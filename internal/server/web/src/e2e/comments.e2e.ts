import { createWebhook, ingest, login, uiPath, unique, updateId } from './fixtures';
import { expect, test } from '@playwright/test';

// session users hold every role, so bob is an admin: he may delete another user's comment but never edit it
test('a comment is edited by its author only', async ({ page, browser }) => {
	await login(page, 'alice', 'updates');
	const application = unique('e2e-comments');
	await ingest(page.request, await createWebhook(page.request), application);
	const route = `updates/${await updateId(page.request, application)}`;
	await page.goto(uiPath(route));
	await page.getByRole('tab', { name: 'Comments' }).click();

	await page.getByRole('button', { name: 'Create new comment' }).first().click();
	await page.getByRole('textbox').last().fill('first thought');
	await page.getByRole('button', { name: 'Submit' }).click();
	const comment = page.locator('.ant-list-item').filter({ hasText: 'first thought' });
	await expect(comment).toBeVisible();

	await comment.getByRole('button', { name: 'edit' }).click();
	const editor = page.locator('.ant-list-item').filter({ has: page.getByRole('button', { name: 'Cancel' }) });
	await editor.getByRole('textbox').fill('second thought');
	await editor.getByRole('button', { name: 'Submit' }).click();
	await expect(page.locator('.ant-list-item').filter({ hasText: 'second thought' })).toBeVisible();

	const bobContext = await browser.newContext();
	const bob = await bobContext.newPage();
	await login(bob, 'bob', route);
	await bob.getByRole('tab', { name: 'Comments' }).click();
	const seenByBob = bob.locator('.ant-list-item').filter({ hasText: 'second thought' });
	await expect(seenByBob).toBeVisible();
	await expect(seenByBob.getByRole('button', { name: 'edit' })).toHaveCount(0);
	await expect(seenByBob.getByRole('button', { name: 'delete' })).toBeVisible();
	await bobContext.close();
});
