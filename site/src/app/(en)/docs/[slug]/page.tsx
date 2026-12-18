// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/metadata';
import { DocView, docPage, docSlugs } from '@/views/DocView';

export const dynamicParams = false;

export const generateStaticParams = docSlugs;

export async function generateMetadata({ params }: PageProps<'/docs/[slug]'>): Promise<Metadata> {
  const page = await docPage('EN_US', (await params).slug);
  return page ? pageMetadata(page) : { title: 'Not found — ouija docs' };
}

export default async function DocPage({ params }: PageProps<'/docs/[slug]'>) {
  return <DocView slug={(await params).slug} locale="EN_US" />;
}
