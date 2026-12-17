// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { type CSSProperties, useEffect, useRef, useState } from 'react';
import { markBootDone, resetBootSignal } from '@/lib/boot-signal';
import { ASSET_BASE } from '@/lib/constants';
import { useMessages } from '@/lib/i18n';

declare global {
  interface Window {
    __ouijaBootStart?: number;
    __ouijaBootSkipped?: boolean;
    __ouijaBootClean?: () => void;
  }
}

export function BootSplash() {
  const { boot } = useMessages();
  const [visible, setVisible] = useState(true);
  const [closing, setClosing] = useState(false);
  const bootRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    window.__ouijaBootClean?.();

    const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    const finePointer = window.matchMedia('(hover: hover) and (pointer: fine)').matches;
    let seen = false;
    try {
      seen = Boolean(sessionStorage.getItem('ouija-booted'));
    } catch {
      seen = false;
    }

    const active = document.documentElement.dataset.boot === '1' && !window.__ouijaBootSkipped;
    const timers: ReturnType<typeof setTimeout>[] = [];

    if (!active || still || seen || location.hash || window.innerWidth <= 860 || !finePointer) {
      try {
        sessionStorage.setItem('ouija-booted', '1');
      } catch {
        // ignore storage errors
      }
      if (document.documentElement.dataset.boot === '1') {
        delete document.documentElement.dataset.boot;
      }
      markBootDone();
      timers.push(setTimeout(() => setVisible(false), 0));
      return () => timers.forEach(clearTimeout);
    }

    resetBootSignal();
    const elapsed =
      typeof window.__ouijaBootStart === 'number' ? Math.max(0, performance.now() - window.__ouijaBootStart) : 0;
    const remaining = Math.max(0, 1050 - elapsed);

    let over = false;
    let finished = false;
    const bootEl = bootRef.current;

    const finish = () => {
      if (finished) return;
      finished = true;
      bootEl?.removeEventListener('transitionend', onTransitionEnd);
      delete document.documentElement.dataset.boot;
      setVisible(false);
    };

    const onTransitionEnd = (e: TransitionEvent) => {
      if (e.target === bootEl && e.propertyName === 'clip-path') {
        finish();
      }
    };

    const end = () => {
      if (over) return;
      over = true;
      timers.forEach(clearTimeout);
      try {
        sessionStorage.setItem('ouija-booted', '1');
      } catch {
        // ignore storage errors
      }
      document.documentElement.dataset.boot = 'out';
      setClosing(true);
      timers.push(setTimeout(() => markBootDone(), 180));
      bootEl?.addEventListener('transitionend', onTransitionEnd);
      timers.push(setTimeout(finish, 650));
    };

    timers.push(setTimeout(end, remaining));

    const onSkip = () => end();
    bootEl?.addEventListener('click', onSkip);
    window.addEventListener('keydown', onSkip, { once: true });

    return () => {
      timers.forEach(clearTimeout);
      bootEl?.removeEventListener('transitionend', onTransitionEnd);
      bootEl?.removeEventListener('click', onSkip);
      window.removeEventListener('keydown', onSkip);
      queueMicrotask(() => {
        if (!document.getElementById('boot')) {
          delete document.documentElement.dataset.boot;
          markBootDone();
        }
      });
    };
  }, []);

  if (!visible) return null;

  return (
    <div id="boot" ref={bootRef} className={closing ? 'out' : undefined} aria-hidden="true">
      <div className="in">
        <img src={`${ASSET_BASE}/logo.svg`} alt="" width={64} height={82} decoding="async" />
        <div className="ln" style={{ '--i': 0 } as CSSProperties}>
          <span className="p">$</span> ouija
        </div>
        <div className="ln dim" style={{ '--i': 1 } as CSSProperties}>
          {'  '}{boot.opening}
        </div>
        <div className="ln" style={{ '--i': 2 } as CSSProperties}>
          {'  '}
          <span className="ok">✓</span> claude{'     '}
          <span className="dim">{boot.ready}</span>
        </div>
        <div className="ln" style={{ '--i': 3 } as CSSProperties}>
          {'  '}
          <span className="ok">✓</span> codex{'      '}
          <span className="dim">{boot.ready}</span>
        </div>
        <div className="ln" style={{ '--i': 4 } as CSSProperties}>
          {'  '}
          <span className="ok">✓</span> opencode{'   '}
          <span className="dim">{boot.ready}</span>
        </div>
        <div className="ln" style={{ '--i': 5 } as CSSProperties}>
          {'  '}
          <span className="acc">⠿</span> {boot.agentsLine}
        </div>
      </div>
      <div className="skip">{boot.skip}</div>
    </div>
  );
}
