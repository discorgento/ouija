// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The Markdown copy of a page of the docs in a language other than English,
// moved by the build to /<lang>/docs/<slug>.md, as app/docs-md/[slug] is.

import { DOCS_ENTRIES } from '@/lib/docs-manifest';
import { LOCALE_SEGMENT, PREFIXED_LOCALES, localeFromSegment } from '@/lib/i18n';
import { docPageMarkdown, markdownResponse } from '@/lib/markdown';

export const dynamic = 'force-static';
export const dynamicParams = false;

export function generateStaticParams(): Array<{ lang: string; slug: string }> {
  return PREFIXED_LOCALES.flatMap((locale) =>
    DOCS_ENTRIES.map((entry) => ({ lang: LOCALE_SEGMENT[locale], slug: entry.slug })),
  );
}

export async function GET(
  _request: Request,
  { params }: { params: Promise<{ lang: string; slug: string }> },
) {
  const { lang, slug } = await params;
  const locale = localeFromSegment(lang);
  const body = locale ? docPageMarkdown(slug, locale) : null;
  if (!body) return new Response('Not found', { status: 404 });
  return markdownResponse(body);
}
