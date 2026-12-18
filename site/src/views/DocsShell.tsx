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
import type { Locale } from '@/lib/i18n';

/** The frame of every page of the docs: header, sidebar, search and footer. */
export async function DocsShell({ locale, children }: { locale: Locale; children: ReactNode }) {
  const searchIndex = await buildSearchIndex(locale);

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
