// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, type CSSProperties, type KeyboardEvent, useMemo, useRef, useState } from 'react';
import { FAQ_ITEMS } from '@/lib/constants';
import { useMessages } from '@/lib/i18n';

type FaqFilter = 'workspace' | 'harness' | 'all';

const FAQ_FILTERS: { key: FaqFilter; icon: string }[] = [
  { key: 'workspace', icon: '#i-split' },
  { key: 'harness', icon: '#i-chat' },
  { key: 'all', icon: '#i-search' },
];

const countFor = (key: FaqFilter) =>
  FAQ_ITEMS.filter((item) => key === 'all' || item.tag === key || item.tag === 'general').length;

function renderAnswer(text: string) {
  const parts = text.split(/("ouija [^"]+"|`[^`]+`)/g).filter(Boolean);
  return parts.map((part, i) => {
    if (part.startsWith('`') && part.endsWith('`')) {
      return <code key={i}>{part.slice(1, -1)}</code>;
    }
    if (part.startsWith('"ouija ') && part.endsWith('"')) {
      return <code key={i}>{part.slice(1, -1)}</code>;
    }
    return <span key={i}>{part}</span>;
  });
}

export const FaqSection = memo(function FaqSection() {
  const { faq } = useMessages();
  const [filter, setFilter] = useState<FaqFilter>('workspace');
  const [open, setOpen] = useState<Set<string>>(new Set());
  const [pulse, setPulse] = useState<string | null>(null);
  const tabRefs = useRef<(HTMLButtonElement | null)[]>([]);
  const activeIndex = FAQ_FILTERS.findIndex((f) => f.key === filter);

  const items = useMemo(
    () =>
      FAQ_ITEMS.filter((item) => {
        if (filter === 'all') return true;
        return item.tag === filter || item.tag === 'general';
      }),
    [filter],
  );

  const toggle = (id: string) => {
    setOpen((prev) => (prev.has(id) ? new Set() : new Set([id])));
    setPulse(id);
    window.setTimeout(() => setPulse((current) => (current === id ? null : current)), 480);
  };

  const changeFilter = (next: FaqFilter) => {
    setFilter(next);
    setOpen(new Set());
  };

  const onTabKeys = (e: KeyboardEvent<HTMLDivElement>) => {
    const last = FAQ_FILTERS.length - 1;
    const next =
      e.key === 'ArrowRight' ? (activeIndex + 1) % FAQ_FILTERS.length
      : e.key === 'ArrowLeft' ? (activeIndex + last) % FAQ_FILTERS.length
      : e.key === 'Home' ? 0
      : e.key === 'End' ? last
      : -1;
    if (next < 0) return;
    e.preventDefault();
    changeFilter(FAQ_FILTERS[next].key);
    tabRefs.current[next]?.focus();
  };

  return (
    <section id="faq">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">{faq.eyebrow}</p>
          <h2>{faq.title}</h2>
        </div>
        <div
          className="faq-tabs"
          role="tablist"
          aria-label={faq.categoryAria}
          style={{ ['--i' as string]: activeIndex } as CSSProperties}
          onKeyDown={onTabKeys}
        >
          <span className="faq-ind" aria-hidden="true" />
          {FAQ_FILTERS.map((f, i) => (
            <button
              key={f.key}
              ref={(el) => {
                tabRefs.current[i] = el;
              }}
              type="button"
              role="tab"
              aria-selected={filter === f.key}
              tabIndex={filter === f.key ? 0 : -1}
              onClick={() => changeFilter(f.key)}
            >
              <svg className="ic" aria-hidden="true">
                <use href={f.icon} />
              </svg>
              <span>{faq.filters[f.key]}</span>
              <em>{countFor(f.key)}</em>
            </button>
          ))}
        </div>
        <div className="faq" key={filter}>
          {items.map((item, index) => {
            const isOpen = open.has(item.id);
            const contentId = `faq-panel-${item.id}`;
            const localized = faq.items[item.id as keyof typeof faq.items];
            const question = localized?.q ?? item.q;
            const answer = localized?.aText ?? item.aText;
            return (
              <div
                key={item.id}
                id={`faq-${item.id}`}
                className={`faq-item${isOpen ? ' is-open' : ''}${pulse === item.id ? ' is-pulsing' : ''}`}
                style={{ ['--faq-i' as string]: index }}
              >
                <div className="faq-item-inner">
                  <button
                    type="button"
                    className="faq-summary"
                    aria-expanded={isOpen}
                    aria-controls={contentId}
                    onClick={() => toggle(item.id)}
                  >
                    <span className="faq-q">{question}</span>
                    <span className={`faq-tag faq-tag-${item.tag}`}>{faq.tags[item.tag]}</span>
                    <span className="faq-icon" aria-hidden="true">
                      <span className="faq-icon-glyph">+</span>
                    </span>
                  </button>
                  <div id={contentId} className="faq-answer" role="region" aria-hidden={!isOpen}>
                    <div className="faq-answer-inner">
                      <p>{renderAnswer(answer)}</p>
                    </div>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
});
