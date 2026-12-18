// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import Script from 'next/script';
import { memo, useEffect, useSyncExternalStore } from 'react';
import { useMessages } from '@/lib/i18n';

// The container ID is public: it ships in the page source of any site that uses it.
const GTM_ID = process.env.NEXT_PUBLIC_GTM_ID ?? 'GTM-W3B93HJ9';
const KEY = 'ouija-analytics';

type Choice = 'granted' | 'denied';

declare global {
  interface Window {
    dataLayer?: unknown[];
  }
}

// Left by the pre-hydration script (app/layout.tsx) when a page from an earlier
// deploy found its chunks gone and reloaded itself: "error" or "status", by
// how the failure was seen.
const STALE_RELOAD_KEY = 'ouija-stale-reloaded';

/** Reports, once and only with consent, that this page needed that reload. */
function reportStaleReload(choice: Choice | 'unset') {
  let why: string | null = null;
  try {
    why = sessionStorage.getItem(STALE_RELOAD_KEY);
    if (why) sessionStorage.removeItem(STALE_RELOAD_KEY);
  } catch {
    return;
  }
  if (!why || choice !== 'granted') return;
  window.dataLayer = window.dataLayer || [];
  window.dataLayer.push({ event: 'stale_build_reload', stale_reload_cause: why });
}

/**
 * Google Tag Manager (which carries Google Analytics), only after the visitor says yes. Nothing is loaded or sent
 * before that, and the container ID can be overridden with NEXT_PUBLIC_GTM_ID at build time.
 */
const listeners = new Set<() => void>();

function subscribe(cb: () => void) {
  listeners.add(cb);
  return () => {
    listeners.delete(cb);
  };
}

function read(): Choice | 'unset' {
  try {
    const saved = localStorage.getItem(KEY);
    return saved === 'granted' || saved === 'denied' ? saved : 'unset';
  } catch {
    return 'unset';
  }
}

export const Analytics = memo(function Analytics() {
  const { analytics } = useMessages();
  // The server snapshot is undefined, so nothing renders until the browser has read the choice.
  const choice = useSyncExternalStore(subscribe, read, () => undefined);

  useEffect(() => {
    if (choice !== undefined) reportStaleReload(choice);
  }, [choice]);

  if (!GTM_ID || choice === undefined) return null;

  const decide = (value: Choice) => {
    try {
      localStorage.setItem(KEY, value);
    } catch {
      // ignore storage errors
    }
    listeners.forEach((l) => l());
  };

  return (
    <>
      {choice === 'granted' && (
        <>
          <Script id="gtm-init" strategy="afterInteractive">
            {`window.dataLayer=window.dataLayer||[];window.dataLayer.push({'gtm.start':new Date().getTime(),event:'gtm.js'});var f=document.getElementsByTagName('script')[0],j=document.createElement('script');j.async=true;j.src='https://www.googletagmanager.com/gtm.js?id=${GTM_ID}';f.parentNode.insertBefore(j,f);`}
          </Script>
        </>
      )}
      {choice === 'unset' && (
        <div className="consent" role="dialog" aria-label={analytics.dialogAria}>
          <p>{analytics.prompt}</p>
          <div className="consent-actions">
            <button type="button" className="consent-no" onClick={() => decide('denied')}>
              {analytics.no}
            </button>
            <button type="button" className="consent-yes" onClick={() => decide('granted')}>
              {analytics.yes}
            </button>
          </div>
        </div>
      )}
    </>
  );
});
