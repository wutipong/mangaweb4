import { expect, test } from '@playwright/test';

test.describe('login page', () => {
	test('shows the welcome message and login button', async ({ page }) => {
		await page.goto('/login');

		await expect(page).toHaveTitle('MangaWeb 4 Login');
		await expect(page.getByText('Welcome to Manga 4.')).toBeVisible();
		await expect(page.getByRole('button', { name: 'Login' })).toBeEnabled();
	});

	test('login button sends a sign-in request for the configured provider', async ({ page }) => {
		const signInRequest = page.waitForRequest(
			(request) => request.url().includes('/api/auth/sign-in/') && request.method() === 'POST'
		);

		await page.goto('/login');
		await page.getByRole('button', { name: 'Login' }).click();

		const request = await signInRequest;
		expect(request.postDataJSON()).toMatchObject({ provider: expect.any(String) });
	});
});
