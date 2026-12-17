// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import {
  createContext,
  memo,
  useContext,
  useEffect,
  useMemo,
  useSyncExternalStore,
  type ReactNode,
} from 'react';
import { usePathname } from 'next/navigation';
import { DEFAULT_LOCALE, LOCALE_META, type Locale, type LocaleMeta } from './config';
import { formatMessage, getNestedValue } from './format';
import { MESSAGES } from './messages';
import {
  getLocaleServerSnapshot,
  getLocaleSnapshot,
  setAppLocale,
  subscribeLocale,
} from './store';
import type { Messages, TranslateFn } from './types';

export interface I18nContextValue {
  readonly locale: Locale;
  readonly meta: LocaleMeta;
  readonly messages: Messages;
  readonly setLocale: (next: Locale) => void;
  readonly t: TranslateFn;
}

function createTranslator(messages: Messages, fallback: Messages): TranslateFn {
  return (key, vars) => {
    const raw = getNestedValue(messages, key) ?? getNestedValue(fallback, key) ?? key;
    return formatMessage(raw, vars);
  };
}

const DEFAULT_CONTEXT: I18nContextValue = {
  locale: DEFAULT_LOCALE,
  meta: LOCALE_META[DEFAULT_LOCALE],
  messages: MESSAGES[DEFAULT_LOCALE],
  setLocale: setAppLocale,
  t: createTranslator(MESSAGES[DEFAULT_LOCALE], MESSAGES[DEFAULT_LOCALE]),
};

const I18nContext = createContext<I18nContextValue>(DEFAULT_CONTEXT);

export const I18nProvider = memo(function I18nProvider({ children }: { children: ReactNode }) {
  const locale = useSyncExternalStore(subscribeLocale, getLocaleSnapshot, getLocaleServerSnapshot);

  const value = useMemo<I18nContextValue>(() => {
    const messages = MESSAGES[locale] ?? MESSAGES[DEFAULT_LOCALE];
    const fallback = MESSAGES[DEFAULT_LOCALE];
    return {
      locale,
      meta: LOCALE_META[locale] ?? LOCALE_META[DEFAULT_LOCALE],
      messages,
      setLocale: setAppLocale,
      t: createTranslator(messages, fallback),
    };
  }, [locale]);

  // The pre-hydration script hid the page for a visitor whose language is
  // not English; show it once the render in that language is committed.
  useEffect(() => {
    const root = document.documentElement;
    if (root.dataset.locale === locale) delete root.dataset.i18nPending;
  }, [locale]);

  const pathname = usePathname();
  useEffect(() => {
    const title = pageTitle(pathname, value.t, value.messages);
    if (!title) return;
    document.title = title;
    // Next writes its English <title> once its metadata resolves, which can
    // land after this render: put the visitor's language back each time.
    const keep = new MutationObserver(() => {
      if (document.title !== title) document.title = title;
    });
    keep.observe(document.head, { subtree: true, childList: true, characterData: true });
    return () => keep.disconnect();
  }, [pathname, value]);

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
});

/** The tab title of a page in the visitor's language, or null to keep Next's. */
function pageTitle(pathname: string | null, t: TranslateFn, messages: Messages): string | null {
  const path = (pathname ?? '/').replace(/\/+$/, '') || '/';
  if (path === '/') return t('pageTitle.home');
  if (path === '/features') return t('pageTitle.features');
  if (path === '/docs') return t('pageTitle.docs');
  const slug = path.startsWith('/docs/') ? path.slice('/docs/'.length) : null;
  const entry = slug ? messages.docs.entries[slug as keyof Messages['docs']['entries']] : undefined;
  return entry ? t('pageTitle.doc', { title: entry.title }) : null;
}

export function useI18n(): I18nContextValue {
  return useContext(I18nContext);
}

export function useMessages(): Messages {
  return useContext(I18nContext).messages;
}

export function useLocale(): readonly [Locale, (next: Locale) => void] {
  const { locale, setLocale } = useContext(I18nContext);
  return [locale, setLocale] as const;
}
