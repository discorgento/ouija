// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { localeFromSegment } from '@/lib/i18n';
import { pageMetadata } from '@/lib/metadata';
import { FeaturesView, featuresPage } from '@/views/FeaturesView';

export async function generateMetadata({ params }: PageProps<'/[lang]/features'>): Promise<Metadata> {
  return pageMetadata(featuresPage(localeFromSegment((await params).lang) ?? 'EN_US'));
}

export default FeaturesView;
