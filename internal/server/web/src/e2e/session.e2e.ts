import { login, password, uiPath } from './fixtures';
import { expect, test } from '@playwright/test';

test('a deep link asks for a login and then opens the page it pointed to', async ({ page }) => {
	await page.goto(uiPath('events'));
	await expect(page.getByLabel('Username')).toBeVisible();

	await page.getByLabel('Username').fill('alice');
	await page.getByLabel('Password').fill(password('alice'));
	await page.getByRole('button', { name: 'Submit' }).click();

	await expect(page).toHaveURL(/#\/events$/);
});

// the API answers wrong credentials with 403, which must not read as a network problem
test('wrong credentials are named as such and keep the login open', async ({ page }) => {
	await page.goto(uiPath('login'));

	await page.getByLabel('Username').fill('alice');
	await page.getByLabel('Password').fill('wrong');
	await page.getByRole('button', { name: 'Submit' }).click();

	await expect(page.getByText('Username or password are incorrect.')).toBeVisible();
	await expect(page.getByLabel('Username')).toBeVisible();
});

test('the session cookie keeps the user logged in across a reload', async ({ page }) => {
	await login(page, 'alice', 'updates');

	await page.reload();

	await expect(page.getByRole('heading', { name: 'Updates' })).toBeVisible();
	await expect(page.getByLabel('Username')).toBeHidden();
});

test('a session the API no longer accepts leads to the session ended page', async ({ page, context }) => {
	await login(page, 'alice', 'updates');
	await expect(page.getByRole('heading', { name: 'Updates' })).toBeVisible();

	await context.clearCookies();
	// a route change within the app requests data; a click could race a request already on its way, which ends the
	// session first and takes the button away
	await page.goto(uiPath('events'));

	await expect(page.getByText('Session ended', { exact: true })).toBeVisible();
});
