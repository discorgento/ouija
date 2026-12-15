// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect } from 'react';

export function ScrollToTop() {
  useEffect(() => {
    if (window.location.hash) return;

    const root = document.documentElement;
    const previous = root.style.scrollBehavior;
    const frame = requestAnimationFrame(() => {
      root.style.scrollBehavior = 'auto';
      window.scrollTo(0, 0);
      root.style.scrollBehavior = previous;
    });

    return () => cancelAnimationFrame(frame);
  }, []);

  return null;
}
