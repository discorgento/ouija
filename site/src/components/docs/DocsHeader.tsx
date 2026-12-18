// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import { memo } from 'react';
import { ASSET_BASE, REPO_URL } from '@/lib/constants';
import { useMessages } from '@/lib/i18n';
import { useOsStore } from '@/lib/os-store';
import { LanguageSwitcher } from '../LanguageSwitcher';
import { ThemeToggle } from '../ThemeToggle';
import { WordmarkSvg } from '../WordmarkSvg';

export const DocsHeader = memo(function DocsHeader() {
  const { detectedOs } = useOsStore();
  const { docs } = useMessages();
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
            aria-label={docs.header.openNavAria}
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
            {docs.header.docs}
          </Link>
        </div>

        <button
          type="button"
          className="docs-search-trigger"
          aria-label={docs.header.searchAria}
          onClick={openSearch}
        >
          <svg className="ic" aria-hidden="true">
            <use href="#i-search" />
          </svg>
          <span>{docs.header.searchPlaceholder}</span>
          <kbd className="docs-kbd docs-search-hint">{shortcutLabel}</kbd>
        </button>

        <div className="docs-header-right">
          <nav className="docs-header-links" aria-label={docs.header.globalNavAria}>
            <Link href="/">{docs.header.home}</Link>
            <a href={REPO_URL} target="_blank" rel="noopener noreferrer">
              {docs.header.github}
            </a>
          </nav>
          <div className="nav-actions">
            <LanguageSwitcher variant="header" />
            <ThemeToggle variant="header" />
          </div>
        </div>
      </div>
    </header>
  );
});
