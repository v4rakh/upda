import { createWebhook, ingest, login, uiPath, unique, updateId } from './helpers';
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

// the buttons must offer exactly the moves the API accepts: the configured transitions
test('state buttons offer the configured transitions only', async ({ page }) => {
	await login(page, 'alice', 'updates');
	const application = unique('e2e-transition');
	await ingest(page.request, await createWebhook(page.request), application);
	const states: { id: string; name: string }[] = (
		await (await page.request.get('/api/v1/update-state-definitions')).json()
	).data.content;
	const pending = states.find((s) => s.name === 'pending');
	expect(pending).toBeDefined();
	// state names are alphanumeric
	const created = await page.request.post('/api/v1/update-state-definitions', {
		data: { name: unique('e2ehold').replace('-', ''), label: 'Hold', color: 'gray', icon: 'TagOutlined' }
	});
	expect(created.status()).toBe(200);
	const hold: { id: string } = (await created.json()).data;
	const transition = await page.request.post('/api/v1/update-state-transitions', {
		data: { fromStateId: pending?.id, toStateId: hold.id }
	});
	expect(transition.status()).toBe(200);

	await page.goto(uiPath(`updates?searchTerm=${application}&searchIn=application`));
	// states and transitions are cached in the page, and only a reload asks the API again
	await page.reload();
	const row = page.getByRole('row').filter({ hasText: application });
	await row.getByRole('button', { name: 'tag' }).click();
	await expect(row.getByText('Hold')).toBeVisible();

	// the new state has no outgoing transition, so not even the initial state is offered
	await expect(row.getByRole('button', { name: 'check-circle' })).toHaveCount(0);
	await expect(row.getByRole('button', { name: 'stop' })).toHaveCount(0);
	await expect(row.getByRole('button', { name: 'interaction' })).toHaveCount(0);

	// a state in use cannot be deleted, and the update has no way out of it
	const id = await updateId(page.request, application);
	expect((await page.request.delete(`/api/v1/updates/${id}`)).status()).toBe(204);
	expect((await page.request.delete(`/api/v1/update-state-definitions/${hold.id}`)).status()).toBe(204);
});

// a webhook sender controls the metadata, so markup in it must not reach the page as markup
test('markup in metadata shows as text, while its links stay links', async ({ page }) => {
	await login(page, 'alice', 'updates');
	const application = unique('e2e-metadata');
	await ingest(page.request, await createWebhook(page.request), application, '1.0.0', {
		note: '<i>x</i>',
		url: 'https://example.com/release'
	});
	const id = await updateId(page.request, application);

	await page.goto(uiPath(`updates/${id}`));
	const metadata = page.locator('pre');
	await expect(metadata).toContainText('"<i>x</i>"');
	await expect(metadata.locator('i')).toHaveCount(0);
	await expect(metadata.getByRole('link', { name: 'https://example.com/release' })).toBeVisible();
});

// a retired host leaves updates under many applications, one confirmation removes them all
test('all updates of a host can be deleted from one of its updates', async ({ page }) => {
	await login(page, 'alice', 'updates');
	const host = unique('e2e-retired');
	const application = unique('e2e-host');
	const webhook = await createWebhook(page.request);
	await ingest(page.request, webhook, `${application}-a`, '1.0.0', undefined, host);
	await ingest(page.request, webhook, `${application}-b`, '1.0.0', undefined, host);

	await page.goto(uiPath(`updates/${await updateId(page.request, `${application}-a`)}`));
	await page.getByRole('button', { name: 'Delete all updates of this host' }).click();
	await page.locator('.ant-popconfirm').getByRole('button', { name: 'Delete' }).click();

	await expect(page).toHaveURL(/#\/updates$/);
	const left = await page.request.get(`/api/v1/updates?searchTerm=${host}&searchIn=host`);
	expect((await left.json()).data.totalElements).toBe(0);
});
