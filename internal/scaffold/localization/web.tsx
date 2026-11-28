'use client';

import { useEffect, useId, type ReactNode } from 'react';
import { I18nProvider, localeName, useI18n, type LocaleStorage } from './runtime';

const storageKey = 'buildui.app.locale';
const storage: LocaleStorage = {
  async read() { return window.localStorage.getItem(storageKey); },
  async write(locale) { window.localStorage.setItem(storageKey, locale); },
};

function DocumentLanguage() {
  const { locale } = useI18n();
  useEffect(() => { document.documentElement.lang = locale; }, [locale]);
  return null;
}

export function AppI18nProvider({ children }: { children: ReactNode }) {
  return <I18nProvider storage={storage}><DocumentLanguage />{children}</I18nProvider>;
}

export function LanguagePicker() {
  const { locale, locales, selectLocale, t } = useI18n();
  const id = useId();
  if (locales.length < 2) return null;

  return (
    <label htmlFor={id} className="inline-flex items-center gap-2 text-sm">
      {t('language.label')}
      <select id={id} value={locale} onChange={(event) => selectLocale(event.currentTarget.value)}>
        {locales.map((tag) => <option key={tag} value={tag} lang={tag}>{localeName(tag)}</option>)}
      </select>
    </label>
  );
}
