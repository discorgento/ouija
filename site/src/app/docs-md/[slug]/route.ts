// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { DOCS_ENTRIES } from '@/lib/docs-manifest';
import { docPageMarkdown, markdownResponse } from '@/lib/markdown';

export const dynamic = 'force-static';
export const dynamicParams = false;

export function generateStaticParams(): Array<{ slug: string }> {
  return DOCS_ENTRIES.map((entry) => ({ slug: entry.slug }));
}

export async function GET(_request: Request, { params }: { params: Promise<{ slug: string }> }) {
  const { slug } = await params;
  const body = docPageMarkdown(slug);
  if (!body) return new Response('Not found', { status: 404 });
  return markdownResponse(body);
}
