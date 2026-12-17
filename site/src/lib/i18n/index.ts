// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

export {
  DEFAULT_LOCALE,
  LOCALE_META,
  LOCALE_STORAGE_KEY,
  SUPPORTED_LOCALES,
  isSupportedLocale,
  matchLocaleTag,
  resolveNavigatorLocale,
  type Locale,
  type LocaleMeta,
} from './config';
export { I18nProvider, useI18n, useLocale, useMessages, type I18nContextValue } from './context';
export { formatMessage, getNestedValue } from './format';
export { RichText, type RichTextProps } from './rich-text';
export {
  applyDocumentLocale,
  detectClientLocale,
  getLocaleServerSnapshot,
  getLocaleSnapshot,
  readStoredLocale,
  setAppLocale,
  subscribeLocale,
} from './store';
export type { Messages, TranslateFn } from './types';
