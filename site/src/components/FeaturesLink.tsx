// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import type { AnchorHTMLAttributes, ReactNode } from 'react';

type Props = Omit<AnchorHTMLAttributes<HTMLAnchorElement>, 'href'> & {
  children: ReactNode;
};

export function FeaturesLink({ children, onClick, ...props }: Props) {
  const pathname = usePathname();
  const current = pathname === '/features';

  return (
    <Link
      href="/features"
      scroll={false}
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
