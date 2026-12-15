package server

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

const envTestWebDir = "TEST_WEB_DIR"

// testWebInterface runs the Playwright suite of the web directory in a browser against the UI this binary embeds,
// which needs a binary built with -tags prod and Playwright's browsers, as the Nix dev shell provides them
func (env *e2eEnv) testWebInterface(t *testing.T) {
	webDir := os.Getenv(envTestWebDir)
	if webDir == "" {
		t.Skipf("'%s' environment not set", envTestWebDir)
	}

	cmd := exec.CommandContext(t.Context(), "pnpm", "exec", "playwright", "test")
	cmd.Dir = webDir
	cmd.Env = append(os.Environ(),
		"E2E_BASE_URL="+env.baseURL,
		"E2E_ALICE_PASSWORD="+env.users["alice"],
		"E2E_BOB_PASSWORD="+env.users["bob"],
	)
	out, err := cmd.CombinedOutput()
	t.Logf("%s", out)
	require.NoError(t, err, "the Playwright suite failed, see its report above")
}
