// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { usePathname } from 'next/navigation';
import { useEffect } from 'react';

export function DocsScrollProgress() {
  const pathname = usePathname();

  useEffect(() => {
    const root = document.documentElement;
    let maxScroll = 0;

    const update = () => {
      const ratio = maxScroll > 0 ? Math.min(1, Math.max(0, window.scrollY / maxScroll)) : 0;
      root.style.setProperty('--docs-scroll-progress', String(ratio));
    };

    const measure = () => {
      maxScroll = document.documentElement.scrollHeight - window.innerHeight;
      update();
    };

    window.addEventListener('scroll', update, { passive: true });
    window.addEventListener('resize', measure);
    window.addEventListener('load', measure);

    let ro: ResizeObserver | null = null;
    if ('ResizeObserver' in window) {
      ro = new ResizeObserver(measure);
      ro.observe(document.body);
    }

    measure();

    return () => {
      window.removeEventListener('scroll', update);
      window.removeEventListener('resize', measure);
      window.removeEventListener('load', measure);
      ro?.disconnect();
    };
  }, [pathname]);

  return <div className="docs-progress docs-progress--top" aria-hidden="true" />;
}
