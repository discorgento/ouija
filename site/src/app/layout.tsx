// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import type { Metadata, Viewport } from 'next';
import localFont from 'next/font/local';
import '@/styles/globals.css';
import { Analytics } from '@/components/Analytics';
import { SvgSprite } from '@/components/SvgSprite';
import { ASSET_BASE, FAQ_ITEMS, REPO_URL, SITE_URL, SOCIAL_IMAGE } from '@/lib/constants';
import { I18nProvider } from '@/lib/i18n';

const inter = localFont({
  src: '../fonts/inter-latin.woff2',
  weight: '400 700',
  style: 'normal',
  display: 'swap',
  variable: '--font-inter',
});

const jetbrainsMono = localFont({
  src: '../fonts/jetbrains-mono-latin.woff2',
  weight: '400 700',
  style: 'normal',
  display: 'swap',
  variable: '--font-jetbrains-mono',
});

const geistMono = localFont({
  src: '../fonts/geist-mono-latin.woff2',
  weight: '700',
  style: 'normal',
  display: 'swap',
  variable: '--font-geist-mono',
});

export const metadata: Metadata = {
  metadataBase: new URL(SITE_URL),
  title: 'ouija: the agent summoning board',
  description:
    'The agent summoning board for your terminal: run Claude Code, Codex or any coding agent side by side in projects, tabs and splits, and see which one needs you. One small binary, no account and no setup.',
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
  alternates: {
    canonical: `${SITE_URL}/`,
    types: {
      'text/plain': [{ url: `${SITE_URL}/llms.txt`, title: 'llms.txt' }],
      'text/markdown': `${SITE_URL}/index.md`,
    },
  },
  icons: {
    icon: [{ url: `${ASSET_BASE}/logo.svg`, type: 'image/svg+xml' }],
  },
  openGraph: {
    title: 'ouija: the agent summoning board',
    description:
      'The agent summoning board for your terminal: run Claude Code, Codex or any coding agent side by side in projects, tabs and splits, and see which one needs you.',
    type: 'website',
    siteName: 'ouija',
    url: `${SITE_URL}/`,
    locale: 'en_US',
    images: [SOCIAL_IMAGE],
  },
  twitter: {
    card: 'summary_large_image',
    title: 'ouija: the agent summoning board',
    description:
      'The agent summoning board for your terminal: run Claude Code, Codex or any coding agent side by side in projects, tabs and splits, and see which one needs you.',
    images: [SOCIAL_IMAGE.url],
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

const FAQ_SCHEMA = {
  '@context': 'https://schema.org',
  '@type': 'FAQPage',
  mainEntity: FAQ_ITEMS.map((item) => ({
    '@type': 'Question',
    name: item.q,
    acceptedAnswer: {
      '@type': 'Answer',
      text: item.aText,
    },
  })),
};

const APP_SCHEMA = {
  '@context': 'https://schema.org',
  '@graph': [
    {
      '@type': 'SoftwareApplication',
      '@id': `${SITE_URL}/#app`,
      name: 'ouija',
      alternateName: 'ouija agent workspace',
      description:
        'The agent summoning board for your terminal: run Claude Code, Codex or any coding agent side by side in projects, tabs and splits, and see which one needs you. One small binary, no account and no setup.',
      applicationCategory: 'DeveloperApplication',
      applicationSubCategory: 'Terminal workspace for AI coding agents',
      operatingSystem: 'Linux, macOS, Windows',
      softwareHelp: {
        '@type': 'CreativeWork',
        url: `${SITE_URL}/docs`,
      },
      downloadUrl: `${REPO_URL}/releases/latest`,
      installUrl: `${REPO_URL}#quick-start`,
      codeRepository: REPO_URL,
      programmingLanguage: 'Go',
      license: 'https://opensource.org/licenses/MIT',
      featureList: [
        'Run Claude Code, Codex, OpenCode, Antigravity, aider or any terminal agent side by side',
        'Projects with tabs and up to four splits per tab',
        'Sidebar listing every running agent with its state: idle, working, done, error, waiting',
        'Notifications: a soft tone, a balloon and an inbox when an agent is done, fails or needs you',
        'Pinned tabs and projects, closed tabs that come back, tabs that rest in Limbo and come back with their agents, go-to by name',
        'Plugins for the work around the agents: find and read files, review and commit git changes, see Docker containers and their logs, keep notes for each tab',
        'Restores the workspace when reopened',
        'Updates itself from the latest release',
        'Single Go binary for Linux, macOS and Windows, no account and no API key',
      ],
      isAccessibleForFree: true,
      offers: {
        '@type': 'Offer',
        price: '0',
        priceCurrency: 'USD',
      },
      image: SOCIAL_IMAGE.url,
      url: `${SITE_URL}/`,
      author: {
        '@type': 'Organization',
        name: 'discorgento',
        url: 'https://discorgento.com/',
      },
    },
    {
      '@type': 'WebSite',
      '@id': `${SITE_URL}/#site`,
      url: `${SITE_URL}/`,
      name: 'ouija',
      inLanguage: 'en',
      publisher: {
        '@type': 'Organization',
        name: 'discorgento',
        url: 'https://discorgento.com/',
      },
    },
  ],
};

const PRE_HYDRATION_SCRIPT =
  'try{var nv=performance.getEntriesByType("navigation")[0];if(!location.hash&&nv&&nv.type!=="back_forward"){history.scrollRestoration="manual";}}catch(e){}try{var t=localStorage.getItem("ouija-theme");if(t)document.documentElement.dataset.theme=t;}catch(e){}try{var lm={EN_US:"en-US",PT_BR:"pt-BR",ES_ES:"es-ES"},lc=null;try{var sl=localStorage.getItem("ouija-locale");if(sl&&lm[sl])lc=sl;}catch(e){}if(!lc){var langs=(navigator.languages&&navigator.languages.length?navigator.languages:[navigator.language]).filter(Boolean);for(var li=0;li<langs.length;li++){var tg=String(langs[li]).trim().toLowerCase().replace(/_/g,"-");if(tg==="pt"||tg.indexOf("pt-")===0){lc="PT_BR";break;}if(tg==="es"||tg.indexOf("es-")===0){lc="ES_ES";break;}if(tg==="en"||tg.indexOf("en-")===0){lc="EN_US";break;}}}lc=lc||"EN_US";document.documentElement.lang=lm[lc];document.documentElement.dataset.locale=lc;if(lc!=="EN_US"){document.documentElement.dataset.i18nPending="1";setTimeout(function(){delete document.documentElement.dataset.i18nPending;},3000);}}catch(e){}try{var p=location.pathname,seen=false;try{seen=Boolean(sessionStorage.getItem("ouija-booted"));}catch(e){seen=false;}if((p==="/"||p==="/index.html")&&!location.hash&&!seen&&innerWidth>860&&matchMedia("(hover:hover) and (pointer:fine)").matches&&!matchMedia("(prefers-reduced-motion:reduce)").matches){var r=document.documentElement,ft=0,done=0;r.dataset.boot="1";window.__ouijaBootStart=performance.now();var clean=function(){clearTimeout(ft);document.removeEventListener("click",onPreSkip);window.removeEventListener("keydown",onPreSkip);};var onPreSkip=function(){if(done)return;done=1;clean();window.__ouijaBootSkipped=true;try{sessionStorage.setItem("ouija-booted","1");}catch(e){}r.dataset.boot="out";setTimeout(function(){if(r.dataset.boot==="out")delete r.dataset.boot;},600);};document.addEventListener("click",onPreSkip);window.addEventListener("keydown",onPreSkip,{once:true});ft=setTimeout(function(){if(r.dataset.boot==="1"){done=1;clean();delete r.dataset.boot;}},2500);window.__ouijaBootClean=clean;}}catch(e){}';

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      data-scroll-behavior="smooth"
      className={`${inter.variable} ${jetbrainsMono.variable} ${geistMono.variable}`}
      suppressHydrationWarning
    >
      <head>
        {/* The llms.txt that covers every page, for the agents that land on one (llms.txt v2). */}
        <link rel="describedby" type="text/plain" href={`${SITE_URL}/llms.txt`} />
        <script dangerouslySetInnerHTML={{ __html: PRE_HYDRATION_SCRIPT }} />
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(FAQ_SCHEMA) }}
        />
        <script
          type="application/ld+json"
          dangerouslySetInnerHTML={{ __html: JSON.stringify(APP_SCHEMA) }}
        />
      </head>
      <body>
        <I18nProvider>
          <SvgSprite />
          {children}
          <Analytics />
        </I18nProvider>
      </body>
    </html>
  );
}
