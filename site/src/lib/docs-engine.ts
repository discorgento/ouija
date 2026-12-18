// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import fs from 'node:fs';
import path from 'node:path';
import GithubSlugger from 'github-slugger';
import type { Element, Root, RootContent, Text } from 'hast';
import { toString as hastToString } from 'hast-util-to-string';
import rehypeRaw from 'rehype-raw';
import rehypeStringify from 'rehype-stringify';
import remarkGfm from 'remark-gfm';
import remarkParse from 'remark-parse';
import remarkRehype from 'remark-rehype';
import { createHighlighter, type Highlighter } from 'shiki';
import { unified } from 'unified';
import { visit } from 'unist-util-visit';
import {
  DOCS_ENTRIES,
  getDocBySlug,
  resolveDocHref,
  type DocAudience,
  type DocEntry,
  type DocQuadrant,
} from './docs-manifest';
import { DEFAULT_LOCALE, type Locale } from './i18n/config';
import { LOCALE_SEGMENT } from './i18n/routing';

export interface TocHeading {
  id: string;
  text: string;
  level: 2 | 3;
}

export interface CompiledDoc {
  entry: DocEntry;
  title: string;
  tagline: string;
  audience: DocAudience;
  quadrant: DocQuadrant;
  readingMinutes: number;
  headings: TocHeading[];
  html: string;
  /** Whether the body is in the language asked for, or the English one. */
  translated: boolean;
}

export interface CliShortcutRow {
  where: string;
  key: string;
  mouse: string;
  action: string;
}

export interface DocsSearchItem {
  id: string;
  href: string;
  title: string;
  section?: string;
  group: string;
  snippet: string;
  keywords: string;
}

const SUPPORTED_LANGS = new Set([
  'sh',
  'bash',
  'go',
  'json',
  'toml',
  'powershell',
  'html',
  'markdown',
  'text',
  'diff',
]);

let highlighterPromise: Promise<Highlighter> | null = null;

function getHighlighter(): Promise<Highlighter> {
  if (!highlighterPromise) {
    highlighterPromise = createHighlighter({
      themes: ['github-dark-default', 'github-light-default'],
      langs: ['sh', 'bash', 'go', 'json', 'toml', 'powershell', 'html', 'markdown', 'diff'],
    });
  }
  return highlighterPromise;
}

function repoRoot(): string {
  return path.resolve(process.cwd(), '..');
}

export function readSourceMarkdown(sourcePath: string): string {
  return fs.readFileSync(path.resolve(repoRoot(), sourcePath), 'utf8');
}

/**
 * Where the translation of a page of the docs lives: site/content/docs/<prefix
 * of the language>/<slug>.md. A page with no file there is shown in English.
 * See "Translating a page of the docs" in site/I18N.md.
 */
export function translationPath(slug: string, locale: Locale): string | null {
  const segment = LOCALE_SEGMENT[locale];
  return segment ? `site/content/docs/${segment}/${slug}.md` : null;
}

// The first line of a translation names what it was translated from:
// <!-- translated from docs/how-to/install.md sha256:0123456789ab -->
const TRANSLATION_HEADER = /^<!--\s*translated from (\S+) sha256:([0-9a-f]{12})\s*-->\s*\n/;

export function readTranslation(slug: string, locale: Locale): string | null {
  const rel = translationPath(slug, locale);
  if (!rel) return null;
  const file = path.resolve(repoRoot(), rel);
  if (!fs.existsSync(file)) return null;
  const raw = fs.readFileSync(file, 'utf8').replace(/\r\n/g, '\n');
  const header = TRANSLATION_HEADER.exec(raw);
  if (!header) throw new Error(`${rel}: the first line must be <!-- translated from <source> sha256:<12 hex> -->`);
  return raw.slice(header[0].length);
}

// A heading of a translation keeps the anchor of the English one, written at
// its end: "## Instalar o binário {#install-the-binary}". So a link to a
// section works in every language.
const EXPLICIT_ID = /\s*\{#([a-z0-9-]+)\}\s*$/;

/** Takes the {#id} off the end of a heading, if it has one, and gives it. */
function takeExplicitId(node: Element): string | null {
  const last = node.children[node.children.length - 1];
  if (!last || last.type !== 'text') return null;
  const m = EXPLICIT_ID.exec(last.value);
  if (!m) return null;
  last.value = last.value.slice(0, m.index);
  return m[1];
}

export function normalizeDocSource(raw: string, slug?: string): {
  title: string | null;
  tagline: string;
  audience: DocAudience | null;
  body: string;
} {
  let text = raw.replace(/\r\n/g, '\n');

  // Fix 3-backtick nested fence inside docs/_style-guide.md Skeleton section in memory
  if (slug === 'writing-docs') {
    text = text.replace(
      /## Skeleton\n+```markdown\n([\s\S]*?\n```)\n+(---\n+🔮[^\n]*)\n```/,
      '## Skeleton\n\n````markdown\n$1\n\n$2\n````',
    );
  }

  // Strip leading "🔮 ouija docs · [Index](...)" + separator
  text = text.replace(/^🔮[^\n]*\n\s*---\s*\n+/u, '');

  // Strip trailing separator + "🔮 ouija docs — ..."
  text = text.replace(/\n+---\s*\n+🔮[^\n]*\s*$/u, '\n');

  let title: string | null = null;
  const h1Match = text.match(/^#\s+([^\n]+)\n+/);
  if (h1Match) {
    title = h1Match[1].trim();
    text = text.slice(h1Match[0].length);
  }

  let tagline = '';
  let audience: DocAudience | null = null;
  const quoteMatch = text.match(/^((?:>[^\n]*\n)+)\s*/);
  if (quoteMatch) {
    const rawQuote = quoteMatch[1]
      .split('\n')
      .map((l) => l.replace(/^>\s?/, '').trim())
      .filter(Boolean)
      .join(' ');
    const audMatch = rawQuote.match(/\bAudience:\s*(user|developer|reference|explanation)\b\.?\s*$/i);
    if (audMatch) {
      audience = audMatch[1].toLowerCase() as DocAudience;
      tagline = rawQuote.slice(0, audMatch.index).trim();
      text = text.slice(quoteMatch[0].length);
    }
  }

  return { title, tagline, audience, body: text };
}

const KEYCAP_EXACT = new Set([
  'Enter',
  'Esc',
  'Tab',
  'Shift',
  'Ctrl',
  'Alt',
  'Delete',
  'Backspace',
  'Space',
  'PgUp',
  'PgDn',
  'Home',
  'End',
  '↑',
  '↓',
  '←',
  '→',
  'Shift+Tab',
  'Shift+Enter',
  'Alt+Enter',
]);

function isShortcutCode(text: string): boolean {
  const s = text.trim();
  if (!s || s.length > 26 || s.includes(' ') && !/^(Ctrl|Alt|Shift)\+/.test(s)) return false;
  if (KEYCAP_EXACT.has(s)) return true;
  if (/^(Ctrl|Alt|Shift)(\+(Ctrl|Alt|Shift))*\+([A-Za-z0-9\[\]<>\/=+?-]|[↑↓←→])$/.test(s)) {
    return true;
  }
  return false;
}

function makeText(value: string): Text {
  return { type: 'text', value };
}

function makeElement(
  tagName: string,
  properties: Element['properties'],
  children: Element['children'] = [],
): Element {
  return { type: 'element', tagName, properties, children };
}

function makeSvgUse(symbolId: string, className = 'ic'): Element {
  return makeElement(
    'svg',
    { className: [className], ariaHidden: 'true' },
    [makeElement('use', { href: `#${symbolId}` })],
  );
}

function rewriteAssetSrc(src: string): string {
  const cleaned = src.trim();
  const match = cleaned.match(/^(?:\.\.\/)+assets\/(.+)$/);
  if (match) return `/assets/${match[1]}`;
  return cleaned;
}

function wrapFigureButton(img: Element, inline = false): Element {
  const src = rewriteAssetSrc(String(img.properties?.src || ''));
  const alt = String(img.properties?.alt || '').trim();
  img.properties = {
    ...img.properties,
    src,
    loading: 'lazy',
    decoding: 'async',
  };
  delete img.properties.width;
  return makeElement(
    'button',
    {
      type: 'button',
      className: inline ? ['docs-figure-btn', 'docs-figure-btn--inline'] : ['docs-figure-btn'],
      dataZoomSrc: src,
      dataZoomAlt: alt,
      ariaLabel: alt ? `Inspect image: ${alt}` : 'Inspect image',
    },
    [img],
  );
}

function isWhitespaceText(node: RootContent): boolean {
  return node.type === 'text' && !node.value.trim();
}

function hasClass(el: Element, name: string): boolean {
  const cls = el.properties?.className;
  return Array.isArray(cls) && cls.includes(name);
}

function rehypeDocsTransform(options: {
  sourcePath: string;
  highlighter: Highlighter;
  headings: TocHeading[];
  /** Every h2, h3 and h4 id, in order, to compare a translation with its source. */
  anchors?: string[];
}) {
  const { sourcePath, highlighter, headings, anchors } = options;
  const slugger = new GithubSlugger();

  return (tree: Root) => {
    // 1. Headings: GitHub-compatible IDs + TOC collection + anchor links
    visit(tree, 'element', (node: Element) => {
      if (node.tagName === 'h4') {
        // Too deep for the list of the page, but a link can go to it.
        const explicit = takeExplicitId(node);
        const id = explicit ?? slugger.slug(hastToString(node).trim());
        node.properties = { ...node.properties, id };
        anchors?.push(id);
        return;
      }
      if (node.tagName === 'h2' || node.tagName === 'h3') {
        const explicit = takeExplicitId(node);
        const text = hastToString(node).trim();
        const id = explicit ?? slugger.slug(text);
        anchors?.push(id);
        node.properties = { ...node.properties, id };
        headings.push({
          id,
          text,
          level: node.tagName === 'h2' ? 2 : 3,
        });
        node.children.push(
          makeElement(
            'a',
            {
              className: ['docs-heading-anchor'],
              href: `#${id}`,
              ariaLabel: `Link to ${text}`,
            },
            [makeSvgUse('i-hash', 'ic docs-hash-ic')],
          ),
        );
      }
    });

    // 2. Links: rewrite internal .md links to /docs/<slug> and phase-2 links to GitHub
    visit(tree, 'element', (node: Element) => {
      if (node.tagName !== 'a') return;
      const rawHref = String(node.properties?.href || '');
      if (!rawHref) return;
      if (hasClass(node, 'docs-heading-anchor')) return;

      const resolved = resolveDocHref(sourcePath, rawHref);
      node.properties = {
        ...node.properties,
        href: resolved.href,
      };
      if (resolved.external) {
        node.properties.target = '_blank';
        node.properties.rel = ['noopener', 'noreferrer'];
        node.properties.className = [
          ...(Array.isArray(node.properties.className) ? node.properties.className : []),
          'docs-ext-link',
        ];
        node.children.push(makeSvgUse('i-external', 'ic docs-ext-ic'));
      }
    });

    // 3. Inline <kbd> conversion (outside pre)
    visit(tree, 'element', (node: Element, index, parent) => {
      if (!parent || index === undefined) return;
      if (node.tagName !== 'code') return;
      if (parent.type === 'element' && parent.tagName === 'pre') return;
      const text = hastToString(node);
      if (!isShortcutCode(text)) return;
      node.tagName = 'kbd';
      node.properties = { className: ['docs-kbd'] };
    });

    // 4. Code blocks: highlight with Shiki dual themes + copy header
    visit(tree, 'element', (node: Element, index, parent) => {
      if (!parent || index === undefined) return;
      if (node.tagName !== 'pre') return;
      const firstChild = node.children.find(
        (c): c is Element => c.type === 'element' && c.tagName === 'code',
      );
      if (!firstChild) return;

      const classes = Array.isArray(firstChild.properties?.className)
        ? firstChild.properties.className.map(String)
        : [];
      const langClass = classes.find((c) => c.startsWith('language-'));
      const rawLang = langClass ? langClass.replace('language-', '').toLowerCase() : '';
      const rawCode = hastToString(firstChild).replace(/\n$/, '');

      const isDiagram = !rawLang || rawLang === 'text' || rawLang === 'console';
      let preNode: Element = node;

      if (rawLang && SUPPORTED_LANGS.has(rawLang) && rawLang !== 'text') {
        try {
          const shikiHast = highlighter.codeToHast(rawCode, {
            lang: rawLang,
            themes: {
              dark: 'github-dark-default',
              light: 'github-light-default',
            },
            defaultColor: false,
          });
          const pre = shikiHast.children.find(
            (c): c is Element => c.type === 'element' && c.tagName === 'pre',
          );
          if (pre) {
            pre.properties = {
              ...pre.properties,
              tabIndex: 0,
            };
            preNode = pre;
          }
        } catch {
          // Keep plain <pre><code> if highlighter lacks grammar
        }
      } else {
        preNode.properties = {
          ...preNode.properties,
          tabIndex: 0,
          className: ['docs-pre-plain'],
        };
      }

      const copyBtn = makeElement(
        'button',
        {
          type: 'button',
          className: ['docs-copy-btn'],
          ariaLabel: 'Copy code snippet',
        },
        [makeSvgUse('i-copy', 'ic docs-copy-ic'), makeElement('span', {}, [makeText('Copy')])],
      );

      const bar = makeElement(
        'div',
        { className: ['docs-code-bar'] },
        [
          makeElement(
            'span',
            { className: ['docs-code-lang'] },
            [makeText(isDiagram ? 'diagram' : rawLang)],
          ),
          copyBtn,
        ],
      );

      const wrapper = makeElement(
        'div',
        {
          className: isDiagram ? ['docs-code', 'docs-code--diagram'] : ['docs-code'],
          dataLang: rawLang || 'diagram',
        },
        [bar, preNode],
      );

      parent.children[index] = wrapper;
    });

    // 5. Blockquotes -> semantic callouts
    visit(tree, 'element', (node: Element, index, parent) => {
      if (!parent || index === undefined) return;
      if (node.tagName !== 'blockquote') return;
      const text = hastToString(node).trim();
      const isWarn =
        /reads the screen|can be wrong|no sandbox|not confined|never|refuses|warning|caution|untried/i.test(
          text,
        );
      const tone = isWarn ? 'warn' : 'info';
      const iconId = isWarn ? 'i-alert' : 'i-info';
      const label = isWarn ? 'Note & caveat' : 'Good to know';

      const aside = makeElement(
        'aside',
        {
          className: ['docs-callout'],
          dataTone: tone,
        },
        [
          makeElement('div', { className: ['docs-callout-head'] }, [
            makeSvgUse(iconId, 'ic docs-callout-ic'),
            makeElement('span', {}, [makeText(label)]),
          ]),
          makeElement('div', { className: ['docs-callout-body'] }, node.children),
        ],
      );
      parent.children[index] = aside;
    });

    // 6. Tables -> accessible scroll container
    visit(tree, 'element', (node: Element, index, parent) => {
      if (!parent || index === undefined) return;
      if (node.tagName !== 'table') return;
      if (parent.type === 'element' && hasClass(parent, 'docs-table-wrap')) return;
      const wrap = makeElement(
        'div',
        {
          className: ['docs-table-wrap'],
          tabIndex: 0,
          role: 'region',
          ariaLabel: 'Scrollable reference table',
        },
        [node],
      );
      parent.children[index] = wrap;
    });

    // 7. Images & GIFs -> semantic <figure> or inline zoomable button inside tables
    visit(tree, 'element', (node: Element, index, parent) => {
      if (!parent || index === undefined) return;
      if (node.tagName !== 'p') return;
      const meaningful = node.children.filter((c) => !isWhitespaceText(c));
      if (meaningful.length !== 1) return;
      const only = meaningful[0];
      if (only.type !== 'element' || only.tagName !== 'img') return;

      const alt = String(only.properties?.alt || '').trim();
      const fig = makeElement(
        'figure',
        { className: ['docs-figure'] },
        [
          wrapFigureButton(only, false),
          ...(alt ? [makeElement('figcaption', {}, [makeText(alt)])] : []),
        ],
      );
      parent.children[index] = fig;
    });

    // Catch remaining <img> (e.g. inside table cells in install.md)
    visit(tree, 'element', (node: Element, index, parent) => {
      if (!parent || index === undefined) return;
      if (node.tagName !== 'img') return;
      if (parent.type === 'element' && hasClass(parent, 'docs-figure-btn')) return;
      parent.children[index] = wrapFigureButton(node, true);
    });
  };
}

function estimateReadingMinutes(markdown: string): number {
  const words = markdown
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/[`*_#>\[\]()|]/g, ' ')
    .trim()
    .split(/\s+/)
    .filter(Boolean).length;
  return Math.max(2, Math.round(words / 210));
}

const compiledCache = new Map<string, Promise<CompiledDoc>>();

async function compileBody(sourcePath: string, body: string) {
  const highlighter = await getHighlighter();
  const headings: TocHeading[] = [];
  const anchors: string[] = [];
  const file = await unified()
    .use(remarkParse)
    .use(remarkGfm)
    .use(remarkRehype, { allowDangerousHtml: true })
    .use(rehypeRaw)
    // The links of a translation are written as in its English source, so they
    // resolve from where that source is.
    .use(rehypeDocsTransform, { sourcePath, highlighter, headings, anchors })
    .use(rehypeStringify)
    .process(body);
  return { headings, anchors, html: String(file) };
}

/**
 * A page of the docs in a language: its translation when there is one,
 * otherwise the English page. A translation must have the sections of its
 * source, with the same anchors and in the same order, or the build stops.
 */
export async function compileDocBySlug(
  slug: string,
  locale: Locale = DEFAULT_LOCALE,
): Promise<CompiledDoc | null> {
  const entry = getDocBySlug(slug);
  if (!entry) return null;

  const key = `${locale}:${slug}`;
  const existing = compiledCache.get(key);
  if (existing) return existing;

  const task = (async (): Promise<CompiledDoc> => {
    const translation = locale === DEFAULT_LOCALE ? null : readTranslation(slug, locale);
    if (!translation && locale !== DEFAULT_LOCALE) {
      const english = await compileDocBySlug(slug);
      return { ...english!, translated: false };
    }

    const raw = translation ?? readSourceMarkdown(entry.sourcePath);
    const { title, tagline, audience, body } = normalizeDocSource(raw, slug);
    const { headings, anchors, html } = await compileBody(entry.sourcePath, body);

    if (translation) {
      const english = await compileBody(entry.sourcePath, normalizeDocSource(readSourceMarkdown(entry.sourcePath), slug).body);
      const want = english.anchors.join('\n');
      if (anchors.join('\n') !== want) {
        const missing = english.anchors.filter((id) => !anchors.includes(id));
        const extra = anchors.filter((id) => !english.anchors.includes(id));
        throw new Error(
          `${translationPath(slug, locale)}: its sections must be those of ${entry.sourcePath}, in order, ` +
            `each heading ending in {#<the English anchor>}` +
            (missing.length ? `; missing: ${missing.join(', ')}` : '') +
            (extra.length ? `; not in the source: ${extra.join(', ')}` : '') +
            (!missing.length && !extra.length ? '; the order differs' : ''),
        );
      }
    }

    return {
      entry,
      title: slug === 'writing-docs' ? entry.title : title || entry.title,
      tagline: tagline || entry.summary,
      audience: audience || entry.audience,
      quadrant: entry.quadrant,
      readingMinutes: estimateReadingMinutes(body),
      headings,
      html,
      translated: translation !== null,
    };
  })();

  compiledCache.set(key, task);
  return task;
}

export function extractCliShortcuts(): CliShortcutRow[] {
  const raw = readSourceMarkdown('docs/reference/cli.md');
  const lines = raw.split(/\r?\n/);
  const rows: CliShortcutRow[] = [];
  let inTable = false;

  for (const line of lines) {
    if (line.trim() === '| Where | Key | Mouse | Action |') {
      inTable = true;
      continue;
    }
    if (!inTable) continue;
    if (!line.trim().startsWith('|')) break;
    if (/^\|\s*---/.test(line.trim())) continue;

    const cols = line
      .split('|')
      .slice(1, -1)
      .map((c) => c.trim());
    if (cols.length < 4) continue;
    const clean = (s: string) =>
      s
        .replace(/\[([^\]]+)\]\([^)]+\)/g, '$1')
        .replace(/`/g, '')
        .replace(/\*\*([^*]+)\*\*/g, '$1')
        .trim();

    rows.push({
      where: clean(cols[0]),
      key: clean(cols[1]),
      mouse: clean(cols[2]),
      action: clean(cols[3]),
    });
  }

  return rows;
}

function stripMarkdownForSearch(md: string): string {
  return md
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/<[^>]+>/g, ' ')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/[`*_>#|]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();
}

export async function buildSearchIndex(locale: Locale = DEFAULT_LOCALE): Promise<DocsSearchItem[]> {
  const items: DocsSearchItem[] = [
    {
      id: 'overview',
      href: '/docs',
      title: 'Documentation overview',
      group: 'Start',
      snippet: 'Start in two minutes, workspace vs. optional harness, and guide directory.',
      keywords: 'overview index diataxis start tutorial reference',
    },
  ];

  for (const entry of DOCS_ENTRIES) {
    const raw = readTranslation(entry.slug, locale) ?? readSourceMarkdown(entry.sourcePath);
    const { body, tagline } = normalizeDocSource(raw, entry.slug);
    const href = `/docs/${entry.slug}`;
    items.push({
      id: entry.slug,
      href,
      title: entry.title,
      group: entry.group,
      snippet: tagline || entry.summary,
      keywords: `${entry.quadrant} ${entry.audience} ${entry.summary}`.toLowerCase(),
    });

    // The ids are those the page itself has, in the same order, so a result always
    // lands on its section.
    const ids = (await compileDocBySlug(entry.slug, locale))?.headings ?? [];
    let at = 0;
    // Parse sections outside code fences
    const lines = body.split('\n');
    let inFence = false;
    let currentHeading: { id: string; text: string } | null = null;
    let buffer: string[] = [];

    const flush = () => {
      if (!currentHeading) return;
      const snippet = stripMarkdownForSearch(buffer.join(' ')).slice(0, 150);
      items.push({
        id: `${entry.slug}#${currentHeading.id}`,
        href: `${href}#${currentHeading.id}`,
        title: entry.title,
        section: currentHeading.text,
        group: entry.group,
        snippet: snippet || entry.summary,
        keywords: `${entry.title} ${currentHeading.text} ${snippet}`.toLowerCase(),
      });
      buffer = [];
    };

    for (const line of lines) {
      if (/^```/.test(line.trim())) {
        inFence = !inFence;
        continue;
      }
      if (inFence) continue;
      const m = line.match(/^(##|###)\s+(.+)$/);
      if (m) {
        flush();
        const heading = ids[at++];
        if (!heading || heading.level !== m[1].length) {
          throw new Error(`${entry.sourcePath}: the search lost track of the sections at "${m[2]}"`);
        }
        currentHeading = { id: heading.id, text: heading.text };
      } else if (currentHeading && buffer.length < 10 && line.trim()) {
        buffer.push(line);
      }
    }
    flush();
    if (at !== ids.length) {
      throw new Error(`${entry.sourcePath}: the search found ${at} sections of ${ids.length}`);
    }
  }

  return items;
}
