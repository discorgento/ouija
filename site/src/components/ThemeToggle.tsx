// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, useCallback, useEffect, useState } from 'react';
import { useMessages } from '@/lib/i18n';

type Theme = 'light' | 'dark';

const listeners = new Set<() => void>();

function currentTheme(): Theme {
  if (typeof document === 'undefined') return 'dark';
  const attr = document.documentElement.dataset.theme;
  if (attr === 'light' || attr === 'dark') return attr;
  return window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
}

function flipTheme(clientX: number, clientY: number) {
  const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const root = document.documentElement;
  const apply = () => {
    const next: Theme = currentTheme() === 'light' ? 'dark' : 'light';
    root.dataset.theme = next;
    try {
      localStorage.setItem('ouija-theme', next);
    } catch {
      // ignore storage errors
    }
    listeners.forEach((l) => l());
  };

  const doc = document as Document & {
    startViewTransition?: (cb: () => void) => { ready: Promise<void> };
  };

  if (still || !doc.startViewTransition) {
    apply();
    return;
  }

  const r = Math.hypot(Math.max(clientX, innerWidth - clientX), Math.max(clientY, innerHeight - clientY));
  const t = doc.startViewTransition(apply);
  t.ready
    .then(() => {
      document.documentElement.animate(
        {
          clipPath: [
            `circle(0px at ${clientX}px ${clientY}px)`,
            `circle(${r}px at ${clientX}px ${clientY}px)`,
          ],
        },
        {
          duration: 650,
          easing: 'cubic-bezier(.2,.7,.2,1)',
          pseudoElement: '::view-transition-new(root)',
        },
      );
    })
    .catch(() => {});
}

interface ThemeToggleProps {
  variant: 'header' | 'appbar';
}

export const ThemeToggle = memo(function ThemeToggle({ variant }: ThemeToggleProps) {
  const [to, setTo] = useState<Theme | undefined>(undefined);
  const { common } = useMessages();

  useEffect(() => {
    const sync = () => setTo(currentTheme() === 'light' ? 'dark' : 'light');
    sync();
    listeners.add(sync);
    return () => {
      listeners.delete(sync);
    };
  }, []);

  const onClick = useCallback((e: React.MouseEvent<HTMLButtonElement>) => {
    flipTheme(e.clientX, e.clientY);
  }, []);

  const ariaLabel =
    to === 'light'
      ? common.switchToLight
      : to === 'dark'
        ? common.switchToDark
        : common.switchTheme;

  const icons = (
    <>
      <svg className="ic ti-sun" viewBox="0 0 24 24" aria-hidden="true">
        <circle cx="12" cy="12" r="4" />
        <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41" />
      </svg>
      <svg className="ic ti-moon" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
      </svg>
    </>
  );

  if (variant === 'appbar') {
    return (
      <button
        className="tbtn abtn"
        id="theme2"
        type="button"
        data-to={to}
        aria-label={ariaLabel}
        onClick={onClick}
      >
        <span className="ticons">{icons}</span>
        {common.theme}
      </button>
    );
  }

  return (
    <button
      className="tbtn"
      id="theme"
      type="button"
      data-to={to}
      aria-label={ariaLabel}
      onClick={onClick}
    >
      {icons}
    </button>
  );
});
