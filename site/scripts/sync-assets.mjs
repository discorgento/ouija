// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { copyFileSync, cpSync, existsSync, mkdirSync, readdirSync, readFileSync, renameSync, rmSync, statSync, symlinkSync } from 'node:fs';
import { createServer } from 'node:http';
import { extname, join, resolve } from 'node:path';

const mode = process.argv[2];
const siteDir = resolve(import.meta.dirname, '..');
const repoAssets = resolve(siteDir, '..', 'assets');
const devAssetsLink = join(siteDir, 'public', 'assets');
const srcFontsDir = join(siteDir, 'src', 'fonts');
const distDir = join(siteDir, 'dist');

// The Markdown copy of a page of the docs is built at /docs-md/<slug>, since
// the app cannot hold a route named [slug].md beside the page [slug]: move each
// one to /docs/<slug>.md, beside its page. The other pages have a route of
// their own name (src/app/features.md) and need nothing here.
//
// A language other than English has its pages under its prefix (/pt-br), and
// so its copies: /pt-br/docs-md/<slug> goes to /pt-br/docs/<slug>.md, and the
// copy of its home, built at /pt-br/index.md, to /pt-br.md, the address of the
// home with .md at the end.
function placeDocsMarkdown() {
  const place = (root) => {
    const built = join(root, 'docs-md');
    for (const slug of readdirSync(built)) {
      renameSync(join(built, slug), join(root, 'docs', `${slug}.md`));
    }
    rmSync(built, { recursive: true });
  };
  place(distDir);
  for (const entry of readdirSync(distDir, { withFileTypes: true })) {
    const root = join(distDir, entry.name);
    if (!entry.isDirectory() || !existsSync(join(root, 'docs-md'))) continue;
    place(root);
    renameSync(join(root, 'index.md'), join(distDir, `${entry.name}.md`));
  }
}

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
  copyFileSync(join(repoAssets, 'workspace.gif'), join(distDir, 'assets', 'workspace.gif'));
  cpSync(join(repoAssets, 'fonts'), join(distDir, 'assets', 'fonts'), { recursive: true });
  cpSync(join(repoAssets, 'screens'), join(distDir, 'assets', 'screens'), { recursive: true });
  cpSync(join(repoAssets, 'sounds'), join(distDir, 'assets', 'sounds'), { recursive: true });
  placeDocsMarkdown();
} else if (mode === 'preview') {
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
    '.md': 'text/markdown; charset=utf-8',
    '.json': 'application/json; charset=utf-8',
  };

  const port = Number(process.env.PORT || 4173);
  const server = createServer((req, res) => {
    const rawUrl = (req.url || '/').split('?')[0];
    const rel = decodeURIComponent(rawUrl.slice(1)).replace(/\/+$/, '');
    const candidate = rel === '' ? 'index.html' : rel;
    let filePath = resolve(distDir, candidate);
    if (!filePath.startsWith(distDir)) {
      res.writeHead(403);
      res.end();
      return;
    }
    const isDir = existsSync(filePath) && statSync(filePath).isDirectory();
    if ((!existsSync(filePath) || isDir) && existsSync(`${filePath}.html`)) {
      filePath = `${filePath}.html`;
    } else if (isDir && existsSync(join(filePath, 'index.html'))) {
      filePath = join(filePath, 'index.html');
    }
    if (!existsSync(filePath) || statSync(filePath).isDirectory()) {
      res.writeHead(404, { 'Content-Type': 'text/html; charset=utf-8' });
      res.end(readFileSync(join(distDir, '404.html')));
      return;
    }

    const type = MIME[extname(filePath).toLowerCase()] || 'application/octet-stream';
    res.writeHead(200, { 'Content-Type': type });
    res.end(readFileSync(filePath));
  });

  server.listen(port, () => {
    console.log(`Preview running at http://localhost:${port}/`);
  });
} else {
  console.error('Usage: sync-assets.mjs <dev|clean-dev|dist|preview>');
  process.exit(1);
}
