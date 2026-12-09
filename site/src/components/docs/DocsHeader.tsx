// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Link from 'next/link';
import { ASSET_BASE, REPO_URL } from '@/lib/constants';
import { useOsStore } from '@/lib/os-store';
import { ThemeToggle } from '../ThemeToggle';
import { WordmarkSvg } from '../WordmarkSvg';

export function DocsHeader() {
  const { detectedOs } = useOsStore();
  const shortcutLabel = detectedOs === 'mac' ? '⌘K' : 'Ctrl K';

  const openSearch = () => {
    window.dispatchEvent(new CustomEvent('ouija-docs-search-open'));
  };

  const openDrawer = () => {
    window.dispatchEvent(new CustomEvent('ouija-docs-drawer-open'));
  };

  return (
    <header className="docs-header">
      <div className="docs-header-inner">
        <div className="docs-header-left">
          <button
            type="button"
            className="docs-icon-btn docs-menu-trigger"
            aria-label="Open documentation navigation"
            onClick={openDrawer}
          >
            <svg className="ic" aria-hidden="true">
              <use href="#i-menu" />
            </svg>
          </button>
          <Link
            className="brand"
            href="/"
            scroll={false}
            onClick={() => window.scrollTo({ top: 0, behavior: 'instant' })}
          >
            <img src={`${ASSET_BASE}/logo.svg`} alt="" width={24} height={24} />
            <WordmarkSvg variant="nav" />
          </Link>
          <span className="docs-header-sep" aria-hidden="true">
            /
          </span>
          <Link className="docs-header-section" href="/docs">
            Docs
          </Link>
        </div>

        <button
          type="button"
          className="docs-search-trigger"
          aria-label="Search documentation"
          onClick={openSearch}
        >
          <svg className="ic" aria-hidden="true">
            <use href="#i-search" />
          </svg>
          <span>Search docs…</span>
          <kbd className="docs-kbd docs-search-hint">{shortcutLabel}</kbd>
        </button>

        <div className="docs-header-right">
          <nav className="docs-header-links" aria-label="Global">
            <Link href="/">Home</Link>
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer">
              GitHub
            </a>
          </nav>
          <ThemeToggle variant="header" />
        </div>
      </div>
    </header>
  );
}
