// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { NextConfig } from 'next';
import { PHASE_DEVELOPMENT_SERVER } from 'next/constants';

export default function nextConfig(phase: string): NextConfig {
  const isDev = phase === PHASE_DEVELOPMENT_SERVER;

  return {
    ...(isDev ? {} : { output: 'export' }),
    reactStrictMode: true,
    // Each language has its own root layout (app/(en), app/[lang]), so the
    // 404 is its own document: app/global-not-found.tsx.
    experimental: {
      globalNotFound: true,
    },
    images: {
      unoptimized: true,
    },
    // The build moves the Markdown of each page of the docs from /docs-md/<slug>
    // to /docs/<slug>.md (scripts/sync-assets.mjs); the dev server, which has no
    // build, finds it there by these rewrites, as for each language (/pt-br.md,
    // /pt-br/docs/<slug>.md).
    ...(isDev
      ? {
          async rewrites() {
            return [
              { source: '/docs/:slug.md', destination: '/docs-md/:slug' },
              { source: '/:lang/docs/:slug.md', destination: '/:lang/docs-md/:slug' },
              { source: '/:lang.md', destination: '/:lang/index.md' },
            ];
          },
        }
      : {}),
  };
}
