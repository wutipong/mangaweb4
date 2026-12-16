import { devices, expect, test } from '@playwright/test';

test.use({ browserName: 'webkit' });

for (const device of [
	'iPhone 13',
	'iPhone 13 landscape',
	'iPad (gen 7)',
	'iPad (gen 7) landscape',
	'Desktop Safari'
]) {
	test.describe(`navbar on ${device}`, () => {
		const { viewport, userAgent, isMobile, hasTouch, deviceScaleFactor } = devices[device];
		test.use({ viewport, userAgent, isMobile, hasTouch, deviceScaleFactor });

		test('keeps the logo compact and the title immediately beside it', async ({ page }) => {
			await page.goto('http://localhost:4173/login');

			const navbar = page.locator('.navbar');
			const logo = navbar.locator('a svg');
			const title = navbar.getByText('Login', { exact: true });

			await expect(logo).toBeVisible();
			await expect(title).toBeVisible();

			await expect(async () => {
				const logoBounds = await logo.boundingBox();
				const titleBounds = await title.boundingBox();

				expect(logoBounds).not.toBeNull();
				expect(titleBounds).not.toBeNull();
				expect(logoBounds!.width).toBeCloseTo(96, 0);
				expect(logoBounds!.height).toBeCloseTo(48, 0);
				const gap = titleBounds!.x - (logoBounds!.x + logoBounds!.width);
				expect(gap).toBeGreaterThanOrEqual(0);
				expect(gap).toBeLessThanOrEqual(8);
				expect(titleBounds!.width).toBeGreaterThan(40);
			}).toPass();
		});
	});
}
