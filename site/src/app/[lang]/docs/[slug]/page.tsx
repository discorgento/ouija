// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { localeFromSegment } from '@/lib/i18n';
import { pageMetadata } from '@/lib/metadata';
import { DocView, docPage, docSlugs } from '@/views/DocView';

export const dynamicParams = false;

export const generateStaticParams = docSlugs;

export async function generateMetadata({
  params,
}: PageProps<'/[lang]/docs/[slug]'>): Promise<Metadata> {
  const { lang, slug } = await params;
  const page = await docPage(localeFromSegment(lang) ?? 'EN_US', slug);
  return page ? pageMetadata(page) : { title: 'Not found — ouija docs' };
}

export default async function DocPage({ params }: PageProps<'/[lang]/docs/[slug]'>) {
  const { lang, slug } = await params;
  return <DocView slug={slug} locale={localeFromSegment(lang) ?? 'EN_US'} />;
}
