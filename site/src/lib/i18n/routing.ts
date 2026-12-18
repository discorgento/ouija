// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Each language has its own address: English at the root (/docs/install),
// the others under a prefix (/pt-br/docs/install, /es/docs/install). The HTML
// of each address is built in its language, so a page reads right before any
// script runs, a search engine indexes each language, and a shared link opens
// in the language it was shared in.

import { DEFAULT_LOCALE, SUPPORTED_LOCALES, type Locale } from './config';

/** The first segment of the address of each language; English has none. */
export const LOCALE_SEGMENT: Readonly<Record<Locale, string>> = {
  EN_US: '',
  PT_BR: 'pt-br',
  ES_ES: 'es',
};

/** The languages served under a prefix, for the [lang] routes. */
export const PREFIXED_LOCALES = SUPPORTED_LOCALES.filter((l) => LOCALE_SEGMENT[l] !== '');

export function localeFromSegment(segment: string | null | undefined): Locale | null {
  if (!segment) return null;
  return PREFIXED_LOCALES.find((l) => LOCALE_SEGMENT[l] === segment) ?? null;
}

const PREFIX = new RegExp(
  `^/(${PREFIXED_LOCALES.map((l) => LOCALE_SEGMENT[l]).join('|')})(?=/|$|[?#])`,
);

// The addresses that are pages of the site, and so exist in every language:
// the home, /features and the docs. A Markdown copy, llms.txt, an asset or a
// chunk has one address for all.
const PAGE = /^\/(?:$|[?#]|(?:features|docs)(?=$|[/?#]))/;

function isPage(path: string): boolean {
  if (!PAGE.test(path)) return false;
  const bare = path.split(/[?#]/, 1)[0];
  return !bare.endsWith('.md') && !bare.endsWith('.txt');
}

/** A page's language and its address in English, from its address in any language. */
export function splitLocalePath(pathname: string): { locale: Locale; path: string } {
  const m = PREFIX.exec(pathname);
  if (!m) return { locale: DEFAULT_LOCALE, path: pathname || '/' };
  const rest = pathname.slice(m[0].length);
  const locale = localeFromSegment(m[1]) ?? DEFAULT_LOCALE;
  return { locale, path: rest === '' || rest.startsWith('?') || rest.startsWith('#') ? `/${rest}` : rest };
}

/**
 * The address of a page in a language, from its address in English or in any
 * other language: /docs/install#x → /pt-br/docs/install#x, / → /pt-br. An
 * address that is not a page of the site is returned as it is.
 */
export function localizePath(href: string, locale: Locale): string {
  if (!href.startsWith('/') || href.startsWith('//')) return href;
  const { path } = splitLocalePath(href);
  if (!isPage(path)) return href;
  const segment = LOCALE_SEGMENT[locale];
  if (!segment) return path;
  return path === '/' || path.startsWith('/?') || path.startsWith('/#')
    ? `/${segment}${path.slice(1)}`
    : `/${segment}${path}`;
}
