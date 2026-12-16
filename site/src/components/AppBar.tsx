// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useEffect, useRef } from 'react';
import { DOCS_URL, REPO_URL } from '@/lib/constants';
import { FeaturesLink } from './FeaturesLink';
import { ThemeToggle } from './ThemeToggle';

export function AppBar() {
  const barRef = useRef<HTMLElement>(null);
  const home = usePathname() === '/';

  useEffect(() => {
    const bar = barRef.current;
    if (!bar || !home) return;
    const links = Array.from(bar.querySelectorAll<HTMLAnchorElement>('[data-s]'));
    let tick = false;
    let raf = 0;

    const mark = () => {
      tick = false;
      let cur = '';
      const line = innerHeight * 0.4;
      links.forEach((a) => {
        const s = a.dataset.s;
        if (!s) return;
        const el = document.getElementById(s);
        if (el && el.getBoundingClientRect().top <= line) cur = s;
      });
      links.forEach((a) => {
        const on = a.dataset.s === cur;
        a.classList.toggle('on', on);
        if (on) a.setAttribute('aria-current', 'true');
        else a.removeAttribute('aria-current');
      });
    };

    const onScroll = () => {
      if (!tick) {
        tick = true;
        raf = requestAnimationFrame(mark);
      }
    };

    window.addEventListener('scroll', onScroll, { passive: true });
    mark();
    return () => {
      window.removeEventListener('scroll', onScroll);
      cancelAnimationFrame(raf);
    };
  }, [home]);

  return (
    <nav className="appbar" id="appbar" ref={barRef} aria-label="Sections">
      {home ? (
        <>
          <FeaturesLink>
            <svg className="ic">
              <use href="#i-split" />
            </svg>
            Features
          </FeaturesLink>
          <a href="#alerts" data-s="alerts">
            <svg className="ic">
              <use href="#i-bell" />
            </svg>
            Alerts
          </a>
          <a href="#install" data-s="install">
            <svg className="ic">
              <use href="#i-download" />
            </svg>
            Install
          </a>
        </>
      ) : (
        <>
          <Link href="/">
            <svg className="ic">
              <use href="#i-arrow-left" />
            </svg>
            Home
          </Link>
          <FeaturesLink>
            <svg className="ic">
              <use href="#i-split" />
            </svg>
            Features
          </FeaturesLink>
          <Link href="/#install">
            <svg className="ic">
              <use href="#i-download" />
            </svg>
            Install
          </Link>
        </>
      )}
      <Link href={DOCS_URL}>
        <svg className="ic">
          <use href="#i-book" />
        </svg>
        Docs
      </Link>
      <a href={REPO_URL}>
        <svg className="ic">
          <use href="#i-code" />
        </svg>
        GitHub
      </a>
      <ThemeToggle variant="appbar" />
    </nav>
  );
}
