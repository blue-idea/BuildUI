import { test, expect } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';

const evidence = resolve('../docs/spec/versions/v37/screenshots');

// v37.REQ-172-001-AC-001：选择日语后，主界面与设置页不再回退为英文。
test('日语界面显示本地化文案并保持设置页语言选择', async ({ page }) => {
  await mkdir(evidence, { recursive: true });
  await page.addInitScript(() => {
    const project = { appId: 37, name: 'Japanese UI', path: '/japanese-ui', blueprintApproved: false };
    localStorage.setItem('liorui_locale', 'ja');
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
  await expect(page.getByTestId('dock-home')).toHaveAttribute('title', 'ホーム');
  await expect(page.getByTestId('dock-settings')).toHaveAttribute('title', '設定');
  await expect(page.locator('html')).toHaveAttribute('lang', 'ja');
  await expect(page.locator('html')).toHaveAttribute('dir', 'ltr');
  await page.screenshot({ path: resolve(evidence, 'japanese-home-baseline.png'), animations: 'disabled' });
  await page.screenshot({ path: resolve(evidence, 'japanese-home-current.png'), animations: 'disabled' });

  // TASK-173：快捷切换到英文后，设置页仍显示已配置的日语。
  await page.screenshot({ path: resolve(evidence, 'quick-switch-baseline.png'), animations: 'disabled' });
  await page.getByRole('button', { name: 'Switch to English' }).click();
  await expect(page.locator('html')).toHaveAttribute('lang', 'en');
  await expect(page.getByTestId('dock-home')).toHaveAttribute('title', 'Home');
  await page.screenshot({ path: resolve(evidence, 'quick-switch-english.png'), animations: 'disabled' });
  await page.getByRole('button', { name: 'Open settings' }).click();
  await page.getByTestId('settings-nav-general').click();
  await expect(page.getByRole('combobox', { name: 'Application language' })).toHaveValue('ja');
  await page.getByRole('button', { name: 'Close settings', exact: true }).click();
  await page.getByRole('button', { name: 'Switch to 日本語' }).click();
  await expect(page.locator('html')).toHaveAttribute('lang', 'ja');

  await page.getByTestId('dock-settings').click();
  await page.getByTestId('settings-nav-general').click();
  await expect(page.getByRole('combobox', { name: 'アプリケーションの言語' })).toHaveValue('ja');
  await expect(page.getByRole('heading', { name: '一般設定' })).toBeVisible();
  await page.screenshot({ path: resolve(evidence, 'japanese-settings-baseline.png'), animations: 'disabled' });
  await page.screenshot({ path: resolve(evidence, 'japanese-settings-current.png'), animations: 'disabled' });
});

// v37.REQ-172-002-AC-004：阿拉伯语同步 HTML lang 与 RTL 方向。
test('阿拉伯语界面设置 RTL 文档方向', async ({ page }) => {
  await page.addInitScript(() => {
    localStorage.setItem('liorui_locale', 'ar');
    localStorage.setItem('liorui_theme_mode', 'light');
    const bindings = window as unknown as { go: unknown };
    bindings.go = { main: { App: {
      GetSettings: async () => ({}), ListApps: async () => [], GetActiveApp: async () => null,
      GetVersions: async () => [], ListProjectFiles: async () => [], SaveSettings: async () => undefined,
    } } };
  });
  await page.goto('/');
  await expect(page.locator('html')).toHaveAttribute('lang', 'ar');
  await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
  await expect(page.getByTestId('dock-home')).toHaveAttribute('title', 'الرئيسية');
});
