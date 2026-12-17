// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { expect, test, type Page } from '@playwright/test';

function trackRuntimeErrors(page: Page): string[] {
  const errors: string[] = [];
  page.on('pageerror', (err) => {
    errors.push(`pageerror: ${err.message}`);
  });
  page.on('console', (msg) => {
    if (msg.type() === 'error') {
      errors.push(`console.error: ${msg.text()}`);
    }
  });
  return errors;
}

/** Skip boot splash and stub external GitHub API calls for deterministic tests. */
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

test.describe('site i18n auto-detection, fallback, and switching', () => {
  test.describe('browser locale auto-detection & EN_US fallback', () => {
    test('auto-detects pt-BR as PT_BR', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'pt-BR' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/');
      await expect(page.locator('html')).toHaveAttribute('lang', 'pt-BR');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'PT_BR');
      await expect(page.locator('header.nav .lbtn .lcode')).toHaveText('PT');
      await expect(page.locator('.hero .tag')).toContainText('invocação de agentes');
      await expect(page.locator('#faq h2')).toHaveText('Pergunte ao tabuleiro.');

      expect(errors).toEqual([]);
      await context.close();
    });

    test('auto-detects es-ES as ES_ES', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'es-ES' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/');
      await expect(page.locator('html')).toHaveAttribute('lang', 'es-ES');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(page.locator('header.nav .lbtn .lcode')).toHaveText('ES');
      await expect(page.locator('.hero .tag')).toContainText('invocación de agentes');
      await expect(page.locator('#faq h2')).toHaveText('Pregunta al tablero.');

      expect(errors).toEqual([]);
      await context.close();
    });

    test('auto-detects regional Spanish (es-MX) as ES_ES', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'es-MX' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/');
      await expect(page.locator('html')).toHaveAttribute('lang', 'es-ES');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(page.locator('header.nav .lbtn .lcode')).toHaveText('ES');

      expect(errors).toEqual([]);
      await context.close();
    });

    test('auto-detects en-US as EN_US', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'en-US' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/');
      await expect(page.locator('html')).toHaveAttribute('lang', 'en-US');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'EN_US');
      await expect(page.locator('header.nav .lbtn .lcode')).toHaveText('EN');
      await expect(page.locator('.hero .tag')).toContainText('summoning board');

      expect(errors).toEqual([]);
      await context.close();
    });

    test('falls back to EN_US for unsupported browser locales (fr-FR, ja-JP)', async ({ browser }) => {
      for (const unsupported of ['fr-FR', 'ja-JP']) {
        const context = await browser.newContext({ locale: unsupported });
        const page = await context.newPage();
        const errors = trackRuntimeErrors(page);
        await preparePage(page);

        await page.goto('/');
        await expect(page.locator('html')).toHaveAttribute('lang', 'en-US');
        await expect(page.locator('html')).toHaveAttribute('data-locale', 'EN_US');
        await expect(page.locator('header.nav .lbtn .lcode')).toHaveText('EN');
        await expect(page.locator('.hero .tag')).toContainText('summoning board');
        await expect(page.locator('#faq h2')).toHaveText('Ask the board.');

        expect(errors).toEqual([]);
        await context.close();
      }
    });
  });

  test.describe('interactive LanguageSwitcher & persistence across routes', () => {
    test('switches EN_US -> PT_BR -> ES_ES, persists on reload, and applies on /features, /docs, /docs/getting-started', async ({
      browser,
    }) => {
      const context = await browser.newContext({ locale: 'en-US' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/');
      const trigger = page.locator('header.nav .lbtn');
      await expect(trigger).toHaveText(/EN/);

      // Open switcher and switch to PT_BR
      await trigger.click();
      const ptOption = page.locator('header.nav + *, .lang-popover--header').locator('[data-locale-option="PT_BR"]');
      await expect(ptOption).toBeVisible();
      await ptOption.click();

      await expect(page.locator('html')).toHaveAttribute('lang', 'pt-BR');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'PT_BR');
      await expect(trigger).toHaveText(/PT/);
      await expect(page.locator('.hero .tag')).toContainText('invocação de agentes');
      await expect(page.locator('#freedom h2')).toContainText('Qualquer terminal');
      await expect(page.locator('#faq h2')).toHaveText('Pergunte ao tabuleiro.');

      // Verify localStorage persistence across reload
      const storedPt = await page.evaluate(() => localStorage.getItem('ouija-locale'));
      expect(storedPt).toBe('PT_BR');
      await page.reload();
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'PT_BR');
      await expect(page.locator('.hero .tag')).toContainText('invocação de agentes');

      // Switch to ES_ES via keyboard navigation
      await trigger.focus();
      await page.keyboard.press('ArrowDown');
      const esOption = page.locator('.lang-popover--header [data-locale-option="ES_ES"]');
      await expect(esOption).toBeVisible();
      await esOption.click();

      await expect(page.locator('html')).toHaveAttribute('lang', 'es-ES');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(trigger).toHaveText(/ES/);
      await expect(page.locator('.hero .tag')).toContainText('invocación de agentes');
      await expect(page.locator('#faq h2')).toHaveText('Pregunta al tablero.');

      // Navigate to /features and verify ES_ES copy
      await page.goto('/features');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(page.locator('#features-title')).toHaveText('Qué hace ouija.');

      // Navigate to /docs and verify ES_ES copy
      await page.goto('/docs');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(page.locator('.docs-hub h1')).toHaveText('documentación de ouija');

      // Navigate to /docs/getting-started and verify English notice appears for ES_ES
      await page.goto('/docs/getting-started');
      await expect(page.locator('[data-i18n-english-notice="true"]')).toBeVisible();
      await expect(page.locator('.docs-article-header h1')).toHaveText('Primeros pasos');

      // Switch back to EN_US in DocsHeader and verify notice disappears
      const docsTrigger = page.locator('.docs-header .lbtn');
      await docsTrigger.click();
      await page.locator('.lang-popover--header [data-locale-option="EN_US"]').click();
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'EN_US');
      await expect(page.locator('[data-i18n-english-notice="true"]')).toHaveCount(0);
      await expect(page.locator('.docs-article-header h1')).toHaveText('Getting started');

      expect(errors).toEqual([]);
      await context.close();
    });

    test('mobile appbar LanguageSwitcher opens and switches locales on 375px viewport', async ({
      browser,
    }) => {
      const context = await browser.newContext({
        locale: 'en-US',
        viewport: { width: 375, height: 812 },
      });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/?psst');
      const appbarTrigger = page.locator('#appbar .lbtn');
      await expect(appbarTrigger).toBeVisible();
      await expect(appbarTrigger).toContainText('EN');

      await appbarTrigger.click();
      const ptOption = page.locator('.lang-popover--appbar [data-locale-option="PT_BR"]');
      await expect(ptOption).toBeVisible();
      await ptOption.click();

      await expect(page.locator('html')).toHaveAttribute('lang', 'pt-BR');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'PT_BR');
      await expect(appbarTrigger).toContainText('PT');
      await expect(page.locator('.hero .tag')).toContainText('invocação de agentes');
      await expect(page.locator('.consent p')).toContainText('Google Analytics');
      await expect(page.locator('.consent .consent-yes')).toHaveText('Sim');

      // Verify psst toast never appears on mobile viewports even with ?psst
      await page.waitForTimeout(2600);
      await expect(page.locator('.psst')).toHaveCount(0);

      expect(errors).toEqual([]);
      await context.close();
    });
  });

  test.describe('first paint and tab title', () => {
    test('a PT_BR visitor never sees the English hero painted before the translation', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'pt-BR' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);
      // Before every frame, note whether the English hero is visible on screen.
      await page.addInitScript(() => {
        const w = window as unknown as { __englishPainted?: boolean };
        w.__englishPainted = false;
        const check = () => {
          const tag = document.querySelector('.hero .tag');
          if (tag && /summoning board/.test(tag.textContent ?? '') && getComputedStyle(tag).visibility === 'visible') {
            w.__englishPainted = true;
          }
          requestAnimationFrame(check);
        };
        requestAnimationFrame(check);
      });

      await page.goto('/');
      await expect(page.locator('.hero .tag')).toContainText('invocação de agentes');
      await expect(page.locator('html')).not.toHaveAttribute('data-i18n-pending');
      await expect(page.locator('.hero .tag')).toBeVisible();
      expect(await page.evaluate(() => (window as unknown as { __englishPainted?: boolean }).__englishPainted)).toBe(false);

      expect(errors).toEqual([]);
      await context.close();
    });

    test('an EN_US visitor is never hidden while the page loads', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'en-US' });
      const page = await context.newPage();
      await preparePage(page);
      await page.goto('/');
      await expect(page.locator('html')).not.toHaveAttribute('data-i18n-pending');
      await context.close();
    });

    test('the tab title follows the language on every page', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'en-US' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/');
      await expect(page).toHaveTitle('ouija: the agent summoning board');

      await page.locator('header.nav .lbtn').click();
      await page.locator('.lang-popover--header [data-locale-option="PT_BR"]').click();
      await expect(page).toHaveTitle('ouija: o tabuleiro de invocação de agentes');

      await page.goto('/features');
      await expect(page).toHaveTitle('Recursos — ouija');
      await page.goto('/docs');
      await expect(page).toHaveTitle('Documentação — ouija');
      await page.goto('/docs/getting-started');
      await expect(page).toHaveTitle('Primeiros passos — docs do ouija');

      await page.locator('.docs-header .lbtn').click();
      await page.locator('.lang-popover--header [data-locale-option="EN_US"]').click();
      await expect(page).toHaveTitle('Getting started — ouija docs');

      expect(errors).toEqual([]);
      await context.close();
    });
  });

  test.describe('docs search', () => {
    test('a PT_BR visitor finds guides by their Portuguese titles, with or without accents', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'pt-BR' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/docs');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'PT_BR');
      await page.keyboard.press('/');
      const input = page.locator('.docs-search-input');
      await expect(input).toBeVisible();
      const firstTitle = page.locator('.docs-search-item-title').first();

      await input.fill('primeiros passos');
      await expect(firstTitle).toHaveText('Primeiros passos');

      await input.fill('icones');
      await expect(firstTitle).toHaveText('Ícones');

      // The English words still find the guide, shown under its Portuguese title.
      await input.fill('getting started');
      await expect(firstTitle).toHaveText('Primeiros passos');

      expect(errors).toEqual([]);
      await context.close();
    });
  });
});
