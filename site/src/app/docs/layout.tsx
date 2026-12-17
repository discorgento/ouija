// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { ReactNode } from 'react';
import { SkipLink } from '@/components/SkipLink';
import { DocsAppBar } from '@/components/docs/DocsAppBar';
import { DocsFooter, DocsSidebarAside } from '@/components/docs/DocsChrome';
import { DocsHeader } from '@/components/docs/DocsHeader';
import { DocsScrollProgress } from '@/components/docs/DocsScrollProgress';
import { DocsSearchDialog } from '@/components/docs/DocsSearchDialog';
import { DocsMobileDrawer, DocsSidebar } from '@/components/docs/DocsSidebar';
import { buildSearchIndex } from '@/lib/docs-engine';

export default async function DocsLayout({ children }: { children: ReactNode }) {
  const searchIndex = await buildSearchIndex();

  return (
    <div className="docs-shell">
      <SkipLink href="#docs-content" />
      <DocsScrollProgress />
      <DocsHeader />
      <DocsMobileDrawer />
      <DocsSearchDialog items={searchIndex} />

      <div className="docs-frame">
        <DocsSidebarAside>
          <DocsSidebar />
        </DocsSidebarAside>
        {children}
      </div>

      <DocsFooter />
      <DocsAppBar />
    </div>
  );
}
