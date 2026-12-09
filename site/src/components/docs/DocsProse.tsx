// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect, useRef, useState } from 'react';

interface DocsProseProps {
  html: string;
}

export function DocsProse({ html }: DocsProseProps) {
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
            if (label) label.textContent = 'Copied';
            if (use) use.setAttribute('href', '#i-check');
            copyBtn.classList.add('is-copied');

            const prev = timers.get(copyBtn);
            if (prev) window.clearTimeout(prev);
            const t = window.setTimeout(() => {
              if (label) label.textContent = 'Copy';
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
        dangerouslySetInnerHTML={{ __html: html }}
      />

      <dialog
        ref={lightboxRef}
        className="docs-lightbox"
        aria-label={zoomed?.alt || 'Screenshot preview'}
        {...({ closedby: 'any' } as Record<string, string>)}
      >
        {zoomed ? (
          <div className="docs-lightbox-inner">
            <div className="docs-lightbox-bar">
              <span>{zoomed.alt || 'Screenshot'}</span>
              <button
                type="button"
                className="docs-icon-btn"
                aria-label="Close image preview"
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
}
