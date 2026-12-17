// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

export const SUPPORTED_LOCALES = ['EN_US', 'PT_BR', 'ES_ES'] as const;

export type Locale = (typeof SUPPORTED_LOCALES)[number];

export const DEFAULT_LOCALE: Locale = 'EN_US';

export const LOCALE_STORAGE_KEY = 'ouija-locale';

export interface LocaleMeta {
  readonly code: Locale;
  readonly bcp47: string;
  readonly shortLabel: string;
  readonly nativeName: string;
}

export const LOCALE_META: Readonly<Record<Locale, LocaleMeta>> = {
  EN_US: {
    code: 'EN_US',
    bcp47: 'en-US',
    shortLabel: 'EN',
    nativeName: 'English (US)',
  },
  PT_BR: {
    code: 'PT_BR',
    bcp47: 'pt-BR',
    shortLabel: 'PT',
    nativeName: 'Português (BR)',
  },
  ES_ES: {
    code: 'ES_ES',
    bcp47: 'es-ES',
    shortLabel: 'ES',
    nativeName: 'Español (ES)',
  },
};

export function isSupportedLocale(value: unknown): value is Locale {
  return typeof value === 'string' && (SUPPORTED_LOCALES as readonly string[]).includes(value);
}

/** Matches a BCP-47 / locale tag (e.g. "pt-BR", "pt_PT", "es-MX", "en") to a supported locale. */
export function matchLocaleTag(tag: string): Locale | null {
  const norm = tag.trim().toLowerCase().replace(/_/g, '-');
  if (!norm) return null;
  if (norm === 'pt' || norm.startsWith('pt-')) return 'PT_BR';
  if (norm === 'es' || norm.startsWith('es-')) return 'ES_ES';
  if (norm === 'en' || norm.startsWith('en-')) return 'EN_US';
  return null;
}

export function resolveNavigatorLocale(
  languages?: readonly string[] | null,
  language?: string | null,
): Locale {
  const candidates =
    languages && languages.length > 0 ? languages : language ? [language] : [];
  for (const tag of candidates) {
    const matched = matchLocaleTag(tag);
    if (matched) return matched;
  }
  return DEFAULT_LOCALE;
}
