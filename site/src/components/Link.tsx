// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import NextLink from 'next/link';
import type { ComponentProps } from 'react';
import { useLocalizePath } from '@/lib/i18n';

/**
 * next/link, with the address of a page of the site turned into its address
 * in the page's language: on /pt-br, href="/docs/install" goes to
 * /pt-br/docs/install. Use it for every link inside the site.
 */
export function Link({ href, ...props }: ComponentProps<typeof NextLink>) {
  const localize = useLocalizePath();
  return <NextLink href={typeof href === 'string' ? localize(href) : href} {...props} />;
}
