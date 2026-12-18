// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import { usePathname } from 'next/navigation';
import { memo, useEffect, useRef } from 'react';
import { REPO_URL } from '@/lib/constants';
import { DOCS_NAV_GROUPS } from '@/lib/docs-manifest';
import { useMessages, usePagePath } from '@/lib/i18n';

function normalizePath(p: string): string {
  if (p.length > 1 && p.endsWith('/')) return p.slice(0, -1);
  return p;
}

const SidebarNav = memo(function SidebarNav({ onNavigate }: { onNavigate?: () => void }) {
  const pathname = normalizePath(usePagePath() || '/docs');
  const { docs } = useMessages();

  return (
    <nav className="docs-nav" aria-label={docs.sidebar.navAria}>
      {DOCS_NAV_GROUPS.map((group) => (
        <div className="docs-nav-group" key={group.title}>
          <div className="docs-nav-heading">{docs.groups[group.title]}</div>
          <ul>
            {group.items.map((item) => {
              const active = pathname === item.href;
              const label = item.slug
                ? docs.entries[item.slug as keyof typeof docs.entries]?.navLabel ?? item.label
                : docs.sidebar.overview;
              return (
                <li key={item.href}>
                  <Link
                    href={item.href}
                    className={active ? 'docs-nav-link is-active' : 'docs-nav-link'}
                    aria-current={active ? 'page' : undefined}
                    onClick={onNavigate}
                  >
                    {label}
                  </Link>
                </li>
              );
            })}
          </ul>
        </div>
      ))}

      <div className="docs-nav-group docs-nav-group--meta">
        <div className="docs-nav-heading">{docs.sidebar.community}</div>
        <ul>
          <li>
            <a
              href={`${REPO_URL}/issues`}
              className="docs-nav-link docs-nav-link--ext"
              target="_blank"
              rel="noopener noreferrer"
              onClick={onNavigate}
            >
              <span>{docs.sidebar.issues}</span>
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
              <span>{docs.sidebar.pullRequests}</span>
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
              <span>{docs.sidebar.changelog}</span>
              <svg className="ic docs-ext-ic" aria-hidden="true">
                <use href="#i-external" />
              </svg>
            </a>
          </li>
        </ul>
      </div>
    </nav>
  );
});

export function DocsSidebar() {
  return <SidebarNav />;
}

export function DocsMobileDrawer() {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const pathname = usePathname();
  const { docs } = useMessages();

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
      aria-label={docs.sidebar.drawerAria}
      {...({ closedby: 'any' } as Record<string, string>)}
    >
      <div className="docs-drawer-sheet">
        <div className="docs-drawer-head">
          <span className="docs-drawer-title">{docs.sidebar.drawerTitle}</span>
          <button
            type="button"
            className="docs-icon-btn"
            aria-label={docs.sidebar.closeNavAria}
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
