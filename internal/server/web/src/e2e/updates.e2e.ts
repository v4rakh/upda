import { createWebhook, ingest, login, uiPath, unique, updateId } from './fixtures';
import { expect, Page, test } from '@playwright/test';

const applications = async (page: Page): Promise<string[]> =>
	page.locator('tbody tr').evaluateAll((rows) => rows.map((r) => r.querySelector('td')?.textContent ?? ''));

test('an ingested update can be moved to another state, which the API keeps', async ({ page }) => {
	await login(page, 'alice', 'updates');
	const application = unique('e2e-state');
	await ingest(page.request, await createWebhook(page.request), application);

	await page.goto(uiPath(`updates?searchTerm=${application}&searchIn=application`));
	const row = page.getByRole('row').filter({ hasText: application });
	await expect(row.getByText('Pending')).toBeVisible();

	await row.getByRole('button', { name: 'check-circle' }).click();
	await expect(row.getByText('Approved')).toBeVisible();

	await page.reload();
	await expect(page.getByRole('row').filter({ hasText: application }).getByText('Approved')).toBeVisible();
	const stored = await page.request.get(`/api/v1/updates/${await updateId(page.request, application)}`);
	expect((await stored.json()).data.state).toBe('approved');
});

// sort state lives in the URL and the order comes from the database, so both ends are checked
test('sorting by a column round-trips through the URL and the API', async ({ page }) => {
	await login(page, 'alice', 'updates');
	const prefix = unique('e2e-sort');
	const webhook = await createWebhook(page.request);
	await ingest(page.request, webhook, `${prefix}-a`);
	await ingest(page.request, webhook, `${prefix}-b`);
	await page.goto(uiPath(`updates?searchTerm=${prefix}&searchIn=application&pageSize=50`));
	const header = page.getByRole('columnheader', { name: 'Application' });

	// the list starts sorted by updated newest first, so its first click turns that around rather than repeating it
	await page.getByRole('columnheader', { name: 'Updated' }).click();
	await expect(page).toHaveURL(/orderBy=updated_at/);
	await expect(page).toHaveURL(/order=asc/);
	await expect(page).toHaveURL(/pageSize=50/);

	await header.click();
	await expect(page).toHaveURL(/orderBy=application/);
	await expect(page).toHaveURL(/order=desc/);
	await expect.poll(() => applications(page)).toEqual([`${prefix}-b`, `${prefix}-a`]);

	await header.click();
	await expect(page).toHaveURL(/order=asc/);
	await expect.poll(() => applications(page)).toEqual([`${prefix}-a`, `${prefix}-b`]);

	// a third click clears the sort, back to the order the API applies
	await header.click();
	await expect(page).not.toHaveURL(/orderBy=/);
});
