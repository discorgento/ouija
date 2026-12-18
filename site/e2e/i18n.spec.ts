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
      await expect(page).toHaveURL(/\/pt-br$/);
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
      await expect(page).toHaveURL(/\/es$/);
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
      await expect(page).toHaveURL(/:\d+\/$/);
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
    test('switches EN_US -> PT_BR -> ES_ES, persists on reload, and applies on /features, /docs and the pages of the docs', async ({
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

      await expect(page).toHaveURL(/\/pt-br$/);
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

      await expect(page).toHaveURL(/\/es$/);
      await expect(page.locator('html')).toHaveAttribute('lang', 'es-ES');
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(trigger).toHaveText(/ES/);
      await expect(page.locator('.hero .tag')).toContainText('invocación de agentes');
      await expect(page.locator('#faq h2')).toHaveText('Pregunta al tablero.');

      // An English address sends the visitor who chose ES_ES to the same page in it
      await page.goto('/features');
      await expect(page).toHaveURL(/\/es\/features$/);
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(page.locator('#features-title')).toHaveText('Qué hace ouija.');

      // Navigate to /docs and verify ES_ES copy
      await page.goto('/docs');
      await expect(page).toHaveURL(/\/es\/docs$/);
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'ES_ES');
      await expect(page.locator('.docs-hub h1')).toHaveText('documentación de ouija');

      // A translated page of the docs reads in ES_ES, with no English notice
      await page.goto('/docs/getting-started');
      await expect(page).toHaveURL(/\/es\/docs\/getting-started$/);
      await expect(page.locator('.docs-article-header h1')).toHaveText('Primeros pasos');
      await expect(page.locator('[id="1-install-ouija"]')).toContainText('Instala ouija');
      await expect(page.locator('[data-i18n-english-notice="true"]')).toHaveCount(0);

      // A page with no translation yet shows its English text under the notice
      await page.goto('/docs/icons');
      await expect(page.locator('[data-i18n-english-notice="true"]')).toBeVisible();
      await expect(page.locator('.docs-article-header h1')).toHaveText('Iconos');

      // Switch back to EN_US in DocsHeader and verify notice disappears
      const docsTrigger = page.locator('.docs-header .lbtn');
      await docsTrigger.click();
      await page.locator('.lang-popover--header [data-locale-option="EN_US"]').click();
      await expect(page).toHaveURL(/:\d+\/docs\/icons$/);
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'EN_US');
      await expect(page.locator('[data-i18n-english-notice="true"]')).toHaveCount(0);
      await expect(page.locator('.docs-article-header h1')).toHaveText('Icons');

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
      await expect(page).toHaveURL(/\/pt-br\/features$/);
      await expect(page).toHaveTitle('Features — ouija');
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
      const input = page.locator('.docs-search-input');
      // data-locale comes from the pre-hydration script, so the page may not
      // listen for the key yet: press it again until the search opens.
      await expect(async () => {
        await page.keyboard.press('/');
        await expect(input).toBeVisible({ timeout: 500 });
      }).toPass({ timeout: 10_000 });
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

  test.describe('an address for each language', () => {
    test('a link to a language opens in it, whatever the browser asks for', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'en-US' });
      const page = await context.newPage();
      const errors = trackRuntimeErrors(page);
      await preparePage(page);

      await page.goto('/pt-br/docs/install');
      await expect(page).toHaveURL(/\/pt-br\/docs\/install$/);
      await expect(page.locator('html')).toHaveAttribute('lang', 'pt-BR');
      await expect(page.locator('.docs-article-header h1')).toHaveText('Instalar');

      expect(errors).toEqual([]);
      await context.close();
    });

    test('a visitor who chose English is not sent to their browser language', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'pt-BR' });
      const page = await context.newPage();
      await preparePage(page);

      await page.goto('/pt-br');
      await page.locator('header.nav .lbtn').click();
      await page.locator('.lang-popover--header [data-locale-option="EN_US"]').click();
      await expect(page).toHaveURL(/:\d+\/$/);

      await page.goto('/docs');
      await expect(page).toHaveURL(/:\d+\/docs$/);
      await expect(page.locator('html')).toHaveAttribute('data-locale', 'EN_US');
      await context.close();
    });

    test('the HTML of each language is already translated, before any script runs', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'en-US', javaScriptEnabled: false });
      const page = await context.newPage();

      await page.goto('/pt-br');
      await expect(page.locator('html')).toHaveAttribute('lang', 'pt-BR');
      await expect(page.locator('.hero .tag')).toContainText('invocação de agentes');
      await expect(page).toHaveTitle('ouija: o tabuleiro de invocação de agentes');

      await page.goto('/es/docs');
      await expect(page.locator('html')).toHaveAttribute('lang', 'es-ES');
      await expect(page.locator('.docs-hub h1')).toHaveText('documentación de ouija');
      await context.close();
    });

    test('the links of a page lead to pages in its language', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'en-US' });
      const page = await context.newPage();
      await preparePage(page);

      for (const path of ['/pt-br', '/pt-br/features', '/pt-br/docs', '/es/docs/workspace']) {
        await page.goto(path);
        const prefix = path.split('/')[1];
        const hrefs = await page.locator('a[href^="/"]').evaluateAll((links) =>
          links.map((a) => a.getAttribute('href') ?? ''),
        );
        // Every link to a page of the site, in any language; not the Markdown
        // copies, llms.txt or the assets, which have one address for all.
        const pages = hrefs.filter(
          (h) => !/\.(md|txt|svg|png|ico|gif)(?:[?#]|$)/.test(h) && !/^\/(?:_next|assets)\//.test(h),
        );
        expect(pages.length, path).toBeGreaterThan(0);
        expect(pages.filter((h) => !h.startsWith(`/${prefix}`)), path).toEqual([]);
      }
      await context.close();
    });

    test('a page names the same page in the other languages', async ({ page }) => {
      await page.goto('/es/features');
      const alternates = await page
        .locator('link[rel="alternate"][hreflang]')
        .evaluateAll((links) => links.map((l) => `${l.getAttribute('hreflang')} ${l.getAttribute('href')}`));
      expect(alternates).toEqual([
        'en-US https://ouija.discorgento.com/features',
        'pt-BR https://ouija.discorgento.com/pt-br/features',
        'es-ES https://ouija.discorgento.com/es/features',
        'x-default https://ouija.discorgento.com/features',
      ]);
    });
  
    test('a translated page of the docs keeps the anchors of the English one', async ({ page }) => {
      const ids = async (path: string) => {
        await page.goto(path);
        return page.locator('.docs-prose :is(h2, h3, h4)[id]').evaluateAll((hs) => hs.map((h) => h.id));
      };
      for (const slug of ['getting-started', 'install', 'workspace', 'troubleshooting']) {
        const english = await ids(`/docs/${slug}`);
        expect(english.length, slug).toBeGreaterThan(0);
        expect(await ids(`/pt-br/docs/${slug}`), slug).toEqual(english);
        expect(await ids(`/es/docs/${slug}`), slug).toEqual(english);
      }

      // A link to a section, written in English, lands on it in Portuguese
      await page.goto('/pt-br/docs/install#let-your-agent-install-it');
      await expect(page.locator('#let-your-agent-install-it')).toContainText('Deixe o seu agente instalar');
      await expect(page.locator('#let-your-agent-install-it')).toBeInViewport();
    });

    test('the docs search finds the sections of a translated page in its language', async ({ browser }) => {
      const context = await browser.newContext({ locale: 'en-US' });
      const page = await context.newPage();
      await preparePage(page);
      await page.goto('/pt-br/docs');
      const input = page.locator('.docs-search-input');
      await expect(async () => {
        await page.keyboard.press('/');
        await expect(input).toBeVisible({ timeout: 500 });
      }).toPass({ timeout: 10_000 });
      await input.fill('desinstalar');
      await expect(page.locator('.docs-search-item').first()).toContainText('Desinstalar');
      await context.close();
    });

    test('every page, in every language, has its Markdown copy at its address with .md at the end', async ({
      request,
    }) => {
      const sitemap = await (await request.get('/sitemap.xml')).text();
      const pages = [...sitemap.matchAll(/<loc>https:\/\/ouija\.discorgento\.com([^<]*)<\/loc>/g)]
        .map((m) => m[1] || '/')
        .filter((path) => !path.endsWith('.txt'));
      expect(pages.length).toBeGreaterThan(70);
      for (const path of pages) {
        const copy = path === '/' ? '/index.md' : `${path}.md`;
        const response = await request.get(copy);
        expect(response.status(), copy).toBe(200);
        const body = await response.text();
        // The copy says which page it is the copy of.
        expect(body, copy).toContain(`url: "https://ouija.discorgento.com${path === '/' ? '/' : path}"`);
      }

      // A translated page of the docs has its copy in its language, and links
      // to the copies in that language.
      const install = await (await request.get('/pt-br/docs/install.md')).text();
      expect(install).toContain('# Instalar');
      expect(install).toContain('https://ouija.discorgento.com/pt-br/docs/getting-started.md#3-install-an-agent');
    });

    test('a missing address shows the 404 in the language of its prefix', async ({ page }) => {
      const english = await page.goto('/no-such-page');
      expect(english?.status()).toBe(404);
      await expect(page.locator('#sub')).toHaveText('The spirits found nothing here.');
      await expect(page.locator('#home')).toHaveAttribute('href', '/');

      const portuguese = await page.goto('/pt-br/docs/no-such-page');
      expect(portuguese?.status()).toBe(404);
      await expect(page.locator('html')).toHaveAttribute('lang', 'pt-BR');
      await expect(page.locator('#sub')).toHaveText('Os espíritos não encontraram nada aqui.');
      await expect(page.locator('#home')).toHaveAttribute('href', '/pt-br');
      await expect(page.locator('#docs')).toHaveAttribute('href', '/pt-br/docs');
      await expect(page).toHaveTitle('ouija: página não encontrada');

      await page.goto('/es/nada');
      await expect(page.locator('#sub')).toHaveText('Los espíritus no encontraron nada aquí.');
      await expect(page.locator('#home')).toHaveAttribute('href', '/es');
    });

    test('the description of the app for search engines is in the language of the page', async ({ request }) => {
      const schema = async (path: string) => {
        const html = await (await request.get(path)).text();
        const blocks = [...html.matchAll(/<script type="application\/ld\+json">([^<]*)<\/script>/g)].map((m) =>
          JSON.parse(m[1]),
        );
        const graph = blocks.find((b) => b['@graph'])['@graph'];
        return {
          app: graph.find((n: { '@type': string }) => n['@type'] === 'SoftwareApplication'),
          site: graph.find((n: { '@type': string }) => n['@type'] === 'WebSite'),
        };
      };
      const en = await schema('/');
      expect(en.site.inLanguage).toBe('en-US');
      expect(en.app.url).toBe('https://ouija.discorgento.com/');
      expect(en.app.featureList[1]).toBe('Projects with tabs and up to four splits per tab');

      const pt = await schema('/pt-br/features');
      expect(pt.site.inLanguage).toBe('pt-BR');
      expect(pt.app.url).toBe('https://ouija.discorgento.com/pt-br');
      expect(pt.app.softwareHelp.url).toBe('https://ouija.discorgento.com/pt-br/docs');
      expect(pt.app.description).toContain('tabuleiro de invocação');
      expect(pt.app.featureList[1]).toBe('Projetos com abas e até quatro splits por aba');

      const es = await schema('/es');
      expect(es.site.inLanguage).toBe('es-ES');
      expect(es.app.featureList[1]).toBe('Proyectos con pestañas y hasta cuatro splits por pestaña');
    });
});
});
