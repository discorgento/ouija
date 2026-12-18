// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { DocsHubContent, type DocsHubGroup } from '@/components/docs/DocsChrome';
import { compileDocBySlug } from '@/lib/docs-engine';
import { DOCS_ENTRIES, DOCS_NAV_GROUPS } from '@/lib/docs-manifest';
import type { Locale } from '@/lib/i18n';
import { MESSAGES } from '@/lib/i18n/messages';

export function docsHubPage(locale: Locale) {
  const m = MESSAGES[locale];
  return { locale, path: '/docs', title: m.pageTitle.docs, description: m.pageDescription.docs };
}

/** The index of the docs. */
export async function DocsHubView() {
  const compiledEntries = await Promise.all(
    DOCS_ENTRIES.map(async (entry) => ({
      entry,
      compiled: await compileDocBySlug(entry.slug),
    })),
  );
  const bySlug = new Map(compiledEntries.map((c) => [c.entry.slug, c]));

  const groups: DocsHubGroup[] = DOCS_NAV_GROUPS.flatMap((group) => {
    const items = group.items
      .filter((i) => i.slug)
      .flatMap((item) => {
        const info = item.slug ? bySlug.get(item.slug) : undefined;
        if (!info) return [];
        return [
          {
            slug: info.entry.slug,
            href: item.href,
            title: info.compiled?.title || info.entry.title,
            tagline: info.compiled?.tagline || info.entry.summary,
            quadrant: info.entry.quadrant,
            readingMinutes: info.compiled?.readingMinutes,
          },
        ];
      });
    return items.length > 0 ? [{ title: group.title, items }] : [];
  });

  return <DocsHubContent groups={groups} />;
}
