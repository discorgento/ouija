// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { MetadataRoute } from 'next';
import { SITE_URL } from '@/lib/constants';
import { DOCS_ENTRIES } from '@/lib/docs-manifest';
import { LOCALE_META, SUPPORTED_LOCALES, type Locale } from '@/lib/i18n/config';
import { localizePath } from '@/lib/i18n/routing';

export const dynamic = 'force-static';

// Every page in every language, each naming the others (hreflang).
function localized(
  path: string,
  extra: Omit<MetadataRoute.Sitemap[number], 'url' | 'alternates'>,
): MetadataRoute.Sitemap {
  const url = (l: Locale) => `${SITE_URL}${localizePath(path, l)}`;
  const languages = Object.fromEntries(SUPPORTED_LOCALES.map((l) => [LOCALE_META[l].bcp47, url(l)]));
  return SUPPORTED_LOCALES.map((l) => ({ url: url(l), alternates: { languages }, ...extra }));
}

export default function sitemap(): MetadataRoute.Sitemap {
  const now = new Date();
  return [
    ...localized('/', { lastModified: now, changeFrequency: 'weekly', priority: 1.0 }),
    ...localized('/features', { lastModified: now, changeFrequency: 'weekly', priority: 0.9 }),
    ...localized('/docs', { lastModified: now, changeFrequency: 'weekly', priority: 0.9 }),
    ...DOCS_ENTRIES.flatMap((doc) =>
      localized(`/docs/${doc.slug}`, { lastModified: now, changeFrequency: 'weekly', priority: 0.8 }),
    ),
    {
      url: `${SITE_URL}/llms.txt`,
      lastModified: now,
    },
    {
      url: `${SITE_URL}/llms-full.txt`,
      lastModified: now,
    },
  ];
}
