// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { memo, useEffect, useMemo, useRef, useState } from 'react';
import { useLocalizePath, useMessages } from '@/lib/i18n';

interface DocsProseProps {
  html: string;
}

export const DocsProse = memo(function DocsProse({ html }: DocsProseProps) {
  const { common, docs } = useMessages();
  const localize = useLocalizePath();
  // The Markdown links to the other pages of the docs in English; on a page in
  // another language they lead to that language.
  const localHtml = useMemo(
    () => html.replace(/href="(\/[^"]*)"/g, (_, href: string) => `href="${localize(href)}"`),
    [html, localize],
  );
  const containerRef = useRef<HTMLDivElement>(null);
  const lightboxRef = useRef<HTMLDialogElement>(null);
  const [zoomed, setZoomed] = useState<{ src: string; alt: string } | null>(null);

  useEffect(() => {
    const dialog = lightboxRef.current;
    if (!dialog) return;

    let pressedOutside = false;
    const isOutside = (e: PointerEvent) => {
      const r = dialog.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    const onPointerDown = (e: PointerEvent) => {
      pressedOutside = isOutside(e);
    };
    const onPointerUp = (e: PointerEvent) => {
      if (pressedOutside && isOutside(e)) dialog.close();
      pressedOutside = false;
    };
    dialog.addEventListener('pointerdown', onPointerDown);
    dialog.addEventListener('pointerup', onPointerUp);
    return () => {
      dialog.removeEventListener('pointerdown', onPointerDown);
      dialog.removeEventListener('pointerup', onPointerUp);
    };
  }, []);

  useEffect(() => {
    const root = containerRef.current;
    if (!root) return;

    const timers = new WeakMap<HTMLButtonElement, number>();

    const onClick = (e: MouseEvent) => {
      const target = e.target as HTMLElement | null;
      if (!target) return;

      const copyBtn = target.closest<HTMLButtonElement>('.docs-copy-btn');
      if (copyBtn) {
        const block = copyBtn.closest('.docs-code');
        const codeText = block?.querySelector('pre')?.textContent ?? '';
        if (!codeText) return;
        navigator.clipboard
          .writeText(codeText.replace(/\n$/, ''))
          .then(() => {
            const label = copyBtn.querySelector('span');
            const use = copyBtn.querySelector('use');
            if (label) label.textContent = root.dataset.copiedLabel || 'Copied';
            if (use) use.setAttribute('href', '#i-check');
            copyBtn.classList.add('is-copied');

            const prev = timers.get(copyBtn);
            if (prev) window.clearTimeout(prev);
            const t = window.setTimeout(() => {
              if (label) label.textContent = root.dataset.copyLabel || 'Copy';
              if (use) use.setAttribute('href', '#i-copy');
              copyBtn.classList.remove('is-copied');
            }, 1500);
            timers.set(copyBtn, t);
          })
          .catch(() => {});
        return;
      }

      const figBtn = target.closest<HTMLButtonElement>('.docs-figure-btn');
      if (figBtn) {
        const src = figBtn.dataset.zoomSrc || '';
        const alt = figBtn.dataset.zoomAlt || '';
        if (!src) return;
        setZoomed({ src, alt });
        requestAnimationFrame(() => {
          const dialog = lightboxRef.current;
          if (dialog && !dialog.open) dialog.showModal();
        });
      }
    };

    root.addEventListener('click', onClick);
    return () => root.removeEventListener('click', onClick);
  }, []);

  return (
    <>
      <div
        ref={containerRef}
        className="docs-prose"
        data-copy-label={common.copy}
        data-copied-label={common.copied}
        dangerouslySetInnerHTML={{ __html: localHtml }}
      />

      <dialog
        ref={lightboxRef}
        className="docs-lightbox"
        aria-label={zoomed?.alt || docs.prose.screenshotPreview}
        {...({ closedby: 'any' } as Record<string, string>)}
      >
        {zoomed ? (
          <div className="docs-lightbox-inner">
            <div className="docs-lightbox-bar">
              <span>{zoomed.alt || docs.prose.screenshot}</span>
              <button
                type="button"
                className="docs-icon-btn"
                aria-label={docs.prose.closePreviewAria}
                autoFocus
                onClick={() => lightboxRef.current?.close()}
              >
                <svg className="ic" aria-hidden="true">
                  <use href="#i-close" />
                </svg>
              </button>
            </div>
            <img src={zoomed.src} alt={zoomed.alt} />
          </div>
        ) : null}
      </dialog>
    </>
  );
});
