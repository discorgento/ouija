// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import {
  DEFAULT_LOCALE,
  isSupportedLocale,
  LOCALE_META,
  LOCALE_STORAGE_KEY,
  resolveNavigatorLocale,
  type Locale,
} from './config';

let currentLocale: Locale = DEFAULT_LOCALE;
let initialized = false;
const listeners = new Set<() => void>();
let windowListenersAttached = false;

function emit() {
  listeners.forEach((l) => l());
}

export function applyDocumentLocale(locale: Locale) {
  if (typeof document === 'undefined') return;
  const root = document.documentElement;
  root.lang = LOCALE_META[locale].bcp47;
  root.dataset.locale = locale;
}

export function readStoredLocale(): Locale | null {
  if (typeof window === 'undefined') return null;
  try {
    const raw = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    return isSupportedLocale(raw) ? raw : null;
  } catch {
    return null;
  }
}

export function detectClientLocale(): Locale {
  const stored = readStoredLocale();
  if (stored) return stored;
  if (typeof navigator === 'undefined') return DEFAULT_LOCALE;
  return resolveNavigatorLocale(navigator.languages, navigator.language);
}

function ensureInit() {
  if (initialized || typeof window === 'undefined') return;
  initialized = true;
  currentLocale = detectClientLocale();
  applyDocumentLocale(currentLocale);
}

function onStorage(e: StorageEvent) {
  if (e.key !== LOCALE_STORAGE_KEY) return;
  const next = isSupportedLocale(e.newValue) ? e.newValue : detectClientLocale();
  if (next === currentLocale) return;
  currentLocale = next;
  applyDocumentLocale(next);
  emit();
}

function onLanguageChange() {
  if (readStoredLocale() !== null) return;
  const next = resolveNavigatorLocale(navigator.languages, navigator.language);
  if (next === currentLocale) return;
  currentLocale = next;
  applyDocumentLocale(next);
  emit();
}

function attachWindowListeners() {
  if (windowListenersAttached || typeof window === 'undefined') return;
  windowListenersAttached = true;
  window.addEventListener('storage', onStorage);
  window.addEventListener('languagechange', onLanguageChange);
}

function detachWindowListenersIfIdle() {
  if (!windowListenersAttached || listeners.size > 0 || typeof window === 'undefined') return;
  windowListenersAttached = false;
  window.removeEventListener('storage', onStorage);
  window.removeEventListener('languagechange', onLanguageChange);
}

export function setAppLocale(next: Locale) {
  if (!isSupportedLocale(next)) return;
  ensureInit();
  try {
    window.localStorage.setItem(LOCALE_STORAGE_KEY, next);
  } catch {
    // ignore storage errors
  }
  if (next === currentLocale) {
    applyDocumentLocale(next);
    return;
  }
  currentLocale = next;
  applyDocumentLocale(next);
  emit();
}

export function subscribeLocale(cb: () => void): () => void {
  ensureInit();
  listeners.add(cb);
  attachWindowListeners();
  return () => {
    listeners.delete(cb);
    detachWindowListenersIfIdle();
  };
}

export function getLocaleSnapshot(): Locale {
  ensureInit();
  return currentLocale;
}

export function getLocaleServerSnapshot(): Locale {
  return DEFAULT_LOCALE;
}
