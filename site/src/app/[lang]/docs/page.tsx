// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { localeFromSegment } from '@/lib/i18n';
import { pageMetadata } from '@/lib/metadata';
import { DocsHubView, docsHubPage } from '@/views/DocsHubView';

export async function generateMetadata({ params }: PageProps<'/[lang]/docs'>): Promise<Metadata> {
  return pageMetadata(docsHubPage(localeFromSegment((await params).lang) ?? 'EN_US'));
}

export default DocsHubView;
