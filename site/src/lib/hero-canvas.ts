// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

import { onBootDone } from './boot-signal';
import { ParticleCloud, wordmarkCells } from './dust';
import { type FpsTier, rafScheduler } from './raf-scheduler';

// ---------------------------------------------------------------------------
// Cubic-bezier easing helpers (matching original CSS keyframes)
// ---------------------------------------------------------------------------

function cubicBezier(p1x: number, p1y: number, p2x: number, p2y: number): (t: number) => number {
  const cx = 3 * p1x;
  const bx = 3 * (p2x - p1x) - cx;
  const ax = 1 - cx - bx;
  const cy = 3 * p1y;
  const by = 3 * (p2y - p1y) - cy;
  const ay = 1 - cy - by;

  const sampleX = (u: number) => ((ax * u + bx) * u + cx) * u;
  const sampleY = (u: number) => ((ay * u + by) * u + cy) * u;
  const sampleDX = (u: number) => (3 * ax * u + 2 * bx) * u + cx;

  return (x: number) => {
    if (x <= 0) return 0;
    if (x >= 1) return 1;
    let u = x;
    for (let i = 0; i < 6; i++) {
      const err = sampleX(u) - x;
      const d = sampleDX(u);
      if (Math.abs(err) < 1e-5 || Math.abs(d) < 1e-6) break;
      u -= err / d;
    }
    u = Math.max(0, Math.min(1, u));
    return sampleY(u);
  };
}

const EASE_STROKE = cubicBezier(0.5, 0, 0.2, 1);
const EASE_POP = cubicBezier(0.34, 1.56, 0.64, 1);

// ---------------------------------------------------------------------------
// Shared pointer & responsive helper utilities
// ---------------------------------------------------------------------------

function clampDpr(tier: FpsTier, logicalArea: number, overloaded = false): number {
  const nativeDpr = Math.min(window.devicePixelRatio || 1, 2);
  if (overloaded) {
    return Math.min(nativeDpr, 1.25);
  }
  // Keep 240fps crisp without pushing excessive fill-rate on huge canvases
  if (tier === 240 && logicalArea > 90000) {
    return Math.min(nativeDpr, 1.5);
  }
  return nativeDpr;
}

function getWordmarkThemeColors(): [string, string, string] {
  const cs = getComputedStyle(document.documentElement);
  return [
    cs.getPropertyValue('--wm1').trim() || '#c39bff',
    cs.getPropertyValue('--wm2').trim() || '#8b5cf6',
    cs.getPropertyValue('--wm3').trim() || '#6d28d9',
  ];
}

// ---------------------------------------------------------------------------
// Planchette Vector Drawing (logo.svg -> native Canvas 2D)
// viewBox="4 2 92 118"
// ---------------------------------------------------------------------------

const PLANCHETTE_VIEW = { x: 4, y: 2, w: 92, h: 118 };

interface PlanchettePaths {
  body: Path2D;
  starLeft: Path2D;
  starRight: Path2D;
  chevron: Path2D;
  cursorBar: Path2D;
}

let cachedPlanchettePaths: PlanchettePaths | null = null;

function getPlanchettePaths(): PlanchettePaths {
  if (cachedPlanchettePaths) return cachedPlanchettePaths;
  cachedPlanchettePaths = {
    body: new Path2D(
      'M21 8 C12 11 8 23 8 40 C8 64 24 93 50 116 C76 93 92 64 92 40 C92 23 88 11 79 8 C70 6 60 13 50 13 C40 13 30 6 21 8 Z',
    ),
    starLeft: new Path2D('M27 40 l1.5 3.5 3.5 1.5 -3.5 1.5 -1.5 3.5 -1.5 -3.5 -3.5 -1.5 3.5 -1.5 z'),
    starRight: new Path2D('M73 40 l1.5 3.5 3.5 1.5 -3.5 1.5 -1.5 3.5 -1.5 -3.5 -3.5 -1.5 3.5 -1.5 z'),
    chevron: new Path2D('M43 64 L50 71 L43 78'),
    cursorBar: new Path2D('M52.5 78 H59'),
  };
  return cachedPlanchettePaths;
}

function drawPlanchetteVector(ctx: CanvasRenderingContext2D, w: number, h: number): void {
  const p = getPlanchettePaths();
  const sx = w / PLANCHETTE_VIEW.w;
  const sy = h / PLANCHETTE_VIEW.h;

  ctx.save();
  ctx.scale(sx, sy);
  ctx.translate(-PLANCHETTE_VIEW.x, -PLANCHETTE_VIEW.y);

  // Body gradient matching SVG objectBoundingBox (8..92, 7..116)
  const grad = ctx.createLinearGradient(8, 7.6, 92, 116);
  grad.addColorStop(0, '#c39bff');
  grad.addColorStop(0.5, '#8b5cf6');
  grad.addColorStop(1, '#5b21b6');
  ctx.fillStyle = grad;
  ctx.fill(p.body);

  // Inner rim highlight
  ctx.save();
  ctx.translate(50, 60);
  ctx.scale(0.88, 0.88);
  ctx.translate(-50, -60);
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.45)';
  ctx.lineWidth = 2;
  ctx.stroke(p.body);
  ctx.restore();

  // Two stars
  ctx.fillStyle = 'rgba(255, 255, 255, 0.85)';
  ctx.fill(p.starLeft);
  ctx.fill(p.starRight);

  // Window circle
  ctx.fillStyle = '#130926';
  ctx.beginPath();
  ctx.arc(50, 71, 17, 0, Math.PI * 2);
  ctx.fill();

  // Prompt >_
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';
  ctx.lineWidth = 5.5;
  ctx.strokeStyle = '#e7a6ff';
  ctx.stroke(p.chevron);
  ctx.strokeStyle = '#c4b5fd';
  ctx.stroke(p.cursorBar);

  ctx.restore();
}

// ---------------------------------------------------------------------------
// Planchette Canvas Controller
// ---------------------------------------------------------------------------

export interface PlanchetteController {
  destroy: () => void;
}

export function createPlanchetteController(
  host: HTMLElement,
  slot: HTMLElement,
  canvas: HTMLCanvasElement,
): PlanchetteController {
  const maybeCtx = canvas.getContext('2d');
  if (!maybeCtx) return { destroy: () => {} };
  const ctx: CanvasRenderingContext2D = maybeCtx;

  const reducedMotionMq = window.matchMedia('(prefers-reduced-motion: reduce)');
  let reducedMotion = reducedMotionMq.matches;
  const finePointer = window.matchMedia('(pointer: fine)').matches;
  const heroEl = document.getElementById('hero');

  const cloud = new ParticleCloud();
  let spriteCanvas: HTMLCanvasElement | null = null;
  let shadeCanvas: HTMLCanvasElement | null = null;

  let lw = 0;
  let lh = 0;
  let pad = 48;
  let cw = 0;
  let ch = 0;
  let dpr = 1;
  let shadowMargin = 48;

  let inView = true;
  let destroyed = false;
  let needsRebuild = true;
  let pendingCloudRebuild = false;
  let cloudBuilt = false;

  // Animation state
  let floatTime = 0;
  let floatBlend = 1;
  let leanX = 0;
  let leanY = 0;
  let targetLeanX = 0;
  let targetLeanY = 0;

  let over = false;
  let mx = -999;
  let my = -999;
  let lx = 0;
  let ly = 0;
  let mvx = 0;
  let mvy = 0;
  let lastMoveTs = 0;
  let touchReleaseTimer: ReturnType<typeof setTimeout> | null = null;

  let mode: 'sprite' | 'dusting' | 'fading' = 'sprite';
  let fadeProgress = 0;
  let dustAlpha = 0;
  let spriteAlpha = 1;

  const taskId = `planchette-${Math.random().toString(36).slice(2, 8)}`;

  function clearTouchRelease(): void {
    if (touchReleaseTimer !== null) {
      clearTimeout(touchReleaseTimer);
      touchReleaseTimer = null;
    }
  }

  function computeLayout(): boolean {
    const rect = slot.getBoundingClientRect();
    if (rect.width < 10) return false;

    lw = Math.round(rect.width);
    lh = Math.round((lw * PLANCHETTE_VIEW.h) / PLANCHETTE_VIEW.w);
    const small = Math.min(lw, lh);
    // Generous yet bounded padding so outer scatter fades before any hard edge
    pad = Math.round(Math.max(54, Math.min(118, small * 0.54)));
    cw = lw + pad * 2;
    ch = lh + pad * 2;
    dpr = clampDpr(rafScheduler.getTier(), cw * ch, rafScheduler.isOverloaded());
    shadowMargin = Math.round(Math.max(28, lw * 0.24));

    canvas.width = Math.round(cw * dpr);
    canvas.height = Math.round(ch * dpr);
    canvas.style.left = `${-pad}px`;
    canvas.style.top = `${-pad}px`;
    canvas.style.width = `${cw}px`;
    canvas.style.height = `${ch}px`;
    return true;
  }

  function rebuildAssets(): void {
    if (!computeLayout()) return;
    needsRebuild = false;
    cloudBuilt = false;

    // 1. Cached sprite with baked drop-shadow (eliminates CSS filter: drop-shadow!)
    const spW = lw + shadowMargin * 2;
    const spH = lh + shadowMargin * 2;
    const sp = spriteCanvas ?? document.createElement('canvas');
    sp.width = Math.round(spW * dpr);
    sp.height = Math.round(spH * dpr);
    const spCtx = sp.getContext('2d');
    if (spCtx) {
      spCtx.setTransform(dpr, 0, 0, dpr, 0, 0);
      spCtx.clearRect(0, 0, spW, spH);
      const shadowScale = lw / 220;
      spCtx.save();
      spCtx.shadowColor = 'rgba(139, 92, 246, 0.55)';
      spCtx.shadowBlur = 34 * shadowScale;
      spCtx.shadowOffsetX = 0;
      spCtx.shadowOffsetY = 16 * shadowScale;
      spCtx.translate(shadowMargin, shadowMargin);
      drawPlanchetteVector(spCtx, lw, lh);
      spCtx.restore();
    }
    spriteCanvas = sp;

    // 2. Cached ground shade ellipse (replaces CSS .shade filter: blur(7px))
    const shW = Math.round(lw * 0.72);
    const shH = Math.round(Math.max(16, lw * 0.14));
    const sh = shadeCanvas ?? document.createElement('canvas');
    sh.width = Math.max(2, Math.round(shW * dpr));
    sh.height = Math.max(2, Math.round(shH * dpr));
    const shCtx = sh.getContext('2d');
    if (shCtx) {
      shCtx.setTransform(dpr, 0, 0, dpr, 0, 0);
      shCtx.clearRect(0, 0, shW, shH);
      shCtx.save();
      shCtx.translate(shW * 0.5, shH * 0.5);
      shCtx.scale(1, shH / shW);
      const rg = shCtx.createRadialGradient(0, 0, 0, 0, 0, shW * 0.5);
      rg.addColorStop(0, 'rgba(139, 92, 246, 0.42)');
      rg.addColorStop(0.55, 'rgba(139, 92, 246, 0.18)');
      rg.addColorStop(1, 'rgba(139, 92, 246, 0)');
      shCtx.fillStyle = rg;
      shCtx.beginPath();
      shCtx.arc(0, 0, shW * 0.5, 0, Math.PI * 2);
      shCtx.fill();
      shCtx.restore();
    }
    shadeCanvas = sh;
  }

  function ensureCloud(): void {
    if (cloudBuilt) return;
    if (needsRebuild) rebuildAssets();
    if (lw <= 0 || lh <= 0) return;

    const sampleOff = document.createElement('canvas');
    sampleOff.width = lw;
    sampleOff.height = lh;
    const sctx = sampleOff.getContext('2d');
    if (sctx) {
      drawPlanchetteVector(sctx, lw, lh);
      const small = Math.min(lw, lh);
      const cells = lw <= 130 ? 46 : lw <= 170 ? 58 : 70;
      cloudBuilt = cloud.buildFromCanvas(sampleOff, lw, lh, dpr, {
        maxCells: cells,
        pad,
        repelRadius: Math.min(96, Math.max(26, small * 0.42)),
        forceScale: 0.55 + 0.45 * Math.min(1, small / 140),
      });
    }
  }

  function getFloatPose(): { tx: number; ty: number; rot: number; liftRatio: number } {
    if (reducedMotion || lw <= 0) {
      return { tx: 0, ty: 0, rot: 0, liftRatio: 0.5 };
    }
    const phase = ((floatTime % 6.5) / 6.5) * Math.PI * 2;
    const scale = (lw / 220) * floatBlend;
    const tx = Math.sin(phase) * 8 * scale;
    const ty = (-6 + Math.cos(phase) * 10) * scale;
    const rot = (((0.5 + 3.5 * Math.sin(phase - 1.1)) * Math.PI) / 180) * floatBlend;
    const rawLift = 0.5 - 0.5 * Math.cos(phase);
    const liftRatio = 0.5 + (rawLift - 0.5) * floatBlend;
    return { tx, ty, rot, liftRatio };
  }

  function render(): void {
    if (destroyed) return;
    if (needsRebuild) rebuildAssets();
    if (!spriteCanvas || lw <= 0) return;

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, cw, ch);

    const { tx, ty, rot, liftRatio } = getFloatPose();

    // Ground shade synced to float height
    if (shadeCanvas && spriteAlpha > 0.02) {
      const shW = shadeCanvas.width / dpr;
      const shH = shadeCanvas.height / dpr;
      const scaleX = (1 - liftRatio * 0.36) * (0.85 + 0.15 * spriteAlpha);
      const alpha = (0.88 - liftRatio * 0.42) * spriteAlpha;
      const drawW = shW * scaleX;
      const shadeX = pad + lw * 0.5 - drawW * 0.5 + (tx + leanX * floatBlend) * 0.45;
      const shadeY = pad + lh + Math.max(2, lw * 0.03) - shH * 0.5;
      ctx.globalAlpha = alpha;
      ctx.drawImage(shadeCanvas, shadeX, shadeY, drawW, shH);
      ctx.globalAlpha = 1;
    }

    // Vector planchette sprite
    if (spriteAlpha > 0.01) {
      const cx = pad + lw * 0.5 + tx + leanX * floatBlend;
      const cy = pad + lh * 0.5 + ty + leanY * floatBlend;
      const spW = spriteCanvas.width / dpr;
      const spH = spriteCanvas.height / dpr;

      ctx.save();
      ctx.globalAlpha = spriteAlpha * (0.94 + 0.06 * liftRatio);
      ctx.translate(cx, cy);
      ctx.rotate(rot);
      ctx.drawImage(spriteCanvas, -spW * 0.5, -spH * 0.5, spW, spH);
      ctx.restore();
      ctx.globalAlpha = 1;
    }

    // Particle cloud
    if (mode !== 'sprite' && dustAlpha > 0.01) {
      cloud.render(ctx, dustAlpha);
    }
  }

  function step(dtSec: number): void {
    if (needsRebuild) rebuildAssets();
    if (reducedMotion) return;

    if (mode === 'sprite') {
      floatTime += dtSec;
      floatBlend = Math.min(1, floatBlend + dtSec * 1.25);
    } else {
      floatBlend = Math.max(0, floatBlend - dtSec * 3.5);
    }

    // Smooth lean toward cursor
    const leanFactor = 1 - Math.exp(-12 * dtSec);
    if (mode === 'sprite') {
      leanX += (targetLeanX - leanX) * leanFactor;
      leanY += (targetLeanY - leanY) * leanFactor;
    } else {
      leanX += (0 - leanX) * leanFactor;
      leanY += (0 - leanY) * leanFactor;
    }

    const dt60 = dtSec * 60;
    const mouseDecay = Math.pow(0.82, dt60);
    mvx *= mouseDecay;
    mvy *= mouseDecay;

    if (mode === 'dusting') {
      dustAlpha = Math.min(1, dustAlpha + dtSec * 6.5);
      spriteAlpha = Math.max(0, spriteAlpha - dtSec * 5.8);
      fadeProgress = 0;
      const energy = cloud.step(dtSec, over, mx, my, mvx, mvy);
      if (!over && energy < 1.35) {
        mode = 'fading';
        fadeProgress = Math.max(0, Math.min(1, spriteAlpha));
      }
    } else if (mode === 'fading') {
      cloud.step(dtSec, false, mx, my, 0, 0);
      fadeProgress = Math.min(1, fadeProgress + dtSec / 0.55);
      const s = fadeProgress * fadeProgress * (3 - 2 * fadeProgress);
      spriteAlpha = s;
      dustAlpha = 1 - s;
      if (fadeProgress >= 1) {
        mode = 'sprite';
        dustAlpha = 0;
        spriteAlpha = 1;
        floatBlend = 0;
        if (pendingCloudRebuild) {
          pendingCloudRebuild = false;
          needsRebuild = true;
          rebuildAssets();
        } else {
          cloud.resetToHome();
        }
      }
    }
  }

  function enterDustMode(): void {
    if (reducedMotion) return;
    ensureCloud();
    if (mode === 'sprite') {
      const { tx, ty, rot } = getFloatPose();
      cloud.seedOffset(pad + lw * 0.5, pad + lh * 0.5, tx + leanX * floatBlend, ty + leanY * floatBlend, rot);
    }
    mode = 'dusting';
    rafScheduler.wake();
  }

  function updatePointerCoords(e: PointerEvent): boolean {
    const r = canvas.getBoundingClientRect();
    if (!r.width || !r.height) return false;
    const nextX = (e.clientX - r.left) * (cw / r.width);
    const nextY = (e.clientY - r.top) * (ch / r.height);
    const now = performance.now();
    const fresh = mx < -900;

    if (fresh) {
      lx = nextX;
      ly = nextY;
      mvx = 0;
      mvy = 0;
    } else {
      const dtMove = Math.max(2, now - lastMoveTs);
      const scale60 = 16.6667 / dtMove;
      const ivx = Math.max(-45, Math.min(45, (nextX - lx) * scale60));
      const ivy = Math.max(-45, Math.min(45, (nextY - ly) * scale60));
      mvx = mvx * 0.5 + ivx * 0.5;
      mvy = mvy * 0.5 + ivy * 0.5;
      lx = nextX;
      ly = nextY;
    }

    lastMoveTs = now;
    mx = nextX;
    my = nextY;

    // Useful hit-box check: only trigger inside the planchette area (+ small margin)
    const hitMargin = Math.min(20, pad * 0.45);
    return (
      mx >= pad - hitMargin &&
      mx <= pad + lw + hitMargin &&
      my >= pad - hitMargin &&
      my <= pad + lh + hitMargin
    );
  }

  const onEnter = (e: PointerEvent) => {
    if (reducedMotion) return;
    clearTouchRelease();
    const inside = updatePointerCoords(e);
    mvx = 0;
    mvy = 0;
    if (inside) {
      over = true;
      enterDustMode();
    }
  };

  const onMove = (e: PointerEvent) => {
    if (reducedMotion) return;
    clearTouchRelease();
    const inside = updatePointerCoords(e);
    if (inside) {
      over = true;
      enterDustMode();
    } else if (over) {
      over = false;
      mx = -999;
      my = -999;
    }
  };

  const onLeave = () => {
    clearTouchRelease();
    over = false;
    mx = -999;
    my = -999;
  };

  const onDown = (e: PointerEvent) => {
    if (reducedMotion) return;
    clearTouchRelease();
    const inside = updatePointerCoords(e);
    if (!inside) return;
    over = true;
    enterDustMode();
    cloud.burst(mx, my);
    if (e.pointerType !== 'mouse') {
      touchReleaseTimer = setTimeout(() => {
        touchReleaseTimer = null;
        over = false;
        mx = -999;
        my = -999;
      }, 90);
    }
  };

  const onHeroMove = (e: PointerEvent) => {
    if (reducedMotion || !finePointer || mode !== 'sprite') return;
    const r = host.getBoundingClientRect();
    const x = (e.clientX - (r.left + r.width * 0.5)) / window.innerWidth;
    const y = (e.clientY - (r.top + r.height * 0.5)) / window.innerHeight;
    targetLeanX = x * 26;
    targetLeanY = y * 20;
  };

  const onHeroLeave = () => {
    targetLeanX = 0;
    targetLeanY = 0;
  };

  host.addEventListener('pointerenter', onEnter);
  host.addEventListener('pointermove', onMove);
  host.addEventListener('pointerleave', onLeave);
  host.addEventListener('pointerdown', onDown);
  if (heroEl && finePointer) {
    heroEl.addEventListener('pointermove', onHeroMove);
    heroEl.addEventListener('pointerleave', onHeroLeave);
  }

  let ro: ResizeObserver | null = null;
  let resizeTimer: ReturnType<typeof setTimeout> | null = null;
  if ('ResizeObserver' in window) {
    ro = new ResizeObserver(() => {
      if (resizeTimer) clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => {
        if (destroyed) return;
        if (mode !== 'sprite') {
          pendingCloudRebuild = true;
          return;
        }
        needsRebuild = true;
        if (reducedMotion || !inView) {
          render();
        } else {
          rafScheduler.wake();
        }
      }, 120);
    });
    ro.observe(slot);
  }

  let io: IntersectionObserver | null = null;
  if ('IntersectionObserver' in window) {
    io = new IntersectionObserver(
      (entries) => {
        inView = entries[0]?.isIntersecting ?? true;
        if (inView && !reducedMotion) {
          rafScheduler.wake();
        }
      },
      { rootMargin: '120px' },
    );
    io.observe(host);
  }

  // The browser may drop the pixels of a canvas (GPU memory pressure, a tab left
  // long in the background): paint the planchette again when the canvas is back.
  const onContextRestored = () => {
    if (destroyed) return;
    if (mode !== 'sprite') {
      pendingCloudRebuild = true;
      return;
    }
    needsRebuild = true;
    render();
    if (!reducedMotion && inView) rafScheduler.wake();
  };
  canvas.addEventListener('contextrestored', onContextRestored);

  const onReducedMotionChange = () => {
    if (destroyed) return;
    reducedMotion = reducedMotionMq.matches;
    if (reducedMotion) {
      clearTouchRelease();
      mode = 'sprite';
      over = false;
      mx = -999;
      my = -999;
      dustAlpha = 0;
      spriteAlpha = 1;
      floatBlend = 1;
      leanX = 0;
      leanY = 0;
      targetLeanX = 0;
      targetLeanY = 0;
      if (pendingCloudRebuild) {
        pendingCloudRebuild = false;
        needsRebuild = true;
        rebuildAssets();
      } else if (cloudBuilt) {
        cloud.resetToHome();
      }
      render();
    } else if (inView) {
      rafScheduler.wake();
    }
  };
  reducedMotionMq.addEventListener('change', onReducedMotionChange);

  // Initial synchronous draw so hydration shows crisp graphics immediately
  rebuildAssets();
  render();

  const unregister = rafScheduler.register({
    id: taskId,
    isActive: () => !destroyed && !reducedMotion && inView,
    step: (dt) => step(dt),
    render: () => render(),
    onTierChange: () => {
      if (mode === 'sprite') {
        needsRebuild = true;
      } else {
        pendingCloudRebuild = true;
      }
    },
  });

  if (!reducedMotion) {
    rafScheduler.wake();
  }

  return {
    destroy: () => {
      destroyed = true;
      unregister();
      clearTouchRelease();
      if (resizeTimer) clearTimeout(resizeTimer);
      ro?.disconnect();
      io?.disconnect();
      canvas.removeEventListener('contextrestored', onContextRestored);
      reducedMotionMq.removeEventListener('change', onReducedMotionChange);
      host.removeEventListener('pointerenter', onEnter);
      host.removeEventListener('pointermove', onMove);
      host.removeEventListener('pointerleave', onLeave);
      host.removeEventListener('pointerdown', onDown);
      if (heroEl && finePointer) {
        heroEl.removeEventListener('pointermove', onHeroMove);
        heroEl.removeEventListener('pointerleave', onHeroLeave);
      }
    },
  };
}

// ---------------------------------------------------------------------------
// Wordmark Vector Drawing (WordmarkSvg.tsx -> native Canvas 2D)
// viewBox="-2 14 162 84"
// ---------------------------------------------------------------------------

const WM_VIEW = { x: -2, y: 14, w: 162, h: 84 };

interface StrokeDef {
  path: Path2D;
  length: number;
  index: number;
}

let cachedWmStrokes: StrokeDef[] | null = null;

function getWordmarkStrokes(): StrokeDef[] {
  if (cachedWmStrokes) return cachedWmStrokes;

  const circleO = new Path2D();
  circleO.arc(20, 52, 16, 0, Math.PI * 2);

  const circleA = new Path2D();
  circleA.arc(136, 52, 16, 0, Math.PI * 2);

  cachedWmStrokes = [
    { path: circleO, length: Math.PI * 32, index: 0 },
    { path: new Path2D('M48 36 V54 A14 14 0 0 0 76 54 V36 M76 36 V68'), length: 112.0, index: 1 },
    { path: new Path2D('M92 40 V68'), length: 28.0, index: 2 },
    { path: new Path2D('M110 40 V80 A11 11 0 0 1 99 91'), length: 57.3, index: 3 },
    { path: circleA, length: Math.PI * 32, index: 4 },
    { path: new Path2D('M152 36 V68'), length: 32.0, index: 5 },
  ];

  return cachedWmStrokes;
}

interface WordmarkDrawState {
  progress?: number[]; // per-stroke 0..1
  strokeWidths?: number[]; // per-stroke width (default 8.5)
  dotScales?: [number, number];
  dotOffsets?: [number, number];
  glowBlur?: number;
}

function drawWordmarkVector(
  ctx: CanvasRenderingContext2D,
  w: number,
  h: number,
  colors: [string, string, string],
  state?: WordmarkDrawState,
): void {
  const strokes = getWordmarkStrokes();
  const sx = w / WM_VIEW.w;
  const sy = h / WM_VIEW.h;

  ctx.save();
  ctx.scale(sx, sy);
  ctx.translate(-WM_VIEW.x, -WM_VIEW.y);

  const grad = ctx.createLinearGradient(0, 0, 152, 0);
  grad.addColorStop(0, colors[0]);
  grad.addColorStop(0.55, colors[1]);
  grad.addColorStop(1, colors[2]);

  if (state?.glowBlur && state.glowBlur > 0) {
    ctx.shadowColor = 'rgba(139, 92, 246, 0.5)';
    ctx.shadowBlur = state.glowBlur;
  }

  ctx.strokeStyle = grad;
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';

  for (let i = 0; i < strokes.length; i++) {
    const st = strokes[i];
    const p = state?.progress ? state.progress[i] : 1;
    if (p <= 0.002) continue;

    ctx.lineWidth = state?.strokeWidths ? state.strokeWidths[i] : 8.5;
    if (p < 0.998) {
      ctx.setLineDash([st.length, st.length]);
      ctx.lineDashOffset = st.length * (1 - p);
    } else {
      ctx.setLineDash([]);
      ctx.lineDashOffset = 0;
    }
    ctx.stroke(st.path);
  }
  ctx.setLineDash([]);
  ctx.lineDashOffset = 0;

  // Two dots above i & j
  const d0Scale = state?.dotScales ? state.dotScales[0] : 1;
  const d1Scale = state?.dotScales ? state.dotScales[1] : 1;
  const d0Y = 22 + (state?.dotOffsets ? state.dotOffsets[0] : 0);
  const d1Y = 22 + (state?.dotOffsets ? state.dotOffsets[1] : 0);

  if (d0Scale > 0.01) {
    ctx.fillStyle = '#c39bff';
    ctx.beginPath();
    ctx.arc(92, d0Y, 5.6 * d0Scale, 0, Math.PI * 2);
    ctx.fill();
  }
  if (d1Scale > 0.01) {
    ctx.fillStyle = '#8b5cf6';
    ctx.beginPath();
    ctx.arc(110, d1Y, 5.6 * d1Scale, 0, Math.PI * 2);
    ctx.fill();
  }

  ctx.restore();
}

// ---------------------------------------------------------------------------
// Wordmark Canvas Controller
// ---------------------------------------------------------------------------

export interface WordmarkController {
  destroy: () => void;
}

export function createWordmarkController(
  host: HTMLElement,
  canvas: HTMLCanvasElement,
): WordmarkController {
  const maybeCtx = canvas.getContext('2d');
  if (!maybeCtx) return { destroy: () => {} };
  const ctx: CanvasRenderingContext2D = maybeCtx;

  const reducedMotionMq = window.matchMedia('(prefers-reduced-motion: reduce)');
  let reducedMotion = reducedMotionMq.matches;
  const cloud = new ParticleCloud();
  let spriteCanvas: HTMLCanvasElement | null = null;
  let themeColors: [string, string, string] = getWordmarkThemeColors();

  let lw = 0;
  let lh = 0;
  let pad = 44;
  let cw = 0;
  let ch = 0;
  let dpr = 1;

  let inView = true;
  let destroyed = false;
  let needsRebuild = true;
  let pendingCloudRebuild = false;
  let cloudBuilt = false;

  // Lifecycle state
  let phase: 'waiting' | 'drawing' | 'idle' | 'dusting' | 'fading' = reducedMotion ? 'idle' : 'waiting';
  let drawElapsed = 0;
  let hovElapsed = -1;

  let over = false;
  let mx = -999;
  let my = -999;
  let lx = 0;
  let ly = 0;
  let mvx = 0;
  let mvy = 0;
  let lastMoveTs = 0;
  let touchReleaseTimer: ReturnType<typeof setTimeout> | null = null;

  let fadeProgress = 0;
  let dustAlpha = 0;
  let spriteAlpha = 1;

  const taskId = `wordmark-${Math.random().toString(36).slice(2, 8)}`;

  function clearTouchRelease(): void {
    if (touchReleaseTimer !== null) {
      clearTimeout(touchReleaseTimer);
      touchReleaseTimer = null;
    }
  }

  function computeLayout(): boolean {
    const rect = host.getBoundingClientRect();
    if (rect.width < 10 || rect.height < 10) return false;

    lw = Math.round(rect.width);
    lh = Math.round(rect.height);
    // Generous yet bounded padding so outer scatter fades before any hard edge
    pad = Math.round(Math.max(46, Math.min(98, lh * 0.65)));
    cw = lw + pad * 2;
    ch = lh + pad * 2;
    dpr = clampDpr(rafScheduler.getTier(), cw * ch, rafScheduler.isOverloaded());

    canvas.width = Math.round(cw * dpr);
    canvas.height = Math.round(ch * dpr);
    canvas.style.left = `${-pad}px`;
    canvas.style.top = `${-pad}px`;
    canvas.style.width = `${cw}px`;
    canvas.style.height = `${ch}px`;
    return true;
  }

  function rebuildSpriteOnly(): void {
    if (lw <= 0 || lh <= 0) return;
    themeColors = getWordmarkThemeColors();
    const sp = spriteCanvas ?? document.createElement('canvas');
    sp.width = Math.round(lw * dpr);
    sp.height = Math.round(lh * dpr);
    const spCtx = sp.getContext('2d');
    if (spCtx) {
      spCtx.setTransform(dpr, 0, 0, dpr, 0, 0);
      spCtx.clearRect(0, 0, lw, lh);
      drawWordmarkVector(spCtx, lw, lh, themeColors);
    }
    spriteCanvas = sp;
  }

  function rebuildAssets(): void {
    if (!computeLayout()) return;
    needsRebuild = false;
    pendingCloudRebuild = false;
    cloudBuilt = false;
    themeColors = getWordmarkThemeColors();

    // Cached crisp sprite for fast idle/fade redraws
    rebuildSpriteOnly();
  }

  function ensureCloud(): void {
    if (cloudBuilt) return;
    if (needsRebuild) rebuildAssets();
    if (lw <= 0 || lh <= 0) return;

    const sampleOff = document.createElement('canvas');
    sampleOff.width = lw;
    sampleOff.height = lh;
    const sctx = sampleOff.getContext('2d');
    if (sctx) {
      drawWordmarkVector(sctx, lw, lh, themeColors);
      const small = Math.min(lw, lh);
      const cells = wordmarkCells(lw);
      cloudBuilt = cloud.buildFromCanvas(sampleOff, lw, lh, dpr, {
        maxCells: cells,
        pad,
        repelRadius: Math.min(94, Math.max(24, small * 0.42)),
        forceScale: 0.55 + 0.45 * Math.min(1, small / 140),
      });
    }
  }

  function buildDrawState(): WordmarkDrawState {
    const progress = [0, 0, 0, 0, 0, 0];
    for (let i = 0; i < 6; i++) {
      const localT = Math.max(0, Math.min(1, (drawElapsed - i * 0.13) / 0.8));
      progress[i] = EASE_STROKE(localT);
    }
    const dotT = Math.max(0, Math.min(1, (drawElapsed - 1.0) / 0.5));
    const dotScale = dotT <= 0 ? 0 : EASE_POP(dotT);
    return {
      progress,
      dotScales: [dotScale, dotScale],
    };
  }

  function buildWobbleState(): WordmarkDrawState {
    const strokeWidths = [8.5, 8.5, 8.5, 8.5, 8.5, 8.5];
    for (let i = 0; i < 6; i++) {
      const localT = Math.max(0, Math.min(1, (hovElapsed - i * 0.06) / 0.9));
      if (localT > 0 && localT < 1) {
        if (localT < 0.35) {
          strokeWidths[i] = 8.5 + (12 - 8.5) * (localT / 0.35);
        } else if (localT < 0.65) {
          strokeWidths[i] = 12 + (7.6 - 12) * ((localT - 0.35) / 0.3);
        } else {
          strokeWidths[i] = 7.6 + (8.5 - 7.6) * ((localT - 0.65) / 0.35);
        }
      }
    }

    const hopOffset = (delay: number): number => {
      const t = Math.max(0, Math.min(1, (hovElapsed - delay) / 0.85));
      if (t <= 0 || t >= 1) return 0;
      if (t < 0.3) return -10 * (t / 0.3);
      if (t < 0.55) return -10 + 12 * ((t - 0.3) / 0.25);
      if (t < 0.75) return 2 - 4 * ((t - 0.55) / 0.2);
      return -2 * (1 - (t - 0.75) / 0.25);
    };

    const glowFactor = hovElapsed >= 0 && hovElapsed < 1.2 ? Math.sin((hovElapsed / 1.2) * Math.PI) : 0;

    return {
      strokeWidths,
      dotOffsets: [hopOffset(0), hopOffset(0.12)],
      glowBlur: glowFactor * 14,
    };
  }

  function render(): void {
    if (destroyed) return;
    if (needsRebuild) rebuildAssets();
    if (lw <= 0) return;

    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, cw, ch);

    if (phase === 'waiting') {
      return;
    }

    if (phase === 'drawing') {
      ctx.save();
      ctx.translate(pad, pad);
      drawWordmarkVector(ctx, lw, lh, themeColors, buildDrawState());
      ctx.restore();
      return;
    }

    if (spriteAlpha > 0.01) {
      if (hovElapsed >= 0 && hovElapsed < 1.25) {
        ctx.save();
        ctx.globalAlpha = spriteAlpha;
        ctx.translate(pad, pad);
        drawWordmarkVector(ctx, lw, lh, themeColors, buildWobbleState());
        ctx.restore();
        ctx.globalAlpha = 1;
      } else if (spriteCanvas) {
        ctx.globalAlpha = spriteAlpha;
        ctx.drawImage(spriteCanvas, pad, pad, lw, lh);
        ctx.globalAlpha = 1;
      }
    }

    if ((phase === 'dusting' || phase === 'fading') && dustAlpha > 0.01) {
      cloud.render(ctx, dustAlpha);
    }
  }

  function step(dtSec: number): void {
    if (needsRebuild) rebuildAssets();
    if (reducedMotion) return;

    if (phase === 'drawing') {
      drawElapsed += dtSec;
      if (drawElapsed >= 1.65) {
        phase = 'idle';
        drawElapsed = 1.65;
        if (over) {
          ensureCloud();
          phase = 'dusting';
        }
      }
      return;
    }

    if (hovElapsed >= 0) {
      hovElapsed += dtSec;
      if (hovElapsed >= 1.25) {
        hovElapsed = -1;
      }
    }

    const dt60 = dtSec * 60;
    const mouseDecay = Math.pow(0.82, dt60);
    mvx *= mouseDecay;
    mvy *= mouseDecay;

    if (phase === 'dusting') {
      dustAlpha = Math.min(1, dustAlpha + dtSec * 7.0);
      spriteAlpha = Math.max(0, spriteAlpha - dtSec * 5.8);
      fadeProgress = 0;
      const energy = cloud.step(dtSec, over, mx, my, mvx, mvy);
      if (!over && energy < 1.15) {
        phase = 'fading';
        fadeProgress = Math.max(0, Math.min(1, spriteAlpha));
      }
    } else if (phase === 'fading') {
      cloud.step(dtSec, false, mx, my, 0, 0);
      fadeProgress = Math.min(1, fadeProgress + dtSec / 0.5);
      const s = fadeProgress * fadeProgress * (3 - 2 * fadeProgress);
      spriteAlpha = s;
      dustAlpha = 1 - s;
      if (fadeProgress >= 1) {
        phase = 'idle';
        dustAlpha = 0;
        spriteAlpha = 1;
        if (pendingCloudRebuild) {
          pendingCloudRebuild = false;
          needsRebuild = true;
          rebuildAssets();
        } else {
          cloud.resetToHome();
        }
      }
    }
  }

  function isActive(): boolean {
    if (destroyed || reducedMotion || !inView) return false;
    if (phase === 'drawing' || phase === 'dusting' || phase === 'fading') return true;
    if (hovElapsed >= 0) return true;
    return false;
  }

  function updatePointerCoords(e: PointerEvent): boolean {
    const r = canvas.getBoundingClientRect();
    if (!r.width || !r.height) return false;
    const nextX = (e.clientX - r.left) * (cw / r.width);
    const nextY = (e.clientY - r.top) * (ch / r.height);
    const now = performance.now();
    const fresh = mx < -900;

    if (fresh) {
      lx = nextX;
      ly = nextY;
      mvx = 0;
      mvy = 0;
    } else {
      const dtMove = Math.max(2, now - lastMoveTs);
      const scale60 = 16.6667 / dtMove;
      const ivx = Math.max(-45, Math.min(45, (nextX - lx) * scale60));
      const ivy = Math.max(-45, Math.min(45, (nextY - ly) * scale60));
      mvx = mvx * 0.5 + ivx * 0.5;
      mvy = mvy * 0.5 + ivy * 0.5;
      lx = nextX;
      ly = nextY;
    }

    lastMoveTs = now;
    mx = nextX;
    my = nextY;

    const hitMargin = Math.min(16, pad * 0.35);
    return (
      mx >= pad - hitMargin &&
      mx <= pad + lw + hitMargin &&
      my >= pad - hitMargin &&
      my <= pad + lh + hitMargin
    );
  }

  const onEnter = (e: PointerEvent) => {
    if (reducedMotion) return;
    clearTouchRelease();
    const inside = updatePointerCoords(e);
    mvx = 0;
    mvy = 0;
    if (inside) {
      over = true;
      if (phase === 'waiting' || phase === 'drawing') return;
      if (phase === 'idle') hovElapsed = 0;
      ensureCloud();
      phase = 'dusting';
      rafScheduler.wake();
    }
  };

  const onMove = (e: PointerEvent) => {
    if (reducedMotion) return;
    clearTouchRelease();
    const inside = updatePointerCoords(e);
    if (inside) {
      over = true;
      if (phase === 'waiting' || phase === 'drawing') return;
      if (phase === 'idle' || phase === 'fading') {
        ensureCloud();
        phase = 'dusting';
      }
      rafScheduler.wake();
    } else if (over) {
      over = false;
      mx = -999;
      my = -999;
    }
  };

  const onLeave = () => {
    clearTouchRelease();
    over = false;
    mx = -999;
    my = -999;
  };

  const onDown = (e: PointerEvent) => {
    if (reducedMotion || phase === 'waiting' || phase === 'drawing') return;
    clearTouchRelease();
    const inside = updatePointerCoords(e);
    if (!inside) return;
    over = true;
    ensureCloud();
    phase = 'dusting';
    cloud.burst(mx, my);
    rafScheduler.wake();
    if (e.pointerType !== 'mouse') {
      touchReleaseTimer = setTimeout(() => {
        touchReleaseTimer = null;
        over = false;
        mx = -999;
        my = -999;
      }, 90);
    }
  };

  host.addEventListener('pointerenter', onEnter);
  host.addEventListener('pointermove', onMove);
  host.addEventListener('pointerleave', onLeave);
  host.addEventListener('pointerdown', onDown);

  let ro: ResizeObserver | null = null;
  let resizeTimer: ReturnType<typeof setTimeout> | null = null;
  if ('ResizeObserver' in window) {
    ro = new ResizeObserver(() => {
      if (resizeTimer) clearTimeout(resizeTimer);
      resizeTimer = setTimeout(() => {
        if (destroyed) return;
        if (phase === 'dusting' || phase === 'fading') {
          pendingCloudRebuild = true;
          return;
        }
        needsRebuild = true;
        render();
        rafScheduler.wake();
      }, 120);
    });
    ro.observe(host);
  }

  let io: IntersectionObserver | null = null;
  if ('IntersectionObserver' in window) {
    io = new IntersectionObserver(
      (entries) => {
        inView = entries[0]?.isIntersecting ?? true;
        if (inView && isActive()) {
          rafScheduler.wake();
        }
      },
      { rootMargin: '120px' },
    );
    io.observe(host);
  }

  const refreshTheme = () => {
    if (destroyed) return;
    if (phase === 'dusting' || phase === 'fading') {
      rebuildSpriteOnly();
      pendingCloudRebuild = true;
      return;
    }
    needsRebuild = true;
    render();
  };
  // The browser may drop the pixels of a canvas (GPU memory pressure, a tab left
  // long in the background); the idle wordmark draws nothing more on its own,
  // so it would stay blank until hovered. Draw it again when the canvas is back.
  canvas.addEventListener('contextrestored', refreshTheme);
  const mo = new MutationObserver(refreshTheme);
  mo.observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
  const colorSchemeMq = window.matchMedia('(prefers-color-scheme: light)');
  colorSchemeMq.addEventListener('change', refreshTheme);

  const onReducedMotionChange = () => {
    if (destroyed) return;
    reducedMotion = reducedMotionMq.matches;
    if (reducedMotion) {
      clearTouchRelease();
      phase = 'idle';
      over = false;
      mx = -999;
      my = -999;
      hovElapsed = -1;
      dustAlpha = 0;
      spriteAlpha = 1;
      if (pendingCloudRebuild) {
        pendingCloudRebuild = false;
        needsRebuild = true;
        rebuildAssets();
      } else if (cloudBuilt) {
        cloud.resetToHome();
      }
      render();
    } else if (inView && isActive()) {
      rafScheduler.wake();
    }
  };
  reducedMotionMq.addEventListener('change', onReducedMotionChange);

  rebuildAssets();
  render();

  const unregister = rafScheduler.register({
    id: taskId,
    isActive,
    step: (dt) => step(dt),
    render: () => render(),
    onTierChange: () => {
      if (phase === 'waiting' || phase === 'drawing' || phase === 'idle') {
        needsRebuild = true;
        if (phase === 'idle') {
          render();
        }
      } else {
        pendingCloudRebuild = true;
      }
    },
  });

  let waitTimer: ReturnType<typeof setTimeout> | null = null;
  const startDrawing = () => {
    if (waitTimer !== null) {
      clearTimeout(waitTimer);
      waitTimer = null;
    }
    if (destroyed || reducedMotion) return;
    if (phase === 'waiting') {
      phase = 'drawing';
      drawElapsed = 0;
      rafScheduler.wake();
    }
  };

  if (phase === 'waiting') {
    waitTimer = setTimeout(startDrawing, 2500);
  }
  const cancelBootSub = onBootDone(startDrawing);

  return {
    destroy: () => {
      destroyed = true;
      if (waitTimer !== null) clearTimeout(waitTimer);
      cancelBootSub();
      unregister();
      clearTouchRelease();
      if (resizeTimer) clearTimeout(resizeTimer);
      ro?.disconnect();
      io?.disconnect();
      mo.disconnect();
      canvas.removeEventListener('contextrestored', refreshTheme);
      colorSchemeMq.removeEventListener('change', refreshTheme);
      reducedMotionMq.removeEventListener('change', onReducedMotionChange);
      host.removeEventListener('pointerenter', onEnter);
      host.removeEventListener('pointermove', onMove);
      host.removeEventListener('pointerleave', onLeave);
      host.removeEventListener('pointerdown', onDown);
    },
  };
}
