// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { DocsHubContent, type DocsHubGroup } from '@/components/docs/DocsChrome';
import { DOCS_DESCRIPTION, SITE_URL } from '@/lib/constants';
import { compileDocBySlug } from '@/lib/docs-engine';
import { DOCS_ENTRIES, DOCS_NAV_GROUPS } from '@/lib/docs-manifest';
import { pageAlternates } from '@/lib/markdown';
import { socialMetadata } from '@/lib/metadata';

export const metadata: Metadata = {
  title: 'Documentation — ouija',
  description: DOCS_DESCRIPTION,
  alternates: pageAlternates('/docs'),
  ...socialMetadata({
    title: 'Documentation — ouija',
    description:
      'Learn how to run Claude Code, Codex, OpenCode, and other CLI agents side by side with ouija.',
    url: `${SITE_URL}/docs`,
  }),
};

export default async function DocsHubPage() {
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
