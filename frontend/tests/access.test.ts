import { expect, test } from '@playwright/test';

test.describe('unauthenticated access', () => {
	test('home page redirects to the login page', async ({ page }) => {
		await page.goto('/');

		await expect(page).toHaveURL(/\/login$/);
		await expect(page.getByRole('button', { name: 'Login' })).toBeVisible();
	});

	for (const path of ['/browse', '/tag', '/history', '/about', '/user']) {
		test(`${path} is forbidden`, async ({ page }) => {
			const response = await page.goto(path);

			expect(response?.status()).toBe(403);
			await expect(page.getByRole('heading', { name: 'forbidden.' })).toBeVisible();
		});
	}

	test('API endpoints reject unauthenticated requests', async ({ request }) => {
		const response = await request.get('/api/tag/thumbnail');

		expect(response.status()).toBe(403);
	});
});
