// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { useEffect, useRef } from 'react';
import { ParticleCloud } from '@/lib/dust';
import { rafScheduler } from '@/lib/raf-scheduler';

const PAD = 80;
const ORANGE = '#f0743f'; // discorgento's, as in the footer logo cursor
const INK = 75; // how much of the text color goes into the name, in percent
const PHONE_INK = 45;
// on a phone the dots are laid out at the largest font size of the word and scaled
// down, the same art as on discorgento.com
const DESIGN_SIZE = 168;

/** The giant footer wordmark, always made of dust, which scatters under the pointer. */
export function FooterWordmark() {
  const textRef = useRef<HTMLSpanElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const word = textRef.current;
    const canvas = canvasRef.current;
    const ctx = canvas?.getContext('2d');
    if (!word || !canvas || !ctx) return;

    const still = window.matchMedia('(prefers-reduced-motion: reduce)');
    const cloud = new ParticleCloud();
    let active = false;
    let over = false;
    let mx = -999;
    let my = -999;
    let mvx = 0;
    let mvy = 0;
    let cw = 0;
    let ch = 0;
    let dpr = 1;
    let scale = 1; // screen pixels per design pixel

    /** Repaints the word as it is on screen now and samples it into particles. */
    function build(): boolean {
      const box = word!.getBoundingClientRect();
      const cs = getComputedStyle(word!);
      const phone = window.matchMedia('(max-width: 639px)').matches;
      scale = phone ? Math.min(1, parseFloat(cs.fontSize) / DESIGN_SIZE) : 1;
      const lw = Math.ceil(box.width / scale);
      const lh = Math.ceil(box.height / scale);
      const src = document.createElement('canvas');
      src.width = lw;
      src.height = lh;
      const s = src.getContext('2d', { willReadFrequently: true });
      if (!s || !lw || !lh) return false;

      s.font = `${cs.fontWeight} ${parseFloat(cs.fontSize) / scale}px ${cs.fontFamily}`;
      s.letterSpacing = `${(parseFloat(cs.letterSpacing) || 0) / scale}px`;
      const root = getComputedStyle(document.documentElement);
      const text = word!.textContent ?? '';
      const m = s.measureText(text);
      const baseline = (lh + m.fontBoundingBoxAscent - m.fontBoundingBoxDescent) / 2;
      // like the small logo: the name in the text color, the cursor in orange
      // (solid mixes with the background, as see-through dots look muddy)
      const name = text.slice(0, -1);
      s.fillStyle = `color-mix(in srgb, ${root.getPropertyValue('--text')} ${phone ? PHONE_INK : INK}%, ${root.getPropertyValue('--bg')})`;
      s.fillText(name, 0, baseline);
      s.fillStyle = ORANGE;
      s.fillText(text.slice(-1), s.measureText(name).width, baseline);

      cw = lw + PAD * 2;
      ch = lh + PAD * 2;
      // design pixels to device pixels: a phone gets its 3x back, the canvas is small there
      dpr = Math.min(window.devicePixelRatio || 1, phone ? 3 : 2) * scale;
      canvas!.width = Math.round(cw * dpr);
      canvas!.height = Math.round(ch * dpr);
      canvas!.style.left = `${-PAD * scale}px`;
      // the inline text box starts above its line box (line-height < 1)
      canvas!.style.top = `${word!.offsetTop - PAD * scale}px`;
      canvas!.style.width = `${cw * scale}px`;
      canvas!.style.height = `${ch * scale}px`;

      // the reach of the burst follows the line box (line-height 0.85), not the taller inline box
      const reach = phone ? (parseFloat(cs.fontSize) / scale) * 0.85 : lh;

      return cloud.buildFromCanvas(src, lw, lh, dpr, {
        maxCells: Math.round(lw / (phone ? 6 : 4)),
        dotRadius: phone ? 0.45 : 0.44,
        pad: PAD,
        repelRadius: Math.min(94, Math.max(32, reach * 0.55)),
        forceScale: 0.55 + 0.45 * Math.min(1, reach / 140),
      });
    }

    function paint(): void {
      ctx!.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx!.clearRect(0, 0, cw, ch);
      cloud.render(ctx!);
    }

    /** Draws the dust at rest; the plain text only shows if this cannot. */
    function rest(): void {
      active = false;
      over = false;
      if (!build()) return;
      word!.style.setProperty('--solid', '0');
      paint();
    }

    const point = (e: PointerEvent): void => {
      if (still.matches || !cloud.count) return;
      const r = canvas!.getBoundingClientRect();
      const x = (e.clientX - r.left) / scale;
      const y = (e.clientY - r.top) / scale;
      mvx = over ? Math.max(-45, Math.min(45, x - mx)) : 0;
      mvy = over ? Math.max(-45, Math.min(45, y - my)) : 0;
      mx = x;
      my = y;
      over = true;
      active = true;
      rafScheduler.wake();
    };

    const leave = (): void => {
      over = false;
    };

    let finger = false;
    const down = (e: PointerEvent): void => {
      finger = e.pointerType !== 'mouse';
      point(e);
      if (active) cloud.burst(mx, my);
    };

    // a tap follows the link only after the burst has been seen
    let visit: ReturnType<typeof setTimeout> | null = null;
    const click = (e: MouseEvent): void => {
      if (!finger || still.matches || !cloud.count) return;
      e.preventDefault();
      if (visit) clearTimeout(visit);
      visit = setTimeout(() => window.location.assign((host as HTMLAnchorElement).href), 500);
    };

    const host = word.parentElement!;
    host.addEventListener('pointerenter', point);
    host.addEventListener('pointermove', point);
    host.addEventListener('pointerdown', down);
    host.addEventListener('pointerleave', leave);
    host.addEventListener('click', click);

    const unregister = rafScheduler.register({
      id: 'footer-wordmark',
      isActive: () => active,
      step: (dt) => {
        const decay = Math.pow(0.82, dt * 60);
        mvx *= decay;
        mvy *= decay;
        const energy = cloud.step(dt, over, mx, my, mvx, mvy);
        if (!over && energy < 0.15) {
          cloud.resetToHome();
          active = false;
        }
      },
      render: paint,
    });

    // the dust is a picture of the text: redraw it when the size or the theme changes
    // `.ink` is inline, and the browser never reports the size of an inline element: watch the
    // inline-block link around it instead, and redraw once the resizing has settled
    let settle: ReturnType<typeof setTimeout> | null = null;
    let first = true;
    const resize = new ResizeObserver(() => {
      if (first) {
        first = false; // observing starts with a report; rest() below has just drawn it
        return;
      }
      if (settle) clearTimeout(settle);
      settle = setTimeout(rest, 120);
    });
    const theme = new MutationObserver(rest);
    // the browser may drop the pixels of a canvas (GPU memory pressure, a tab left long in the
    // background): the word at rest draws nothing more on its own, so draw it again when it is back
    canvas.addEventListener('contextrestored', rest);
    const scheme = window.matchMedia('(prefers-color-scheme: light)');
    let gone = false;
    void document.fonts.ready.then(() => {
      if (gone) return;
      rest();
      resize.observe(host);
      theme.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
      scheme.addEventListener('change', rest);
    });

    return () => {
      gone = true;
      resize.disconnect();
      if (settle) clearTimeout(settle);
      theme.disconnect();
      canvas.removeEventListener('contextrestored', rest);
      scheme.removeEventListener('change', rest);
      host.removeEventListener('pointerenter', point);
      host.removeEventListener('pointermove', point);
      host.removeEventListener('pointerdown', down);
      host.removeEventListener('pointerleave', leave);
      host.removeEventListener('click', click);
      if (visit) clearTimeout(visit);
      unregister();
    };
  }, []);

  return (
    <div className="wordmark" aria-hidden="true">
      <a className="word" href="https://discorgento.com/" tabIndex={-1}>
        <span ref={textRef} className="ink">
          discorgento_
        </span>
        <canvas ref={canvasRef} className="hero-canvas" />
      </a>
    </div>
  );
}
