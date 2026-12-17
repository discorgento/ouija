// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { existsSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';

const siteDir = resolve(import.meta.dirname, '..');
const i18nDir = join(siteDir, 'src', 'lib', 'i18n');

const { DEFAULT_LOCALE, LOCALE_META, SUPPORTED_LOCALES } = await import(
  pathToFileURL(join(i18nDir, 'config.ts')).href
);

function localeFileSlug(locale) {
  return locale.toLowerCase().replace(/_/g, '-');
}

function flattenStrings(obj, prefix = '', out = new Map()) {
  if (typeof obj === 'string') {
    out.set(prefix, obj);
    return out;
  }
  if (Array.isArray(obj)) {
    obj.forEach((item, index) => {
      flattenStrings(item, `${prefix}[${index}]`, out);
    });
    return out;
  }
  if (obj && typeof obj === 'object') {
    for (const [key, value] of Object.entries(obj)) {
      const next = prefix ? `${prefix}.${key}` : key;
      flattenStrings(value, next, out);
    }
  }
  return out;
}

function extractPlaceholders(str) {
  const found = new Set();
  for (const m of str.matchAll(/\{([A-Za-z0-9_]+)\}/g)) {
    found.add(m[1]);
  }
  return [...found].sort();
}

const errors = [];
const catalogs = new Map();

for (const locale of SUPPORTED_LOCALES) {
  if (!LOCALE_META[locale]) {
    errors.push(`Missing LOCALE_META entry for ${locale}`);
  }
  const filePath = join(i18nDir, 'locales', `${localeFileSlug(locale)}.ts`);
  if (!existsSync(filePath)) {
    errors.push(`Missing locale catalog file: ${filePath}`);
    continue;
  }
  const mod = await import(pathToFileURL(filePath).href);
  const catalog = mod[locale];
  if (!catalog || typeof catalog !== 'object') {
    errors.push(`Expected named export "${locale}" in ${filePath}`);
    continue;
  }
  catalogs.set(locale, flattenStrings(catalog));
}

const base = catalogs.get(DEFAULT_LOCALE);
if (!base) {
  errors.push(`Default locale "${DEFAULT_LOCALE}" catalog failed to load.`);
} else {
  for (const [locale, map] of catalogs.entries()) {
    for (const [key, baseValue] of base.entries()) {
      if (!map.has(key)) {
        errors.push(`[${locale}] Missing key: ${key}`);
        continue;
      }
      const value = map.get(key);
      if (typeof value !== 'string' || value.trim().length === 0) {
        errors.push(`[${locale}] Empty string value at key: ${key}`);
        continue;
      }
      if (/\b(TODO|FIXME|TBD)\b/.test(value)) {
        errors.push(`[${locale}] Placeholder marker found at key "${key}": ${value}`);
      }
      const expectedVars = extractPlaceholders(baseValue);
      const actualVars = extractPlaceholders(value);
      if (JSON.stringify(expectedVars) !== JSON.stringify(actualVars)) {
        errors.push(
          `[${locale}] Interpolation mismatch at "${key}": expected {${expectedVars.join(', ')}}, got {${actualVars.join(', ')}}`,
        );
      }
    }

    for (const key of map.keys()) {
      if (!base.has(key)) {
        errors.push(`[${locale}] Extra key not present in ${DEFAULT_LOCALE}: ${key}`);
      }
    }
  }
}

if (errors.length > 0) {
  console.error(`i18n check failed with ${errors.length} error(s):`);
  for (const err of errors) {
    console.error(`  - ${err}`);
  }
  process.exit(1);
}

console.log(
  `i18n check passed: ${SUPPORTED_LOCALES.length} locales (${SUPPORTED_LOCALES.join(', ')}), ${base.size} keys each.`,
);
