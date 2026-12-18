// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { localeFromSegment } from '@/lib/i18n';
import { DocsShell } from '@/views/DocsShell';

export default async function DocsLayout({ children, params }: LayoutProps<'/[lang]/docs'>) {
  const locale = localeFromSegment((await params).lang) ?? 'EN_US';
  return <DocsShell locale={locale}>{children}</DocsShell>;
}
