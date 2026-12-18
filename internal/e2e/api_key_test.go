package e2e

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (env *e2eEnv) createApiKey(t *testing.T, c *apiClient, label string, role string) api.ApiKeyResponse {
	t.Helper()

	expiresAt := time.Now().Add(time.Hour)
	key := call[api.ApiKeyResponse](t, c, http.MethodPost, "/api-keys", api.CreateApiKeyRequest{Label: label, Role: role, ExpiresAt: &expiresAt}, http.StatusOK)
	require.True(t, strings.HasPrefix(key.Key, "upda_"), "key %q lacks its prefix", key.Key)

	return key
}

func (env *e2eEnv) testApiKeys(t *testing.T) {
	alice := env.login(t, "alice")
	bob := env.login(t, "bob")

	created := env.createApiKey(t, alice, "e2e-key", "operator")
	assert.Equal(t, "alice", created.Owner)
	assert.Equal(t, "operator", created.Role)

	var stored []string
	require.NoError(t, env.db.Raw("select key_hash from api_keys where id = ?", created.ID).Scan(&stored).Error)
	require.Len(t, stored, 1)
	assert.NotContains(t, stored[0], created.Key, "the key is stored, not its hash")

	listed := func(c *apiClient) map[string]*api.ApiKeyResponse {
		t.Helper()
		page := call[api.ApiKeyPageResponse](t, c, http.MethodGet, "/api-keys", nil, http.StatusOK)
		m := map[string]*api.ApiKeyResponse{}
		for _, e := range page.Content {
			m[e.ID] = e
		}
		return m
	}
	require.Contains(t, listed(alice), created.ID)
	assert.Empty(t, listed(alice)[created.ID].Key, "a listed key shows the key itself")

	past := time.Now().Add(-time.Minute)
	call[any](t, alice, http.MethodPost, "/api-keys", api.CreateApiKeyRequest{Label: "e2e-expired", Role: "viewer", ExpiresAt: &past}, http.StatusBadRequest)
	call[any](t, alice, http.MethodPost, "/api-keys", api.CreateApiKeyRequest{Label: "e2e-role", Role: "owner"}, http.StatusBadRequest)

	// a key without expiry is allowed
	forever := call[api.ApiKeyResponse](t, alice, http.MethodPost, "/api-keys", api.CreateApiKeyRequest{Label: "e2e-forever", Role: "viewer"}, http.StatusOK)
	assert.Nil(t, forever.ExpiresAt)

	// session users hold every role, so bob is an admin who sees and revokes alice's keys
	require.Contains(t, listed(bob), forever.ID)
	call[any](t, bob, http.MethodDelete, "/api-keys/"+forever.ID, nil, http.StatusNoContent)

	call[any](t, alice, http.MethodDelete, "/api-keys/"+created.ID, nil, http.StatusNoContent)
	call[any](t, alice, http.MethodDelete, "/api-keys/"+created.ID, nil, http.StatusNotFound)
	assert.NotContains(t, listed(alice), created.ID)
}
