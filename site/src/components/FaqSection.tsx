// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useMemo, useState } from 'react';
import { FAQ_ITEMS, type FaqTag } from '@/lib/constants';

type FaqFilter = 'workspace' | 'harness' | 'all';

const FAQ_FILTERS: { key: FaqFilter; label: string }[] = [
  { key: 'workspace', label: 'Workspace' },
  { key: 'harness', label: 'Harness' },
  { key: 'all', label: 'All' },
];

const TAG_LABEL: Record<FaqTag, string> = {
  workspace: 'Workspace',
  harness: 'Harness',
  general: 'General',
};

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

export function FaqSection() {
  const [filter, setFilter] = useState<FaqFilter>('workspace');
  const [open, setOpen] = useState<Set<string>>(new Set());
  const [pulse, setPulse] = useState<string | null>(null);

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

  return (
    <section id="faq">
      <div className="wrap">
        <div className="head-c">
          <p className="eyebrow">Questions</p>
          <h2>Ask the board.</h2>
        </div>
        <div className="tabs faq-tabs" role="tablist" aria-label="FAQ category">
          {FAQ_FILTERS.map((f) => (
            <button
              key={f.key}
              type="button"
              role="tab"
              aria-selected={filter === f.key}
              onClick={() => changeFilter(f.key)}
            >
              {f.label}
            </button>
          ))}
        </div>
        <div className="faq" key={filter}>
          {items.map((item, index) => {
            const isOpen = open.has(item.id);
            const contentId = `faq-panel-${item.id}`;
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
                    <span className="faq-q">{item.q}</span>
                    <span className={`faq-tag faq-tag-${item.tag}`}>{TAG_LABEL[item.tag]}</span>
                    <span className="faq-icon" aria-hidden="true">
                      <span className="faq-icon-glyph">+</span>
                    </span>
                  </button>
                  <div id={contentId} className="faq-answer" role="region" aria-hidden={!isOpen}>
                    <div className="faq-answer-inner">
                      <p>{renderAnswer(item.aText)}</p>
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
}
