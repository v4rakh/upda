package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// The tests in this file drive the binary TestApplication spawns, over HTTP and against Postgres, the way the web
// interface and webhook senders do. Nothing inside the binary is replaced, so a test only fails on behavior a
// client can observe. Each test creates its own records under a distinct application name, which keeps them
// independent of one another and of their order.

const (
	e2eMaxRetries = 2
	// polled work runs every 500ms, so this leaves room for several ticks and retries
	e2eEventually = 20 * time.Second
	e2eTick       = 100 * time.Millisecond
)

type e2eEnv struct {
	baseURL string
	db      *gorm.DB
	users   map[string]string
	// the binary under test and where it writes its coverage, for the commands it runs as a client
	binary      string
	coverageDir string
	// every span the binary exported
	traces *otlpReceiver
	// everything the binary logged so far
	logs func() string
}

func runE2E(t *testing.T, env *e2eEnv) {
	t.Run("session", env.testSession)
	t.Run("webhook ingest", env.testWebhookIngest)
	t.Run("update pagination", env.testUpdatePagination)
	t.Run("update states", env.testUpdateStates)
	t.Run("delete by", env.testDeleteBy)
	t.Run("action pipeline", env.testActionPipeline)
	t.Run("comments", env.testComments)
	t.Run("filter presets", env.testFilterPresets)
	t.Run("api keys", env.testApiKeys)
	t.Run("mcp", env.testMcp)
	t.Run("credentials at rest", env.testCredentialsAtRest)
	t.Run("constants", env.testConstants)
	t.Run("secrets", env.testSecrets)
	t.Run("webhook edit", env.testWebhookEdit)
	t.Run("action edit", env.testActionEdit)
	t.Run("yafe action", env.testYafeAction)
	t.Run("state actions", env.testStateActions)
	t.Run("comment action", env.testCommentAction)
	t.Run("state transitions", env.testStateTransitions)
	t.Run("state reorder", env.testStateReorder)
	t.Run("cli webhook send", env.testCLIWebhookSend)
	t.Run("tracing", env.testTracing)
	t.Run("web interface", env.testWebInterface)
}

// apiClient carries the session cookie by hand: the cookie is Secure, and a cookie jar withholds it over plain http
type apiClient struct {
	baseURL string
	cookies []*http.Cookie
}

func (c *apiClient) request(t *testing.T, method string, path string, body any, header map[string]string) (int, []byte) {
	t.Helper()

	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		reader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(t.Context(), method, c.baseURL+"/api/v1"+path, reader)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	for _, cookie := range c.cookies {
		req.AddCookie(cookie)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	if cookies := resp.Cookies(); len(cookies) > 0 {
		c.cookies = cookies
	}

	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, b
}

// call sends a request, requires the status and decodes the data envelope every JSON response uses
func call[T any](t *testing.T, c *apiClient, method string, path string, body any, wantStatus int) T {
	t.Helper()

	status, b := c.request(t, method, path, body, nil)
	require.Equalf(t, wantStatus, status, "%s %s answered %s", method, path, b)

	var out struct {
		Data T `json:"data"`
	}
	if len(b) > 0 && status < 300 {
		require.NoError(t, json.Unmarshal(b, &out), string(b))
	}

	return out.Data
}

func (env *e2eEnv) login(t *testing.T, user string) *apiClient {
	t.Helper()

	c := &apiClient{baseURL: env.baseURL}
	call[any](t, c, http.MethodPost, "/login", map[string]string{"username": user, "password": env.users[user]}, http.StatusNoContent)
	require.NotEmpty(t, c.cookies, "login set no session cookie")

	return c
}

func (env *e2eEnv) anonymous() *apiClient {
	return &apiClient{baseURL: env.baseURL}
}

func (env *e2eEnv) createWebhook(t *testing.T, c *apiClient, label string, webhookType string, ignoreHost bool) api.WebhookResponse {
	t.Helper()

	w := call[api.WebhookResponse](t, c, http.MethodPost, "/webhooks", api.CreateWebhookRequest{
		Label: label, Type: webhookType, IgnoreHost: ignoreHost, IgnoreHostReplacement: "replaced",
	}, http.StatusOK)
	require.NotEmpty(t, w.Token, "a created webhook must hand out its token once")

	return w
}

func (env *e2eEnv) ingest(t *testing.T, w api.WebhookResponse, body any) (int, []byte) {
	t.Helper()
	return env.anonymous().request(t, http.MethodPost, "/webhooks/"+w.ID, body, map[string]string{api.HeaderWebhookToken: w.Token})
}

func (env *e2eEnv) ingestGeneric(t *testing.T, w api.WebhookResponse, application string, version string) {
	t.Helper()

	status, b := env.ingest(t, w, api.WebhookGenericRequest{Application: application, Host: "web01", Version: version})
	require.Equalf(t, http.StatusNoContent, status, "ingest answered %s", b)
}

func (env *e2eEnv) findUpdates(t *testing.T, c *apiClient, query url.Values) api.UpdatePageResponse {
	t.Helper()
	return call[api.UpdatePageResponse](t, c, http.MethodGet, "/updates?"+query.Encode(), nil, http.StatusOK)
}

// findUpdate returns the only update of an application, which every test keeps unique to itself
func (env *e2eEnv) findUpdate(t *testing.T, c *apiClient, application string) api.UpdateResponse {
	t.Helper()

	page := env.findUpdates(t, c, url.Values{"searchTerm": {application}, "searchIn": {"application"}, "pageSize": {"100"}})
	var found []*api.UpdateResponse
	for _, u := range page.Content {
		if u.Application == application {
			found = append(found, u)
		}
	}
	require.Lenf(t, found, 1, "updates of application %q", application)

	return *found[0]
}

func (env *e2eEnv) eventNames(t *testing.T, c *apiClient, updateID string) []string {
	t.Helper()

	window := call[api.EventWindowResponse](t, c, http.MethodGet, "/events?size=100&updateId="+updateID, nil, http.StatusOK)
	names := make([]string, 0, len(window.Content))
	for _, e := range window.Content {
		names = append(names, e.Name)
	}

	return names
}

// a stolen cookie must stop working once its session logged out, which only a server-side session store ensures
func (env *e2eEnv) testSession(t *testing.T) {
	anonymous := env.anonymous()
	call[any](t, anonymous, http.MethodGet, "/updates", nil, http.StatusUnauthorized)
	call[any](t, anonymous, http.MethodPost, "/login", map[string]string{"username": "alice", "password": "wrong"}, http.StatusForbidden)

	alice := env.login(t, "alice")
	profile := call[map[string]any](t, alice, http.MethodGet, "/profile", nil, http.StatusOK)
	assert.Equal(t, "alice", profile["preferredUsername"])
	call[any](t, alice, http.MethodGet, "/updates", nil, http.StatusOK)

	stolen := &apiClient{baseURL: env.baseURL, cookies: alice.cookies}
	call[any](t, alice, http.MethodPost, "/logout", nil, http.StatusNoContent)
	call[any](t, stolen, http.MethodGet, "/updates", nil, http.StatusUnauthorized)
}

func (env *e2eEnv) testWebhookIngest(t *testing.T) {
	alice := env.login(t, "alice")

	t.Run("generic creates and then updates one update", func(t *testing.T) {
		w := env.createWebhook(t, alice, "e2e-generic", "generic", false)

		env.ingestGeneric(t, w, "e2e-ingest", "1.0.0")
		created := env.findUpdate(t, alice, "e2e-ingest")
		assert.Equal(t, "1.0.0", created.Version)
		assert.Equal(t, "web01", created.Host)
		assert.Equal(t, "e2e-generic", created.Provider, "a request without provider falls back to the webhook label")
		assert.Equal(t, "pending", created.State, "a new update starts in the initial state")

		env.ingestGeneric(t, w, "e2e-ingest", "1.1.0")
		updated := env.findUpdate(t, alice, "e2e-ingest")
		assert.Equal(t, created.ID, updated.ID)
		assert.Equal(t, "1.1.0", updated.Version)

		assert.ElementsMatch(t, []string{"update_created", "update_updated_version"}, env.eventNames(t, alice, created.ID))
	})

	t.Run("a repeated report moves only reportedAt", func(t *testing.T) {
		w := env.createWebhook(t, alice, "e2e-reported", "generic", false)

		env.ingestGeneric(t, w, "e2e-reported", "1.0.0")
		first := env.findUpdate(t, alice, "e2e-reported")
		env.ingestGeneric(t, w, "e2e-reported", "1.0.0")
		again := env.findUpdate(t, alice, "e2e-reported")

		assert.True(t, again.ReportedAt.After(first.ReportedAt), "reportedAt %s did not move past %s", again.ReportedAt, first.ReportedAt)
		assert.True(t, again.UpdatedAt.Equal(first.UpdatedAt), "updatedAt moved without a change")
		assert.ElementsMatch(t, []string{"update_created"}, env.eventNames(t, alice, first.ID))
	})

	t.Run("diun splits the image and replaces the host", func(t *testing.T) {
		w := env.createWebhook(t, alice, "e2e-diun", "diun", true)

		status, b := env.ingest(t, w, api.WebhookDiunRequest{
			DiunVersion: "4", Hostname: "docker01", Status: "update", Provider: "docker",
			Image: "registry:5000/e2e/diun-app:2.0", MimeType: "application/json", Digest: "sha256:abc",
			Created: "2026-01-01T00:00:00Z", Platform: "linux/amd64",
		})
		require.Equalf(t, http.StatusNoContent, status, "ingest answered %s", b)

		u := env.findUpdate(t, alice, "registry:5000/e2e/diun-app")
		assert.Equal(t, "2.0", u.Version)
		assert.Equal(t, "replaced", u.Host)
		assert.Equal(t, "e2e-diun", u.Provider)
	})

	t.Run("an unknown webhook is answered like a wrong token", func(t *testing.T) {
		w := env.createWebhook(t, alice, "e2e-token", "generic", false)
		body := api.WebhookGenericRequest{Application: "e2e-rejected", Host: "web01", Version: "1"}

		wrongToken := w
		wrongToken.Token = "wrong"
		statusWrong, bodyWrong := env.ingest(t, wrongToken, body)

		unknownID := w
		unknownID.ID = "00000000-0000-4000-8000-000000000000"
		statusUnknown, bodyUnknown := env.ingest(t, unknownID, body)

		assert.Equal(t, http.StatusForbidden, statusWrong)
		assert.Equal(t, statusWrong, statusUnknown)
		assert.JSONEq(t, string(bodyWrong), string(bodyUnknown))
		assert.Empty(t, env.findUpdates(t, alice, url.Values{"searchTerm": {"e2e-rejected"}}).Content)
	})

	// replicas behind a load balancer race on the first insert, which only a real unique index reports as a conflict
	t.Run("parallel ingests of one update create it once", func(t *testing.T) {
		w := env.createWebhook(t, alice, "e2e-parallel", "generic", false)
		b, err := json.Marshal(api.WebhookGenericRequest{Application: "e2e-parallel", Host: "web01", Version: "1"})
		require.NoError(t, err)

		statuses := make([]int, 10)
		var wg sync.WaitGroup
		for i := range statuses {
			wg.Go(func() {
				req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, env.baseURL+"/api/v1/webhooks/"+w.ID, bytes.NewReader(b))
				if err != nil {
					return
				}
				req.Header.Set(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
				req.Header.Set(api.HeaderWebhookToken, w.Token)
				resp, err := http.DefaultClient.Do(req)
				if err != nil {
					return
				}
				_ = resp.Body.Close()
				statuses[i] = resp.StatusCode
			})
		}
		wg.Wait()

		for i, status := range statuses {
			assert.Equalf(t, http.StatusNoContent, status, "ingest %d", i)
		}
		u := env.findUpdate(t, alice, "e2e-parallel")
		created := 0
		for _, name := range env.eventNames(t, alice, u.ID) {
			if name == "update_created" {
				created++
			}
		}
		assert.Equal(t, 1, created)
	})

	t.Run("an incomplete payload is refused", func(t *testing.T) {
		w := env.createWebhook(t, alice, "e2e-invalid", "generic", false)

		status, _ := env.ingest(t, w, map[string]string{"application": "e2e-invalid", "host": "web01"})
		assert.Equal(t, http.StatusBadRequest, status)
	})
}

func (env *e2eEnv) testUpdatePagination(t *testing.T) {
	alice := env.login(t, "alice")
	w := env.createWebhook(t, alice, "e2e-page", "generic", false)
	for _, app := range []string{"e2e-page-b", "e2e-page-c", "e2e-page-a"} {
		env.ingestGeneric(t, w, app, "1")
	}

	page := env.findUpdates(t, alice, url.Values{
		"searchTerm": {"e2e-page-"}, "searchIn": {"application"},
		"orderBy": {"application"}, "order": {"asc"}, "pageSize": {"2"}, "page": {"2"},
	})
	assert.EqualValues(t, 3, page.TotalElements)
	assert.EqualValues(t, 2, page.TotalPages)
	require.Len(t, page.Content, 1)
	assert.Equal(t, "e2e-page-c", page.Content[0].Application)

	call[any](t, alice, http.MethodGet, "/updates?orderBy=password", nil, http.StatusBadRequest)
}

// covers the rules spread over update, state definition and transition services, as a client meets them
func (env *e2eEnv) testUpdateStates(t *testing.T) {
	alice := env.login(t, "alice")
	w := env.createWebhook(t, alice, "e2e-states", "generic", false)
	env.ingestGeneric(t, w, "e2e-states", "1")
	u := env.findUpdate(t, alice, "e2e-states")

	setState := func(state string, wantStatus int) {
		t.Helper()
		call[any](t, alice, http.MethodPatch, "/updates/"+u.ID+"/state", api.ModifyUpdateStateRequest{State: state}, wantStatus)
	}
	stateByName := func(name string) api.UpdateStateDefinitionResponse {
		t.Helper()
		all := call[api.UpdateStateDefinitionPageResponse](t, alice, http.MethodGet, "/update-state-definitions", nil, http.StatusOK)
		for _, d := range all.Content {
			if d.Name == name {
				return *d
			}
		}
		t.Fatalf("state %q not found", name)
		return api.UpdateStateDefinitionResponse{}
	}

	review := call[api.UpdateStateDefinitionResponse](t, alice, http.MethodPost, "/update-state-definitions", api.CreateUpdateStateDefinitionRequest{
		Name: "e2ereview", Label: "Review", Color: "gray", Icon: "TagOutlined",
	}, http.StatusOK)
	modify := func(name string, label string) api.ModifyUpdateStateDefinitionRequest {
		return api.ModifyUpdateStateDefinitionRequest{Name: name, Label: label, Color: review.Color, Icon: review.Icon, SortOrder: review.SortOrder}
	}

	setState("nope", http.StatusBadRequest)

	// pending has outgoing transitions, so one to the new state must be added before it is allowed
	setState("e2ereview", http.StatusBadRequest)
	call[api.UpdateStateTransitionResponse](t, alice, http.MethodPost, "/update-state-transitions", api.CreateUpdateStateTransitionRequest{
		FromStateId: stateByName("pending").ID, ToStateId: review.ID,
	}, http.StatusOK)
	setState("e2ereview", http.StatusOK)

	// updates reference a state by name, so a state in use keeps its name and stays
	call[any](t, alice, http.MethodPut, "/update-state-definitions/"+review.ID, modify("e2erenamed", "Review"), http.StatusUnprocessableEntity)
	call[any](t, alice, http.MethodDelete, "/update-state-definitions/"+review.ID, nil, http.StatusUnprocessableEntity)
	relabeled := call[api.UpdateStateDefinitionResponse](t, alice, http.MethodPut, "/update-state-definitions/"+review.ID, modify("e2ereview", "Second look"), http.StatusOK)
	assert.Equal(t, "Second look", relabeled.Label)

	// a state without outgoing transitions allows no move, not even back to the initial state
	setState("approved", http.StatusBadRequest)
	setState("pending", http.StatusBadRequest)
	call[api.UpdateStateTransitionResponse](t, alice, http.MethodPost, "/update-state-transitions", api.CreateUpdateStateTransitionRequest{
		FromStateId: review.ID, ToStateId: stateByName("pending").ID,
	}, http.StatusOK)
	setState("pending", http.StatusOK)
	setState("approved", http.StatusOK)

	env.ingestGeneric(t, w, "e2e-states", "2")
	u = env.findUpdate(t, alice, "e2e-states")
	assert.Equal(t, "2", u.Version)
	assert.Equal(t, "pending", u.State, "a new version returns the update to the initial state")

	setState("ignored", http.StatusOK)
	env.ingestGeneric(t, w, "e2e-states", "3")
	u = env.findUpdate(t, alice, "e2e-states")
	assert.Equal(t, "2", u.Version, "an ignored update skips new versions")
	assert.Equal(t, "ignored", u.State)
	// an ignored update moves only along its transitions, and ignored has none to e2ereview
	setState("e2ereview", http.StatusBadRequest)

	call[any](t, alice, http.MethodPut, "/update-state-definitions/"+review.ID, modify("e2erenamed", "Review"), http.StatusOK)
	call[any](t, alice, http.MethodDelete, "/update-state-definitions/"+review.ID, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodDelete, "/update-state-definitions/"+stateByName("pending").ID, nil, http.StatusBadRequest)

	call[any](t, alice, http.MethodDelete, "/updates/"+u.ID, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodGet, "/updates/"+u.ID, nil, http.StatusNotFound)
}

// a retired host or a removed application takes its updates along, while names only containing it keep theirs
func (env *e2eEnv) testDeleteBy(t *testing.T) {
	alice := env.login(t, "alice")
	w := env.createWebhook(t, alice, "e2e-delete-by", "generic", false)
	ingest := func(application string, provider string, host string) {
		status, b := env.ingest(t, w, api.WebhookGenericRequest{Application: application, Provider: provider, Host: host, Version: "1"})
		require.Equalf(t, http.StatusNoContent, status, "ingest answered %s", b)
	}
	remaining := func(applicationPrefix string) int64 {
		return env.findUpdates(t, alice, url.Values{"searchTerm": {applicationPrefix}, "searchIn": {"application"}}).TotalElements
	}

	call[any](t, alice, http.MethodDelete, "/updates", nil, http.StatusBadRequest)

	ingest("e2e-delete-by-host-a", "e2e-p", "e2e-retired")
	ingest("e2e-delete-by-host-b", "e2e-p", "e2e-retired")
	ingest("e2e-delete-by-host-c", "e2e-p", "e2e-retired-not")
	call[any](t, alice, http.MethodDelete, "/updates?host=e2e-retired", nil, http.StatusNoContent)
	assert.EqualValues(t, 1, remaining("e2e-delete-by-host"))
	call[any](t, alice, http.MethodDelete, "/updates?host=e2e-retired", nil, http.StatusNotFound)

	ingest("e2e-delete-by-app", "e2e-p", "e2e-web1")
	ingest("e2e-delete-by-app", "e2e-p", "e2e-web2")
	ingest("e2e-delete-by-app-not", "e2e-p", "e2e-web1")
	call[any](t, alice, http.MethodDelete, "/updates?application=e2e-delete-by-app", nil, http.StatusNoContent)
	assert.EqualValues(t, 1, remaining("e2e-delete-by-app"))

	ingest("e2e-delete-by-provider-a", "e2e-old", "e2e-web3")
	ingest("e2e-delete-by-provider-b", "e2e-old", "e2e-web4")
	ingest("e2e-delete-by-provider-c", "e2e-new", "e2e-web3")
	call[any](t, alice, http.MethodDelete, "/updates?provider=e2e-old&host=e2e-web3", nil, http.StatusNoContent)
	assert.EqualValues(t, 2, remaining("e2e-delete-by-provider"), "the provider delete reached beyond its host")
}

type receivedRequest struct {
	path string
	body string
}

// newReceiver stands in for the notification target of a shoutrrr action and reports what reached it
func newReceiver(t *testing.T) (*httptest.Server, <-chan receivedRequest) {
	t.Helper()

	received := make(chan receivedRequest, 16)
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		received <- receivedRequest{path: r.URL.Path, body: string(b)}
	}))
	t.Cleanup(srv.Close)

	return srv, received
}

func (env *e2eEnv) invocationsOf(t *testing.T, c *apiClient, actionID string) []*api.ActionInvocationResponse {
	t.Helper()

	page := call[api.ActionInvocationPageResponse](t, c, http.MethodGet, "/action-invocations?pageSize=1000", nil, http.StatusOK)
	var invocations []*api.ActionInvocationResponse
	for _, i := range page.Content {
		if i.ActionID == actionID {
			invocations = append(invocations, i)
		}
	}

	return invocations
}

// awaitInvocation waits until the only invocation of an action reached a final state
func (env *e2eEnv) awaitInvocation(t *testing.T, c *apiClient, actionID string) api.ActionInvocationResponse {
	t.Helper()

	var last *api.ActionInvocationResponse
	require.EventuallyWithTf(t, func(collect *assert.CollectT) {
		invocations := env.invocationsOf(t, c, actionID)
		if !assert.Len(collect, invocations, 1) {
			return
		}
		last = invocations[0]
		assert.Containsf(collect, []string{"success", "error"}, last.State, "invocation %+v", last)
	}, e2eEventually, e2eTick, "invocation of action %s did not finish", actionID)

	return *last
}

// the whole path from a webhook to a notification: event, enqueue task, invoke task and marker expansion
func (env *e2eEnv) testActionPipeline(t *testing.T) {
	alice := env.login(t, "alice")
	srv, received := newReceiver(t)
	target := "generic://" + strings.TrimPrefix(srv.URL, "http://")

	call[any](t, alice, http.MethodPost, "/secrets", api.CreateSecretRequest{Key: "E2E_PATH", Value: "hook-path"}, http.StatusOK)
	call[any](t, alice, http.MethodPost, "/constants", api.CreateConstantRequest{Key: "E2E_TEAM", Value: "ops"}, http.StatusOK)

	matchEvent := "update_created"
	matchApplication := "e2e-action"
	action := call[api.ActionResponse](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
		Label: "e2e-action", Type: "shoutrrr", MatchEvent: &matchEvent, MatchApplication: &matchApplication, Enabled: true,
		Payload: map[string]any{
			"urls": []string{target + "/<SECRET>E2E_PATH</SECRET>?disabletls=yes"},
			"body": "<CONST>E2E_TEAM</CONST>: <VAR>APPLICATION</VAR> <VAR>VERSION</VAR> on <VAR>HOST</VAR>",
		},
	}, http.StatusOK)
	// matches the same event, so the pass that enqueues the enabled action would enqueue it too
	disabled := call[api.ActionResponse](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
		Label: "e2e-action-disabled", Type: "shoutrrr", MatchEvent: &matchEvent, MatchApplication: &matchApplication, Enabled: false,
		Payload: map[string]any{"urls": []string{target + "/disabled?disabletls=yes"}, "body": "disabled"},
	}, http.StatusOK)

	w := env.createWebhook(t, alice, "e2e-action", "generic", false)
	// both match the event, only the second the application
	env.ingestGeneric(t, w, "e2e-action-other", "1.0.0")
	env.ingestGeneric(t, w, "e2e-action", "1.0.0")

	select {
	case got := <-received:
		assert.Equal(t, "/hook-path", got.path)
		assert.Equal(t, "ops: e2e-action 1.0.0 on web01", got.body)
	case <-time.After(e2eEventually):
		t.Fatal("the action did not send a notification")
	}

	invocation := env.awaitInvocation(t, alice, action.ID)
	assert.Equal(t, "success", invocation.State)
	assert.Zero(t, invocation.RetryCount)
	assert.Empty(t, received, "an action must only run for events it matches")
	assert.Empty(t, env.invocationsOf(t, alice, disabled.ID), "a disabled action must not be enqueued")

	t.Run("test sends right away with the given values", func(t *testing.T) {
		result := call[api.ActionTestResponse](t, alice, http.MethodPost, "/actions/"+action.ID+"/test", api.TestActionRequest{
			Application: "tested", Provider: "p", Host: "h", Version: "9", State: "pending",
		}, http.StatusOK)
		assert.Truef(t, result.Success, "test failed: %s", result.Message)

		select {
		case got := <-received:
			assert.Equal(t, "ops: tested 9 on h", got.body)
		case <-time.After(e2eEventually):
			t.Fatal("the test did not send a notification")
		}
	})

	// the configured maximum is the number of attempts, so a failing target is tried exactly that often
	t.Run("a failing target is tried as often as configured, then errors", func(t *testing.T) {
		var attempts atomic.Int32
		failingTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		t.Cleanup(failingTarget.Close)

		app := "e2e-action-fail"
		failing := call[api.ActionResponse](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
			Label: "e2e-action-fail", Type: "shoutrrr", MatchEvent: &matchEvent, MatchApplication: &app, Enabled: true,
			Payload: map[string]any{
				"urls": []string{"generic://" + strings.TrimPrefix(failingTarget.URL, "http://") + "/?disabletls=yes"},
				"body": "x",
			},
		}, http.StatusOK)

		env.ingestGeneric(t, w, app, "1.0.0")

		invocation := env.awaitInvocation(t, alice, failing.ID)
		assert.Equal(t, "error", invocation.State)
		assert.Equal(t, e2eMaxRetries, invocation.RetryCount)
		assert.EqualValues(t, e2eMaxRetries, attempts.Load())
		require.NotNil(t, invocation.Message)
		assert.NotEmpty(t, *invocation.Message)
	})
}

func (env *e2eEnv) testComments(t *testing.T) {
	alice := env.login(t, "alice")
	bob := env.login(t, "bob")
	w := env.createWebhook(t, alice, "e2e-comments", "generic", false)
	env.ingestGeneric(t, w, "e2e-comments", "1")
	u := env.findUpdate(t, alice, "e2e-comments")

	comment := call[api.CommentResponse](t, alice, http.MethodPost, "/comments/"+u.ID, api.CreateCommentRequest{Content: "first"}, http.StatusOK)
	assert.Equal(t, "alice", comment.Author)

	// session users hold every role, so bob is an admin: he may delete but never edit another user's comment
	call[any](t, bob, http.MethodPatch, "/comments/"+comment.ID+"/content", api.ModifyCommentContentRequest{Content: "bob was here"}, http.StatusForbidden)
	content := func() string {
		t.Helper()
		page := call[api.CommentPageResponse](t, bob, http.MethodGet, "/comments/"+u.ID, nil, http.StatusOK)
		require.Len(t, page.Content, 1)
		return page.Content[0].Content
	}
	// read before alice edits, or her edit would hide a refused one that was written anyway
	assert.Equal(t, "first", content())

	call[any](t, alice, http.MethodPatch, "/comments/"+comment.ID+"/content", api.ModifyCommentContentRequest{Content: "edited"}, http.StatusOK)
	assert.Equal(t, "edited", content())

	assert.Contains(t, env.eventNames(t, alice, u.ID), "comment_created")

	call[any](t, bob, http.MethodDelete, "/comments/"+comment.ID, nil, http.StatusNoContent)
	page := call[api.CommentPageResponse](t, alice, http.MethodGet, "/comments/"+u.ID, nil, http.StatusOK)
	assert.Empty(t, page.Content)
}

func (env *e2eEnv) testFilterPresets(t *testing.T) {
	alice := env.login(t, "alice")

	preset := call[api.FilterPresetResponse](t, alice, http.MethodPost, "/filter-presets", api.CreateFilterPresetRequest{
		Type: "update", Label: "e2e-preset", Parameters: "state=pending",
	}, http.StatusOK)

	labels := func() []string {
		page := call[api.FilterPresetPageResponse](t, alice, http.MethodGet, "/filter-presets/update", nil, http.StatusOK)
		var l []string
		for _, p := range page.Content {
			l = append(l, p.Label)
		}
		return l
	}
	assert.Contains(t, labels(), "e2e-preset")

	call[any](t, alice, http.MethodDelete, "/filter-presets/"+preset.ID, nil, http.StatusNoContent)
	assert.NotContains(t, labels(), "e2e-preset")
}

// secret values and webhook tokens are encrypted by model hooks, which only a look at the table can confirm
func (env *e2eEnv) testCredentialsAtRest(t *testing.T) {
	alice := env.login(t, "alice")

	const plain = "e2e-plain-secret-value"
	created := call[api.SecretResponse](t, alice, http.MethodPost, "/secrets", api.CreateSecretRequest{Key: "E2E_AT_REST", Value: plain}, http.StatusOK)
	storedValue := func() string {
		t.Helper()
		var stored string
		require.NoError(t, env.db.Raw("select value from secrets where id = ?", created.ID).Scan(&stored).Error)
		require.NotEmpty(t, stored)
		return stored
	}
	// most secrets are never edited, so the value written on create must already be encrypted
	assert.NotContains(t, storedValue(), plain)

	updated := plain + "-updated"
	call[any](t, alice, http.MethodPatch, "/secrets/"+created.ID+"/value", api.ModifySecretValueRequest{Value: updated}, http.StatusOK)
	assert.NotContains(t, storedValue(), plain)

	w := env.createWebhook(t, alice, "e2e-at-rest", "generic", false)
	var stored string
	require.NoError(t, env.db.Raw("select token from webhooks where id = ?", w.ID).Scan(&stored).Error)
	assert.NotEmpty(t, stored)
	assert.NotEqual(t, w.Token, stored)

	// the stored token still authorizes, so it is decrypted on read rather than merely mangled
	status, b := env.ingest(t, w, api.WebhookGenericRequest{Application: "e2e-at-rest", Host: "h", Version: "1"})
	assert.Equalf(t, http.StatusNoContent, status, "ingest answered %s", b)
}
