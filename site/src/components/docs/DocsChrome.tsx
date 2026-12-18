// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import { memo, type ReactNode } from 'react';
import { REPO_URL } from '@/lib/constants';
import type { DocAudience, DocEntry, DocGroup, DocQuadrant } from '@/lib/docs-manifest';
import { RichText, useI18n, useMessages } from '@/lib/i18n';
import { DocsHubSearchButton } from './DocsHubSearchButton';
import { InlineCodeText } from './InlineCodeText';
import { PluginsGuide } from './PluginsGuide';

export const DocsSidebarAside = memo(function DocsSidebarAside({ children }: { children: ReactNode }) {
  const { docs } = useMessages();
  return (
    <aside className="docs-sidebar-col" aria-label={docs.shell.sidebarAria}>
      <div className="docs-sidebar-sticky">{children}</div>
    </aside>
  );
});

export const DocsFooter = memo(function DocsFooter() {
  const { docs } = useMessages();
  return (
    <footer className="docs-footer">
      <div className="docs-footer-inner">
        <span>{docs.shell.footerText}</span>
        <nav aria-label={docs.shell.footerAria}>
          <a href="/llms.txt">llms.txt</a>
          <a href="/llms-full.txt">llms-full.txt</a>
          <Link href="/docs/writing-docs">{docs.shell.writingDocs}</Link>
          <a href={`${REPO_URL}/issues`} target="_blank" rel="noopener noreferrer">
            {docs.shell.issues}
          </a>
          <a href={`${REPO_URL}/blob/main/SECURITY.md`} target="_blank" rel="noopener noreferrer">
            {docs.shell.security}
          </a>
        </nav>
      </div>
    </footer>
  );
});

export interface DocsHubGuideItem {
  readonly slug: string;
  readonly href: string;
  readonly title: string;
  readonly tagline: string;
  readonly quadrant: DocQuadrant;
  readonly readingMinutes?: number;
}

export interface DocsHubGroup {
  readonly title: DocGroup;
  readonly items: readonly DocsHubGuideItem[];
}

export const DocsHubContent = memo(function DocsHubContent({
  groups,
}: {
  groups: readonly DocsHubGroup[];
}) {
  const { docs } = useMessages();
  const { hub } = docs;

  return (
    <main id="docs-content" className="docs-main docs-hub">
      <div className="docs-article-wrap">
        <header className="docs-article-header">
          <div className="docs-breadcrumb">
            <Link href="/">{hub.home}</Link>
            <span aria-hidden="true">/</span>
            <span>{hub.docs}</span>
          </div>
          <h1>{hub.title}</h1>
          <p className="docs-lead">{hub.lead}</p>
          <div className="docs-hub-actions">
            <Link className="docs-cta-primary" href="/docs/getting-started">
              <span>{hub.startCta}</span>
              <svg className="ic" aria-hidden="true">
                <use href="#i-arrow-right" />
              </svg>
            </Link>
            <DocsHubSearchButton />
          </div>
        </header>

        <section className="docs-hub-section" aria-labelledby="hub-path">
          <h2 id="hub-path">{hub.firstStepsTitle}</h2>
          <ol className="docs-quick-steps">
            <li>
              <Link href="/docs/install">
                <span className="docs-rank">1</span>
                <div>
                  <strong>{hub.firstSteps.install.title}</strong>
                  <span>{hub.firstSteps.install.text}</span>
                </div>
              </Link>
            </li>
            <li>
              <Link href="/docs/getting-started">
                <span className="docs-rank">2</span>
                <div>
                  <strong>{hub.firstSteps.run.title}</strong>
                  <span>{hub.firstSteps.run.text}</span>
                </div>
              </Link>
            </li>
            <li>
              <Link href="/docs/workspace">
                <span className="docs-rank">3</span>
                <div>
                  <strong>{hub.firstSteps.master.title}</strong>
                  <span>{hub.firstSteps.master.text}</span>
                </div>
              </Link>
            </li>
          </ol>
        </section>

        <section className="docs-hub-section" aria-labelledby="hub-parts">
          <h2 id="hub-parts">{hub.twoPartsTitle}</h2>
          <div className="docs-boundary-grid">
            <div className="docs-boundary-box">
              <strong>
                <RichText text={hub.coreWorkspaceTitle} />
              </strong>
              <p>{hub.coreWorkspaceBody}</p>
            </div>
            <div className="docs-boundary-box">
              <strong>
                <RichText text={hub.optionalHarnessTitle} />
              </strong>
              <p>
                <RichText text={hub.optionalHarnessBody} />
              </p>
            </div>
          </div>
        </section>

        <section className="docs-hub-section" aria-labelledby="hub-plugins">
          <h2 id="hub-plugins">{hub.pluginsTitle}</h2>
          <p className="docs-hub-note">{hub.pluginsNote}</p>
          <PluginsGuide />
        </section>

        <section className="docs-hub-section" aria-labelledby="hub-guides">
          <h2 id="hub-guides">{hub.guidesTitle}</h2>
          <div className="docs-directory">
            {groups.map((group) => (
              <div className="docs-directory-group" key={group.title}>
                <h3>{docs.groups[group.title]}</h3>
                <ul className="docs-directory-list">
                  {group.items.map((item) => {
                    const entryCopy = docs.entries[item.slug as keyof typeof docs.entries];
                    const title = entryCopy?.title ?? item.title;
                    const summary = entryCopy?.summary ?? item.tagline;
                    return (
                      <li key={item.href}>
                        <Link href={item.href} className="docs-directory-row">
                          <div className="docs-directory-main">
                            <strong>{title}</strong>
                            <span>
                              <InlineCodeText text={summary} />
                            </span>
                          </div>
                          <div className="docs-directory-meta">
                            <span className="docs-badge">{docs.quadrants[item.quadrant]}</span>
                            {item.readingMinutes ? (
                              <span className="docs-read-time">
                                {item.readingMinutes} {hub.minSuffix}
                              </span>
                            ) : null}
                          </div>
                        </Link>
                      </li>
                    );
                  })}
                </ul>
              </div>
            ))}
          </div>
        </section>

        <section className="docs-hub-section" aria-labelledby="hub-collab">
          <h2 id="hub-collab">{hub.collabTitle}</h2>
          <p className="docs-hub-note">
            <RichText text={hub.collabNote} />
          </p>
          <ul className="docs-github-list">
            <li>
              <Link href="/docs/writing-docs">
                <div>
                  <strong>{hub.collabLinks.writingDocsTitle}</strong>
                  <span>{hub.collabLinks.writingDocsDesc}</span>
                </div>
                <span className="docs-badge">{hub.collabLinks.guideBadge}</span>
              </Link>
            </li>
            <li>
              <Link href="/docs/contribute">
                <div>
                  <strong>{hub.collabLinks.contributeTitle}</strong>
                  <span>{hub.collabLinks.contributeDesc}</span>
                </div>
                <span className="docs-badge">{hub.collabLinks.guideBadge}</span>
              </Link>
            </li>
            <li>
              <a href={`${REPO_URL}/issues`} target="_blank" rel="noopener noreferrer">
                <div>
                  <strong>{hub.collabLinks.issuesTitle}</strong>
                  <span>{hub.collabLinks.issuesDesc}</span>
                </div>
                <span className="docs-github-tag">
                  GitHub
                  <svg className="ic docs-ext-ic" aria-hidden="true">
                    <use href="#i-external" />
                  </svg>
                </span>
              </a>
            </li>
            <li>
              <a href={`${REPO_URL}/pulls`} target="_blank" rel="noopener noreferrer">
                <div>
                  <strong>{hub.collabLinks.pullsTitle}</strong>
                  <span>{hub.collabLinks.pullsDesc}</span>
                </div>
                <span className="docs-github-tag">
                  GitHub
                  <svg className="ic docs-ext-ic" aria-hidden="true">
                    <use href="#i-external" />
                  </svg>
                </span>
              </a>
            </li>
          </ul>
        </section>
      </div>
    </main>
  );
});

export const DocsArticleHeader = memo(function DocsArticleHeader({
  entry,
  title,
  tagline,
  quadrant,
  audience,
  readingMinutes,
  translated = false,
}: {
  entry: DocEntry;
  title: string;
  tagline: string;
  quadrant: DocQuadrant;
  audience: DocAudience;
  readingMinutes: number;
  /** The title and tagline are already in the page's language, from its translation. */
  translated?: boolean;
}) {
  const { locale, messages, t } = useI18n();
  const { docs } = messages;
  const entryCopy = docs.entries[entry.slug as keyof typeof docs.entries];
  const own = locale === 'EN_US' || translated;
  const displayTitle = own ? title : entryCopy?.title ?? title;
  const displayTagline = own ? tagline : entryCopy?.summary ?? tagline;

  return (
    <header className="docs-article-header">
      <div className="docs-breadcrumb">
        <Link href="/docs">{docs.header.docs}</Link>
        <span aria-hidden="true">/</span>
        <span>{docs.groups[entry.group]}</span>
      </div>
      <h1>{displayTitle}</h1>
      <p className="docs-lead">
        <InlineCodeText text={displayTagline} />
      </p>
      <div className="docs-meta-strip">
        <span className="docs-badge">{docs.quadrants[quadrant]}</span>
        <span className="docs-meta-pill">
          {t('docs.article.audienceLabel', { audience: docs.audiences[audience] })}
        </span>
        <span className="docs-meta-pill">
          {t('docs.article.readTime', { minutes: readingMinutes })}
        </span>
        <a
          className="docs-edit-link"
          href={`${REPO_URL}/blob/main/${entry.sourcePath}`}
          target="_blank"
          rel="noopener noreferrer"
        >
          <span>{docs.article.editOnGithub}</span>
          <svg className="ic docs-ext-ic" aria-hidden="true">
            <use href="#i-external" />
          </svg>
        </a>
      </div>
    </header>
  );
});

export const DocsEnglishNotice = memo(function DocsEnglishNotice() {
  const { locale, messages } = useI18n();
  if (locale === 'EN_US') return null;

  return (
    <aside className="docs-callout" data-tone="info" data-i18n-english-notice="true">
      <div className="docs-callout-head">
        <svg className="ic docs-callout-ic" aria-hidden="true">
          <use href="#i-info" />
        </svg>
        <span>{messages.docs.article.englishNoticeTitle}</span>
      </div>
      <div className="docs-callout-body">
        <p>
          <RichText text={messages.docs.article.englishNoticeBody} />
        </p>
      </div>
    </aside>
  );
});

export const DocsArticlePager = memo(function DocsArticlePager({
  prev,
  next,
}: {
  prev: { href: string; title: string; slug?: string } | null;
  next: { href: string; title: string; slug?: string } | null;
}) {
  const { docs } = useMessages();

  const resolveTitle = (item: { title: string; slug?: string }) =>
    item.slug
      ? docs.entries[item.slug as keyof typeof docs.entries]?.title ?? item.title
      : docs.sidebar.overview;

  return (
    <nav className="docs-pager" aria-label={docs.article.pagerAria}>
      {prev ? (
        <Link href={prev.href} className="docs-pager-link is-prev">
          <svg className="ic" aria-hidden="true">
            <use href="#i-arrow-left" />
          </svg>
          <div>
            <span className="docs-pager-dir">{docs.article.previous}</span>
            <strong>{resolveTitle(prev)}</strong>
          </div>
        </Link>
      ) : (
        <div />
      )}
      {next ? (
        <Link href={next.href} className="docs-pager-link is-next">
          <div>
            <span className="docs-pager-dir">{docs.article.next}</span>
            <strong>{resolveTitle(next)}</strong>
          </div>
          <svg className="ic" aria-hidden="true">
            <use href="#i-arrow-right" />
          </svg>
        </Link>
      ) : null}
    </nav>
  );
});
