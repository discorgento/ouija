// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import Link from 'next/link';
import { ASSET_BASE, DOCS_URL, REPO_URL } from '@/lib/constants';
import { ThemeToggle } from './ThemeToggle';
import { WordmarkSvg } from './WordmarkSvg';

export function Header() {
  return (
    <header className="nav">
      <div className="wrap">
        <a className="brand" href="#top">
          <img src={`${ASSET_BASE}/logo.svg`} alt="" width={24} height={24} />
          <WordmarkSvg variant="nav" />
        </a>
        <nav>
          <a href="#features">Features</a>
          <a href="#files">Files</a>
          <a href="#alerts">Alerts</a>
          <a href="#install">Install</a>
          <a href="#keys">Keys</a>
          <Link className="keep" href={DOCS_URL}>
            Docs
          </Link>
          <a className="keep" href={REPO_URL}>
            GitHub
          </a>
        </nav>
        <ThemeToggle variant="header" />
      </div>
    </header>
  );
}
