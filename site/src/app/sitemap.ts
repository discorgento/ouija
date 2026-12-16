// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { MetadataRoute } from 'next';
import { SITE_URL } from '@/lib/constants';
import { DOCS_ENTRIES } from '@/lib/docs-manifest';

export const dynamic = 'force-static';

export default function sitemap(): MetadataRoute.Sitemap {
  const now = new Date();
  return [
    {
      url: `${SITE_URL}/`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 1.0,
    },
    {
      url: `${SITE_URL}/features`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 0.9,
    },
    {
      url: `${SITE_URL}/docs`,
      lastModified: now,
      changeFrequency: 'weekly',
      priority: 0.9,
    },
    ...DOCS_ENTRIES.map((doc) => ({
      url: `${SITE_URL}/docs/${doc.slug}`,
      lastModified: now,
      changeFrequency: 'weekly' as const,
      priority: 0.8,
    })),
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
