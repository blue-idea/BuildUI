import { expect, test } from '@playwright/test';

test('开始页开启定制模板，单选 Next.js 并进入构建区', async ({ page }, testInfo) => {
  await page.goto('/');
  const enabled = page.getByRole('switch', { name: 'Custom template' });
  await expect(enabled).toHaveAttribute('aria-checked', 'false', { timeout: 3000 });
  await expect(page.getByRole('dialog', { name: 'Custom template' })).toBeHidden();
  await enabled.click();
  const trigger = page.getByRole('button', { name: 'Starter template' });
  await expect(trigger).toHaveAttribute('aria-expanded', 'true');
  await expect(page.getByRole('radio')).toHaveCount(2);
  const react = page.getByRole('radio', { name: 'React', exact: true });
  const next = page.getByRole('radio', { name: 'Next.js' });
  await react.check();
  await next.check();
  await expect(next).toBeChecked();
  await expect(react).not.toBeChecked();
  await page.screenshot({ path: testInfo.outputPath('next-template-selected.png') });
  await next.press('Escape');
  await expect(trigger).toBeFocused();
  await page.getByTestId('guide-user-input').fill('Sample AI App');
  await page.getByTestId('guide-submit-btn').click();
  await expect(page.getByText('Chat & Blueprint', { exact: false })).toBeVisible();
});

test('从 Web 切到 Desktop 后仅能选择 React 起步模板', async ({ page }, testInfo) => {
  await page.goto('/');
  await page.getByRole('switch', { name: 'Custom template' }).click();
  await page.getByRole('radio', { name: 'Next.js' }).check();
  await page.getByTestId('guide-tab-desktop').click();
  await page.getByRole('button', { name: 'Starter template' }).click();
  const react = page.getByRole('radio', { name: 'React', exact: true });
  await expect(page.getByRole('radio')).toHaveCount(1);
  await expect(react).not.toBeChecked();
  await expect(page.getByTestId('guide-submit-btn')).toBeDisabled();
  await react.check();
  await page.screenshot({ path: testInfo.outputPath('desktop-react-selected.png') });
  await page.getByTestId('guide-user-input').fill('Sample AI App');
  await page.getByTestId('guide-submit-btn').click();
  await expect(page.getByText('Chat & Blueprint', { exact: false })).toBeVisible();
});
