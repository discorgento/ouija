// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { NextConfig } from 'next';
import { PHASE_DEVELOPMENT_SERVER } from 'next/constants';

export default function nextConfig(phase: string): NextConfig {
  const isDev = phase === PHASE_DEVELOPMENT_SERVER;

  return {
    ...(isDev ? {} : { output: 'export' }),
    reactStrictMode: true,
    images: {
      unoptimized: true,
    },
    // The build moves the Markdown of each page of the docs from /docs-md/<slug>
    // to /docs/<slug>.md (scripts/sync-assets.mjs); the dev server, which has no
    // build, finds it there by this rewrite.
    ...(isDev
      ? {
          async rewrites() {
            return [{ source: '/docs/:slug.md', destination: '/docs-md/:slug' }];
          },
        }
      : {}),
  };
}
