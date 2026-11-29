import { test, expect } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';

const evidence = resolve('../docs/spec/versions/v36/screenshots');

// v36.REQ-002-AC-001：验证设置页展示十种语言并可选择印度尼西亚语。
test('设置页展示十种应用语言并保存选择', async ({ page }) => {
  await mkdir(evidence, { recursive: true });
  await page.addInitScript(() => {
    const project = { appId: 36, name: 'Language Settings', path: '/language-settings', blueprintApproved: false };
    localStorage.setItem('liorui_locale', 'en');
    localStorage.setItem('liorui_theme_mode', 'light');
    const bindings = window as unknown as { go: unknown };
    bindings.go = { main: { App: {
      GetSettings: async () => ({}),
      ListApps: async () => [{ id: project.appId, name: project.name, path: project.path }],
      GetActiveApp: async () => project,
      SwitchApp: async () => project,
      GetProjectChat: async () => ({ chatId: 1, messages: [], blueprint: null, clarification: null }),
      GetVersions: async () => [],
      ListProjectFiles: async () => [],
      SaveSettings: async () => undefined,
    } } };
  });

  await page.goto('/');
  await page.getByRole('button', { name: 'Open settings' }).click();
  await page.getByTestId('settings-nav-general').click();

  // 语言切换后 aria-label 会随界面语言变化，使用稳定的 combobox 角色定位。
  const select = page.getByRole('combobox').first();
  await expect(select.locator('option')).toHaveCount(10);
  await page.screenshot({ path: resolve(evidence, 'language-settings-baseline.png'), animations: 'disabled' });

  await select.selectOption('id');
  await expect(select).toHaveValue('id');
  await expect.poll(() => page.evaluate(() => localStorage.getItem('liorui_locale'))).toBe('id');
  await page.screenshot({ path: resolve(evidence, 'language-settings-selected.png'), animations: 'disabled' });
});
