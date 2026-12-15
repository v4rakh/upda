package server

import (
	"net/http"
	"testing"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (env *e2eEnv) states(t *testing.T, c *apiClient) []*api.UpdateStateDefinitionResponse {
	t.Helper()
	return call[api.UpdateStateDefinitionPageResponse](t, c, http.MethodGet, "/update-state-definitions", nil, http.StatusOK).Content
}

func (env *e2eEnv) testStateTransitions(t *testing.T) {
	alice := env.login(t, "alice")

	var pending *api.UpdateStateDefinitionResponse
	for _, s := range env.states(t, alice) {
		if s.Name == "pending" {
			pending = s
		}
	}
	require.NotNil(t, pending)

	hold := call[api.UpdateStateDefinitionResponse](t, alice, http.MethodPost, "/update-state-definitions", api.CreateUpdateStateDefinitionRequest{
		Name: "e2ehold", Label: "Hold", Color: "gray", Icon: "TagOutlined",
	}, http.StatusOK)
	// a deferred call still has the test context, which is canceled before cleanup functions run
	defer call[any](t, alice, http.MethodDelete, "/update-state-definitions/"+hold.ID, nil, http.StatusNoContent)
	transition := call[api.UpdateStateTransitionResponse](t, alice, http.MethodPost, "/update-state-transitions", api.CreateUpdateStateTransitionRequest{
		FromStateId: pending.ID, ToStateId: hold.ID,
	}, http.StatusOK)

	fromPending := func() []string {
		t.Helper()
		page := call[api.UpdateStateTransitionPageResponse](t, alice, http.MethodGet, "/update-state-transitions/from/"+pending.ID, nil, http.StatusOK)
		return idsOf(page.Content, func(tr *api.UpdateStateTransitionResponse) string { return tr.ID })
	}
	assert.Contains(t, fromPending(), transition.ID)

	w := env.createWebhook(t, alice, "e2e-transitions", "generic", false)
	env.ingestGeneric(t, w, "e2e-transitions", "1")
	u := env.findUpdate(t, alice, "e2e-transitions")

	call[any](t, alice, http.MethodDelete, "/update-state-transitions/"+transition.ID, nil, http.StatusNoContent)
	assert.NotContains(t, fromPending(), transition.ID)
	// pending keeps its other outgoing transitions, so without this one the move is refused
	call[any](t, alice, http.MethodPatch, "/updates/"+u.ID+"/state", api.ModifyUpdateStateRequest{State: hold.Name}, http.StatusBadRequest)
}

func (env *e2eEnv) testStateReorder(t *testing.T) {
	alice := env.login(t, "alice")
	before := env.states(t, alice)
	require.GreaterOrEqual(t, len(before), 2)

	reorder := func(items []api.ReorderUpdateStateDefinitionItem) {
		t.Helper()
		call[any](t, alice, http.MethodPatch, "/update-state-definitions/reorder", api.ReorderUpdateStateDefinitionsRequest{Items: items}, http.StatusNoContent)
	}

	// the last state moves to the front, every other one keeps its place behind it
	last := before[len(before)-1]
	moved := []api.ReorderUpdateStateDefinitionItem{{ID: last.ID, SortOrder: 0}}
	restore := make([]api.ReorderUpdateStateDefinitionItem, 0, len(before))
	for _, s := range before {
		restore = append(restore, api.ReorderUpdateStateDefinitionItem{ID: s.ID, SortOrder: s.SortOrder})
		if s.ID != last.ID {
			moved = append(moved, api.ReorderUpdateStateDefinitionItem{ID: s.ID, SortOrder: s.SortOrder + 1})
		}
	}
	// the web interface tests run later and expect the default order
	defer reorder(restore)

	reorder(moved)
	after := idsOf(env.states(t, alice), func(s *api.UpdateStateDefinitionResponse) string { return s.ID })
	want := append([]string{last.ID}, idsOf(before[:len(before)-1], func(s *api.UpdateStateDefinitionResponse) string { return s.ID })...)
	assert.Equal(t, want, after)
}
