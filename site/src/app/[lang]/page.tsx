// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { localeFromSegment } from '@/lib/i18n';
import { pageMetadata } from '@/lib/metadata';
import { HomeView, homePage } from '@/views/HomeView';

export async function generateMetadata({ params }: PageProps<'/[lang]'>): Promise<Metadata> {
  return pageMetadata(homePage(localeFromSegment((await params).lang) ?? 'EN_US'));
}

export default HomeView;
