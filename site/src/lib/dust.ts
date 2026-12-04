// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

interface Particle {
  hx: number;
  hy: number;
  x: number;
  y: number;
  vx: number;
  vy: number;
  s: number;
  k: number;
  c: string;
}

export interface DustOptions {
  host: HTMLElement;
  trigger: Element;
  pad: number;
  cells: number;
  origin?: () => { x: number; y: number };
  ok?: () => boolean;
  size: () => { w: number; h: number } | null;
  paint: (ctx: CanvasRenderingContext2D, w: number, h: number, done: (err?: Error) => void) => void;
}

// the logo and the name fall to dust under the cursor: their pixels become dots that scatter, drift and settle back
export function createDustEffect(o: DustOptions): { stale: () => void; destroy: () => void } {
  const host = o.host;
  const trig = o.trigger;
  let PAD = o.pad;
  let RR = 100;
  let FS = 1;
  const cv = document.createElement('canvas');
  const ctx = cv.getContext('2d');
  if (!ctx) {
    return { stale: () => {}, destroy: () => {} };
  }
  const context = ctx;

  cv.className = 'dust';
  cv.setAttribute('aria-hidden', 'true');
  host.appendChild(cv);

  let P: Particle[] = [];
  let pRadius = 1.5;
  let ready = false;
  let building = false;
  let dead = false;
  let running = false;
  let raf = 0;
  let fadeT: ReturnType<typeof setTimeout> | 0 = 0;
  let dpr = 1;
  let cw = 0;
  let ch = 0;
  let mx = -999;
  let my = -999;
  let lx = 0;
  let ly = 0;
  let mvx = 0;
  let mvy = 0;
  let over = false;
  let destroyed = false;

  function sample(src: HTMLCanvasElement, lw: number, lh: number) {
    const sctx = src.getContext('2d', { willReadFrequently: true });
    if (!sctx) return;
    const d = sctx.getImageData(0, 0, lw, lh).data;
    const gap = Math.max(2, Math.round(lw / o.cells));
    P = [];
    for (let y = gap / 2; y < lh; y += gap) {
      for (let x = gap / 2; x < lw; x += gap) {
        const i = (Math.floor(y) * lw + Math.floor(x)) * 4;
        if (d[i + 3] < 110) continue;
        P.push({
          hx: x + PAD,
          hy: y + PAD,
          x: x + PAD,
          y: y + PAD,
          vx: 0,
          vy: 0,
          s: Math.random() < 0.5 ? -1 : 1,
          k: 0.6 + Math.random() * 0.8,
          c: `rgb(${d[i]},${d[i + 1]},${d[i + 2]})`,
        });
      }
    }
    pRadius = gap * 0.62;
  }

  function build(done: (err?: Error) => void) {
    const z = o.size();
    if (!z) return done(new Error('not ready'));
    const lw = z.w;
    const lh = z.h;
    const small = Math.min(lw, lh);
    dpr = Math.min(window.devicePixelRatio || 1, 2);
    PAD = Math.round(o.pad * Math.min(1, small / 140));
    RR = Math.min(100, Math.max(24, small * 0.4));
    FS = 0.55 + 0.45 * Math.min(1, small / 140);
    const org = o.origin ? o.origin() : { x: 0, y: 0 };
    cw = lw + PAD * 2;
    ch = lh + PAD * 2;
    cv.width = cw * dpr;
    cv.height = ch * dpr;
    cv.style.cssText = `display:block;left:${org.x - PAD}px;top:${org.y - PAD}px;width:${cw}px;height:${ch}px`;
    const off = document.createElement('canvas');
    off.width = lw;
    off.height = lh;
    const octx = off.getContext('2d');
    if (!octx) return done(new Error('2d unavailable'));
    o.paint(octx, lw, lh, (err) => {
      if (err) return done(err);
      try {
        sample(off, lw, lh);
      } catch (e) {
        return done(e instanceof Error ? e : new Error('sample failed'));
      }
      done();
    });
  }

  function fade() {
    host.classList.add('fading');
    fadeT = setTimeout(() => {
      fadeT = 0;
      context.clearRect(0, 0, cw, ch);
      host.classList.remove('dusting', 'fading');
    }, 640);
  }

  function frame() {
    if (destroyed) return;
    const R = RR;
    const R2 = R * R;
    let e = 0;
    const n = P.length;
    context.setTransform(dpr, 0, 0, dpr, 0, 0);
    context.clearRect(0, 0, cw, ch);
    mvx *= 0.82;
    mvy *= 0.82;
    for (let i = 0; i < n; i++) {
      const p = P[i];
      if (!(p.x === p.x && p.y === p.y && p.vx === p.vx && p.vy === p.vy)) {
        p.x = p.hx;
        p.y = p.hy;
        p.vx = p.vy = 0;
      }
      let dx = p.x - mx;
      let dy = p.y - my;
      const d2 = dx * dx + dy * dy;
      if (over && d2 < R2 && d2 > 0.01) {
        const dd = Math.sqrt(d2);
        const t = 1 - dd / R;
        const f = t * Math.sqrt(t) * 12 * p.k * FS;
        p.vx += (dx / dd) * f - (dy / dd) * f * 0.45 * p.s + mvx * t * 0.42 + (Math.random() - 0.5) * f * 2.4;
        p.vy += (dy / dd) * f + (dx / dd) * f * 0.45 * p.s + mvy * t * 0.42 + (Math.random() - 0.5) * f * 2.4;
      }
      p.vx += (p.hx - p.x) * 0.02;
      p.vy += (p.hy - p.y) * 0.02;
      p.vx *= 0.93;
      p.vy *= 0.93;
      p.x += p.vx;
      p.y += p.vy;
      dx = p.hx - p.x;
      dy = p.hy - p.y;
      const disp = Math.sqrt(dx * dx + dy * dy);
      e += Math.abs(p.vx) + Math.abs(p.vy) + disp;
      context.globalAlpha = Math.max(0.3, 1 - disp / 220);
      context.fillStyle = p.c;
      context.beginPath();
      context.arc(p.x, p.y, pRadius * (1 - Math.min(disp / 260, 0.4)), 0, 6.2832);
      context.fill();
    }
    context.globalAlpha = 1;
    if (!over && n > 0 && e / n < 0.06) {
      running = false;
      fade();
      return;
    }
    raf = requestAnimationFrame(frame);
  }

  function start() {
    if (destroyed || dead || (o.ok && !o.ok())) return;
    if (fadeT) {
      clearTimeout(fadeT);
      fadeT = 0;
      host.classList.remove('fading');
    }
    if (!ready) {
      if (building) return;
      building = true;
      build((err) => {
        building = false;
        if (destroyed) return;
        if (err) {
          if (err.message !== 'not ready') dead = true;
          return;
        }
        ready = true;
        if (over) start();
      });
      return;
    }
    if (running) return;
    running = true;
    host.classList.add('dusting');
    raf = requestAnimationFrame(frame);
  }

  function at(e: PointerEvent) {
    const r = cv.getBoundingClientRect();
    if (!ready || !r.width || !r.height) return;
    const fresh = mx < -900;
    mx = (e.clientX - r.left) * (cw / r.width);
    my = (e.clientY - r.top) * (ch / r.height);
    if (fresh) {
      lx = mx;
      ly = my;
      mvx = mvy = 0;
    }
    mvx = mvx * 0.5 + (mx - lx) * 0.5;
    mvy = mvy * 0.5 + (my - ly) * 0.5;
    lx = mx;
    ly = my;
    if (!isFinite(mvx) || !isFinite(mvy)) mvx = mvy = 0;
  }

  const onEnter = (e: Event) => {
    over = true;
    lx = mx;
    ly = my;
    at(e as PointerEvent);
    mvx = mvy = 0;
    start();
  };
  const onMove = (e: Event) => {
    over = true;
    at(e as PointerEvent);
    start();
  };
  const onLeave = () => {
    over = false;
    mx = my = -999;
  };
  const onDown = (e: Event) => {
    const pe = e as PointerEvent;
    at(pe);
    start();
    if (!ready) return;
    P.forEach((p) => {
      const dx = p.x - mx;
      const dy = p.y - my;
      const dd = Math.sqrt(dx * dx + dy * dy) || 1;
      if (dd < RR) {
        const f = (1 - dd / RR) * 24 * p.k * FS;
        p.vx += (dx / dd) * f;
        p.vy += (dy / dd) * f;
      }
    });
    if (pe.pointerType !== 'mouse') {
      setTimeout(() => {
        over = false;
        mx = my = -999;
      }, 80);
    }
  };

  trig.addEventListener('pointerenter', onEnter);
  trig.addEventListener('pointermove', onMove);
  trig.addEventListener('pointerleave', onLeave);
  trig.addEventListener('pointerdown', onDown);

  return {
    stale: () => {
      if (!running && !fadeT) ready = false;
    },
    destroy: () => {
      destroyed = true;
      cancelAnimationFrame(raf);
      if (fadeT) clearTimeout(fadeT);
      host.classList.remove('dusting', 'fading');
      trig.removeEventListener('pointerenter', onEnter);
      trig.removeEventListener('pointermove', onMove);
      trig.removeEventListener('pointerleave', onLeave);
      trig.removeEventListener('pointerdown', onDown);
      cv.remove();
    },
  };
}
