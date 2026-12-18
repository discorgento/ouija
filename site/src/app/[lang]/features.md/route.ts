// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The Markdown copy of the page in a language other than English (such as /pt-br/features.md).


import { LOCALE_SEGMENT, PREFIXED_LOCALES, localeFromSegment } from '@/lib/i18n';
import { featuresMarkdown, markdownResponse } from '@/lib/markdown';

export const dynamic = 'force-static';
export const dynamicParams = false;

export function generateStaticParams(): Array<{ lang: string }> {
  return PREFIXED_LOCALES.map((locale) => ({ lang: LOCALE_SEGMENT[locale] }));
}

export async function GET(_request: Request, { params }: { params: Promise<{ lang: string }> }) {
  const locale = localeFromSegment((await params).lang);
  if (!locale) return new Response('Not found', { status: 404 });
  return markdownResponse(featuresMarkdown(locale));
}
