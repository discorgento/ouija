// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useRouter } from 'next/navigation';
import { memo, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { DocsSearchItem } from '@/lib/docs-engine';
import { useI18n, useLocalizePath } from '@/lib/i18n';

interface DocsSearchDialogProps {
  items: readonly DocsSearchItem[];
}

/** Lowercase and without accents, so "instalacao" finds "Instalação". */
function fold(text: string): string {
  return text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();
}

function scoreItem(item: DocsSearchItem, tokens: string[]): number {
  const title = fold(item.title);
  const section = fold(item.section || '');
  const snippet = fold(item.snippet);
  const keywords = fold(item.keywords);

  let score = 0;
  for (const t of tokens) {
    // A page whose own title has the word comes before a section of another
    // page that has it ("icons": the Icons page, then "Sharper icons").
    if (!item.section && title.includes(t)) score += 13;
    else if (section.includes(t)) score += 12;
    else if (title.includes(t)) score += 10;
    else if (keywords.includes(t)) score += 5;
    else if (snippet.includes(t)) score += 3;
    else return 0;
  }
  if (!item.section) score += 2;
  return score;
}

export const DocsSearchDialog = memo(function DocsSearchDialog({ items }: DocsSearchDialogProps) {
  const { messages, t } = useI18n();
  const { docs } = messages;
  const router = useRouter();
  const localize = useLocalizePath();
  const dialogRef = useRef<HTMLDialogElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);
  const [query, setQuery] = useState('');
  const [selectedIndex, setSelectedIndex] = useState(0);

  const openModal = useCallback(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    if (!dialog.open) {
      setQuery('');
      setSelectedIndex(0);
      dialog.showModal();
      requestAnimationFrame(() => inputRef.current?.focus());
    }
  }, []);

  useEffect(() => {
    const onCustomOpen = () => openModal();
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        if (dialogRef.current?.open) dialogRef.current.close();
        else openModal();
        return;
      }
      if (e.key === '/' && !e.metaKey && !e.ctrlKey && !e.altKey) {
        const target = e.target as HTMLElement | null;
        const tag = target?.tagName;
        if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target?.isContentEditable) {
          return;
        }
        e.preventDefault();
        openModal();
      }
    };

    window.addEventListener('ouija-docs-search-open', onCustomOpen);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('ouija-docs-search-open', onCustomOpen);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [openModal]);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;

    // Safari fallback for closedby="any"
    let pressedOutside = false;
    const isOutside = (e: PointerEvent) => {
      const r = dialog.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    const onPointerDown = (e: PointerEvent) => {
      pressedOutside = isOutside(e);
    };
    const onPointerUp = (e: PointerEvent) => {
      if (pressedOutside && isOutside(e)) dialog.close();
      pressedOutside = false;
    };
    dialog.addEventListener('pointerdown', onPointerDown);
    dialog.addEventListener('pointerup', onPointerUp);
    return () => {
      dialog.removeEventListener('pointerdown', onPointerDown);
      dialog.removeEventListener('pointerup', onPointerUp);
    };
  }, []);

  // The index is built from the English Markdown: show each guide under the
  // title the visitor's language gives it, and let both titles find it.
  const localized = useMemo(
    () =>
      items.map((item) => {
        if (item.id === 'overview') {
          return { ...item, title: docs.sidebar.overview, keywords: `${item.keywords} ${item.title} ${docs.sidebar.overview}` };
        }
        const entry = docs.entries[item.id.split('#')[0] as keyof typeof docs.entries];
        if (!entry) return item;
        return {
          ...item,
          title: entry.title,
          snippet: item.section ? item.snippet : entry.summary,
          keywords: `${item.keywords} ${item.title} ${entry.title} ${entry.summary}`,
        };
      }),
    [items, docs],
  );

  const results = useMemo(() => {
    const trimmed = fold(query.trim());
    if (!trimmed) {
      return localized.filter((item) => !item.section);
    }
    const tokens = trimmed.split(/\s+/).filter(Boolean);
    return localized
      .map((item) => ({ item, score: scoreItem(item, tokens) }))
      .filter((r) => r.score > 0)
      .sort((a, b) => b.score - a.score)
      .slice(0, 14)
      .map((r) => r.item);
  }, [localized, query]);

  const navigateTo = (href: string) => {
    dialogRef.current?.close();
    router.push(localize(href));
  };

  const onInputKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (results.length === 0) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setSelectedIndex((i) => (i + 1) % results.length);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setSelectedIndex((i) => (i - 1 + results.length) % results.length);
    } else if (e.key === 'Enter') {
      e.preventDefault();
      const target = results[selectedIndex];
      if (target) navigateTo(target.href);
    }
  };

  return (
    <dialog
      ref={dialogRef}
      className="docs-search-dialog"
      aria-label={docs.search.dialogAria}
      {...({ closedby: 'any' } as Record<string, string>)}
    >
      <div className="docs-search-box">
        <div className="docs-search-input-row">
          <svg className="ic" aria-hidden="true">
            <use href="#i-search" />
          </svg>
          <input
            ref={inputRef}
            type="search"
            className="docs-search-input"
            placeholder={docs.search.placeholder}
            aria-label={docs.search.inputAria}
            value={query}
            onChange={(e) => {
              setQuery(e.target.value);
              setSelectedIndex(0);
            }}
            onKeyDown={onInputKeyDown}
            autoFocus
          />
          <button
            type="button"
            className="docs-icon-btn"
            aria-label={docs.search.closeAria}
            onClick={() => dialogRef.current?.close()}
          >
            <svg className="ic" aria-hidden="true">
              <use href="#i-close" />
            </svg>
          </button>
        </div>

        <div className="docs-search-results" role="listbox" aria-label={docs.search.resultsAria}>
          {results.length === 0 ? (
            <div className="docs-search-empty">
              <p>{t('docs.search.emptyTitle', { query: query.trim() })}</p>
              <span>{docs.search.emptyHint}</span>
            </div>
          ) : (
            results.map((item, idx) => {
              const active = idx === selectedIndex;
              const groupLabel = docs.groups[item.group as keyof typeof docs.groups] ?? item.group;
              return (
                <button
                  key={item.id}
                  type="button"
                  role="option"
                  aria-selected={active}
                  className={active ? 'docs-search-item is-selected' : 'docs-search-item'}
                  onMouseEnter={() => setSelectedIndex(idx)}
                  onClick={() => navigateTo(item.href)}
                >
                  <div className="docs-search-item-top">
                    <span className="docs-search-item-title">
                      {item.section ? `${item.title} — ${item.section}` : item.title}
                    </span>
                    <span className="docs-search-item-group">{groupLabel}</span>
                  </div>
                  <div className="docs-search-item-snippet">{item.snippet}</div>
                </button>
              );
            })
          )}
        </div>

        <div className="docs-search-footer">
          <span>
            <kbd className="docs-kbd">↑</kbd> <kbd className="docs-kbd">↓</kbd> {docs.search.footerNavigate}
          </span>
          <span>
            <kbd className="docs-kbd">Enter</kbd> {docs.search.footerOpen}
          </span>
          <span>
            <kbd className="docs-kbd">Esc</kbd> {docs.search.footerClose}
          </span>
        </div>
      </div>
    </dialog>
  );
});
