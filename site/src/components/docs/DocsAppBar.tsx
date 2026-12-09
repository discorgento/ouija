// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { REPO_URL } from '@/lib/constants';
import { ThemeToggle } from '../ThemeToggle';

export function DocsAppBar() {
  const pathname = usePathname() || '/docs';
  const onDocs = pathname === '/docs' || pathname.startsWith('/docs/');

  return (
    <nav className="appbar docs-appbar" aria-label="Documentation navigation">
      <div className="docs-progress docs-progress--appbar" aria-hidden="true" />
      <Link href="/" className="docs-appbar-back" aria-label="Back to home">
        <svg className="ic" aria-hidden="true">
          <use href="#i-arrow-left" />
        </svg>
        Back
      </Link>

      <button
        type="button"
        className="abtn docs-appbar-menu"
        aria-label="Open documentation menu"
        onClick={() => window.dispatchEvent(new CustomEvent('ouija-docs-drawer-open'))}
      >
        <svg className="ic" aria-hidden="true">
          <use href="#i-menu" />
        </svg>
        Menu
      </button>

      <button
        type="button"
        className="abtn"
        aria-label="Search documentation"
        onClick={() => window.dispatchEvent(new CustomEvent('ouija-docs-search-open'))}
      >
        <svg className="ic" aria-hidden="true">
          <use href="#i-search" />
        </svg>
        Search
      </button>

      <Link
        href="/docs"
        className={onDocs ? 'on' : undefined}
        aria-current={pathname === '/docs' ? 'page' : undefined}
      >
        <svg className="ic" aria-hidden="true">
          <use href="#i-book" />
        </svg>
        Docs
      </Link>

      <a href={REPO_URL} target="_blank" rel="noopener noreferrer">
        <svg className="ic" aria-hidden="true">
          <use href="#i-code" />
        </svg>
        GitHub
      </a>

      <ThemeToggle variant="appbar" />
    </nav>
  );
}
