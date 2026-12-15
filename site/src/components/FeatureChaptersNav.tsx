// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// The tabs of the chapters of the features page. They are links, so they work
// without script; with it, the pill follows the chapter in sight and, on a
// narrow screen where the bar scrolls, brings its tab into view.

import { type CSSProperties, useEffect, useRef, useState } from 'react';
import { FEATURE_GROUPS } from '@/lib/features';

export function FeatureChaptersNav() {
  const [active, setActive] = useState(0);
  const wrapRef = useRef<HTMLDivElement>(null);
  const linkRefs = useRef<(HTMLAnchorElement | null)[]>([]);

  // The chapter in sight is the last one whose top has gone above the middle
  // of the screen.
  useEffect(() => {
    const sections = FEATURE_GROUPS.map((group) => document.getElementById(group.id));
    const update = () => {
      const line = window.innerHeight * 0.4;
      let current = 0;
      sections.forEach((section, index) => {
        if (section && section.getBoundingClientRect().top <= line) current = index;
      });
      setActive(current);
    };
    update();
    window.addEventListener('scroll', update, { passive: true });
    window.addEventListener('resize', update);
    return () => {
      window.removeEventListener('scroll', update);
      window.removeEventListener('resize', update);
    };
  }, []);

  // Bring the active tab to the middle of the bar when the bar scrolls.
  useEffect(() => {
    const wrap = wrapRef.current;
    const link = linkRefs.current[active];
    if (!wrap || !link || wrap.scrollWidth <= wrap.clientWidth) return;
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    wrap.scrollTo({
      left: link.offsetLeft - (wrap.clientWidth - link.offsetWidth) / 2,
      behavior: reduce ? 'auto' : 'smooth',
    });
  }, [active]);

  return (
    <nav className="feature-chapters" aria-label="Feature chapters">
      <div className="wrap" ref={wrapRef}>
        <div
          className="faq-tabs"
          style={{ '--n': FEATURE_GROUPS.length, '--i': active } as CSSProperties}
        >
          <span className="faq-ind" aria-hidden="true" />
          {FEATURE_GROUPS.map((group, index) => (
            <a
              key={group.id}
              ref={(node) => {
                linkRefs.current[index] = node;
              }}
              href={`#${group.id}`}
              title={group.hint}
              aria-current={active === index ? 'true' : undefined}
            >
              <svg className="ic" aria-hidden="true">
                <use href={group.icon} />
              </svg>
              {group.navLabel}
            </a>
          ))}
        </div>
      </div>
    </nav>
  );
}
