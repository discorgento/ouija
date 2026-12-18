// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import { memo, type ReactNode } from 'react';
import { ASSET_BASE, DOCS_URL, REPO_URL } from '@/lib/constants';
import { useMessages } from '@/lib/i18n';
import { FeaturesLink } from './FeaturesLink';
import { LanguageSwitcher } from './LanguageSwitcher';
import { ThemeToggle } from './ThemeToggle';
import { WordmarkSvg } from './WordmarkSvg';

// A section of the home: a plain anchor on the home itself, and a Link from any
// other page, so going there is a navigation of the app and not a reload.
function HomeSection({
  home,
  id,
  className,
  children,
}: {
  home: boolean;
  id: string;
  className?: string;
  children: ReactNode;
}) {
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

export const Header = memo(function Header({ home = false }: { home?: boolean }) {
  const { nav } = useMessages();

  return (
    <header className="nav">
      <div className="wrap">
        <HomeSection home={home} id="top" className="brand">
          <img src={`${ASSET_BASE}/logo.svg`} alt="" width={24} height={24} />
          <WordmarkSvg variant="nav" />
        </HomeSection>
        <nav>
          <FeaturesLink>{nav.features}</FeaturesLink>
          <HomeSection home={home} id="files">
            {nav.files}
          </HomeSection>
          <HomeSection home={home} id="alerts">
            {nav.alerts}
          </HomeSection>
          <HomeSection home={home} id="install">
            {nav.install}
          </HomeSection>
          <HomeSection home={home} id="keys">
            {nav.keys}
          </HomeSection>
          <Link className="keep" href={DOCS_URL}>
            {nav.docs}
          </Link>
          <a className="keep nav-ext" href={REPO_URL} target="_blank" rel="noopener noreferrer">
            <span>{nav.github}</span>
            <svg className="ic nav-ext-ic" aria-hidden="true">
              <use href="#i-external" />
            </svg>
          </a>
        </nav>
        <div className="nav-actions">
          <LanguageSwitcher variant="header" />
          <ThemeToggle variant="header" />
        </div>
      </div>
    </header>
  );
});
