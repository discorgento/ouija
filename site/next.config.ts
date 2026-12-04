// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  output: 'export',
  basePath: '/ouija',
  reactStrictMode: true,
  images: {
    unoptimized: true,
  },
};

export default nextConfig;
