// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { isSupportedLocale, LOCALE_STORAGE_KEY, type Locale } from './config';
import { localizePath, splitLocalePath } from './routing';

/** The language the visitor chose in the menu, if they ever chose one. */
export function readStoredLocale(): Locale | null {
  if (typeof window === 'undefined') return null;
  try {
    const raw = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    return isSupportedLocale(raw) ? raw : null;
  } catch {
    return null;
  }
}

/**
 * Keeps the visitor's choice and opens the page they are on in that language.
 * Each language has its own address and its own HTML, so this is a full load.
 */
export function setAppLocale(next: Locale) {
  if (!isSupportedLocale(next)) return;
  try {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, next);
  } catch {
    // ignore storage errors
  }
  const { locale, path } = splitLocalePath(window.location.pathname);
  if (locale === next) return;
  const target = localizePath(path, next) + window.location.search + window.location.hash;
  window.location.assign(target);
}
