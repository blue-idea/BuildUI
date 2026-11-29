'use client';

import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';
import resources from './messages.json';

type Messages = Record<string, string>;
type TranslateValues = Record<string, string | number>;
const messages: Record<string, Messages> = resources;
const defaultLocale = 'en';
const locales = [defaultLocale, ...Object.keys(messages).filter((tag) => tag !== defaultLocale)];

export interface LocaleStorage {
  read(): Promise<string | null>;
  write(locale: string): Promise<void>;
}

// 优先返回非空译文，避免空字符串导致界面空白。
function pickMessage(locale: string, key: string): string {
  const localized = messages[locale]?.[key];
  if (typeof localized === 'string' && localized.trim() !== '') {
    return localized;
  }
  const fallback = messages[defaultLocale]?.[key];
  if (typeof fallback === 'string' && fallback.trim() !== '') {
    return fallback;
  }
  return key;
}

function interpolate(message: string, values?: TranslateValues): string {
  if (!values) return message;
  return message.replace(/\{(\w+)\}/g, (match, name: string) => {
    const value = values[name];
    return value === undefined ? match : String(value);
  });
}

export function translate(locale: string, key: string, values?: TranslateValues): string {
  return interpolate(pickMessage(locale, key), values);
}

export function localeName(tag: string): string {
  try {
    return new Intl.DisplayNames([tag], { type: 'language' }).of(tag) ?? tag;
  } catch {
    return tag;
  }
}

interface I18nContextValue {
  locale: string;
  locales: readonly string[];
  selectLocale(locale: string): void;
  t(key: string, values?: TranslateValues): string;
}

const I18nContext = createContext<I18nContextValue | null>(null);

export function I18nProvider({ children, storage }: { children: ReactNode; storage: LocaleStorage }) {
  const [selected, setSelected] = useState<string | null>(null);
  const locale = selected ?? defaultLocale;

  useEffect(() => {
    let cancelled = false;
    void storage.read().then((stored) => {
      if (!cancelled && stored && locales.includes(stored)) {
        // 读取完成前的主动选择优先于旧偏好。
        setSelected((current) => current ?? stored);
      }
    }).catch(() => {});
    return () => { cancelled = true; };
  }, [storage]);

  const selectLocale = (next: string) => {
    if (!locales.includes(next)) return;
    setSelected(next);
    void storage.write(next).catch(() => {});
  };

  return (
    <I18nContext.Provider
      value={{
        locale,
        locales,
        selectLocale,
        t: (key, values) => translate(locale, key, values),
      }}
    >
      {children}
    </I18nContext.Provider>
  );
}

export function useI18n(): I18nContextValue {
  const context = useContext(I18nContext);
  if (!context) throw new Error('useI18n must be used inside I18nProvider.');
  return context;
}
