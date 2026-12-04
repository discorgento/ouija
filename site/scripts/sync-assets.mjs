// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { copyFileSync, cpSync, existsSync, mkdirSync, readFileSync, rmSync, symlinkSync } from 'node:fs';
import { createServer } from 'node:http';
import { extname, join, resolve } from 'node:path';

const mode = process.argv[2];
const siteDir = resolve(import.meta.dirname, '..');
const repoAssets = resolve(siteDir, '..', 'assets');
const devAssetsLink = join(siteDir, 'public', 'assets');
const srcFontsDir = join(siteDir, 'src', 'fonts');
const distDir = join(siteDir, 'dist');

function syncFonts() {
  mkdirSync(srcFontsDir, { recursive: true });
  cpSync(join(repoAssets, 'fonts'), srcFontsDir, { recursive: true });
}

if (mode === 'dev') {
  syncFonts();
  if (!existsSync(devAssetsLink)) {
    symlinkSync(repoAssets, devAssetsLink, 'dir');
  }
} else if (mode === 'clean-dev') {
  rmSync(devAssetsLink, { recursive: true, force: true });
  syncFonts();
} else if (mode === 'dist') {
  mkdirSync(join(distDir, 'assets', 'fonts'), { recursive: true });
  mkdirSync(join(distDir, 'assets', 'screens'), { recursive: true });
  mkdirSync(join(distDir, 'assets', 'sounds'), { recursive: true });

  copyFileSync(join(siteDir, 'public', '404.html'), join(distDir, '404.html'));
  copyFileSync(join(repoAssets, 'logo.svg'), join(distDir, 'assets', 'logo.svg'));
  copyFileSync(join(repoAssets, 'social.png'), join(distDir, 'assets', 'social.png'));
  cpSync(join(repoAssets, 'fonts'), join(distDir, 'assets', 'fonts'), { recursive: true });
  cpSync(join(repoAssets, 'screens'), join(distDir, 'assets', 'screens'), { recursive: true });
  cpSync(join(repoAssets, 'sounds'), join(distDir, 'assets', 'sounds'), { recursive: true });
} else if (mode === 'preview') {
  const BASE = '/ouija';
  const MIME = {
    '.html': 'text/html; charset=utf-8',
    '.js': 'text/javascript; charset=utf-8',
    '.css': 'text/css; charset=utf-8',
    '.svg': 'image/svg+xml',
    '.png': 'image/png',
    '.avif': 'image/avif',
    '.woff2': 'font/woff2',
    '.mp3': 'audio/mpeg',
    '.xml': 'application/xml; charset=utf-8',
    '.txt': 'text/plain; charset=utf-8',
    '.json': 'application/json; charset=utf-8',
  };

  const port = Number(process.env.PORT || 4173);
  const server = createServer((req, res) => {
    const rawUrl = (req.url || '/').split('?')[0];
    if (rawUrl === '/' || rawUrl === BASE) {
      res.writeHead(302, { Location: `${BASE}/` });
      res.end();
      return;
    }
    if (!rawUrl.startsWith(`${BASE}/`)) {
      res.writeHead(404, { 'Content-Type': 'text/html; charset=utf-8' });
      res.end(readFileSync(join(distDir, '404.html')));
      return;
    }

    const rel = decodeURIComponent(rawUrl.slice(`${BASE}/`.length));
    const candidate = rel === '' ? 'index.html' : rel;
    let filePath = resolve(distDir, candidate);
    if (!filePath.startsWith(distDir)) {
      res.writeHead(403);
      res.end();
      return;
    }
    if (!existsSync(filePath) && existsSync(`${filePath}.html`)) {
      filePath = `${filePath}.html`;
    }
    if (!existsSync(filePath)) {
      res.writeHead(404, { 'Content-Type': 'text/html; charset=utf-8' });
      res.end(readFileSync(join(distDir, '404.html')));
      return;
    }

    const type = MIME[extname(filePath).toLowerCase()] || 'application/octet-stream';
    res.writeHead(200, { 'Content-Type': type });
    res.end(readFileSync(filePath));
  });

  server.listen(port, () => {
    console.log(`Preview running at http://localhost:${port}${BASE}/`);
  });
} else {
  console.error('Usage: sync-assets.mjs <dev|clean-dev|dist|preview>');
  process.exit(1);
}
