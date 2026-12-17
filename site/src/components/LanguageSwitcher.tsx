// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import {
  memo,
  useCallback,
  useId,
  useRef,
  useState,
  type CSSProperties,
  type KeyboardEvent,
  type ToggleEvent,
} from 'react';
import { LOCALE_META, SUPPORTED_LOCALES, type Locale, useI18n } from '@/lib/i18n';

interface LanguageSwitcherProps {
  variant: 'header' | 'appbar';
}

export const LanguageSwitcher = memo(function LanguageSwitcher({ variant }: LanguageSwitcherProps) {
  const { locale, meta, messages, setLocale } = useI18n();
  const [open, setOpen] = useState(false);

  const rawId = useId().replace(/:/g, '');
  const triggerId = `lang-trigger-${variant}-${rawId}`;
  const menuId = `lang-menu-${variant}-${rawId}`;
  const anchorName = `--lang-anchor-${variant}-${rawId}`;

  const triggerRef = useRef<HTMLButtonElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);
  const itemRefs = useRef<(HTMLButtonElement | null)[]>([]);
  const enterOnOpenRef = useRef(false);

  const focusItem = useCallback((index: number) => {
    itemRefs.current[index]?.focus({ preventScroll: true });
  }, []);

  const positionFallback = useCallback(
    (popover: HTMLDivElement, trigger: HTMLButtonElement) => {
      if (typeof CSS !== 'undefined' && CSS.supports?.('position-area', 'block-end')) {
        popover.style.left = '';
        popover.style.top = '';
        return;
      }
      const tr = trigger.getBoundingClientRect();
      const pr = popover.getBoundingClientRect();
      const pad = 8;
      const maxLeft = Math.max(pad, window.innerWidth - pr.width - pad);
      const left = Math.min(maxLeft, Math.max(pad, tr.right - pr.width));
      let top = variant === 'appbar' ? tr.top - pr.height - 8 : tr.bottom + 8;
      if (top < pad) {
        top = Math.min(window.innerHeight - pr.height - pad, tr.bottom + 8);
      } else if (top + pr.height > window.innerHeight - pad) {
        top = Math.max(pad, tr.top - pr.height - 8);
      }
      popover.style.left = `${Math.round(left)}px`;
      popover.style.top = `${Math.round(top)}px`;
    },
    [variant],
  );

  const handleToggle = useCallback(
    (e: ToggleEvent<HTMLDivElement>) => {
      const isOpen = e.newState === 'open';
      setOpen(isOpen);

      const popover = popoverRef.current;
      const trigger = triggerRef.current;
      if (!isOpen || !popover || !trigger) {
        enterOnOpenRef.current = false;
        return;
      }

      positionFallback(popover, trigger);

      if (enterOnOpenRef.current) {
        enterOnOpenRef.current = false;
        const activeIdx = Math.max(0, SUPPORTED_LOCALES.indexOf(locale));
        requestAnimationFrame(() => focusItem(activeIdx));
      }
    },
    [focusItem, locale, positionFallback],
  );

  const handleTriggerKeyDown = useCallback(
    (e: KeyboardEvent<HTMLButtonElement>) => {
      if (e.key === 'ArrowDown') {
        e.preventDefault();
        const popover = popoverRef.current;
        if (!popover) return;
        if (!open) {
          enterOnOpenRef.current = true;
          popover.showPopover();
        } else {
          focusItem(0);
        }
      } else if (e.key === 'Enter' || e.key === ' ') {
        if (!open) {
          enterOnOpenRef.current = true;
        }
      }
    },
    [focusItem, open],
  );

  const handleMenuKeyDown = useCallback(
    (e: KeyboardEvent<HTMLDivElement>) => {
      const items = itemRefs.current.filter((el): el is HTMLButtonElement => Boolean(el));
      if (items.length === 0) return;

      if (e.key === 'Escape') {
        e.preventDefault();
        popoverRef.current?.hidePopover();
        triggerRef.current?.focus({ preventScroll: true });
        return;
      }

      if (e.key === 'Tab') {
        popoverRef.current?.hidePopover();
        return;
      }

      if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(e.key)) return;
      e.preventDefault();

      const current = items.indexOf(document.activeElement as HTMLButtonElement);
      const next =
        e.key === 'Home'
          ? 0
          : e.key === 'End'
            ? items.length - 1
            : current < 0
              ? 0
              : (current + (e.key === 'ArrowUp' ? -1 : 1) + items.length) % items.length;

      items[next]?.focus({ preventScroll: true });
    },
    [],
  );

  const selectLocale = useCallback(
    (next: Locale) => {
      setLocale(next);
      popoverRef.current?.hidePopover();
      triggerRef.current?.focus({ preventScroll: true });
    },
    [setLocale],
  );

  return (
    <>
      <button
        ref={triggerRef}
        id={triggerId}
        type="button"
        className={variant === 'appbar' ? 'abtn lbtn' : 'lbtn'}
        style={{ anchorName } as CSSProperties}
        popoverTarget={menuId}
        popoverTargetAction="toggle"
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        aria-label={`${messages.common.languageSwitcherLabel}: ${meta.nativeName}`}
        data-locale={locale}
        onKeyDown={handleTriggerKeyDown}
      >
        <svg className="ic" viewBox="0 0 24 24" aria-hidden="true">
          <use href="#i-globe" />
        </svg>
        <span className="lcode">{meta.shortLabel}</span>
      </button>

      <div
        ref={popoverRef}
        id={menuId}
        popover="auto"
        className={`lang-popover lang-popover--${variant}`}
        style={{ positionAnchor: anchorName } as CSSProperties}
        onToggle={handleToggle}
      >
        <div
          className="lang-menu"
          role="menu"
          aria-labelledby={triggerId}
          aria-label={messages.common.languageMenuLabel}
          onKeyDown={handleMenuKeyDown}
        >
          {SUPPORTED_LOCALES.map((code, index) => {
            const item = LOCALE_META[code];
            const selected = locale === code;
            return (
              <button
                key={code}
                ref={(el) => {
                  itemRefs.current[index] = el;
                }}
                type="button"
                role="menuitemradio"
                aria-checked={selected}
                className={selected ? 'lang-option is-active' : 'lang-option'}
                data-locale-option={code}
                onClick={() => selectLocale(code)}
              >
                <span className="lang-option-name">{item.nativeName}</span>
                <span className="lang-option-code" aria-hidden="true">
                  {item.shortLabel}
                </span>
              </button>
            );
          })}
        </div>
      </div>
    </>
  );
});
