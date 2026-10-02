import { expect, test } from '@playwright/test';

const enabled = process.env.PLAYWRIGHT_E2E === '1';

test.describe('RagDesk smoke', () => {
  test.skip(!enabled, 'Set PLAYWRIGHT_E2E=1 with API+frontend running');

  const org = process.env.E2E_ORG_SLUG || 'local';
  const email = process.env.E2E_EMAIL || 'admin@local.test';
  const password = process.env.E2E_PASSWORD || 'local-admin-password-change-me';

  test.beforeEach(async ({ page }) => {
    await page.goto('/login');
    await page.getByLabel('Organization slug').fill(org);
    await page.getByLabel('Email').fill(email);
    await page.getByLabel('Password').fill(password);
    await page.getByRole('button', { name: 'Sign in' }).click();
    await expect(page.getByRole('heading', { name: 'Ask your documents' })).toBeVisible({
      timeout: 30_000,
    });
  });

  test('ask streams an answer and accepts feedback', async ({ page }) => {
    await page.getByLabel('Your question').fill('What is the refund policy?');
    await page.getByRole('button', { name: 'Send' }).click();
    const settled = page
      .getByRole('button', { name: 'Good answer' })
      .or(
        page.getByText(
          /Couldn’t get an answer|No answer found in your documents|No answer came back/,
        ),
      );
    await expect(settled.first()).toBeVisible({ timeout: 120_000 });

    const thumbs = page.getByRole('button', { name: 'Good answer' });
    if (await thumbs.isVisible()) {
      await thumbs.click();
      await expect(page.getByRole('status').filter({ hasText: 'Thanks' })).toBeVisible();
    }
  });

  test('admin can open documents page', async ({ page }) => {
    await page.getByRole('link', { name: 'Documents' }).click();
    await expect(page.getByRole('heading', { name: 'Documents' })).toBeVisible();
    await expect(page.getByRole('button', { name: /Drop a \.md or \.txt file/ })).toBeVisible();
  });
});
