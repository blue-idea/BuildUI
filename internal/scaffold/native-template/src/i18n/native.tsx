import type { ReactNode } from 'react';
import AsyncStorage from '@react-native-async-storage/async-storage';
import { Pressable, View } from 'react-native';
import { Text } from '@/components/ui/text';
import { I18nProvider, localeName, useI18n, type LocaleStorage } from './runtime';

const storageKey = 'buildui.app.locale';
const storage: LocaleStorage = {
  read: () => AsyncStorage.getItem(storageKey),
  write: (locale) => AsyncStorage.setItem(storageKey, locale),
};

export function AppI18nProvider({ children }: { children: ReactNode }) {
  return <I18nProvider storage={storage}>{children}</I18nProvider>;
}

export function LanguagePicker() {
  const { locale, locales, selectLocale, t } = useI18n();
  if (locales.length < 2) return null;

  return (
    <View accessibilityRole="radiogroup" accessibilityLabel={t('language.label')} className="gap-2">
      <Text>{t('language.label')}</Text>
      <View className="flex-row flex-wrap gap-2">
        {locales.map((tag) => (
          <Pressable
            key={tag}
            accessibilityRole="radio"
            accessibilityState={{ checked: tag === locale }}
            onPress={() => selectLocale(tag)}
            className={`rounded-lg border px-3 py-2 ${tag === locale ? 'border-foreground' : 'border-border'}`}
          >
            <Text>{localeName(tag)}</Text>
          </Pressable>
        ))}
      </View>
    </View>
  );
}
