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

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>;
});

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
