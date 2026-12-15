package server

import (
	"net/http"
	"os"
	"os/exec"
	"testing"

	"git.myservermanager.com/varakh/upda/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// webhook send is how scripts report updates, so it runs as the binary against the daemon
func (env *e2eEnv) testCLIWebhookSend(t *testing.T) {
	alice := env.login(t, "alice")
	w := env.createWebhook(t, alice, "e2e-cli", "generic", false)

	send := func(env2 []string, args ...string) ([]byte, error) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), env.binary, append([]string{"webhook", "send"}, args...)...)
		cmd.Env = append(os.Environ(), append(env2, "GOCOVERDIR="+env.coverageDir)...)
		return cmd.CombinedOutput()
	}

	out, err := send(nil, "--url", env.baseURL, "--webhook-id", w.ID, "--webhook-token", w.Token,
		"--application", "e2e-cli", "--host", "web01", "--application-version", "1.0.0", "--provider", "cli", "--metadata", "team=ops")
	require.NoError(t, err, string(out))
	u := env.findUpdate(t, alice, "e2e-cli")
	assert.Equal(t, "1.0.0", u.Version)
	assert.Equal(t, "web01", u.Host)
	assert.Equal(t, "cli", u.Provider)
	// the list leaves metadata out, the update itself carries the whole request
	stored := call[api.UpdateResponse](t, alice, http.MethodGet, "/updates/"+u.ID, nil, http.StatusOK)
	require.IsType(t, map[string]any{}, stored.Metadata)
	assert.Equal(t, map[string]any{"team": "ops"}, stored.Metadata.(map[string]any)["metadata"])

	// without the update flags the first argument is the whole payload, and the connection comes from the environment
	connection := []string{"UPDA_SERVER_URL=" + env.baseURL, "UPDA_WEBHOOK_ID=" + w.ID, "UPDA_WEBHOOK_TOKEN=" + w.Token}
	out, err = send(connection, `{"application":"e2e-cli","provider":"cli","host":"web01","version":"2.0.0"}`)
	require.NoError(t, err, string(out))
	assert.Equal(t, "2.0.0", env.findUpdate(t, alice, "e2e-cli").Version)

	_, err = send(connection, "not json")
	assert.Error(t, err)
	_, err = send(nil, "--url", env.baseURL, "--webhook-id", w.ID, "--webhook-token", "wrong", `{"application":"e2e-cli","provider":"cli","host":"web01","version":"3.0.0"}`)
	assert.Error(t, err, "a refused webhook must fail the command")
	assert.Equal(t, "2.0.0", env.findUpdate(t, alice, "e2e-cli").Version)
}
