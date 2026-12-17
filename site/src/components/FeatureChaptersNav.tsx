// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The tabs of the chapters of the features page. They are links, so they work
// without script; with it, the pill follows the chapter in sight and, on a
// narrow screen where the bar scrolls, brings its tab into view.

import { memo, type CSSProperties, useEffect, useRef, useState } from 'react';
import { FEATURE_GROUPS } from '@/lib/features';
import { useMessages } from '@/lib/i18n';

export const FeatureChaptersNav = memo(function FeatureChaptersNav() {
  const { featuresPage } = useMessages();
  const [active, setActive] = useState(0);
  const wrapRef = useRef<HTMLDivElement>(null);
  const linkRefs = useRef<(HTMLAnchorElement | null)[]>([]);
  const activeRef = useRef(0);

  useEffect(() => {
    const sections = FEATURE_GROUPS.map((group) => document.getElementById(group.id)).filter(
      (el): el is HTMLElement => Boolean(el),
    );
    if (!sections.length) return;

    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    const scrollActiveIntoView = (index: number) => {
      const wrap = wrapRef.current;
      const link = linkRefs.current[index];
      if (!wrap || !link) return;

      const wrapRect = wrap.getBoundingClientRect();
      const linkRect = link.getBoundingClientRect();
      const overflowLeft = linkRect.left - wrapRect.left;
      const overflowRight = linkRect.right - wrapRect.right;
      if (overflowLeft >= 0 && overflowRight <= 0) return;

      const targetLeft = wrap.scrollLeft + overflowLeft - (wrap.clientWidth - linkRect.width) / 2;
      const maxLeft = wrap.scrollWidth - wrap.clientWidth;
      wrap.scrollTo({
        left: Math.min(maxLeft, Math.max(0, targetLeft)),
        behavior: reduce ? 'auto' : 'smooth',
      });
    };

    // Ignore the initial observer flush to avoid scrolling the menu on mount.
    let ready = false;
    const io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting) continue;
          const id = (entry.target as HTMLElement).id;
          const index = FEATURE_GROUPS.findIndex((group) => group.id === id);
          if (index < 0 || activeRef.current === index) continue;
          activeRef.current = index;
          setActive(index);
          if (!ready) continue;
          cancelAnimationFrame(frame);
          frame = requestAnimationFrame(() => scrollActiveIntoView(index));
        }
        ready = true;
      },
      { rootMargin: '-20% 0px -60% 0px', threshold: 0 },
    );

    sections.forEach((section) => io.observe(section));
    let frame = requestAnimationFrame(() => {
      ready = true;
    });

    return () => {
      io.disconnect();
      cancelAnimationFrame(frame);
    };
  }, []);

  return (
    <nav className="feature-chapters" aria-label={featuresPage.chaptersNavAria}>
      <div className="wrap" ref={wrapRef}>
        <div
          className="faq-tabs"
          style={{ '--n': FEATURE_GROUPS.length, '--i': active } as CSSProperties}
        >
          <span className="faq-ind" aria-hidden="true" />
          {FEATURE_GROUPS.map((group, index) => {
            const copy = featuresPage.groups[group.id];
            return (
              <a
                key={group.id}
                ref={(node) => {
                  linkRefs.current[index] = node;
                }}
                href={`#${group.id}`}
                title={copy.hint}
                aria-current={active === index ? 'true' : undefined}
              >
                <svg className="ic" aria-hidden="true">
                  <use href={group.icon} />
                </svg>
                {copy.navLabel}
              </a>
            );
          })}
        </div>
      </div>
    </nav>
  );
});
