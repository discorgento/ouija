// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata, Viewport } from 'next';
import localFont from 'next/font/local';
import '@/styles/globals.css';
import { Analytics } from '@/components/Analytics';
import { SvgSprite } from '@/components/SvgSprite';
import { ASSET_BASE, FAQ_ITEMS, REPO_URL, SITE_URL, SOCIAL_IMAGE } from '@/lib/constants';
import {
  DEFAULT_LOCALE,
  I18nProvider,
  LOCALE_META,
  LOCALE_SEGMENT,
  PREFIXED_LOCALES,
  localizePath,
  type Locale,
} from '@/lib/i18n';
import { MESSAGES } from '@/lib/i18n/messages';

const inter = localFont({
  src: '../../fonts/inter-latin.woff2',
  weight: '400 700',
  style: 'normal',
  display: 'swap',
  variable: '--font-inter',
});

const jetbrainsMono = localFont({
  src: '../../fonts/jetbrains-mono-latin.woff2',
  weight: '400 700',
  style: 'normal',
  display: 'swap',
  variable: '--font-jetbrains-mono',
});

const geistMono = localFont({
  src: '../../fonts/geist-mono-latin.woff2',
  weight: '700',
  style: 'normal',
  display: 'swap',
  variable: '--font-geist-mono',
});

/** What every page shares; each page adds its title, description and addresses. */
export const baseMetadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  authors: [{ name: 'discorgento' }],
  keywords: [
    'Claude Code',
    'Codex',
    'OpenCode',
    'terminal multiplexer',
    'AI coding agents',
    'agent workspace',
    'TUI',
    'Go',
  ],
  icons: {
    icon: [{ url: `${ASSET_BASE}/logo.svg`, type: 'image/svg+xml' }],
  },
  robots: {
    index: true,
    follow: true,
    'max-image-preview': 'large',
    'max-snippet': -1,
  },
};

export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
  viewportFit: 'cover',
  themeColor: '#0b0b0e',
};

function faqSchema(locale: Locale) {
  const localized = MESSAGES[locale].faq.items;
  return {
    '@context': 'https://schema.org',
    '@type': 'FAQPage',
    inLanguage: LOCALE_META[locale].bcp47,
    mainEntity: FAQ_ITEMS.map((item) => {
      const own = localized[item.id as keyof typeof localized];
      return {
        '@type': 'Question',
        name: own?.q ?? item.q,
        acceptedAnswer: {
          '@type': 'Answer',
          text: own?.aText ?? item.aText,
        },
      };
    }),
  };
}

/** What ouija is, for search engines, in the language of the page. */
function appSchema(locale: Locale) {
  const m = MESSAGES[locale];
  const home = `${SITE_URL}${localizePath('/', locale)}`;
  return {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'SoftwareApplication',
        '@id': `${SITE_URL}/#app`,
        name: 'ouija',
        alternateName: 'ouija agent workspace',
        description: m.pageDescription.home,
        applicationCategory: 'DeveloperApplication',
        applicationSubCategory: m.appSchema.subCategory,
        operatingSystem: 'Linux, macOS, Windows',
        softwareHelp: {
          '@type': 'CreativeWork',
          url: `${SITE_URL}${localizePath('/docs', locale)}`,
        },
        downloadUrl: `${REPO_URL}/releases/latest`,
        installUrl: `${REPO_URL}#quick-start`,
        codeRepository: REPO_URL,
        programmingLanguage: 'Go',
        license: 'https://opensource.org/licenses/MIT',
        featureList: Object.values(m.appSchema.featureList),
        isAccessibleForFree: true,
        offers: {
          '@type': 'Offer',
          price: '0',
          priceCurrency: 'USD',
        },
        image: SOCIAL_IMAGE.url,
        url: locale === DEFAULT_LOCALE ? `${SITE_URL}/` : home,
        author: {
          '@type': 'Organization',
          name: 'discorgento',
          url: 'https://discorgento.com/',
        },
      },
      {
        '@type': 'WebSite',
        '@id': `${SITE_URL}/#site`,
        url: locale === DEFAULT_LOCALE ? `${SITE_URL}/` : home,
        name: 'ouija',
        inLanguage: LOCALE_META[locale].bcp47,
        publisher: {
          '@type': 'Organization',
          name: 'discorgento',
          url: 'https://discorgento.com/',
        },
      },
    ],
  };
}

// Each deploy to GitHub Pages replaces the whole site, so an HTML page the
// browser kept from an earlier build (cache, a restored tab) asks for chunks
// that are gone: the page shows its static HTML and never comes to life. When a
// chunk of the first load fails, reload once to fetch the current HTML. The
// chunk tags come before this script, so a failure it could not hear is caught
// at load by the status Resource Timing gives; a failure after load (a lazy
// chunk) never reloads under the reader, and the flag stops a reload loop. The
// reload leaves a note the analytics read once, so we know how often it helps.
const STALE_BUILD_RECOVERY =
  'try{var sk="ouija-stale-reload",gone=0,isNext=function(u){return typeof u==="string"&&u.indexOf("/_next/static/")>=0;},retry=function(why){if(gone)return;gone=1;try{if(sessionStorage.getItem(sk))return;sessionStorage.setItem(sk,"1");sessionStorage.setItem("ouija-stale-reloaded",why);}catch(e){return;}location.reload();};window.addEventListener("error",function(e){var t=e.target;if(document.readyState!=="complete"&&t&&((t.tagName==="SCRIPT"&&isNext(t.src))||(t.tagName==="LINK"&&isNext(t.href))))retry("error");},true);window.addEventListener("load",function(){var bad=0;try{performance.getEntriesByType("resource").forEach(function(r){if(isNext(r.name)&&r.responseStatus>=400)bad=1;});}catch(e){}if(bad)retry("status");else if(!gone){try{sessionStorage.removeItem(sk);}catch(e){}}});}catch(e){}';

// The pages of each language, as a pattern the scripts below can test.
const SEGMENTS = PREFIXED_LOCALES.map((l) => LOCALE_SEGMENT[l]).join('|');
const HOME_PATTERN = `/^\\/(?:(?:${SEGMENTS})(?:\\/|\\.html)?)?(?:index\\.html)?$/`;

// On an English address, a visitor who chose another language in the menu, or
// whose browser asks for one and who never chose, is sent to the same page in
// it; the page is hidden meanwhile so its English does not flash. An address
// with a language prefix is always shown in that language.
const SEND_TO_LANGUAGE =
  'try{var lm=' +
  JSON.stringify(Object.fromEntries(PREFIXED_LOCALES.map((l) => [l, LOCALE_SEGMENT[l]]))) +
  ',lc=null;try{var sl=localStorage.getItem("ouija-locale");if(sl==="EN_US"||lm[sl])lc=sl;}catch(e){}if(!lc){var langs=(navigator.languages&&navigator.languages.length?navigator.languages:[navigator.language]).filter(Boolean);for(var li=0;li<langs.length;li++){var tg=String(langs[li]).trim().toLowerCase().replace(/_/g,"-");if(tg==="pt"||tg.indexOf("pt-")===0){lc="PT_BR";break;}if(tg==="es"||tg.indexOf("es-")===0){lc="ES_ES";break;}if(tg==="en"||tg.indexOf("en-")===0){lc="EN_US";break;}}}if(lc&&lm[lc]){var lp=location.pathname.replace(/(?:\\/index)?\\.html$/,"")||"/";var r=document.documentElement;r.dataset.i18nPending="1";setTimeout(function(){delete r.dataset.i18nPending;},3000);location.replace("/"+lm[lc]+(lp==="/"?"":lp)+location.search+location.hash);}}catch(e){}';

const PAGE_SCRIPT =
  'try{var nv=performance.getEntriesByType("navigation")[0];if(!location.hash&&nv&&nv.type!=="back_forward"){history.scrollRestoration="manual";}}catch(e){}try{var t=localStorage.getItem("ouija-theme");if(t)document.documentElement.dataset.theme=t;}catch(e){}' +
  'var HOME=' +
  HOME_PATTERN +
  ';' +
  'try{var p=location.pathname,seen=false;try{seen=Boolean(sessionStorage.getItem("ouija-booted"));}catch(e){seen=false;}if(HOME.test(p)&&!location.hash&&!seen&&innerWidth>860&&matchMedia("(hover:hover) and (pointer:fine)").matches&&!matchMedia("(prefers-reduced-motion:reduce)").matches){var r=document.documentElement,ft=0,done=0;r.dataset.boot="1";window.__ouijaBootStart=performance.now();var clean=function(){clearTimeout(ft);document.removeEventListener("click",onPreSkip);window.removeEventListener("keydown",onPreSkip);};var onPreSkip=function(){if(done)return;done=1;clean();window.__ouijaBootSkipped=true;try{sessionStorage.setItem("ouija-booted","1");}catch(e){}r.dataset.boot="out";setTimeout(function(){if(r.dataset.boot==="out")delete r.dataset.boot;},600);};document.addEventListener("click",onPreSkip);window.addEventListener("keydown",onPreSkip,{once:true});ft=setTimeout(function(){if(r.dataset.boot==="1"){done=1;clean();delete r.dataset.boot;}},2500);window.__ouijaBootClean=clean;}}catch(e){}';

function preHydrationScript(locale: Locale): string {
  return STALE_BUILD_RECOVERY + (locale === DEFAULT_LOCALE ? SEND_TO_LANGUAGE : '') + PAGE_SCRIPT;
}

/** The <html> of every page, in the language of its address. */
export function RootDocument({
  locale,
  children,
}: Readonly<{
  locale: Locale;
  children: React.ReactNode;
}>) {
  return (
    <html
      lang={LOCALE_META[locale].bcp47}
      data-locale={locale}
      data-scroll-behavior="smooth"
      className={`${inter.variable} ${jetbrainsMono.variable} ${geistMono.variable}`}
      suppressHydrationWarning
    >
      <head>
        {/* The llms.txt that covers every page, for the agents that land on one (llms.txt v2). */}
        <link rel="describedby" type="text/plain" href={`${SITE_URL}/llms.txt`} />
        <script dangerouslySetInnerHTML={{ __html: preHydrationScript(locale) }} />
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(faqSchema(locale)) }}
        />
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(appSchema(locale)) }}
        />
      </head>
      <body>
        <I18nProvider locale={locale}>
          <SvgSprite />
          {children}
          <Analytics />
        </I18nProvider>
      </body>
    </html>
  );
}
