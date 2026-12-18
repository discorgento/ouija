// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { notFound } from 'next/navigation';
import {
  DocsArticleHeader,
  DocsArticlePager,
  DocsEnglishNotice,
} from '@/components/docs/DocsChrome';
import {
  CliShortcutsExplorer,
  ConfigPrecedenceVisual,
  GettingStartedTrack,
  HarnessQuickFlow,
  SecurityOverviewBanner,
  WorkspacePluginsGuide,
  WorkspaceStatesLegend,
  WritingDocsGuide,
} from '@/components/docs/DocsEnhancements';
import { DocsProse } from '@/components/docs/DocsProse';
import { DocsToc } from '@/components/docs/DocsToc';
import { compileDocBySlug, extractCliShortcuts } from '@/lib/docs-engine';
import { DOCS_ENTRIES, getAdjacentDocs } from '@/lib/docs-manifest';
import { DEFAULT_LOCALE, formatMessage, type Locale } from '@/lib/i18n';
import { MESSAGES } from '@/lib/i18n/messages';

export function docSlugs(): Array<{ slug: string }> {
  return DOCS_ENTRIES.map((entry) => ({ slug: entry.slug }));
}

/**
 * The title and description of a page of the docs in a language: in English
 * and in a translated page those of its Markdown, in the others those of the
 * catalog, which translates the title and summary of every page.
 */
export async function docPage(locale: Locale, slug: string) {
  const doc = await compileDocBySlug(slug, locale);
  if (!doc) return null;
  const m = MESSAGES[locale];
  const own =
    locale === DEFAULT_LOCALE || doc.translated ? undefined : m.docs.entries[slug as keyof typeof m.docs.entries];
  return {
    locale,
    path: `/docs/${slug}`,
    title: formatMessage(m.pageTitle.doc, { title: own?.title ?? doc.title }),
    description: own?.summary ?? doc.tagline,
    type: 'article' as const,
  };
}

/** A page of the docs. */
export async function DocView({ slug, locale }: { slug: string; locale: Locale }) {
  const doc = await compileDocBySlug(slug, locale);
  if (!doc) notFound();

  const { prev, next } = getAdjacentDocs(slug);
  const cliShortcuts = slug === 'cli' ? extractCliShortcuts() : [];

  return (
    <div className="docs-article-layout">
      <main id="docs-content" className="docs-main">
        <article className="docs-article-wrap">
          <DocsArticleHeader
            entry={doc.entry}
            title={doc.title}
            tagline={doc.tagline}
            quadrant={doc.quadrant}
            audience={doc.audience}
            readingMinutes={doc.readingMinutes}
            translated={doc.translated}
          />

          {doc.translated ? null : <DocsEnglishNotice />}

          <DocsToc headings={doc.headings} variant="mobile" />

          {slug === 'getting-started' ? <GettingStartedTrack headings={doc.headings} /> : null}
          {slug === 'workspace' ? (
            <>
              <WorkspaceStatesLegend />
              <WorkspacePluginsGuide />
            </>
          ) : null}
          {slug === 'configure' || slug === 'chat' ? <HarnessQuickFlow /> : null}
          {slug === 'cli' ? <CliShortcutsExplorer rows={cliShortcuts} /> : null}
          {slug === 'config-schema' ? <ConfigPrecedenceVisual /> : null}
          {slug === 'security' ? <SecurityOverviewBanner headings={doc.headings} /> : null}
          {slug === 'writing-docs' ? <WritingDocsGuide /> : null}

          <DocsProse html={doc.html} />

          <DocsArticlePager prev={prev} next={next} />
        </article>
      </main>

      <DocsToc headings={doc.headings} variant="desktop" />
    </div>
  );
}
