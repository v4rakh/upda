import { login, unique } from './helpers';
import { expect, test } from '@playwright/test';

test('an API key is shown once on creation and can be deleted', async ({ page }) => {
	await login(page, 'alice', 'api-keys');
	const label = unique('e2e-key');

	await page.getByRole('button', { name: 'Create new API key' }).first().click();
	await page.getByRole('textbox', { name: /Label/ }).fill(label);
	await page.getByRole('button', { name: 'Submit' }).click();

	const dialog = page.getByRole('dialog', { name: 'API key created' });
	const shown = dialog.locator('code').first();
	await expect(shown).toHaveText(/^upda_/);
	const key = (await shown.textContent()) as string;
	await dialog.getByRole('button', { name: 'Done' }).click();
	await expect(dialog).toBeHidden();

	const row = page.getByRole('row', { name: new RegExp(label) });
	await expect(row).toBeVisible();
	await expect(row).not.toContainText(key);

	await row.getByRole('button', { name: 'delete' }).click();
	await page.locator('.ant-popconfirm').getByRole('button', { name: 'Delete' }).click();
	await expect(row).toHaveCount(0);
});
