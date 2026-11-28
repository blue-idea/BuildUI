import { test, expect } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';

const evidence = resolve('../docs/spec/versions/v35/screenshots');

// v35.REQ-001-AC-002、v35.REQ-002-AC-002：通过实际构建界面核对提交到 Wails 的请求。
test('中文澄清支持多选和补充，提交时会话语言与项目语言各自传递', async ({ page }) => {
  await mkdir(evidence, { recursive: true });
  const requests: unknown[] = [];
  await page.exposeFunction('recordBuildTurn', (request: unknown) => { requests.push(request); });
  await page.addInitScript(() => {
    const project = { appId: 35, name: 'Habit Tracker', path: '/habit-tracker', blueprintApproved: false };
    localStorage.setItem('blot_locale', 'zh');
    localStorage.setItem('blot_theme_mode', 'light');
    const bindings = window as unknown as { go: unknown; recordBuildTurn: (request: unknown) => Promise<void> };
    bindings.go = { main: { App: {
      GetSettings: async () => ({}),
      ListApps: async () => [{ id: project.appId, name: project.name, path: project.path }],
      GetActiveApp: async () => project,
      SwitchApp: async () => project,
      GetProjectChat: async () => ({
        chatId: 1, messages: [], blueprint: null,
        clarification: { questions: [{
          id: 'product_languages', category: 'languages', type: 'multi_choice', allowCustom: true,
          question: '应用还需要支持哪些语言？英文始终内置。',
          options: ['日本語', 'Français'], optionValues: { 日本語: 'ja', Français: 'fr' },
        }] },
      }),
      GetVersions: async () => [],
      ListProjectFiles: async () => [],
      StreamChat: bindings.recordBuildTurn,
    } } };
  });

  await page.goto('/');
  await page.getByTestId('dock-builder').click();
  const card = page.getByTestId('questionnaire-card');
  const japanese = card.getByRole('button', { name: '日本語' });
  const french = card.getByRole('button', { name: 'Français' });
  await expect(card.getByText('应用还需要支持哪些语言？英文始终内置。', { exact: false })).toBeVisible();
  await card.screenshot({ path: resolve(evidence, 'clarification-baseline.png'), animations: 'disabled' });

  await japanese.click();
  await french.click();
  await expect(japanese).toHaveAttribute('aria-pressed', 'true');
  await expect(french).toHaveAttribute('aria-pressed', 'true');
  await card.getByRole('textbox').fill('Italian');
  await card.screenshot({ path: resolve(evidence, 'clarification-selected.png'), animations: 'disabled' });

  await page.getByTestId('questionnaire-submit-btn').click();
  await expect.poll(() => requests).toEqual([expect.objectContaining({
    locale: 'zh', appLocales: ['ja', 'fr'], stage: 'blueprint',
    prompt: expect.stringContaining('Italian'),
  })]);
});
