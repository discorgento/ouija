// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// The pages in English, at the root of the site. The other languages have
// their own root layout in [lang]; see lib/i18n/routing.ts.

import type { Metadata } from 'next';
import { RootDocument, baseMetadata } from '@/app/_shell/RootDocument';

export { viewport } from '@/app/_shell/RootDocument';

export const metadata: Metadata = baseMetadata;

export default function EnglishLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <RootDocument locale="EN_US">{children}</RootDocument>;
}
