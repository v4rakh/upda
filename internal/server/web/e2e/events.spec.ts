import { createWebhook, ingest, login, uiPath, unique, updateId } from './helpers';
import { expect, test } from '@playwright/test';

test('an event links to its update only while the update exists', async ({ page }) => {
	await login(page, 'alice', 'events');
	const application = unique('e2e-event');
	await ingest(page.request, await createWebhook(page.request), application);
	const id = await updateId(page.request, application);

	await page.reload();
	await page.getByRole('link', { name: application }).click();
	await expect(page).toHaveURL(new RegExp(`#/updates/${id}$`));

	expect((await page.request.delete(`/api/v1/updates/${id}`)).status()).toBe(204);
	await page.goto(uiPath('events'));
	// the update query is cached in the page, and only a reload asks the API again
	await page.reload();

	// the created and the deleted event both name the application, neither links to it
	await expect(page.getByText(application, { exact: true })).toHaveCount(2);
	await expect(page.getByRole('link', { name: application })).toHaveCount(0);
});

// a webhook sender controls the payload, so markup in it must not reach the page as markup
test('markup in an application name shows as text', async ({ page }) => {
	await login(page, 'alice', 'events');
	const application = `${unique('e2e-markup')}<i>x</i>`;
	await ingest(page.request, await createWebhook(page.request), application);

	await page.reload();
	await expect(page.getByRole('link', { name: application })).toBeVisible();
});
