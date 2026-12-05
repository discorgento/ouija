// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { NextConfig } from 'next';
import { PHASE_DEVELOPMENT_SERVER } from 'next/constants';

export default function nextConfig(phase: string): NextConfig {
  const isDev = phase === PHASE_DEVELOPMENT_SERVER;

  return {
    ...(isDev
      ? {
          async redirects() {
            return [
              {
                source: '/',
                destination: '/ouija',
                basePath: false,
                permanent: false,
              },
            ];
          },
        }
      : { output: 'export' }),
    basePath: '/ouija',
    reactStrictMode: true,
    images: {
      unoptimized: true,
    },
  };
}
