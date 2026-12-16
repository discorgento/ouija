// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import Link from 'next/link';
import { notFound } from 'next/navigation';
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
import { InlineCodeText } from '@/components/docs/InlineCodeText';
import { REPO_URL, SITE_URL } from '@/lib/constants';
import { compileDocBySlug, extractCliShortcuts } from '@/lib/docs-engine';
import { DOCS_ENTRIES, getAdjacentDocs } from '@/lib/docs-manifest';
import { pageAlternates } from '@/lib/markdown';
import { socialMetadata } from '@/lib/metadata';

export const dynamicParams = false;

export function generateStaticParams(): Array<{ slug: string }> {
  return DOCS_ENTRIES.map((entry) => ({ slug: entry.slug }));
}

export async function generateMetadata({
  params,
}: {
  params: Promise<{ slug: string }>;
}): Promise<Metadata> {
  const { slug } = await params;
  const doc = await compileDocBySlug(slug);
  if (!doc) return { title: 'Not found — ouija docs' };

  const url = `${SITE_URL}/docs/${slug}`;
  return {
    title: `${doc.title} — ouija docs`,
    description: doc.tagline,
    alternates: pageAlternates(`/docs/${slug}`),
    ...socialMetadata({ title: `${doc.title} — ouija docs`, description: doc.tagline, url, type: 'article' }),
  };
}

export default async function DocDetailPage({
  params,
}: {
  params: Promise<{ slug: string }>;
}) {
  const { slug } = await params;
  const doc = await compileDocBySlug(slug);
  if (!doc) notFound();

  const { prev, next } = getAdjacentDocs(slug);
  const cliShortcuts = slug === 'cli' ? extractCliShortcuts() : [];

  return (
    <div className="docs-article-layout">
      <main id="docs-content" className="docs-main">
        <article className="docs-article-wrap">
          <header className="docs-article-header">
            <div className="docs-breadcrumb">
              <Link href="/docs">Docs</Link>
              <span aria-hidden="true">/</span>
              <span>{doc.entry.group}</span>
            </div>
            <h1>{doc.title}</h1>
            <p className="docs-lead">
              <InlineCodeText text={doc.tagline} />
            </p>
            <div className="docs-meta-strip">
              <span className="docs-badge">{doc.quadrant}</span>
              <span className="docs-meta-pill">Audience: {doc.audience}</span>
              <span className="docs-meta-pill">{doc.readingMinutes} min read</span>
              <a
                className="docs-edit-link"
                href={`${REPO_URL}/blob/main/${doc.entry.sourcePath}`}
                target="_blank"
                rel="noopener noreferrer"
              >
                <span>Edit / view on GitHub</span>
                <svg className="ic docs-ext-ic" aria-hidden="true">
                  <use href="#i-external" />
                </svg>
              </a>
            </div>
          </header>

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

          <nav className="docs-pager" aria-label="Page navigation">
            {prev ? (
              <Link href={prev.href} className="docs-pager-link is-prev">
                <svg className="ic" aria-hidden="true">
                  <use href="#i-arrow-left" />
                </svg>
                <div>
                  <span className="docs-pager-dir">Previous</span>
                  <strong>{prev.title}</strong>
                </div>
              </Link>
            ) : (
              <div />
            )}
            {next ? (
              <Link href={next.href} className="docs-pager-link is-next">
                <div>
                  <span className="docs-pager-dir">Next</span>
                  <strong>{next.title}</strong>
                </div>
                <svg className="ic" aria-hidden="true">
                  <use href="#i-arrow-right" />
                </svg>
              </Link>
            ) : null}
          </nav>
        </article>
      </main>

      <DocsToc headings={doc.headings} variant="desktop" />
    </div>
  );
}
