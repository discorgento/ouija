// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { CSSProperties } from 'react';

interface WordmarkSvgProps {
  variant: 'nav' | 'hero';
}

export function WordmarkSvg({ variant }: WordmarkSvgProps) {
  const gradId = variant === 'nav' ? 'wmg2' : 'wmg1';
  const cls = variant === 'nav' ? 'wmk sm' : 'wmk';

  return (
    <svg className={cls} viewBox="-2 14 162 84" role="img" aria-label="ouija">
      <defs>
        <linearGradient id={gradId} gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="152" y2="0">
          <stop offset="0" style={{ stopColor: 'var(--wm1)' }} />
          <stop offset=".55" style={{ stopColor: 'var(--wm2)' }} />
          <stop offset="1" style={{ stopColor: 'var(--wm3)' }} />
        </linearGradient>
      </defs>
      <g
        fill="none"
        stroke={`url(#${gradId})`}
        strokeWidth="8.5"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <circle className="st" pathLength={1} style={{ '--i': 0 } as CSSProperties} cx="20" cy="52" r="16" />
        <path
          className="st"
          pathLength={1}
          style={{ '--i': 1 } as CSSProperties}
          d="M48 36 V54 A14 14 0 0 0 76 54 V36 M76 36 V68"
        />
        <path className="st" pathLength={1} style={{ '--i': 2 } as CSSProperties} d="M92 40 V68" />
        <path
          className="st"
          pathLength={1}
          style={{ '--i': 3 } as CSSProperties}
          d="M110 40 V80 A11 11 0 0 1 99 91"
        />
        <circle className="st" pathLength={1} style={{ '--i': 4 } as CSSProperties} cx="136" cy="52" r="16" />
        <path className="st" pathLength={1} style={{ '--i': 5 } as CSSProperties} d="M152 36 V68" />
      </g>
      <circle className="dot" cx="92" cy="22" r="5.6" fill="#c39bff" />
      <circle className="dot" cx="110" cy="22" r="5.6" fill="#8b5cf6" />
    </svg>
  );
}
