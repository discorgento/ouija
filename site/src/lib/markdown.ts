// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The Markdown copy of each page, for the agents that read the site: the same
// address with .md at the end (/docs/install.md, /features.md, /index.md). It
// is made from what the page itself is made of, the docs or the lists of
// lib/, so the two can never say different things.

import { isValidElement, type ReactNode } from 'react';
import { readSourceMarkdown, normalizeDocSource } from './docs-engine';
import { DOCS_ENTRIES, resolveDocHref } from './docs-manifest';
import { DOCS_DESCRIPTION, FAQ_ITEMS, INSTALL_PS1_URL, INSTALL_SH_URL, REPO_URL, SITE_URL } from './constants';
import { FEATURE_GROUPS, FEATURES, FEATURES_INTRO, FEATURES_TITLE, HOME_FEATURES } from './features';

/** Where the Markdown copy of a page is served, from the page's own path. */
export function markdownPath(pagePath: string): string {
  return pagePath === '/' ? '/index.md' : `${pagePath.replace(/\/$/, '')}.md`;
}

/** The alternates of a page: its canonical address and its Markdown copy. */
export function pageAlternates(pagePath: string) {
  return {
    canonical: `${SITE_URL}${pagePath}`,
    types: { 'text/markdown': `${SITE_URL}${markdownPath(pagePath)}` },
  };
}

/** A Markdown response, served as text and never as a download. */
export function markdownResponse(body: string): Response {
  return new Response(body, {
    headers: { 'Content-Type': 'text/markdown; charset=utf-8' },
  });
}

function frontmatter(fields: { title: string; description: string; url: string }): string {
  const line = (key: string, value: string) => `${key}: ${JSON.stringify(value)}`;
  return ['---', line('title', fields.title), line('description', fields.description), line('url', fields.url), '---', ''].join('\n');
}

/** Turns the short texts of lib/ (words, <code> and <kbd>) into Markdown. */
function inline(node: ReactNode): string {
  if (node === null || node === undefined || typeof node === 'boolean') return '';
  if (typeof node === 'string' || typeof node === 'number') return String(node);
  if (Array.isArray(node)) return node.map(inline).join('');
  if (isValidElement<{ children?: ReactNode }>(node)) {
    const text = inline(node.props.children);
    return node.type === 'code' || node.type === 'kbd' ? `\`${text}\`` : text;
  }
  return '';
}

/**
 * The links of a doc point at other .md files of the repository: on the site
 * they become the Markdown copies of those pages, and the rest GitHub.
 */
function siteLinks(sourcePath: string, body: string): string {
  // Code blocks are left as written: a fence of three or more backticks, closed
  // by one as long. The split also returns the backticks of each fence, which
  // are dropped, so text and code blocks alternate.
  return body
    .split(/(^(`{3,})[^\n]*\n[\s\S]*?^\2[ \t]*$)/m)
    .filter((_, i) => i % 3 !== 2)
    .map((part, i) =>
      i % 2 === 1
        ? part
        : part.replace(/\]\(([^)\s]+)\)/g, (whole, href: string) => {
            if (href.startsWith('#')) return whole;
            const resolved = resolveDocHref(sourcePath, href);
            if (resolved.external) return `](${resolved.href})`;
            const [pagePath, hash = ''] = resolved.href.split('#');
            return `](${SITE_URL}${markdownPath(pagePath)}${hash ? `#${hash}` : ''})`;
          }),
    )
    .join('');
}

function docMarkdown(
  sourcePath: string,
  slug: string | undefined,
  pagePath: string,
  fallback: { title: string; description?: string },
): string {
  const doc = normalizeDocSource(readSourceMarkdown(sourcePath), slug);
  const title = doc.title ?? fallback.title;
  const description = doc.tagline || fallback.description || '';
  return [
    frontmatter({ title, description, url: `${SITE_URL}${pagePath}` }),
    `# ${title}`,
    '',
    ...(doc.tagline ? [`> ${doc.tagline}`, ''] : []),
    siteLinks(sourcePath, doc.body).trim(),
    '',
  ].join('\n');
}

/** The Markdown of one page of the docs, by its slug. */
export function docPageMarkdown(slug: string): string | null {
  const entry = DOCS_ENTRIES.find((e) => e.slug === slug);
  if (!entry) return null;
  return docMarkdown(entry.sourcePath, entry.slug, `/docs/${entry.slug}`, { title: entry.title });
}

/** The Markdown of the docs hub, from docs/index.md. */
export function docsIndexMarkdown(): string {
  return docMarkdown('docs/index.md', undefined, '/docs', { title: 'ouija documentation', description: DOCS_DESCRIPTION });
}

const INSTALL = [
  '## Install',
  '',
  'Linux and macOS:',
  '',
  '```sh',
  `curl -fsSL ${INSTALL_SH_URL} | sh`,
  '```',
  '',
  'Windows (PowerShell):',
  '',
  '```powershell',
  `irm ${INSTALL_PS1_URL} | iex`,
  '```',
  '',
  `Everything else about installing: ${SITE_URL}/docs/install.md`,
  '',
].join('\n');

/** The Markdown of the features page: every chapter and every feature. */
export function featuresMarkdown(): string {
  const chapters = FEATURE_GROUPS.map((group) => {
    const items = FEATURES.filter((f) => f.group === group.id).map((f) => `- **${f.title}.** ${inline(f.text)}`);
    return [`## ${group.title}`, '', group.description, '', ...items, ''].join('\n');
  });
  return [
    frontmatter({
      title: 'Features — ouija',
      description: FEATURES_INTRO,
      url: `${SITE_URL}/features`,
    }),
    `# ${FEATURES_TITLE.replace(/\.$/, '')}`,
    '',
    FEATURES_INTRO,
    '',
    ...chapters,
    INSTALL,
  ].join('\n');
}

/**
 * A FAQ answer as Markdown: the commands written in quotes ("ouija status")
 * are code, as the FAQ of the page shows them (FaqSection's renderAnswer).
 */
function faqAnswer(text: string): string {
  return text.replace(/"(ouija [^"]+)"/g, '`$1`');
}

/** The Markdown of the home page: what ouija is, its main features, install and the FAQ. */
export function homeMarkdown(): string {
  const intro = FAQ_ITEMS.find((item) => item.id === 'what-is-ouija')?.aText ?? '';
  return [
    frontmatter({ title: 'ouija: the agent summoning board', description: intro, url: `${SITE_URL}/` }),
    '# ouija',
    '',
    intro,
    '',
    '## Features',
    '',
    ...HOME_FEATURES.map((f) => `- **${f.title}.** ${inline(f.text)}`),
    '',
    `Every feature: ${SITE_URL}/features.md`,
    '',
    INSTALL,
    '## FAQ',
    '',
    ...FAQ_ITEMS.flatMap((item) => [`### ${item.q}`, '', faqAnswer(item.aText), '']),
    '## More',
    '',
    `- Documentation: ${SITE_URL}/docs.md`,
    `- Source code: ${REPO_URL}`,
    `- Summary for assistants: ${SITE_URL}/llms.txt`,
    '',
  ].join('\n');
}
