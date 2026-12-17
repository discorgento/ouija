// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, useEffect, useState } from 'react';
import type { TocHeading } from '@/lib/docs-engine';
import { useMessages } from '@/lib/i18n';

interface DocsTocProps {
  headings: readonly TocHeading[];
  variant: 'desktop' | 'mobile';
}

export const DocsToc = memo(function DocsToc({ headings, variant }: DocsTocProps) {
  const { docs } = useMessages();
  const [rawActiveId, setActiveId] = useState<string>(headings[0]?.id ?? '');
  const activeId = headings.some((h) => h.id === rawActiveId)
    ? rawActiveId
    : (headings[0]?.id ?? '');

  useEffect(() => {
    if (variant !== 'desktop' || headings.length === 0) return;

    const elements = headings
      .map((h) => document.getElementById(h.id))
      .filter((el): el is HTMLElement => el !== null);

    if (elements.length === 0) return;

    const observer = new IntersectionObserver(
      (entries) => {
        const visible = entries
          .filter((e) => e.isIntersecting)
          .sort((a, b) => a.boundingClientRect.top - b.boundingClientRect.top);
        if (visible.length > 0) {
          setActiveId(visible[0].target.id);
        }
      },
      {
        rootMargin: '-72px 0px -68% 0px',
        threshold: [0, 1],
      },
    );

    elements.forEach((el) => observer.observe(el));

    const onHashChange = () => {
      const hashId = window.location.hash.slice(1);
      if (hashId) setActiveId(hashId);
    };
    window.addEventListener('hashchange', onHashChange);

    return () => {
      observer.disconnect();
      window.removeEventListener('hashchange', onHashChange);
    };
  }, [headings, variant]);

  if (headings.length === 0) return null;

  if (variant === 'mobile') {
    return (
      <details className="docs-toc-mobile">
        <summary>
          <span>{docs.toc.onThisPage}</span>
          <svg className="ic docs-toc-chevron" aria-hidden="true">
            <use href="#i-chevron" />
          </svg>
        </summary>
        <nav aria-label={docs.toc.onThisPage}>
          <ol>
            {headings.map((h) => (
              <li key={h.id} className={h.level === 3 ? 'is-sub' : undefined}>
                <a href={`#${h.id}`}>{h.text}</a>
              </li>
            ))}
          </ol>
        </nav>
      </details>
    );
  }

  return (
    <aside className="docs-toc-col" aria-label={docs.toc.onThisPage}>
      <div className="docs-toc-sticky">
        <div className="docs-toc-title">{docs.toc.onThisPage}</div>
        <nav>
          <ol className="docs-toc-list">
            {headings.map((h) => {
              const isActive = activeId === h.id;
              return (
                <li
                  key={h.id}
                  className={[h.level === 3 ? 'is-sub' : '', isActive ? 'is-active' : '']
                    .filter(Boolean)
                    .join(' ')}
                >
                  <a
                    href={`#${h.id}`}
                    aria-current={isActive ? 'location' : undefined}
                    onClick={() => setActiveId(h.id)}
                  >
                    {h.text}
                  </a>
                </li>
              );
            })}
          </ol>
        </nav>
      </div>
    </aside>
  );
});
