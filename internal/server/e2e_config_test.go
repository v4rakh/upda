package server

import (
	"net/http"
	"testing"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (env *e2eEnv) testConstants(t *testing.T) {
	alice := env.login(t, "alice")

	created := call[api.ConstantResponse](t, alice, http.MethodPost, "/constants", api.CreateConstantRequest{Key: "E2E_ROUND_TRIP", Value: "one"}, http.StatusOK)
	path := "/constants/" + created.ID

	call[any](t, alice, http.MethodPatch, path+"/value", api.ModifyConstantValueRequest{Value: "two"}, http.StatusOK)
	got := call[api.ConstantResponse](t, alice, http.MethodGet, path, nil, http.StatusOK)
	assert.Equal(t, "E2E_ROUND_TRIP", got.Key)
	assert.Equal(t, "two", got.Value)

	page := call[api.ConstantPageResponse](t, alice, http.MethodGet, "/constants", nil, http.StatusOK)
	assert.Contains(t, idsOf(page.Content, func(c *api.ConstantResponse) string { return c.ID }), created.ID)

	call[any](t, alice, http.MethodDelete, path, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodGet, path, nil, http.StatusNotFound)
}

// the value of a secret is only ever written, a read hands out its key alone
func (env *e2eEnv) testSecrets(t *testing.T) {
	alice := env.login(t, "alice")

	created := call[api.SecretResponse](t, alice, http.MethodPost, "/secrets", api.CreateSecretRequest{Key: "E2E_ROUND_TRIP", Value: "hidden"}, http.StatusOK)
	path := "/secrets/" + created.ID

	got := call[api.SecretResponse](t, alice, http.MethodGet, path, nil, http.StatusOK)
	assert.Equal(t, "E2E_ROUND_TRIP", got.Key)
	assert.Empty(t, got.Value)

	page := call[api.SecretPageResponse](t, alice, http.MethodGet, "/secrets", nil, http.StatusOK)
	var listed *api.SecretResponse
	for _, s := range page.Content {
		if s.ID == created.ID {
			listed = s
		}
	}
	require.NotNil(t, listed, "the created secret is not listed")
	assert.Empty(t, listed.Value)

	call[any](t, alice, http.MethodDelete, path, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodGet, path, nil, http.StatusNotFound)
}

// an edit writes the webhook through the hook that encrypts its token, so it must leave the token working
func (env *e2eEnv) testWebhookEdit(t *testing.T) {
	alice := env.login(t, "alice")
	w := env.createWebhook(t, alice, "e2e-webhook-edit", "generic", false)
	path := "/webhooks/" + w.ID

	call[any](t, alice, http.MethodPatch, path+"/label", api.ModifyWebhookLabelRequest{Label: "e2e-webhook-renamed"}, http.StatusOK)
	call[any](t, alice, http.MethodPatch, path+"/ignore-host", api.ModifyWebhookIgnoreHostRequest{IgnoreHost: true}, http.StatusOK)
	call[any](t, alice, http.MethodPatch, path+"/ignore-host-replacement", api.ModifyWebhookIgnoreHostReplacementRequest{IgnoreHostReplacement: "e2e-replaced"}, http.StatusOK)

	got := call[api.WebhookResponse](t, alice, http.MethodGet, path, nil, http.StatusOK)
	assert.Equal(t, "e2e-webhook-renamed", got.Label)
	assert.True(t, got.IgnoreHost)
	assert.Equal(t, "e2e-replaced", got.IgnoreHostReplacement)
	assert.Empty(t, got.Token, "only the create hands out the token")

	page := call[api.WebhookPageResponse](t, alice, http.MethodGet, "/webhooks?pageSize=1000", nil, http.StatusOK)
	assert.Contains(t, idsOf(page.Content, func(w *api.WebhookResponse) string { return w.ID }), w.ID)

	env.ingestGeneric(t, w, "e2e-webhook-edit", "1")
	u := env.findUpdate(t, alice, "e2e-webhook-edit")
	assert.Equal(t, "e2e-replaced", u.Host)
	assert.Equal(t, "e2e-webhook-renamed", u.Provider, "an ingest without provider takes the webhook label")

	call[any](t, alice, http.MethodDelete, path, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodGet, path, nil, http.StatusNotFound)
	status, _ := env.ingest(t, w, api.WebhookGenericRequest{Application: "e2e-webhook-edit", Host: "h", Version: "2"})
	assert.Equal(t, http.StatusForbidden, status)
}

func idsOf[T any](items []T, id func(T) string) []string {
	ids := make([]string, 0, len(items))
	for _, i := range items {
		ids = append(ids, id(i))
	}
	return ids
}
