// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { Link } from '@/components/Link';
import type { AnchorHTMLAttributes, ReactNode } from 'react';
import { usePagePath } from '@/lib/i18n';

type Props = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & {
  children: ReactNode;
};

export function FeaturesLink({ children, onClick, ...props }: Props) {
  const pathname = usePagePath();
  const current = pathname === '/features';

  return (
    <Link
      href="/features"
      aria-current={current ? 'page' : undefined}
      onClick={(event) => {
        onClick?.(event);
        if (!event.defaultPrevented && current) {
          event.preventDefault();
        }
      }}
      {...props}
    >
      {children}
    </Link>
  );
}
