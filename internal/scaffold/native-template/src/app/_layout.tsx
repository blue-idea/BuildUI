import '../../global.css';

import { Stack } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useColorScheme } from 'react-native';
import { AppI18nProvider } from '@/i18n/native';
import { useI18n } from '@/i18n/runtime';

export default function RootLayout() {
  return <AppI18nProvider><RootNavigation /></AppI18nProvider>;
}

function RootNavigation() {
  const dark = useColorScheme() === 'dark';
  const { t } = useI18n();
  return (
    <>
      <StatusBar style={dark ? 'light' : 'dark'} />
      <Stack screenOptions={{
        headerStyle: { backgroundColor: dark ? '#09090b' : '#ffffff' },
        headerTintColor: dark ? '#fafafa' : '#18181b',
        contentStyle: { backgroundColor: dark ? '#09090b' : '#ffffff' },
      }}>
        <Stack.Screen name="index" options={{ headerShown: false }} />
        <Stack.Screen name="details" options={{ title: t('details.title') }} />
      </Stack>
    </>
  );
}
