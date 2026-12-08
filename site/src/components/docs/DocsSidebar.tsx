// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useEffect, useRef } from 'react';
import { REPO_URL } from '@/lib/constants';
import { DOCS_NAV_GROUPS } from '@/lib/docs-manifest';

function normalizePath(p: string): string {
  if (p.length > 1 && p.endsWith('/')) return p.slice(0, -1);
  return p;
}

function SidebarNav({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = normalizePath(usePathname() || '/docs');

  return (
    <nav className="docs-nav" aria-label="Documentation">
      {DOCS_NAV_GROUPS.map((group) => (
        <div className="docs-nav-group" key={group.title}>
          <div className="docs-nav-heading">{group.title}</div>
          <ul>
            {group.items.map((item) => {
              const active = pathname === item.href;
              return (
                <li key={item.href}>
                  <Link
                    href={item.href}
                    className={active ? 'docs-nav-link is-active' : 'docs-nav-link'}
                    aria-current={active ? 'page' : undefined}
                    onClick={onNavigate}
                  >
                    {item.label}
                  </Link>
                </li>
              );
            })}
          </ul>
        </div>
      ))}

      <div className="docs-nav-group docs-nav-group--meta">
        <div className="docs-nav-heading">Community</div>
        <ul>
          <li>
            <a
              href={`${REPO_URL}/issues`}
              className="docs-nav-link docs-nav-link--ext"
              target="_blank"
              rel="noopener noreferrer"
              onClick={onNavigate}
            >
              <span>Issues</span>
              <svg className="ic docs-ext-ic" aria-hidden="true">
                <use href="#i-external" />
              </svg>
            </a>
          </li>
          <li>
            <a
              href={`${REPO_URL}/pulls`}
              className="docs-nav-link docs-nav-link--ext"
              target="_blank"
              rel="noopener noreferrer"
              onClick={onNavigate}
            >
              <span>Pull requests</span>
              <svg className="ic docs-ext-ic" aria-hidden="true">
                <use href="#i-external" />
              </svg>
            </a>
          </li>
          <li>
            <a
              href={`${REPO_URL}/blob/main/CHANGELOG.md`}
              className="docs-nav-link docs-nav-link--ext"
              target="_blank"
              rel="noopener noreferrer"
              onClick={onNavigate}
            >
              <span>Changelog</span>
              <svg className="ic docs-ext-ic" aria-hidden="true">
                <use href="#i-external" />
              </svg>
            </a>
          </li>
        </ul>
      </div>
    </nav>
  );
}

export function DocsSidebar() {
  return <SidebarNav />;
}

export function DocsMobileDrawer() {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const pathname = usePathname();

  useEffect(() => {
    const dialog = dialogRef.current;
    if (dialog?.open) dialog.close();
  }, [pathname]);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;

    const onOpen = () => {
      if (!dialog.open) dialog.showModal();
    };
    window.addEventListener('ouija-docs-drawer-open', onOpen);

    // Safari fallback for light-dismiss when closedby="any" is unsupported
    let pressedOutside = false;
    const isOutside = (e: PointerEvent) => {
      const sheet = dialog.querySelector('.docs-drawer-sheet');
      if (!sheet) return false;
      const r = sheet.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    const onPointerDown = (e: PointerEvent) => {
      pressedOutside = isOutside(e);
    };
    const onPointerUp = (e: PointerEvent) => {
      if (pressedOutside && isOutside(e)) dialog.close();
      pressedOutside = false;
    };

    dialog.addEventListener('pointerdown', onPointerDown);
    dialog.addEventListener('pointerup', onPointerUp);

    return () => {
      window.removeEventListener('ouija-docs-drawer-open', onOpen);
      dialog.removeEventListener('pointerdown', onPointerDown);
      dialog.removeEventListener('pointerup', onPointerUp);
    };
  }, []);

  const close = () => dialogRef.current?.close();

  return (
    <dialog
      ref={dialogRef}
      className="docs-drawer"
      aria-label="Documentation navigation"
      {...({ closedby: 'any' } as Record<string, string>)}
    >
      <div className="docs-drawer-sheet">
        <div className="docs-drawer-head">
          <span className="docs-drawer-title">Documentation</span>
          <button
            type="button"
            className="docs-icon-btn"
            aria-label="Close navigation"
            autoFocus
            onClick={close}
          >
            <svg className="ic" aria-hidden="true">
              <use href="#i-close" />
            </svg>
          </button>
        </div>
        <div className="docs-drawer-body">
          <SidebarNav onNavigate={close} />
        </div>
      </div>
    </dialog>
  );
}
