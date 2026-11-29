import { describe, it, expect, beforeEach } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { en } from './locales/en';
import { zh } from './locales/zh';
import { es } from './locales/es';
import { pt } from './locales/pt';
import { fr } from './locales/fr';
import { ja } from './locales/ja';
import { de } from './locales/de';
import { ko } from './locales/ko';
import { ar } from './locales/ar';
import { id } from './locales/id';
import { I18nProvider, useI18n } from './I18nContext';
import { detectLocale, SUPPORTED_LOCALES } from './localeCatalog';
import { LanguageSwitcher } from '../components/LanguageSwitcher';

describe('TASK-026: i18n Localization Engine and Dictionaries', () => {
  beforeEach(() => {
    localStorage.clear();
    document.documentElement.lang = '';
    document.documentElement.dir = '';
  });

  it('should have 100% key parity between en and zh dictionaries', () => {
    const getKeys = (obj: Record<string, any>, prefix = ''): string[] => {
      let keys: string[] = [];
      for (const k of Object.keys(obj)) {
        const val = obj[k];
        const fullKey = prefix ? `${prefix}.${k}` : k;
        if (typeof val === 'object' && val !== null) {
          keys = keys.concat(getKeys(val, fullKey));
        } else {
          keys.push(fullKey);
        }
      }
      return keys;
    };

    const enKeys = getKeys(en).sort();
    const zhKeys = getKeys(zh).sort();
    expect(enKeys).toEqual(zhKeys);
  });

  it('十种语言字典与英文基准保持完整键集合一致', () => {
    const getKeys = (obj: Record<string, any>, prefix = ''): string[] => Object.entries(obj).flatMap(([key, value]) => {
      const fullKey = prefix ? `${prefix}.${key}` : key;
      return value && typeof value === 'object' ? getKeys(value, fullKey) : [fullKey];
    });
    const expected = getKeys(en).sort();
    for (const dictionary of [zh, es, pt, fr, ja, de, ko, ar, id]) {
      expect(getKeys(dictionary).sort()).toEqual(expected);
    }
  });

  const TestConsumer = () => {
    const { locale, setLocale, t } = useI18n();
    return (
      <div>
        <span data-testid="current-locale">{locale}</span>
        <span data-testid="translated-home">{t('dock.home')}</span>
        <span data-testid="fallback">{t('non.existent.key', 'FallbackText')}</span>
        <button onClick={() => setLocale('zh')}>SetZH</button>
        <button onClick={() => setLocale('en')}>SetEN</button>
      </div>
    );
  };

  const LocaleCopyProbe = () => {
    const { t } = useI18n();
    return (
      <div>
        <span data-testid="locale-home">{t('dock.home')}</span>
        <span data-testid="locale-settings">{t('settingsModal.title')}</span>
        <span data-testid="locale-language">{t('language.select')}</span>
      </div>
    );
  };

  it('should initialize with en locale and switch to zh on demand', () => {
    render(
      <I18nProvider>
        <TestConsumer />
      </I18nProvider>
    );

    expect(screen.getByTestId('current-locale').textContent).toBe('en');
    expect(screen.getByTestId('translated-home').textContent).toBe('Home');
    expect(screen.getByTestId('fallback').textContent).toBe('FallbackText');

    // Switch to zh
    fireEvent.click(screen.getByRole('button', { name: 'SetZH' }));

    expect(screen.getByTestId('current-locale').textContent).toBe('zh');
    expect(screen.getByTestId('translated-home').textContent).toBe('首页');
    expect(localStorage.getItem('liorui_locale')).toBe('zh');

    // Switch back to en
    fireEvent.click(screen.getByRole('button', { name: 'SetEN' }));
    expect(screen.getByTestId('current-locale').textContent).toBe('en');
    expect(screen.getByTestId('translated-home').textContent).toBe('Home');
    expect(localStorage.getItem('liorui_locale')).toBe('en');
  });

  it('should load persisted locale from localStorage', () => {
    localStorage.setItem('liorui_locale', 'zh');

    render(
      <I18nProvider>
        <TestConsumer />
      </I18nProvider>
    );

    expect(screen.getByTestId('current-locale').textContent).toBe('zh');
    expect(screen.getByTestId('translated-home').textContent).toBe('首页');
  });

  it('支持十种应用语言设置，并为每种语言使用对应的界面字典', () => {
    expect(SUPPORTED_LOCALES).toEqual(['en', 'zh', 'es', 'pt', 'fr', 'ja', 'de', 'ko', 'ar', 'id']);
    expect(detectLocale('id_ID')).toBe('id');
    render(
      <I18nProvider initialLocale="id">
        <TestConsumer />
      </I18nProvider>
    );

    expect(screen.getByTestId('current-locale').textContent).toBe('id');
    expect(screen.getByTestId('translated-home').textContent).toBe('Beranda');
  });

  it('十种应用语言均提供本地化主导航、设置标题和语言标签', () => {
    const expected: Record<string, { home: string; settings: string; language: string }> = {
      en: { home: 'Home', settings: 'Preferences & Settings', language: 'Application language' },
      zh: { home: '首页', settings: '系统设置', language: '应用语言' },
      es: { home: 'Inicio', settings: 'Preferencias y configuración', language: 'Idioma de la aplicación' },
      pt: { home: 'Início', settings: 'Preferências e configurações', language: 'Idioma do aplicativo' },
      fr: { home: 'Accueil', settings: 'Préférences et paramètres', language: 'Langue de l’application' },
      ja: { home: 'ホーム', settings: '環境設定と設定', language: 'アプリケーションの言語' },
      de: { home: 'Startseite', settings: 'Einstellungen', language: 'Anwendungssprache' },
      ko: { home: '홈', settings: '환경설정 및 설정', language: '애플리케이션 언어' },
      ar: { home: 'الرئيسية', settings: 'التفضيلات والإعدادات', language: 'لغة التطبيق' },
      id: { home: 'Beranda', settings: 'Preferensi & Pengaturan', language: 'Bahasa aplikasi' },
    };

    for (const [locale, copy] of Object.entries(expected)) {
      const { unmount } = render(
        <I18nProvider initialLocale={locale as any}>
          <LocaleCopyProbe />
        </I18nProvider>
      );

      expect(screen.getByTestId('locale-home').textContent).toBe(copy.home);
      expect(screen.getByTestId('locale-settings').textContent).toBe(copy.settings);
      expect(screen.getByTestId('locale-language').textContent).toBe(copy.language);
      unmount();
    }
  });

  it('切换语言时同步 HTML lang 与文档方向', () => {
    const DirectionProbe = () => {
      const { setLocale } = useI18n();
      return <button onClick={() => setLocale('ar')}>Arabic</button>;
    };

    render(
      <I18nProvider initialLocale="en">
        <DirectionProbe />
      </I18nProvider>
    );

    expect(document.documentElement.lang).toBe('en');
    expect(document.documentElement.dir).toBe('ltr');
    fireEvent.click(screen.getByRole('button', { name: 'Arabic' }));
    expect(document.documentElement.lang).toBe('ar');
    expect(document.documentElement.dir).toBe('rtl');
  });

  it.each([
    ['ja', '日本語'],
    ['zh', '中文'],
    ['ar', 'العربية'],
  ] as const)('设置语言为 %s 时在该语言与英文之间切换', (configuredLocale, label) => {
    localStorage.setItem('liorui_locale', configuredLocale);
    render(
      <I18nProvider>
        <LanguageSwitcher />
        <TestConsumer />
      </I18nProvider>
    );

    fireEvent.click(screen.getByRole('button', { name: 'Switch to English' }));
    expect(screen.getByTestId('current-locale').textContent).toBe('en');
    expect(localStorage.getItem('liorui_locale')).toBe(configuredLocale);

    fireEvent.click(screen.getByRole('button', { name: `Switch to ${label}` }));
    expect(screen.getByTestId('current-locale').textContent).toBe(configuredLocale);
  });

  it('设置语言为英文时停用快捷切换', () => {
    render(<I18nProvider initialLocale="en"><LanguageSwitcher /></I18nProvider>);
    expect(screen.getByRole('button', { name: 'Application language: English' }).hasAttribute('disabled')).toBe(true);
  });

  it('generateSandboxDoc renders full Chinese content when locale is zh', async () => {
    const { generateSandboxDoc } = await import('../utils/sandboxTemplate');
    const zhDoc = generateSandboxDoc('Pantry Planner', 'clean-light', null, 'zh');
    expect(zhDoc).toContain('🥫 食材库存清单');
    expect(zhDoc).toContain('🍽️ 今晚菜谱推荐');
    expect(zhDoc).toContain('经典番茄罗勒意面');
    expect(zhDoc).toContain('实时沙箱运行中');

    const enDoc = generateSandboxDoc('Pantry Planner', 'clean-light', null, 'en');
    expect(enDoc).toContain('🥫 Pantry Inventory');
    expect(enDoc).toContain('🍽️ Dinner Suggestions');
    expect(enDoc).toContain('Live Sandbox');
  });

  it('renders App in full Chinese when liorui_locale is zh', async () => {
    localStorage.setItem('liorui_locale', 'zh');
    const { App } = await import('../App');
    render(<App initialDockTab="builder" />);

    // 顶部与操作栏验证
    expect(screen.getByText('工作区:')).toBeDefined();
    expect(screen.getByText('管理应用')).toBeDefined();
    expect(screen.getByText('局部编辑')).toBeDefined();

    // 会话流与工具条验证
    expect(screen.getByText('新建对话')).toBeDefined();
    expect(screen.getByText('对话与蓝图')).toBeDefined();
    expect(screen.getByText('构建一个食材食谱规划器，根据我现有的食材推荐晚餐')).toBeDefined();
    expect(screen.getByText(/欢迎使用 LiorUI！已为您配置食材管理清单与晚餐推荐方案/)).toBeDefined();

    // 模式与输入框验证
    expect(screen.getByText('构建模式')).toBeDefined();
    expect(screen.getByText('模型: 自动')).toBeDefined();
    expect(screen.getByPlaceholderText('输入您的开发需求或提问...')).toBeDefined();

    // 工作区标签栏验证
    expect(screen.getByText('实时预览')).toBeDefined();
    expect(screen.getByText('代码检视')).toBeDefined();
    expect(screen.getByText('打包发布')).toBeDefined();
  });

  it('renders Guided Mode Home in full Chinese when liorui_locale is zh', async () => {
    localStorage.setItem('liorui_locale', 'zh');
    const { App } = await import('../App');
    render(<App initialDockTab="home" />);

    expect(screen.getByRole('heading', { name: /你定义边界，\s*光便落入其中。/ })).toBeDefined();
    expect(screen.getByText('Web')).toBeDefined();
    expect(screen.getByText('Desktop')).toBeDefined();
    expect(screen.getByText('App')).toBeDefined();
    expect(screen.queryByTestId('guide-blank-project-btn')).toBeNull();
    expect(screen.queryByTestId('guide-templates-btn')).toBeNull();
    expect(screen.queryByRole('button', { name: '从自定义设计开始' })).toBeNull();
    fireEvent.click(screen.getByTestId('guide-style-btn'));
    expect(screen.getByRole('dialog', { name: '设计系统预设' })).toBeDefined();
    expect(screen.queryByRole('button', { name: '从自定义设计开始' })).toBeNull();
  });

  it('renders ComponentCenterView in Chinese when locale is zh and English when locale is en', async () => {
    const { ComponentCenterView } = await import('../components/ComponentCenterView');

    // zh 测试
    const { unmount } = render(
      <I18nProvider initialLocale="zh">
        <ComponentCenterView />
      </I18nProvider>
    );

    expect(screen.getByText('插件与组件扩展')).toBeDefined();
    expect(screen.getByText('连接外部插件（MCP 服务器）赋予 AI 更多生产力工具。')).toBeDefined();
    expect(screen.getByRole('button', { name: /\+ 添加插件/i })).toBeDefined();
    expect(screen.getByText('从精选目录添加')).toBeDefined();
    expect(screen.getByText('精选推荐')).toBeDefined();
    expect(screen.getByText('AI 与多媒体')).toBeDefined();
    expect(screen.getByPlaceholderText('搜索插件目录...')).toBeDefined();

    unmount();

    // en 测试
    render(
      <I18nProvider initialLocale="en">
        <ComponentCenterView />
      </I18nProvider>
    );

    expect(screen.getByRole('heading', { level: 1, name: 'Plugins' })).toBeDefined();
    expect(screen.getByText('Connect plugins (MCP servers) to give the AI new tools.')).toBeDefined();
    expect(screen.getByRole('button', { name: /\+ Add Plugin/i })).toBeDefined();
    expect(screen.getByText('Add from catalog')).toBeDefined();
    expect(screen.getByText('Featured')).toBeDefined();
    expect(screen.getByText('AI & Media')).toBeDefined();
    expect(screen.getByPlaceholderText('Search catalog')).toBeDefined();
  });

  it('renders StyleCenterView & StyleExtractor in Chinese when locale is zh and English when en', async () => {
    const { StyleCenterView } = await import('../components/StyleCenterView');

    const samplePresets = [
      {
        id: 'macos',
        name: 'macOS Tahoe Blue',
        primary: '#007aff',
        background: '#f8fafc',
        surface: '#ffffff',
        text: '#0f172a',
      },
    ];

    // zh 测试
    const { unmount } = render(
      <I18nProvider initialLocale="zh">
        <StyleCenterView presets={samplePresets} activeThemeId="macos" onSelectTheme={() => {}} />
      </I18nProvider>
    );

    expect(screen.getByText('风格与设计中心')).toBeDefined();
    expect(screen.getByText('风格模版库')).toBeDefined();
    expect(screen.getByText('参照物风格提取器')).toBeDefined();
    expect(screen.getByText(/可用风格模版 \(1\)/)).toBeDefined();
    expect(screen.getByText('已启用')).toBeDefined();

    // 切换至提取器
    fireEvent.click(screen.getByTestId('style-tab-extractor'));
    expect(screen.getByText('参照物输入')).toBeDefined();
    expect(screen.getByText('参照物品牌或关键词')).toBeDefined();
    expect(screen.getByPlaceholderText(/例如：Linear, Stripe, Apple/i)).toBeDefined();
    expect(screen.getByRole('button', { name: /提取风格与设计 Prompt/i })).toBeDefined();

    unmount();

    // en 测试
    render(
      <I18nProvider initialLocale="en">
        <StyleCenterView presets={samplePresets} activeThemeId="macos" onSelectTheme={() => {}} />
      </I18nProvider>
    );

    expect(screen.getByText('Design & Style Center')).toBeDefined();
    expect(screen.getByText('Style Templates')).toBeDefined();
    expect(screen.getByText('Reference Extractor')).toBeDefined();
    expect(screen.getByText(/Available Templates \(1\)/)).toBeDefined();
    expect(screen.getByText('Active')).toBeDefined();

    fireEvent.click(screen.getByTestId('style-tab-extractor'));
    expect(screen.getByText('Reference Input')).toBeDefined();
    expect(screen.getByText('Reference Brand or Keyword')).toBeDefined();
    expect(screen.getByPlaceholderText(/e\.g\. Linear, Stripe, Apple/i)).toBeDefined();
    expect(screen.getByRole('button', { name: /Extract Style & Prompt/i })).toBeDefined();
  });

  it('十种语言字典均补齐新增插件与模板词条且插值占位符与英文基准一致', () => {
    // 校验中文模板重名提示已完成本地化
    expect(zh.templatesPage.nameExists).not.toBe(en.templatesPage.nameExists);

    // 校验非英文语言均已本地化插件弹窗关键字段与校验错误提示
    const localizedDictionaries = [
      ['zh', zh],
      ['es', es],
      ['pt', pt],
      ['fr', fr],
      ['ja', ja],
      ['de', de],
      ['ko', ko],
      ['ar', ar],
      ['id', id],
    ] as const;

    const mustTranslatePluginKeys = [
      'modalTransportStdio',
      'modalCommandLabel',
      'modalServerUrlLabel',
      'modalArgsLabel',
      'errorNameRequired',
      'errorEndpointRequired',
      'errorArgsJson',
    ] as const;

    for (const [localeCode, dict] of localizedDictionaries) {
      for (const key of mustTranslatePluginKeys) {
        // 法语中 "Arguments" 与英文同形，其余语言均应提供区别于英文的本地化文案
        if (localeCode === 'fr' && key === 'modalArgsLabel') {
          expect(dict.pluginsPage[key]).toBe('Arguments');
          continue;
        }
        expect(dict.pluginsPage[key], `${localeCode}.pluginsPage.${key} 不应回退为英文`).not.toBe(
          en.pluginsPage[key]
        );
      }
    }

    // 校验所有语言字典中的插值占位符与英文基准完全一致
    const flatten = (obj: Record<string, any>, prefix = ''): Array<[string, string]> =>
      Object.entries(obj).flatMap(([key, value]) => {
        const fullKey = prefix ? `${prefix}.${key}` : key;
        return value && typeof value === 'object' ? flatten(value, fullKey) : [[fullKey, String(value)]];
      });
    const extractPlaceholders = (text: string): string[] => (text.match(/\{[a-zA-Z0-9_]+\}/g) ?? []).sort();

    const enEntries = Object.fromEntries(flatten(en));
    for (const [localeCode, dict] of localizedDictionaries) {
      for (const [key, value] of flatten(dict)) {
        expect(extractPlaceholders(value), `${localeCode}.${key} 占位符与英文基准不一致`).toEqual(
          extractPlaceholders(enEntries[key])
        );
      }
    }
  });
});
