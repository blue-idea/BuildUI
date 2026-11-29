import { test, expect } from '@playwright/test';
import { mkdir } from 'node:fs/promises';
import { resolve } from 'node:path';

const evidence = resolve('../docs/spec/versions/v38/screenshots');

// v38.AC-001 至 AC-003：验证日语问卷与提交到 Wails 的页面和语言选择。
test('日语澄清展示六题，提交页面选择与项目语言', async ({ page }) => {
  await mkdir(evidence, { recursive: true });
  const requests: unknown[] = [];
  await page.exposeFunction('recordBuildTurn', (request: unknown) => { requests.push(request); });
  await page.addInitScript(() => {
    const project = { appId: 35, name: 'Habit Tracker', path: '/habit-tracker', blueprintApproved: false };
    localStorage.setItem('liorui_locale', 'ja');
    localStorage.setItem('liorui_theme_mode', 'light');
    const bindings = window as unknown as { go: unknown; recordBuildTurn: (request: unknown) => Promise<void> };
    bindings.go = { main: { App: {
      GetSettings: async () => ({}),
      ListApps: async () => [{ id: project.appId, name: project.name, path: project.path }],
      GetActiveApp: async () => project,
      SwitchApp: async () => project,
      GetProjectChat: async () => ({
        chatId: 1, messages: [], blueprint: null,
        clarification: { questions: [
          { id: 'q1', category: 'features', type: 'text', question: '優先する機能は？' },
          { id: 'q2', category: 'features', type: 'text', question: '通知の頻度は？' },
          { id: 'q3', category: 'palette', type: 'text', question: '好みの配色は？' },
          { id: 'q4', category: 'ui', type: 'text', question: '表示する指標は？' },
          {
            id: 'project_pages', category: 'ui', type: 'multi_choice', allowCustom: true,
            question: 'どのページを生成しますか？', options: ['ダッシュボード', '習慣の統計'],
          },
          {
            id: 'product_languages', category: 'languages', type: 'multi_choice', allowCustom: true,
            question: 'アプリで追加で対応する言語は何ですか？英語は常に含まれます。',
            options: ['日本語', 'フランス語'], optionValues: { 日本語: 'ja', フランス語: 'fr' },
          },
        ] },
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
  const french = card.getByRole('button', { name: 'フランス語' });
  await expect(card.getByText('0/6 件回答済み')).toBeVisible();
  await expect(card.getByText('どのページを生成しますか？', { exact: false })).toBeVisible();
  await expect(card.getByText('英語は常に含まれます。', { exact: false })).toBeVisible();
  await card.screenshot({ path: resolve(evidence, 'clarification-baseline.png'), animations: 'disabled' });

  await japanese.click();
  await french.click();
  await expect(japanese).toHaveAttribute('aria-pressed', 'true');
  await expect(french).toHaveAttribute('aria-pressed', 'true');
  await card.getByRole('button', { name: 'ダッシュボード' }).click();
  await card.getByRole('button', { name: '習慣の統計' }).click();
  await card.getByRole('textbox', { name: '追加の希望（任意） 6' }).fill('Italian');
  await card.screenshot({ path: resolve(evidence, 'clarification-selected.png'), animations: 'disabled' });

  // 临时切换到英文界面后，构建仍使用设置中的日语。
  await page.getByRole('button', { name: 'Switch to English' }).click();
  await page.getByTestId('questionnaire-submit-btn').click();
  await expect.poll(() => requests).toEqual([expect.objectContaining({
    locale: 'ja', appLocales: ['ja', 'fr'], stage: 'blueprint',
    prompt: expect.stringMatching(/ダッシュボード, 習慣の統計[\s\S]*Italian/),
  })]);
});
