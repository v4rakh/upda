import { defineConfig } from '@playwright/test';

// Runs against an upda daemon that serves this web interface, started by TestApplication in internal/e2e or by hand.
// See e2e/helpers.ts for the environment it expects.
export default defineConfig({
	testDir: './e2e',
	// one daemon and one database serve every test, so they run one after another
	workers: 1,
	forbidOnly: true,
	reporter: 'list',
	// the action pipeline is polled, so a notification can take several seconds to arrive
	timeout: 60_000,
	expect: { timeout: 10_000 },
	use: {
		baseURL: process.env.E2E_BASE_URL,
		// the nix devShell provides chromium only, without the headless shell
		channel: 'chromium',
		trace: 'retain-on-failure'
	}
});
