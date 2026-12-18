// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { expect, test } from '@playwright/test';

// The browser may drop the pixels of a canvas (GPU memory pressure, a tab left
// long in the background) and tell the page with `contextrestored`. A canvas at
// rest draws nothing more on its own, so it must answer that event.

const CANVASES = ['.ghost canvas', '.wm canvas', 'footer canvas'];

// Still canvases: no animation frame would paint them again by chance.
test.use({ reducedMotion: 'reduce' });

test.beforeEach(async ({ page }) => {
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
});

for (const selector of CANVASES) {
  test(`${selector} is drawn again when its context comes back`, async ({ page }) => {
    await page.goto('/');
    const canvas = page.locator(selector).first();
    await canvas.scrollIntoViewIfNeeded();

    const painted = () =>
      canvas.evaluate((c: HTMLCanvasElement) => {
        const d = c.getContext('2d')!.getImageData(0, 0, c.width, c.height).data;
        let n = 0;
        for (let i = 3; i < d.length; i += 16) if (d[i]) n++;
        return n;
      });

    await expect.poll(painted, { timeout: 10_000 }).toBeGreaterThan(0);
    await page.mouse.move(0, 0);

    // A canvas may draw once more as its font arrives: wait until it settles,
    // so the only thing that can paint it again is the event below.
    await page.evaluate(() => document.fonts.ready);
    let last = -1;
    await expect
      .poll(async () => {
        const now = await painted();
        const settled = now === last;
        last = now;
        return settled;
      })
      .toBe(true);

    // Clear and count in the same task, with no frame between them.
    const left = await canvas.evaluate((c: HTMLCanvasElement) => {
      const ctx = c.getContext('2d')!;
      ctx.setTransform(1, 0, 0, 1, 0, 0);
      ctx.clearRect(0, 0, c.width, c.height);
      return ctx.getImageData(0, 0, c.width, c.height).data.some((v, i) => i % 4 === 3 && v !== 0);
    });
    expect(left).toBe(false);

    await canvas.evaluate((c: HTMLCanvasElement) => c.dispatchEvent(new Event('contextrestored')));

    await expect.poll(painted, { timeout: 3000 }).toBeGreaterThan(0);
  });
}
