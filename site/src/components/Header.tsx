// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import Link from 'next/link';
import type { ReactNode } from 'react';
import { ASSET_BASE, DOCS_URL, REPO_URL } from '@/lib/constants';
import { FeaturesLink } from './FeaturesLink';
import { ThemeToggle } from './ThemeToggle';
import { WordmarkSvg } from './WordmarkSvg';

// A section of the home: a plain anchor on the home itself, and a Link from any
// other page, so going there is a navigation of the app and not a reload.
function HomeSection({ home, id, className, children }: { home: boolean; id: string; className?: string; children: ReactNode }) {
  return home ? (
    <a className={className} href={`#${id}`}>
      {children}
    </a>
  ) : (
    <Link className={className} href={id === 'top' ? '/' : `/#${id}`}>
      {children}
    </Link>
  );
}

export function Header({ home = false }: { home?: boolean }) {
  return (
    <header className="nav">
      <div className="wrap">
        <HomeSection home={home} id="top" className="brand">
          <img src={`${ASSET_BASE}/logo.svg`} alt="" width={24} height={24} />
          <WordmarkSvg variant="nav" />
        </HomeSection>
        <nav>
          <FeaturesLink>Features</FeaturesLink>
          <HomeSection home={home} id="files">
            Files
          </HomeSection>
          <HomeSection home={home} id="alerts">
            Alerts
          </HomeSection>
          <HomeSection home={home} id="install">
            Install
          </HomeSection>
          <HomeSection home={home} id="keys">
            Keys
          </HomeSection>
          <Link className="keep" href={DOCS_URL}>
            Docs
          </Link>
          <a className="keep nav-ext" href={REPO_URL} target="_blank" rel="noopener noreferrer">
            <span>GitHub</span>
            <svg className="ic nav-ext-ic" aria-hidden="true">
              <use href="#i-external" />
            </svg>
          </a>
        </nav>
        <ThemeToggle variant="header" />
      </div>
    </header>
  );
}
