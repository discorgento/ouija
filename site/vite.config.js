// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { copyFileSync, cpSync, mkdirSync, readFileSync } from 'node:fs';
import { defineConfig } from 'vite';

// The 404 page is served from any depth, so it names the logo and the fonts by their absolute
// path under the base. They are copied into the build so `vite preview` shows the same page
// that Pages does; the workflow publishes the rest of `assets/` (the README images) itself.
const sharedAssets = {
  name: 'copy-shared-assets',
  apply: 'build',
  closeBundle() {
    mkdirSync('dist/assets/fonts', { recursive: true });
    copyFileSync('../assets/logo.svg', 'dist/assets/logo.svg');
    cpSync('../assets/fonts', 'dist/assets/fonts', { recursive: true });
  },
};

// GitHub Pages answers a page that does not exist with 404.html and a 404 status, where Vite's
// dev and preview servers fall back to the home page. This makes both behave like Pages.
const BASE = '/ouija/';
function notFound(file) {
  return (req, res, next) => {
    const url = (req.url || '').split('?')[0];
    if (!url.startsWith(BASE) || !/text\/html/.test(req.headers.accept || '')) return next();
    const rel = url.slice(BASE.length);
    if (rel === '' || rel === 'index.html' || rel === '404.html') return next();
    if (/\.[a-z0-9]+$/i.test(rel) && !rel.endsWith('.html')) return next();
    res.statusCode = 404;
    res.setHeader('Content-Type', 'text/html; charset=utf-8');
    res.end(readFileSync(file));
  };
}
const pagesNotFound = {
  name: 'pages-not-found',
  configureServer: (server) => { server.middlewares.use(notFound('public/404.html')); },
  configurePreviewServer: (server) => { server.middlewares.use(notFound('dist/404.html')); },
};

// The landing page, served at /ouija/ in dev, in preview and on Pages alike. `assets/` at the
// repo root (the screenshots, the fonts, the sounds) is reached through the `site/assets`
// symlink; what the page references is hashed into `static/`.
export default defineConfig({
  base: '/ouija/',
  publicDir: 'public',
  plugins: [sharedAssets, pagesNotFound],
  server: { fs: { allow: ['..'] } },
  build: {
    outDir: 'dist',
    emptyOutDir: true,
    assetsDir: 'static',
    assetsInlineLimit: 0,
    modulePreload: { polyfill: false },
    target: 'es2020',
  },
});
