import type { Metadata } from 'next';
import type { ReactNode } from 'react';
import './globals.css';
import { AppI18nProvider } from '../i18n/web';

export const metadata: Metadata = { title: 'BuildUI Next.js Starter' };

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body><AppI18nProvider>{children}</AppI18nProvider></body>
    </html>
  );
}
