import { createWebhook, ingest, login, unique } from './fixtures';
import { expect, test } from '@playwright/test';
import { createServer, Server } from 'node:http';
import { AddressInfo } from 'node:net';

let receiver: Server;
const received: string[] = [];

// stands in for the notification target, reached by the daemon over HTTP
test.beforeAll(async () => {
	receiver = createServer((request, response) => {
		let body = '';
		request.on('data', (chunk) => (body += chunk));
		request.on('end', () => {
			received.push(body);
			response.end();
		});
	});
	await new Promise<void>((resolve) => receiver.listen(0, '127.0.0.1', resolve));
});

test.afterAll(() => new Promise<void>((resolve) => receiver.close(() => resolve())));

// the form is the only place an action's payload is put together, so this guards the contract with the API too
test('an action created in the form notifies when a matching update arrives', async ({ page }) => {
	await login(page, 'alice', 'actions');
	const application = unique('e2e-action');
	const { port } = receiver.address() as AddressInfo;

	await page.getByRole('button', { name: 'Create new action' }).first().click();
	const form = page.locator('.ant-collapse').filter({ hasText: 'Create new action' }).locator('form');
	await form.getByLabel('Label').fill(application);
	// neither the event select nor the URL and body fields are tied to their labels, so they are found by place and placeholder
	await form
		.locator('.ant-form-item')
		.filter({ has: page.getByText('Event', { exact: true }) })
		.getByRole('combobox')
		.click();
	await page.getByTitle('Update created').click();
	await form.getByLabel('Application').fill(application);
	await form.getByRole('button', { name: 'New URL' }).click();
	await form.getByPlaceholder(/^ntfy:\/\//).fill(`generic://127.0.0.1:${port}/hook?disabletls=yes`);
	await form
		.getByPlaceholder(/^Update arrived on/)
		.fill('<VAR>APPLICATION</VAR> <VAR>VERSION</VAR> on <VAR>HOST</VAR>');
	await form.getByRole('button', { name: 'Submit' }).click();
	await expect(page.getByRole('row', { name: new RegExp(application) })).toBeVisible();

	await ingest(page.request, await createWebhook(page.request), application, '2.0.0');

	await expect.poll(() => received, { timeout: 20_000 }).toContain(`${application} 2.0.0 on web01`);
});
