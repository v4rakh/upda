package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// awaitEventsEnqueued waits until the enqueue task handled every event, after which a matching action has its invocation
func (env *e2eEnv) awaitEventsEnqueued(t *testing.T) {
	t.Helper()

	require.Eventually(t, func() bool {
		var created int64
		require.NoError(t, env.db.Raw("select count(*) from events where state = ?", "created").Scan(&created).Error)
		return created == 0
	}, e2eEventually, e2eTick, "events were not enqueued")
}

// every edit changes what the action matches or sends, so only an action that reads the edited values runs as expected
func (env *e2eEnv) testActionEdit(t *testing.T) {
	alice := env.login(t, "alice")
	srv, received := newReceiver(t)
	target := "generic://" + strings.TrimPrefix(srv.URL, "http://")

	app := "e2e-action-edit"
	created := "update_created"
	action := call[api.ActionResponse](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
		Label: app, Type: "shoutrrr", MatchEvent: &created, MatchApplication: &app, Enabled: true,
		Payload: map[string]any{"urls": []string{target + "/before?disabletls=yes"}, "body": "before"},
	}, http.StatusOK)
	path := "/actions/" + action.ID
	w := env.createWebhook(t, alice, app, "generic", false)

	versionChanged := "update_updated_version"
	host := "web01"
	call[any](t, alice, http.MethodPatch, path+"/label", api.ModifyActionLabelRequest{Label: "e2e-action-edited"}, http.StatusOK)
	call[any](t, alice, http.MethodPatch, path+"/match-event", api.ModifyActionMatchEventRequest{MatchEvent: &versionChanged}, http.StatusOK)
	call[any](t, alice, http.MethodPatch, path+"/match-host", api.ModifyActionMatchHostRequest{MatchHost: &host}, http.StatusOK)
	// an ingest without provider takes the webhook label
	call[any](t, alice, http.MethodPatch, path+"/match-provider", api.ModifyActionMatchProviderRequest{MatchProvider: &w.Label}, http.StatusOK)
	call[any](t, alice, http.MethodPatch, path+"/match-application", api.ModifyActionMatchApplicationRequest{MatchApplication: &app}, http.StatusOK)
	call[any](t, alice, http.MethodPatch, path+"/payload", api.ModifyActionTypeAndPayloadRequest{
		Type: "shoutrrr", Payload: map[string]any{"urls": []string{target + "/after?disabletls=yes"}, "body": "<VAR>VERSION</VAR>"},
	}, http.StatusOK)

	got := call[api.ActionResponse](t, alice, http.MethodGet, path, nil, http.StatusOK)
	assert.Equal(t, "e2e-action-edited", got.Label)
	assert.Equal(t, &versionChanged, got.MatchEvent)
	assert.Equal(t, &host, got.MatchHost)
	assert.Equal(t, &w.Label, got.MatchProvider)
	page := call[api.ActionPageResponse](t, alice, http.MethodGet, "/actions?pageSize=1000", nil, http.StatusOK)
	assert.Contains(t, idsOf(page.Content, func(a *api.ActionResponse) string { return a.ID }), action.ID)

	// the first version creates the update, which the action no longer matches
	env.ingestGeneric(t, w, app, "1")
	env.ingestGeneric(t, w, app, "2")
	select {
	case r := <-received:
		assert.Equal(t, "/after", r.path)
		assert.Equal(t, "2", r.body)
	case <-time.After(e2eEventually):
		t.Fatal("the edited action did not send a notification")
	}
	invocation := env.awaitInvocation(t, alice, action.ID)
	assert.Equal(t, "success", invocation.State)

	call[any](t, alice, http.MethodPatch, path+"/enabled", api.ModifyActionEnabledRequest{Enabled: false}, http.StatusOK)
	env.ingestGeneric(t, w, app, "3")
	env.awaitEventsEnqueued(t)
	assert.Len(t, env.invocationsOf(t, alice, action.ID), 1, "a disabled action must not be enqueued")

	invocationPath := "/action-invocations/" + invocation.ID
	assert.Equal(t, invocation.ID, call[api.ActionInvocationResponse](t, alice, http.MethodGet, invocationPath, nil, http.StatusOK).ID)
	call[any](t, alice, http.MethodDelete, invocationPath, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodGet, invocationPath, nil, http.StatusNotFound)

	call[any](t, alice, http.MethodDelete, path, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodGet, path, nil, http.StatusNotFound)

	u := env.findUpdate(t, alice, app)
	window := call[api.EventWindowResponse](t, alice, http.MethodGet, "/events?size=100&updateId="+u.ID, nil, http.StatusOK)
	require.NotEmpty(t, window.Content)
	event := window.Content[0]
	eventPath := "/events/" + event.ID
	assert.Equal(t, event.Name, call[api.EventResponse](t, alice, http.MethodGet, eventPath, nil, http.StatusOK).Name)
	call[any](t, alice, http.MethodDelete, eventPath, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodGet, eventPath, nil, http.StatusNotFound)
}

type yafeJob struct {
	path   string
	apiKey string
	flow   string
	inputs map[string]string
	// the trace of the invocation, continued in yafe
	traceparent string
}

// a yafe action enqueues a job through yafe's REST API, which a stub stands in for
func (env *e2eEnv) testYafeAction(t *testing.T) {
	alice := env.login(t, "alice")

	jobs := make(chan yafeJob, 4)
	yafe := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Flow   string            `json:"flow"`
			Inputs map[string]string `json:"inputs"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		jobs <- yafeJob{path: r.URL.Path, apiKey: r.Header.Get("X-Api-Key"), flow: body.Flow, inputs: body.Inputs, traceparent: r.Header.Get("traceparent")}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"job_id":"e2e-job"}`))
	}))
	t.Cleanup(yafe.Close)

	app := "e2e-yafe"
	created := "update_created"
	call[any](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
		Label: app, Type: "yafe", MatchEvent: &created, MatchApplication: &app, Enabled: true,
		Payload: map[string]any{"url": yafe.URL},
	}, http.StatusBadRequest)

	call[any](t, alice, http.MethodPost, "/secrets", api.CreateSecretRequest{Key: "E2E_YAFE_KEY", Value: "yafe-key"}, http.StatusOK)
	action := call[api.ActionResponse](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
		Label: app, Type: "yafe", MatchEvent: &created, MatchApplication: &app, Enabled: true,
		Payload: map[string]any{
			"url": yafe.URL + "/", "apiKey": "<SECRET>E2E_YAFE_KEY</SECRET>", "flow": "deploy",
			"inputs": map[string]string{"VERSION": "<VAR>VERSION</VAR>"},
		},
	}, http.StatusOK)

	w := env.createWebhook(t, alice, app, "generic", false)
	env.ingestGeneric(t, w, app, "1.2.3")

	select {
	case job := <-jobs:
		assert.Equal(t, "/api/v1/jobs", job.path)
		assert.Equal(t, "yafe-key", job.apiKey)
		assert.Equal(t, "deploy", job.flow)
		assert.Equal(t, map[string]string{"VERSION": "1.2.3"}, job.inputs)
		assert.NotEmpty(t, job.traceparent, "yafe must continue the invocation's trace")
	case <-time.After(e2eEventually):
		t.Fatal("the action did not enqueue a job")
	}
	assert.Equal(t, "success", env.awaitInvocation(t, alice, action.ID).State)
}

// awaitReceived waits for the next request a receiver got
func awaitReceived(t *testing.T, received <-chan receivedRequest) receivedRequest {
	t.Helper()

	select {
	case r := <-received:
		return r
	case <-time.After(e2eEventually):
		t.Fatal("the action did not send a notification")
		return receivedRequest{}
	}
}

// a new version resets the update to the initial state, so its event must carry the state the update is left in
func (env *e2eEnv) testStateActions(t *testing.T) {
	alice := env.login(t, "alice")
	srv, received := newReceiver(t)
	target := "generic://" + strings.TrimPrefix(srv.URL, "http://")

	app := "e2e-state-action"
	w := env.createWebhook(t, alice, app, "generic", false)
	env.ingestGeneric(t, w, app, "1")
	u := env.findUpdate(t, alice, app)

	stateChanged, versionChanged := "update_updated_state", "update_updated_version"
	for event, body := range map[string]string{stateChanged: "<VAR>STATE</VAR>", versionChanged: "<VAR>VERSION</VAR> <VAR>STATE</VAR>"} {
		call[any](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
			Label: app + "-" + event, Type: "shoutrrr", MatchEvent: &event, MatchApplication: &app, Enabled: true,
			Payload: map[string]any{"urls": []string{target + "/" + event + "?disabletls=yes"}, "body": body},
		}, http.StatusOK)
	}

	call[any](t, alice, http.MethodPatch, "/updates/"+u.ID+"/state", api.ModifyUpdateStateRequest{State: "approved"}, http.StatusOK)
	assert.Equal(t, receivedRequest{path: "/" + stateChanged, body: "approved"}, awaitReceived(t, received))

	env.ingestGeneric(t, w, app, "2")
	assert.Equal(t, receivedRequest{path: "/" + versionChanged, body: "2 pending"}, awaitReceived(t, received))
}

// an action without an event match runs for every event, comments included
func (env *e2eEnv) testCommentAction(t *testing.T) {
	alice := env.login(t, "alice")
	srv, received := newReceiver(t)
	target := "generic://" + strings.TrimPrefix(srv.URL, "http://")

	app := "e2e-comment-action"
	w := env.createWebhook(t, alice, app, "generic", false)
	env.ingestGeneric(t, w, app, "1")
	u := env.findUpdate(t, alice, app)
	// created after update_created was enqueued, so the comment is the only event it meets
	env.awaitEventsEnqueued(t)

	action := call[api.ActionResponse](t, alice, http.MethodPost, "/actions", api.CreateActionRequest{
		Label: app, Type: "shoutrrr", MatchApplication: &app, Enabled: true,
		Payload: map[string]any{
			"urls": []string{target + "/?disabletls=yes"},
			"body": "<VAR>COMMENT_AUTHOR</VAR>: <VAR>COMMENT_CONTENT</VAR>",
		},
	}, http.StatusOK)

	call[any](t, alice, http.MethodPost, "/comments/"+u.ID, api.CreateCommentRequest{Content: "looks good"}, http.StatusOK)
	assert.Equal(t, "alice: looks good", awaitReceived(t, received).body)
	assert.Equal(t, "success", env.awaitInvocation(t, alice, action.ID).State)
}
