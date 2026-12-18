package e2e

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bearerTransport struct {
	key string
}

func (b *bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.key)
	return http.DefaultTransport.RoundTrip(r)
}

func (env *e2eEnv) mcpSession(t *testing.T, key string) (*mcp.ClientSession, error) {
	t.Helper()

	client := mcp.NewClient(&mcp.Implementation{Name: "e2e", Version: "1"}, nil)
	session, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{
		Endpoint:   env.baseURL + "/api/v1/mcp",
		HTTPClient: &http.Client{Transport: &bearerTransport{key: key}},
		MaxRetries: -1,
	}, nil)
	if err == nil {
		t.Cleanup(func() { _ = session.Close() })
	}

	return session, err
}

// callTool requires the call to succeed and decodes its structured content
func callTool[T any](t *testing.T, s *mcp.ClientSession, name string, args map[string]any) T {
	t.Helper()

	res, err := s.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	require.NoError(t, err)
	require.Falsef(t, res.IsError, "%s failed: %+v", name, res.Content)

	b, err := json.Marshal(res.StructuredContent)
	require.NoError(t, err)
	var out T
	require.NoError(t, json.Unmarshal(b, &out))

	return out
}

func toolNames(t *testing.T, s *mcp.ClientSession) []string {
	t.Helper()

	res, err := s.ListTools(t.Context(), nil)
	require.NoError(t, err)
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}

	return names
}

func (env *e2eEnv) testMcp(t *testing.T) {
	alice := env.login(t, "alice")
	w := env.createWebhook(t, alice, "e2e-mcp", "generic", false)
	env.ingestGeneric(t, w, "e2e-mcp", "1")
	u := env.findUpdate(t, alice, "e2e-mcp")

	status, _ := alice.request(t, http.MethodPost, "/mcp", map[string]any{}, nil)
	assert.Equal(t, http.StatusUnauthorized, status, "a session cookie must not open the MCP endpoint")
	_, err := env.mcpSession(t, "upda_unknown")
	require.Error(t, err, "an unknown key connected")

	operatorKey := env.createApiKey(t, alice, "e2e-mcp-operator", "operator")
	operator, err := env.mcpSession(t, operatorKey.Key)
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{"list_updates", "get_update", "list_update_states", "list_events", "list_comments", "set_update_state", "add_comment"}, toolNames(t, operator))

	page := callTool[api.UpdatePageResponse](t, operator, "list_updates", map[string]any{"searchTerm": "e2e-mcp"})
	require.Len(t, page.Content, 1)
	assert.Equal(t, u.ID, page.Content[0].ID)

	got := callTool[api.UpdateResponse](t, operator, "get_update", map[string]any{"id": u.ID})
	assert.Equal(t, "e2e-mcp", got.Application)
	assert.Equal(t, "pending", got.State)

	// the server checks input with the rules of the REST API, so an order clause cannot be smuggled in
	res, err := operator.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_updates", Arguments: map[string]any{"orderBy": "id; drop table updates"}})
	require.NoError(t, err)
	assert.True(t, res.IsError)

	states := callTool[struct {
		Transitions []struct{ From, To string } `json:"transitions"`
	}](t, operator, "list_update_states", nil)
	i := slices.IndexFunc(states.Transitions, func(tr struct{ From, To string }) bool { return tr.From == "pending" })
	require.GreaterOrEqual(t, i, 0, "no transition leaves pending")
	target := states.Transitions[i].To

	moved := callTool[api.UpdateResponse](t, operator, "set_update_state", map[string]any{"id": u.ID, "state": target})
	assert.Equal(t, target, moved.State)

	comment := callTool[api.CommentResponse](t, operator, "add_comment", map[string]any{"updateId": u.ID, "content": "via mcp"})
	assert.Equal(t, "alice", comment.Author, "a comment is authored by the key's owner")

	comments := callTool[api.CommentPageResponse](t, operator, "list_comments", map[string]any{"updateId": u.ID})
	require.Len(t, comments.Content, 1)
	assert.Equal(t, "via mcp", comments.Content[0].Content)

	events := callTool[api.EventWindowResponse](t, operator, "list_events", map[string]any{"updateId": u.ID, "size": 100})
	var names []string
	for _, e := range events.Content {
		names = append(names, e.Name)
	}
	assert.Contains(t, names, "update_updated_state")
	assert.Contains(t, names, "comment_created")

	viewerKey := env.createApiKey(t, alice, "e2e-mcp-viewer", "viewer")
	viewer, err := env.mcpSession(t, viewerKey.Key)
	require.NoError(t, err)
	assert.NotContains(t, toolNames(t, viewer), "set_update_state")
	assert.NotContains(t, toolNames(t, viewer), "add_comment")
	res, err = viewer.CallTool(t.Context(), &mcp.CallToolParams{Name: "add_comment", Arguments: map[string]any{"updateId": u.ID, "content": "denied"}})
	if err == nil {
		assert.True(t, res.IsError, "a viewer key wrote a comment")
	}

	// a revoked key stops working with the next request, nothing is cached
	call[any](t, alice, http.MethodDelete, "/api-keys/"+operatorKey.ID, nil, http.StatusNoContent)
	_, err = operator.CallTool(t.Context(), &mcp.CallToolParams{Name: "list_updates"})
	require.Error(t, err)
	assert.True(t, strings.Contains(err.Error(), "401") || strings.Contains(strings.ToLower(err.Error()), "unauthorized"), err.Error())
}
