// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The pages in every language but English, under its prefix: /pt-br, /es.

import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { LOCALE_SEGMENT, PREFIXED_LOCALES, localeFromSegment } from '@/lib/i18n';
import { RootDocument, baseMetadata } from '@/app/_shell/RootDocument';

export { viewport } from '@/app/_shell/RootDocument';

export const dynamicParams = false;

export function generateStaticParams(): Array<{ lang: string }> {
  return PREFIXED_LOCALES.map((locale) => ({ lang: LOCALE_SEGMENT[locale] }));
}

export const metadata: Metadata = baseMetadata;

export default async function LanguageLayout({ children, params }: LayoutProps<'/[lang]'>) {
  const locale = localeFromSegment((await params).lang);
  if (!locale) notFound();
  return <RootDocument locale={locale}>{children}</RootDocument>;
}
