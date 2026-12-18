// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// Each language has its own root layout, so a 404 has none to borrow. The
// export ships public/404.html in its place (scripts/sync-assets.mjs); this
// page is what the dev server shows.

import type { Metadata } from 'next';
import Link from 'next/link';

export const metadata: Metadata = {
  title: 'ouija: page not found',
  robots: { index: false },
};

export default function GlobalNotFound() {
  return (
    <html lang="en">
      <body>
        <h1>404</h1>
        <p>
          This page does not exist. <Link href="/">Back to ouija</Link>
        </p>
      </body>
    </html>
  );
}
