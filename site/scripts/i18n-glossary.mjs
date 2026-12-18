// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The words a translation must not use, by locale, with the word to use instead.
// The site is written in English and translated after: a developer reading in
// Portuguese or Spanish says "features", "split" and "logs", so a word-for-word
// translation of those reads as foreign. site/I18N.md explains the glossary;
// scripts/check-i18n.mjs fails when a catalog uses a word listed here.

/** @type {Record<string, { word: string, use: string }[]>} */
export const AVOID = {
  PT_BR: [
    { word: 'recursos?', use: 'features (or "consumo" for CPU and memory)' },
    { word: 'divis(?:ão|ões)', use: 'split / splits' },
    { word: 'pain(?:el|éis) dividid[oa]s?', use: 'split / splits' },
    { word: 'contêiner(?:es)?', use: 'container / containers' },
    { word: 'cartão|cartões', use: 'painel' },
    { word: 'esquemas?', use: 'schema' },
    { word: 'mescl\\p{L}*', use: 'merge, or "precedência" for configuration layers' },
    { word: 'lançamentos?', use: 'versão / release' },
    { word: 'localizad[oa]s?', use: 'traduzido (localizado means "found somewhere")' },
  ],
  ES_ES: [
    { word: 'funci(?:ón|ones)', use: 'feature / features' },
    { word: 'funcionalidad(?:es)?', use: 'feature / features' },
    { word: 'divisi(?:ón|ones)', use: 'split / splits' },
    { word: 'espacios? de trabajo', use: 'workspace' },
    { word: 'tarjetas?', use: 'panel' },
    { word: 'esquemas?', use: 'schema' },
    { word: 'incidencias?', use: 'issue / issues' },
    { word: 'registros', use: 'logs' },
    { word: 'combinación', use: 'precedencia, or merge' },
    { word: 'lanzamientos?', use: 'versión / release' },
    { word: 'localizad[oa]s?', use: 'traducido' },
  ],
};

/** A pattern that finds the word whole, accented letters included. */
export function avoidPattern(word) {
  return new RegExp(`(?<!\\p{L})(?:${word})(?!\\p{L})`, 'iu');
}
