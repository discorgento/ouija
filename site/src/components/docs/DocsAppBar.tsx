// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { memo } from 'react';
import { REPO_URL } from '@/lib/constants';
import { useMessages } from '@/lib/i18n';
import { LanguageSwitcher } from '../LanguageSwitcher';
import { ThemeToggle } from '../ThemeToggle';

export const DocsAppBar = memo(function DocsAppBar() {
  const pathname = usePathname() || '/docs';
  const onDocs = pathname === '/docs' || pathname.startsWith('/docs/');
  const { docs } = useMessages();

  return (
    <nav className="appbar docs-appbar" aria-label={docs.appbar.navAria}>
      <div className="docs-progress docs-progress--appbar" aria-hidden="true" />
      <Link href="/" className="docs-appbar-back" aria-label={docs.appbar.backAria}>
        <svg className="ic" aria-hidden="true">
          <use href="#i-arrow-left" />
        </svg>
        {docs.appbar.back}
      </Link>

      <button
        type="button"
        className="abtn docs-appbar-menu"
        aria-label={docs.appbar.menuAria}
        onClick={() => window.dispatchEvent(new CustomEvent('ouija-docs-drawer-open'))}
      >
        <svg className="ic" aria-hidden="true">
          <use href="#i-menu" />
        </svg>
        {docs.appbar.menu}
      </button>

      <button
        type="button"
        className="abtn"
        aria-label={docs.appbar.searchAria}
        onClick={() => window.dispatchEvent(new CustomEvent('ouija-docs-search-open'))}
      >
        <svg className="ic" aria-hidden="true">
          <use href="#i-search" />
        </svg>
        {docs.appbar.search}
      </button>

      <Link
        href="/docs"
        className={onDocs ? 'on' : undefined}
        aria-current={pathname === '/docs' ? 'page' : undefined}
      >
        <svg className="ic" aria-hidden="true">
          <use href="#i-book" />
        </svg>
        {docs.appbar.docs}
      </Link>

      <a href={REPO_URL} target="_blank" rel="noopener noreferrer">
        <svg className="ic" aria-hidden="true">
          <use href="#i-code" />
        </svg>
        {docs.appbar.github}
      </a>

      <LanguageSwitcher variant="appbar" />
      <ThemeToggle variant="appbar" />
    </nav>
  );
});
