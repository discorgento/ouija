// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import Link from 'next/link';
import { DocsHubSearchButton } from '@/components/docs/DocsHubSearchButton';
import { InlineCodeText } from '@/components/docs/InlineCodeText';
import { REPO_URL, SITE_URL } from '@/lib/constants';
import { compileDocBySlug } from '@/lib/docs-engine';
import { DOCS_NAV_GROUPS, PHASE1_DOCS, PHASE2_GITHUB_DOCS } from '@/lib/docs-manifest';

export const metadata: Metadata = {
  title: 'Documentation — ouija',
  description:
    'Guides, workspace workflows, CLI & shortcut reference, config schema, and security model for ouija.',
  alternates: {
    canonical: `${SITE_URL}/docs`,
  },
  openGraph: {
    title: 'Documentation — ouija',
    description:
      'Learn how to run Claude Code, Codex, OpenCode, and other CLI agents side by side with ouija.',
    url: `${SITE_URL}/docs`,
    type: 'website',
  },
};

export default async function DocsHubPage() {
  const compiledEntries = await Promise.all(
    PHASE1_DOCS.map(async (entry) => ({
      entry,
      compiled: await compileDocBySlug(entry.slug),
    })),
  );
  const bySlug = new Map(compiledEntries.map((c) => [c.entry.slug, c]));

  return (
    <main id="docs-content" className="docs-main docs-hub">
      <div className="docs-article-wrap">
        <header className="docs-article-header">
          <div className="docs-breadcrumb">
            <Link href="/">Home</Link>
            <span aria-hidden="true">/</span>
            <span>Docs</span>
          </div>
          <h1>ouija documentation</h1>
          <p className="docs-lead">
            Run Claude Code, Codex, OpenCode, or any terminal agent side by side in projects, tabs,
            and splits—with a live sidebar and notifications when an agent needs you.
          </p>
          <div className="docs-hub-actions">
            <Link className="docs-cta-primary" href="/docs/getting-started">
              <span>Start in 2 minutes</span>
              <svg className="ic" aria-hidden="true">
                <use href="#i-arrow-right" />
              </svg>
            </Link>
            <DocsHubSearchButton />
          </div>
        </header>

        <section className="docs-hub-section" aria-labelledby="hub-path">
          <h2 id="hub-path">First 3 steps</h2>
          <ol className="docs-quick-steps">
            <li>
              <Link href="/docs/install">
                <span className="docs-rank">1</span>
                <div>
                  <strong>Install the binary</strong>
                  <span>One script for Linux/macOS or PowerShell on Windows, verified by SHA256.</span>
                </div>
              </Link>
            </li>
            <li>
              <Link href="/docs/getting-started">
                <span className="docs-rank">2</span>
                <div>
                  <strong>Run your first agents</strong>
                  <span>Open a project, start an agent, split a second one beside it, and reopen later.</span>
                </div>
              </Link>
            </li>
            <li>
              <Link href="/docs/workspace">
                <span className="docs-rank">3</span>
                <div>
                  <strong>Master the workspace</strong>
                  <span>Use Limbo, pinned tabs, the files card, and agent hooks for exact states.</span>
                </div>
              </Link>
            </li>
          </ol>
        </section>

        <section className="docs-hub-section" aria-labelledby="hub-parts">
          <h2 id="hub-parts">Two parts, one binary</h2>
          <div className="docs-boundary-grid">
            <div className="docs-boundary-box">
              <strong>Core workspace (bare <code>ouija</code>)</strong>
              <p>
                Projects, tabs, up to four splits, agent state tracking, notifications, Limbo, and
                session restore. Requires no account and no API key; agents keep their own logins
                and run with your normal terminal permissions.
              </p>
            </div>
            <div className="docs-boundary-box">
              <strong>Optional built-in harness (<code>ouija chat</code> &amp; totems)</strong>
              <p>
                An interactive chat TUI, Go-authored workflows (<code>task</code>,{' '}
                <code>review</code>, <code>doc</code>, <code>sticker</code>), and MCP server—protected
                by five security layers and a provider key (or local Ollama).
              </p>
            </div>
          </div>
        </section>

        <section className="docs-hub-section" aria-labelledby="hub-guides">
          <h2 id="hub-guides">Guides &amp; reference</h2>
          <div className="docs-directory">
            {DOCS_NAV_GROUPS.map((group) => {
              const items = group.items.filter((i) => i.slug);
              if (items.length === 0) return null;
              return (
                <div className="docs-directory-group" key={group.title}>
                  <h3>{group.title}</h3>
                  <ul className="docs-directory-list">
                    {items.map((item) => {
                      const info = item.slug ? bySlug.get(item.slug) : undefined;
                      if (!info) return null;
                      return (
                        <li key={item.href}>
                          <Link href={item.href} className="docs-directory-row">
                            <div className="docs-directory-main">
                              <strong>{info.compiled?.title || info.entry.title}</strong>
                              <span>
                                <InlineCodeText
                                  text={info.compiled?.tagline || info.entry.summary}
                                />
                              </span>
                            </div>
                            <div className="docs-directory-meta">
                              <span className="docs-badge">{info.entry.quadrant}</span>
                              {info.compiled ? (
                                <span className="docs-read-time">
                                  {info.compiled.readingMinutes} min
                                </span>
                              ) : null}
                            </div>
                          </Link>
                        </li>
                      );
                    })}
                  </ul>
                </div>
              );
            })}
          </div>
        </section>

        <section className="docs-hub-section" aria-labelledby="hub-more">
          <h2 id="hub-more">More documentation on GitHub</h2>
          <p className="docs-hub-note">
            Deep dives for <code>ouija chat</code>, writing custom Go totems, MCP editor setup, and
            contributing live in the repository and are linked directly below.
          </p>
          <ul className="docs-github-list">
            {PHASE2_GITHUB_DOCS.map((doc) => (
              <li key={doc.sourcePath}>
                <a
                  href={`${REPO_URL}/blob/main/${doc.sourcePath}`}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  <div>
                    <strong>{doc.title}</strong>
                    <span>{doc.summary}</span>
                  </div>
                  <span className="docs-github-tag">
                    {doc.quadrant}
                    <svg className="ic docs-ext-ic" aria-hidden="true">
                      <use href="#i-external" />
                    </svg>
                  </span>
                </a>
              </li>
            ))}
          </ul>
        </section>
      </div>
    </main>
  );
}
