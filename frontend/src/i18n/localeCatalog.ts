/**
 * 应用界面支持的语言目录。全部十种语言均提供完整本地化词条，仅品牌名与协议标识保留行业惯用写法。
 */
export const SUPPORTED_LOCALES = ['en', 'zh', 'es', 'pt', 'fr', 'ja', 'de', 'ko', 'ar', 'id'] as const;

export type Locale = (typeof SUPPORTED_LOCALES)[number];

export const LOCALE_LABELS: Record<Locale, string> = {
  en: 'English',
  zh: '\u4e2d\u6587',
  es: 'Espa\u00f1ol',
  pt: 'Portugu\u00eas',
  fr: 'Fran\u00e7ais',
  ja: '\u65e5\u672c\u8a9e',
  de: 'Deutsch',
  ko: '\ud55c\uad6d\uc5b4',
  ar: '\u0627\u0644\u0639\u0631\u0628\u064a\u0629',
  id: 'Bahasa Indonesia',
};

export const isSupportedLocale = (value: string | null | undefined): value is Locale =>
  value !== null && value !== undefined && (SUPPORTED_LOCALES as readonly string[]).includes(value);

export const detectLocale = (language: string | undefined): Locale => {
  const normalized = (language?.toLowerCase().trim() ?? '').replace('_', '-');
  const matched = SUPPORTED_LOCALES.find((locale) => normalized === locale || normalized.startsWith(`${locale}-`));
  return matched ?? 'en';
};
