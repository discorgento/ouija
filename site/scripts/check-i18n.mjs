// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { createHash } from 'node:crypto';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import { AVOID, avoidPattern } from './i18n-glossary.mjs';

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

// The glossary: words a developer would not use in that language.
for (const [locale, avoid] of Object.entries(AVOID)) {
  const map = catalogs.get(locale);
  if (!map) continue;
  for (const { word, use } of avoid) {
    const pattern = avoidPattern(word);
    for (const [key, value] of map.entries()) {
      const hit = value.match(pattern);
      if (hit) {
        errors.push(`[${locale}] "${hit[0]}" at "${key}": use ${use} (see the glossary in site/I18N.md)`);
      }
    }
  }
}


// The translations of the pages of the docs (site/content/docs/<prefix>/<slug>.md).
// Each names the English file it was translated from and its hash: when that
// file changes, the translation must be read again and brought up to date, and
// its hash with it. See "Translating a page of the docs" in site/I18N.md.
const repoRoot = resolve(siteDir, '..');
const docsI18nDir = join(siteDir, 'content', 'docs');
const routing = readFileSync(join(siteDir, 'src', 'lib', 'i18n', 'routing.ts'), 'utf8');
const segmentBlock = routing.match(/LOCALE_SEGMENT[^=]*=\s*\{([\s\S]*?)\}/)?.[1] ?? '';
const localeBySegment = new Map(
  [...segmentBlock.matchAll(/(\w+):\s*'([a-z-]*)'/g)].filter(([, , seg]) => seg).map(([, locale, seg]) => [seg, locale]),
);
const manifest = readFileSync(join(siteDir, 'src', 'lib', 'docs-manifest.ts'), 'utf8');
const sourceBySlug = new Map(
  [...manifest.matchAll(/slug:\s*'([^']+)'[\s\S]*?sourcePath:\s*'([^']+)'/g)].map(([, slug, source]) => [slug, source]),
);
let translatedDocs = 0;
if (existsSync(docsI18nDir)) {
  for (const segment of readdirSync(docsI18nDir)) {
    const locale = localeBySegment.get(segment);
    if (!locale) {
      errors.push(`site/content/docs/${segment}: no language has the prefix "${segment}" (LOCALE_SEGMENT in routing.ts)`);
      continue;
    }
    for (const name of readdirSync(join(docsI18nDir, segment))) {
      const rel = `site/content/docs/${segment}/${name}`;
      const slug = name.replace(/\.md$/, '');
      const source = sourceBySlug.get(slug);
      if (!name.endsWith('.md') || !source) {
        errors.push(`${rel}: not a page of the docs (no slug "${slug}" in docs-manifest.ts)`);
        continue;
      }
      translatedDocs++;
      const text = readFileSync(join(docsI18nDir, segment, name), 'utf8');
      const english = readFileSync(join(repoRoot, source));
      const hash = createHash('sha256').update(english).digest('hex').slice(0, 12);
      const header = text.match(/^<!--\s*translated from (\S+) sha256:([0-9a-f]{12})\s*-->/);
      if (!header || header[1] !== source) {
        errors.push(`${rel}: its first line must be <!-- translated from ${source} sha256:${hash} -->`);
      } else if (header[2] !== hash) {
        errors.push(
          `${rel} is out of date: ${source} changed since it was translated. ` +
            `Bring the translation up to date (git diff the English file), then set its hash to sha256:${hash}`,
        );
      }
      const prose = text
        .replace(/^<!--[\s\S]*?-->/, '')
        .replace(/```[\s\S]*?```/g, '')
        .replace(/`[^`\n]*`/g, '')
        .replace(/\]\([^)]*\)/g, ']')
        .replace(/\{#[a-z0-9-]+\}/g, '');
      for (const { word, use } of AVOID[locale] ?? []) {
        const hit = prose.match(avoidPattern(word));
        if (hit) errors.push(`${rel}: "${hit[0]}": use ${use} (see the glossary in site/I18N.md)`);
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
  `i18n check passed: ${SUPPORTED_LOCALES.length} locales (${SUPPORTED_LOCALES.join(', ')}), ${base.size} keys each; ${translatedDocs} translated pages of the docs, up to date.`,
);
