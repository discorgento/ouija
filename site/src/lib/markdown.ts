// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The Markdown copy of each page, for the agents that read the site: the same
// address with .md at the end (/docs/install.md, /features.md, /index.md). It
// is made from what the page itself is made of, the docs or the lists of
// lib/, so the two can never say different things.

import { isValidElement, type ReactNode } from 'react';
import { normalizeDocSource, readSourceMarkdown, readTranslation } from './docs-engine';
import { DOCS_ENTRIES, resolveDocHref } from './docs-manifest';
import { DOCS_DESCRIPTION, FAQ_ITEMS, INSTALL_PS1_URL, INSTALL_SH_URL, REPO_URL, SITE_URL } from './constants';
import { DEFAULT_LOCALE, LOCALE_META, SUPPORTED_LOCALES, type Locale } from './i18n/config';
import { MESSAGES } from './i18n/messages';
import type { Messages } from './i18n/types';
import { localizePath } from './i18n/routing';
import { FEATURE_GROUPS, FEATURES, FEATURES_INTRO, FEATURES_TITLE, HOME_FEATURES } from './features';

/** Where the Markdown copy of a page is served, from the page's own path. */
export function markdownPath(pagePath: string): string {
  return pagePath === '/' ? '/index.md' : `${pagePath.replace(/\/$/, '')}.md`;
}

/**
 * The alternates of a page: its canonical address in its language, the same
 * page in the other languages, and its Markdown copy, which is in English.
 */
export function pageAlternates(pagePath: string, locale: Locale = DEFAULT_LOCALE) {
  const url = (l: Locale) => `${SITE_URL}${localizePath(pagePath, l)}`;
  return {
    canonical: url(locale),
    languages: {
      ...Object.fromEntries(SUPPORTED_LOCALES.map((l) => [LOCALE_META[l].bcp47, url(l)])),
      'x-default': url(DEFAULT_LOCALE),
    },
    types: { 'text/markdown': markdownUrl(pagePath, locale) },
  };
}

/** The address of the Markdown copy of a page in a language: /pt-br/docs/install.md. */
export function markdownUrl(pagePath: string, locale: Locale = DEFAULT_LOCALE): string {
  return `${SITE_URL}${markdownPath(localizePath(pagePath, locale))}`;
}

const pageUrl = (pagePath: string, locale: Locale) => `${SITE_URL}${localizePath(pagePath, locale)}`;

/** The inline marks of the catalogs (RichText) as Markdown: [[key]] is a key. */
function richToMarkdown(text: string): string {
  return text.replace(/\[\[([^\]]+)\]\]/g, '`$1`');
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
function siteLinks(sourcePath: string, body: string, locale: Locale): string {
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
            return `](${markdownUrl(pagePath, locale)}${hash ? `#${hash}` : ''})`;
          }),
    )
    .join('');
}

function docMarkdown(
  raw: string,
  sourcePath: string,
  slug: string | undefined,
  pagePath: string,
  locale: Locale,
  fallback: { title: string; description?: string },
): string {
  const doc = normalizeDocSource(raw, slug);
  const title = doc.title ?? fallback.title;
  const description = doc.tagline || fallback.description || '';
  return [
    frontmatter({ title, description, url: pageUrl(pagePath, locale) }),
    `# ${title}`,
    '',
    ...(doc.tagline ? [`> ${doc.tagline}`, ''] : []),
    // A translation's links are written as in its English source, so they
    // resolve from where that source is.
    siteLinks(sourcePath, doc.body, locale).trim(),
    '',
  ].join('\n');
}

/**
 * The Markdown of one page of the docs, by its slug, in a language: its
 * translation when it has one, as the page shows it; otherwise the English
 * text, under the title the page gives it in that language.
 */
export function docPageMarkdown(slug: string, locale: Locale = DEFAULT_LOCALE): string | null {
  const entry = DOCS_ENTRIES.find((e) => e.slug === slug);
  if (!entry) return null;
  const pagePath = `/docs/${entry.slug}`;
  const translation = locale === DEFAULT_LOCALE ? null : readTranslation(slug, locale);
  if (translation) {
    return docMarkdown(translation, entry.sourcePath, entry.slug, pagePath, locale, { title: entry.title });
  }
  const own = locale === DEFAULT_LOCALE ? undefined : MESSAGES[locale].docs.entries[slug as keyof Messages['docs']['entries']];
  const english = normalizeDocSource(readSourceMarkdown(entry.sourcePath), entry.slug);
  const raw = readSourceMarkdown(entry.sourcePath);
  if (!own) return docMarkdown(raw, entry.sourcePath, entry.slug, pagePath, locale, { title: entry.title });
  return [
    frontmatter({ title: own.title, description: own.summary, url: pageUrl(pagePath, locale) }),
    `# ${own.title}`,
    '',
    `> ${own.summary}`,
    '',
    siteLinks(entry.sourcePath, english.body, locale).trim(),
    '',
  ].join('\n');
}

/** The Markdown of the docs hub, from docs/index.md. */
export function docsIndexMarkdown(locale: Locale = DEFAULT_LOCALE): string {
  const raw = readSourceMarkdown('docs/index.md');
  if (locale === DEFAULT_LOCALE) {
    return docMarkdown(raw, 'docs/index.md', undefined, '/docs', locale, {
      title: 'ouija documentation',
      description: DOCS_DESCRIPTION,
    });
  }
  const m = MESSAGES[locale];
  return [
    frontmatter({ title: m.docs.hub.title, description: m.pageDescription.docs, url: pageUrl('/docs', locale) }),
    `# ${m.docs.hub.title}`,
    '',
    `> ${m.pageDescription.docs}`,
    '',
    siteLinks('docs/index.md', normalizeDocSource(raw).body, locale).trim(),
    '',
  ].join('\n');
}

function install(locale: Locale): string {
  const m = MESSAGES[locale].markdownCopy;
  return [
    `## ${m.install}`,
    '',
    `${m.linuxMac}:`,
    '',
    '```sh',
    `curl -fsSL ${INSTALL_SH_URL} | sh`,
    '```',
    '',
    `${m.windows}:`,
    '',
    '```powershell',
    `irm ${INSTALL_PS1_URL} | iex`,
    '```',
    '',
    `${m.installMore}: ${markdownUrl('/docs/install', locale)}`,
    '',
  ].join('\n');
}

/** A feature as a line of Markdown, in the words the page uses in that language. */
function featureLine(f: (typeof FEATURES)[number], locale: Locale): string {
  const copy =
    locale === DEFAULT_LOCALE
      ? undefined
      : MESSAGES[locale].featuresPage.items[f.id as keyof Messages['featuresPage']['items']];
  return copy ? `- **${copy.title}.** ${richToMarkdown(copy.text)}` : `- **${f.title}.** ${inline(f.text)}`;
}

/** The Markdown of the features page: every chapter and every feature. */
export function featuresMarkdown(locale: Locale = DEFAULT_LOCALE): string {
  const m = MESSAGES[locale];
  const english = locale === DEFAULT_LOCALE;
  const chapters = FEATURE_GROUPS.map((group) => {
    const copy = english ? undefined : m.featuresPage.groups[group.id];
    const items = FEATURES.filter((f) => f.group === group.id).map((f) => featureLine(f, locale));
    return [`## ${copy?.title ?? group.title}`, '', copy?.description ?? group.description, '', ...items, ''].join('\n');
  });
  const title = english ? FEATURES_TITLE : m.featuresPage.title;
  const intro = english ? FEATURES_INTRO : m.featuresPage.intro;
  return [
    frontmatter({
      title: m.pageTitle.features,
      description: intro,
      url: pageUrl('/features', locale),
    }),
    `# ${title.replace(/\.$/, '')}`,
    '',
    intro,
    '',
    ...chapters,
    install(locale),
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
export function homeMarkdown(locale: Locale = DEFAULT_LOCALE): string {
  const m = MESSAGES[locale];
  const english = locale === DEFAULT_LOCALE;
  const faq = FAQ_ITEMS.map((item) => {
    const own = english ? undefined : m.faq.items[item.id as keyof Messages['faq']['items']];
    return { id: item.id, q: own?.q ?? item.q, a: own?.aText ?? item.aText };
  });
  const intro = faq.find((item) => item.id === 'what-is-ouija')?.a ?? '';
  const c = m.markdownCopy;
  return [
    frontmatter({ title: m.pageTitle.home, description: intro, url: english ? `${SITE_URL}/` : pageUrl('/', locale) }),
    '# ouija',
    '',
    intro,
    '',
    `## ${c.features}`,
    '',
    ...HOME_FEATURES.map((f) => featureLine(f, locale)),
    '',
    `${c.everyFeature}: ${markdownUrl('/features', locale)}`,
    '',
    install(locale),
    `## ${c.faq}`,
    '',
    ...faq.flatMap((item) => [`### ${item.q}`, '', faqAnswer(item.a), '']),
    `## ${c.more}`,
    '',
    `- ${c.documentation}: ${markdownUrl('/docs', locale)}`,
    `- ${c.sourceCode}: ${REPO_URL}`,
    `- ${c.forAssistants}: ${SITE_URL}/llms.txt`,
    '',
  ].join('\n');
}
