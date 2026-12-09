// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import Link from 'next/link';
import type { ReactNode } from 'react';
import { DocsAppBar } from '@/components/docs/DocsAppBar';
import { DocsHeader } from '@/components/docs/DocsHeader';
import { DocsScrollProgress } from '@/components/docs/DocsScrollProgress';
import { DocsSearchDialog } from '@/components/docs/DocsSearchDialog';
import { DocsMobileDrawer, DocsSidebar } from '@/components/docs/DocsSidebar';
import { REPO_URL } from '@/lib/constants';
import { buildSearchIndex } from '@/lib/docs-engine';

export default async function DocsLayout({ children }: { children: ReactNode }) {
  const searchIndex = await buildSearchIndex();

  return (
    <div className="docs-shell">
      <a className="skip-link" href="#docs-content">
        Skip to content
      </a>
      <DocsScrollProgress />
      <DocsHeader />
      <DocsMobileDrawer />
      <DocsSearchDialog items={searchIndex} />

      <div className="docs-frame">
        <aside className="docs-sidebar-col" aria-label="Documentation sidebar">
          <div className="docs-sidebar-sticky">
            <DocsSidebar />
          </div>
        </aside>
        {children}
      </div>

      <footer className="docs-footer">
        <div className="docs-footer-inner">
          <span>ouija documentation · MIT licensed · built by discorgento</span>
          <nav aria-label="Documentation footer">
            <a href="/llms.txt">llms.txt</a>
            <a href="/llms-full.txt">llms-full.txt</a>
            <Link href="/docs/writing-docs">Writing docs</Link>
            <a href={`${REPO_URL}/issues`} target="_blank" rel="noopener noreferrer">
              Issues
            </a>
            <a href={`${REPO_URL}/blob/main/SECURITY.md`} target="_blank" rel="noopener noreferrer">
              Security
            </a>
          </nav>
        </div>
      </footer>
      <DocsAppBar />
    </div>
  );
}
