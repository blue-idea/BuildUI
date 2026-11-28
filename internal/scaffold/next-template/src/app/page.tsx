'use client';

import { useI18n } from '../i18n/runtime';
import { LanguagePicker } from '../i18n/web';

export default function HomePage() {
  const { t } = useI18n();
  return (
    <main className="grid min-h-screen place-items-center bg-slate-50 px-6 text-slate-950">
      <div className="max-w-xl">
        <h1 className="text-4xl font-semibold tracking-tight">{t('home.title')}</h1>
        <p className="mt-3 text-slate-600">{t('home.description')}</p>
        <LanguagePicker />
      </div>
    </main>
  );
}
