// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { expect, test, type Page } from '@playwright/test';

// An HTML page kept from an earlier deploy asks for chunks the current one no
// longer has. These tests answer 404 for chunks the way GitHub Pages does then.

async function preparePage(page: Page) {
  await page.addInitScript(() => {
    try {
      sessionStorage.setItem('ouija-booted', '1');
    } catch {
      // ignore
    }
  });
  await page.route('https://api.github.com/**', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ stargazers_count: 42, tag_name: 'v0.30.1' }),
    }),
  );
}

function countDocumentLoads(page: Page): { n: number } {
  const loads = { n: 0 };
  page.on('request', (req) => {
    if (req.resourceType() === 'document') loads.n++;
  });
  return loads;
}

const hydrated = (page: Page) => page.locator('.os.mine');

test.describe('a page from an earlier deploy', () => {
  test('reloads once when a chunk is gone, and the page comes to life', async ({ page }) => {
    await preparePage(page);
    const loads = countDocumentLoads(page);
    let failed = 0;
    await page.route('**/_next/static/chunks/*.js', (route) => {
      if (failed === 0) {
        failed++;
        return route.fulfill({ status: 404, body: 'Not Found' });
      }
      return route.continue();
    });

    await page.goto('/');

    await expect(hydrated(page)).toHaveCount(1);
    expect(failed).toBe(1);
    expect(loads.n).toBe(2);
  });

  for (const consent of ['granted', 'denied'] as const) {
    test(`reports the reload to analytics only with consent (${consent})`, async ({ page }) => {
      await preparePage(page);
      await page.addInitScript((c) => localStorage.setItem('ouija-analytics', c), consent);
      await page.route('https://www.googletagmanager.com/**', (route) =>
        route.fulfill({ status: 200, contentType: 'text/javascript', body: '' }),
      );
      let failed = 0;
      await page.route('**/_next/static/chunks/*.js', (route) => {
        if (failed === 0) {
          failed++;
          return route.fulfill({ status: 404, body: 'Not Found' });
        }
        return route.continue();
      });

      await page.goto('/');
      await expect(hydrated(page)).toHaveCount(1);

      const reported = () =>
        page.evaluate(() =>
          ((window as unknown as { dataLayer?: Record<string, unknown>[] }).dataLayer ?? []).filter(
            (e) => e.event === 'stale_build_reload',
          ),
        );
      if (consent === 'granted') {
        await expect.poll(reported).toEqual([{ event: 'stale_build_reload', stale_reload_cause: expect.any(String) }]);
      } else {
        await page.waitForTimeout(500);
        expect(await reported()).toEqual([]);
      }
      expect(await page.evaluate(() => sessionStorage.getItem('ouija-stale-reloaded'))).toBeNull();
    });
  }

  test('reloads only once when the chunk stays gone', async ({ page }) => {
    await preparePage(page);
    const loads = countDocumentLoads(page);
    await page.route('**/_next/static/chunks/*.js', (route, req) =>
      /turbopack-/.test(req.url()) ? route.fulfill({ status: 404, body: 'Not Found' }) : route.continue(),
    );

    await page.goto('/');
    await page.waitForLoadState('load');
    await page.waitForTimeout(1500);

    expect(loads.n).toBe(2);
  });

  test('a chunk that fails after the page loaded does not reload it', async ({ page }) => {
    await preparePage(page);
    const loads = countDocumentLoads(page);
    await page.route('**/_next/static/chunks/gone-*.js', (route) =>
      route.fulfill({ status: 404, body: 'Not Found' }),
    );

    await page.goto('/');
    await expect(hydrated(page)).toHaveCount(1);
    await page.evaluate(
      () =>
        new Promise<void>((resolve) => {
          const s = document.createElement('script');
          s.src = '/_next/static/chunks/gone-lazy.js';
          s.onerror = () => resolve();
          document.head.appendChild(s);
        }),
    );
    await page.waitForTimeout(1000);

    expect(loads.n).toBe(1);
    await expect(hydrated(page)).toHaveCount(1);
  });
});
