// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import Link from 'next/link';
import { ASSET_BASE, DOCS_URL, REPO_URL } from '@/lib/constants';
import { FeaturesLink } from './FeaturesLink';
import { ThemeToggle } from './ThemeToggle';
import { WordmarkSvg } from './WordmarkSvg';

export function Header({ home = false }: { home?: boolean }) {
  return (
    <header className="nav">
      <div className="wrap">
        <a className="brand" href={home ? '#top' : '/'}>
          <img src={`${ASSET_BASE}/logo.svg`} alt="" width={24} height={24} />
          <WordmarkSvg variant="nav" />
        </a>
        <nav>
          <FeaturesLink>Features</FeaturesLink>
          <a href={home ? '#files' : '/#files'}>Files</a>
          <a href={home ? '#alerts' : '/#alerts'}>Alerts</a>
          <a href={home ? '#install' : '/#install'}>Install</a>
          <a href={home ? '#keys' : '/#keys'}>Keys</a>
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
