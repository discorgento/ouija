// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect, useRef, useState } from 'react';
import { markBootDone, resetBootSignal } from '@/lib/boot-signal';
import { ASSET_BASE } from '@/lib/constants';

export function BootSplash() {
  const [visible, setVisible] = useState(true);
  const [shownLines, setShownLines] = useState(0);
  const [closing, setClosing] = useState(false);
  const bootRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    let seen = false;
    try {
      seen = Boolean(sessionStorage.getItem('ouija-booted'));
    } catch {
      seen = false;
    }

    const timers: ReturnType<typeof setTimeout>[] = [];

    if (still || seen || location.hash || window.innerWidth <= 860) {
      try {
        sessionStorage.setItem('ouija-booted', '1');
      } catch {
        // ignore storage errors
      }
      if (bootRef.current) bootRef.current.style.display = 'none';
      timers.push(setTimeout(() => setVisible(false), 0));
      markBootDone();
      return () => timers.forEach(clearTimeout);
    }

    resetBootSignal();
    document.documentElement.style.overflow = 'hidden';
    let over = false;
    const total = 6;

    const end = () => {
      if (over) return;
      over = true;
      timers.forEach(clearTimeout);
      try {
        sessionStorage.setItem('ouija-booted', '1');
      } catch {
        // ignore storage errors
      }
      setShownLines(total);
      setClosing(true);
      document.documentElement.style.overflow = '';
      timers.push(setTimeout(() => setVisible(false), 800));
      timers.push(setTimeout(() => markBootDone(), 200));
    };

    for (let i = 0; i < total; i++) {
      timers.push(
        setTimeout(() => {
          setShownLines((prev) => Math.max(prev, i + 1));
        }, 100 + i * 120),
      );
    }
    timers.push(setTimeout(end, 100 + total * 120 + 300));

    const onSkip = () => end();
    const bootEl = bootRef.current;
    bootEl?.addEventListener('click', onSkip);
    window.addEventListener('keydown', onSkip, { once: true });

    return () => {
      timers.forEach(clearTimeout);
      document.documentElement.style.overflow = '';
      bootEl?.removeEventListener('click', onSkip);
      window.removeEventListener('keydown', onSkip);
    };
  }, []);

  if (!visible) return null;

  return (
    <div id="boot" ref={bootRef} className={closing ? 'out' : undefined} aria-hidden="true">
      <div className="in">
        <img src={`${ASSET_BASE}/logo.svg`} alt="" width={64} height={82} />
        <div className={`ln${shownLines >= 1 ? ' on' : ''}`}>
          <span className="p">$</span> ouija
        </div>
        <div className={`ln dim${shownLines >= 2 ? ' on' : ''}`}>  opening the workspace…</div>
        <div className={`ln${shownLines >= 3 ? ' on' : ''}`}>
          {'  '}
          <span className="ok">✓</span> claude{'     '}
          <span className="dim">ready</span>
        </div>
        <div className={`ln${shownLines >= 4 ? ' on' : ''}`}>
          {'  '}
          <span className="ok">✓</span> codex{'      '}
          <span className="dim">ready</span>
        </div>
        <div className={`ln${shownLines >= 5 ? ' on' : ''}`}>
          {'  '}
          <span className="ok">✓</span> opencode{'   '}
          <span className="dim">ready</span>
        </div>
        <div className={`ln${shownLines >= 6 ? ' on' : ''}`}>
          {'  '}
          <span className="acc">⠿</span> 3 agents, side by side
        </div>
      </div>
      <div className="skip">click or press any key to skip</div>
    </div>
  );
}
