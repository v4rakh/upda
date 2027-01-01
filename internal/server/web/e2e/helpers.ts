import { APIRequestContext, expect, Page } from '@playwright/test';
import { randomUUID } from 'node:crypto';

// The binary under test must run with session auth and these two users. TestApplication in internal/e2e sets
// them; to run against your own instance, export E2E_BASE_URL, E2E_ALICE_PASSWORD and E2E_BOB_PASSWORD.
export type User = 'alice' | 'bob';

const passwords: Record<User, string | undefined> = {
	alice: process.env.E2E_ALICE_PASSWORD,
	bob: process.env.E2E_BOB_PASSWORD
};

export const password = (user: User): string => {
	const value = passwords[user];
	if (!value) {
		throw new Error(`E2E_${user.toUpperCase()}_PASSWORD is not set`);
	}
	return value;
};

// the UI is served under ui/ and routes through the URL hash
export const uiPath = (route = ''): string => `/ui/#/${route}`;

// every test names what it creates uniquely, because the database outlives a single test
export const unique = (prefix: string): string => `${prefix}-${randomUUID().slice(0, 8)}`;

export const login = async (page: Page, user: User, route = ''): Promise<void> => {
	await page.goto(uiPath(route));
	await page.getByLabel('Username').fill(user);
	await page.getByLabel('Password').fill(password(user));
	await page.getByRole('button', { name: 'Submit' }).click();
	await expect(page.getByLabel('Username')).toBeHidden();
};

// creates a generic webhook through the API, with the session the page holds
export const createWebhook = async (request: APIRequestContext): Promise<{ id: string; token: string }> => {
	const response = await request.post('/api/v1/webhooks', {
		data: { label: unique('e2e-ui'), type: 'generic', ignoreHost: false, ignoreHostReplacement: 'replaced' }
	});
	expect(response.status()).toBe(200);
	return (await response.json()).data;
};

// reports an update the way a webhook sender does, without a session
export const ingest = async (
	request: APIRequestContext,
	webhook: { id: string; token: string },
	application: string,
	version = '1.0.0',
	metadata?: unknown,
	host = 'web01'
): Promise<void> => {
	const response = await request.post(`/api/v1/webhooks/${webhook.id}`, {
		headers: { 'X-Webhook-Token': webhook.token },
		data: { application, host, version, metadata }
	});
	expect(response.status()).toBe(204);
};

// the id of the update of an application, which a test keeps unique to itself
export const updateId = async (request: APIRequestContext, application: string): Promise<string> => {
	const response = await request.get(`/api/v1/updates?searchTerm=${application}&searchIn=application`);
	expect(response.status()).toBe(200);
	const content: { id: string; application: string }[] = (await response.json()).data.content;
	const found = content.filter((u) => u.application === application);
	expect(found).toHaveLength(1);
	return found[0].id;
};
