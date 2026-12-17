// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

'use client';

// ↑ ↑ ↓ ↓ ← → ← → b a : the hero terminal turns into a tiny first-person shooter, one level, a few bugs.
// Everything is drawn here, nothing comes from another game. WASD or arrows move and turn, space or click shoots,
// the mouse looks around once you click the screen, Enter starts again, Esc leaves.

const CODE = ['ArrowUp', 'ArrowUp', 'ArrowDown', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'ArrowLeft', 'ArrowRight', 'b', 'a'];
const MAP = [
  '################',
  '#..............#',
  '#..##....##....#',
  '#..#......#....#',
  '#.........#....#',
  '#....##........#',
  '#....##....#...#',
  '#..........#...#',
  '#..#...........#',
  '#..#....####...#',
  '#.......#......#',
  '#...##..#..##..#',
  '#...##.........#',
  '#..........#...#',
  '#..............#',
  '################',
];

const N = 16;
const H = 200;
const BUGS_POS: readonly [number, number][] = [
  [13.5, 1.5], [9.5, 1.5], [7.5, 3.5], [13.5, 6.5], [3.5, 7.5],
  [6.5, 10.5], [13.5, 10.5], [9.5, 12.5], [12.5, 13.5], [3.5, 13.5],
];

const LEVELS = [
  { name: 'intern, day one', sub: 'the bugs are as lost as you', count: 6, bugHp: 2, speed: 0.7, bite: 5, grace: 2.5 },
  { name: 'legacy code, no docs', sub: 'nobody knows why it works', count: 10, bugHp: 4, speed: 1.3, bite: 11, grace: 1.5 },
  { name: 'deploy on friday, 6pm', sub: 'rollback is not an option', count: 10, bugHp: 9999, speed: 3.4, bite: 16, grace: 0.6 },
];

type Rgb = [number, number, number];
interface Bug {
  x: number;
  y: number;
  hp: number;
  hit: number;
  bite: number;
  ph: number;
}

function rgb(r: number, g: number, b: number): number {
  return (0xff000000 | (b << 16) | (g << 8) | r) >>> 0;
}

function noise(x: number, y: number): number {
  let h = (Math.imul(x, 374761393) + Math.imul(y, 668265263)) | 0;
  h = Math.imul(h ^ (h >>> 13), 1274126177);
  return ((h ^ (h >>> 16)) & 255) / 255;
}

function clamp(v: number): number {
  return v < 0 ? 0 : v > 255 ? 255 : v | 0;
}

function tex(fn: (x: number, y: number) => Rgb): Uint32Array {
  const t = new Uint32Array(4096);
  for (let y = 0; y < 64; y++) {
    for (let x = 0; x < 64; x++) {
      const c = fn(x, y);
      const n = (noise(x, y) - 0.5) * 22;
      t[y * 64 + x] = rgb(clamp(c[0] + n), clamp(c[1] + n), clamp(c[2] + n));
    }
  }
  return t;
}

const BRICK = tex((x, y) => {
  const row = y >> 4;
  const bx = (x + (row & 1) * 16) & 31;
  const id = (((x + (row & 1) * 16) >> 5) + row * 3) & 3;
  if ((y & 15) === 0 || bx === 0) return [28, 22, 46];
  if ((y & 15) === 1 || bx === 1) return [138, 122, 188];
  if ((y & 15) === 15 || bx === 31) return [64, 54, 96];
  const t = [0, 10, -8, 6][id];
  return [104 + t, 90 + t, 146 + t];
});

const PANEL = tex((x, y) => {
  const px = x & 31;
  const py = y & 31;
  if (px < 2 || py < 2) return [58, 26, 18];
  if (px > 29 || py > 29) return [124, 58, 34];
  if (py >= 24 && py < 29) return ((x + y) >> 2) & 1 ? [236, 190, 52] : [36, 28, 24];
  if ((px === 4 || px === 27) && (py === 4 || py === 20)) return [250, 190, 140];
  return [176, 84, 48];
});

const FLOOR = tex((x, y) =>
  (x & 31) === 0 || (y & 31) === 0
    ? [20, 15, 36]
    : ((x >> 5) + (y >> 5)) & 1
      ? [48, 38, 78]
      : [40, 31, 66],
);

const CEIL = tex((x, y) =>
  (x & 63) < 2 || (y & 63) < 2
    ? [12, 9, 22]
    : x > 22 && x < 42 && y > 26 && y < 38
      ? [150, 128, 220]
      : [30, 24, 52],
);

const SW = 32;
const SH = 48;
const EYE = rgb(255, 232, 60);
const EYE_RGB: Rgb = [255, 232, 60];
const BONE: Rgb = [244, 236, 206];

function sprite(fn: (x: number, y: number) => Rgb | null): Uint32Array {
  const a = new Uint32Array(SW * SH);
  for (let y = 0; y < SH; y++) {
    for (let x = 0; x < SW; x++) {
      const c = fn(x, y);
      a[y * SW + x] = c ? rgb(c[0], c[1], c[2]) : 0;
    }
  }
  const o = a.slice();
  for (let y = 0; y < SH; y++) {
    for (let x = 0; x < SW; x++) {
      if (a[y * SW + x]) continue;
      if (
        (x > 0 && a[y * SW + x - 1]) ||
        (x < SW - 1 && a[y * SW + x + 1]) ||
        (y > 0 && a[(y - 1) * SW + x]) ||
        (y < SH - 1 && a[(y + 1) * SW + x])
      ) {
        o[y * SW + x] = rgb(22, 3, 8);
      }
    }
  }
  return o;
}

const BAYER = [
  [0, 8, 2, 10],
  [12, 4, 14, 6],
  [3, 11, 1, 9],
  [15, 7, 13, 5],
];
const SKIN: Rgb[] = [
  [62, 8, 14],
  [118, 16, 22],
  [170, 34, 26],
  [222, 78, 40],
];

function flesh(x: number, y: number, light: number): Rgb {
  const v = light + (BAYER[y & 3][x & 3] / 16 - 0.5) * 0.55 + (noise(x, y) - 0.5) * 0.25;
  return SKIN[v < 0.25 ? 0 : v < 0.5 ? 1 : v < 0.75 ? 2 : 3];
}

function ell(x: number, y: number, cx: number, cy: number, rx: number, ry: number): number {
  return Math.pow((x - cx) / rx, 2) + Math.pow((y - cy) / ry, 2);
}

function headPix(x: number, y: number, open: number): Rgb | null {
  const mx = Math.abs(x - 15.5);
  const side = x < 16 ? 0 : 1;
  const hx = 5 + y * 0.5;
  const hw = 0.9 + y * 0.22;
  const hxx = side ? 31 - x : x;
  if (y >= 0 && y < 9 && Math.abs(hxx - hx) < hw) return y < 3 ? BONE : hxx < hx ? [200, 186, 150] : BONE;
  const d = ell(x, y, 15.5, 16.5, 12.5, 11.5);
  if (d > 1) return null;
  const light = 0.55 - (x - 15.5) * 0.018 - (y - 16.5) * 0.02 - d * 0.35;
  if (mx > 2.5 && mx < 11.5 && Math.abs(y - (9.5 - (mx - 3) * 0.375)) < 1.1) return [40, 4, 10];
  if (mx > 3.5 && mx < 9.5 && y >= 10 && y < 15) {
    if (Math.abs(mx - 6.5) < 0.7) return [24, 2, 6];
    return y === 10 || y === 14 || mx > 8.8 || mx < 4.2 ? [236, 120, 30] : EYE_RGB;
  }
  if (y === 16 && mx > 1.2 && mx < 2.6) return [30, 3, 8];
  const mt = 19;
  const mh = 5 + open * 6;
  const my = y - mt;
  if (my >= 0 && my < mh && mx < 9.5 * Math.sqrt(Math.max(0, 1 - Math.pow(my / mh - 0.15, 2)))) {
    const teethTop = my < 4 && ((x & 3) === 1 || (x & 3) === 2) && my < ((x & 3) === 1 ? 3 : 4);
    const teethBot = my >= mh - 3 && ((x & 3) === 3 || (x & 3) === 0) && my >= mh - ((x & 3) === 3 ? 2 : 3);
    if (teethTop || teethBot) return my > 1 || teethBot ? [240, 232, 196] : [216, 206, 170];
    if (open && my > mh - 5 && mx < 3.2) return [214, 64, 88];
    return [58, 3, 10];
  }
  if (open && y >= mt + mh && y < mt + mh + 3 + ((x * 5) & 3) && (x === 9 || x === 22 || x === 13 || x === 18)) {
    return [190, 18, 22];
  }
  if (noise(x * 3, y * 3) > 0.93 && d > 0.2) return [48, 4, 12];
  return flesh(x, y, light);
}

function limb(x: number, y: number, pts: [number, number][], rad: number[]): [number, number] {
  let best = 2;
  let part = 0;
  for (let k = 0; k < pts.length - 1; k++) {
    const ax = pts[k][0];
    const ay = pts[k][1];
    const vx = pts[k + 1][0] - ax;
    const vy = pts[k + 1][1] - ay;
    let t = ((x - ax) * vx + (y - ay) * vy) / (vx * vx + vy * vy);
    t = t < 0 ? 0 : t > 1 ? 1 : t;
    const d = Math.hypot(ax + vx * t - x, ay + vy * t - y) / (rad[k] + (rad[k + 1] - rad[k]) * t);
    if (d < best) {
      best = d;
      part = k + t;
    }
  }
  return [best, part];
}

function demon(step: number, open: number): Uint32Array {
  return sprite((x, y) => {
    const dx = x - 15.5;
    const mx = Math.abs(dx);
    const s = dx < 0 ? -1 : 1;
    const S = 0.7;
    const sw = step ? 1 : -1;
    let hx = Math.round(15.5 + dx / S);
    const hy = Math.round(16.5 + (y - 13.5) / S);
    if (hy > 16 && Math.abs(hx - 15.5) > 12.2 - (hy - 16) * 1.05) hx = -99;
    const h = hx === -99 ? null : headPix(hx, hy, open);
    if (h) return h;
    const armSw = s * sw;
    const hand: [number, number] = [15.5 + s * (13.4 - armSw * 0.8), 38.6 + armSw * 1.4];
    const arm = limb(x, y, [[15.5 + s * 8.4, 22.8], [15.5 + s * (13.8 + armSw * 0.3), 30 + armSw * 0.8], hand], [3.4, 2.7, 2.1]);
    if (arm[0] < 1) return flesh(x, y, 0.42 + (s > 0 ? -0.1 : 0.06) - arm[0] * 0.2 + (arm[1] > 1.05 ? -0.04 : 0));
    const cx = x - hand[0];
    const cy = y - hand[1];
    for (let k = -1; k <= 1; k++) {
      if (cy > 0.5 && cy < 5.2 - Math.abs(k) && Math.abs(cx - (k * 1.7 + s * k * cy * 0.15)) < 0.8 - cy * 0.09) {
        return cy < 3 ? [150, 130, 100] : BONE;
      }
    }
    const tw = 9.3 - Math.max(0, y - 22) * 0.42;
    const top = 19.6 + Math.max(0, mx - 3) * 0.55;
    if (y >= top && y < 33 && mx < tw) {
      const lit = 0.58 - dx * 0.03 - Math.max(0, y - 28) * 0.02;
      if (y >= 23 && y < 29 && mx > 1 && mx < 6.6 && Math.abs(y - (27 - Math.abs(mx - 3.8) * 0.4)) < 0.6) return [50, 6, 12];
      if (mx < 0.7 && y > 22) return [90, 10, 18];
      if (y >= 29 && mx > 0.9 && mx < 4.2 && (y & 1) === 0) return [58, 5, 12];
      return flesh(x, y, lit);
    }
    if (y >= 32 && y < 35.5 && mx < 7.2) return mx < 1.4 ? BONE : [60, 36, 50];
    const lift = s * sw > 0 ? -1.6 : 0.4;
    const leg = limb(
      x,
      y,
      [
        [15.5 + s * 4.4, 34.2],
        [15.5 + s * 7.6, 39.2 + lift],
        [15.5 + s * 4.8, 44.2],
        [15.5 + s * 8.2, 46.3],
      ],
      [4, 3.3, 2.1, 2.1],
    );
    if (leg[0] < 1) return leg[1] > 2.4 ? [30, 20, 28] : flesh(x, y, 0.4 - leg[0] * 0.22 - (s > 0 ? 0.08 : 0));
    const tail = limb(x, y, [[15.5, 34.5], [20.5, 41.5 + sw * 0.5], [27, 39.5], [29.2, 33.6]], [2.2, 1.7, 1.2, 0.5]);
    if (tail[0] < 1) return tail[1] > 2.5 ? BONE : flesh(x, y, 0.3 - tail[0] * 0.1);
    return null;
  });
}

const BUG = [demon(0, 0), demon(1, 1)];
const SPLAT = sprite((x, y0) => {
  const y = y0 - 20;
  const pool = Math.pow((x - 15.5) / 14, 2) + Math.pow((y - 27.5) / 3.6, 2);
  const sd = Math.hypot(x - 15.5, (y - 23.5) * 1.1);
  if (sd < 4.6 && y < 27) {
    if ((x === 13 || x === 14 || x === 17 || x === 18) && (y === 22 || y === 23)) return [20, 2, 6];
    if (y === 26 && (x & 1)) return [90, 80, 60];
    return sd > 3.4 ? [170, 158, 124] : [240, 232, 196];
  }
  if (pool < 1) {
    const n = noise(x, y0);
    if (n > 0.92) return [255, 120, 120];
    if (pool > 0.65) return [96, 10, 18];
    return n > 0.6 ? [150, 20, 26] : [118, 12, 20];
  }
  if ((x - 5) * (x - 5) + (y - 26) * (y - 26) < 3 || (x - 26) * (x - 26) + (y - 25) * (y - 25) < 4) return [176, 34, 30];
  return null;
});

const NAVY: Rgb = [26, 24, 92];
const SK_L: Rgb = [255, 200, 168];
const SK_D: Rgb = [192, 138, 132];
const HAIR: Rgb = [252, 208, 140];
const HAIR_D: Rgb = [204, 160, 100];
const TEETH: Rgb = [250, 250, 246];

function facePix(x: number, y: number, mood: string, look: number): Rgb | null {
  const ux = x - 11.5;
  const uax = Math.abs(ux);
  const cx = ux - look * 1.2;
  const ax = Math.abs(cx);
  const dead = mood === 'dead';
  const hurt = mood === 'hurt' || mood === 'bad' || mood === 'shout';
  const jaw = y >= 19 ? (y - 19) * 1.25 : 0;
  const inFace = x >= 1 + jaw && x <= 22 - jaw && y >= 1 && y <= 22 && !(y < 2 && uax > 7.6);
  const shade = ux < -1.7;
  const lensBottom = 15.3 - Math.abs(ax - 5.6) * 0.4;
  const inShades = y >= 11 && y < lensBottom && !(ax < 1.3 && y >= 12.6);
  if (inShades) {
    if (mood === 'bad' && ux > 0 && (x + y) % 4 === 0) return [150, 160, 215];
    if (dead && (x - y) % 5 === 0) return [150, 160, 215];
    if (y === 12 && ax > 4.6 && ax < 6.6) return [74, 78, 150];
    return NAVY;
  }
  if (!inFace) return null;
  const cut = 4.2 + (ax < 2.6 ? (2.6 - ax) * 0.8 : 0);
  if (y < cut || (uax > 9 && y < 11)) {
    if (y === 3 && uax > 2 && uax < 8) return [255, 238, 196];
    return shade ? HAIR_D : HAIR;
  }
  const skin = shade ? SK_D : SK_L;
  if (hurt && x === 15 && y >= 5 && y < 8) return [190, 24, 32];
  if (
    (mood === 'bad' || dead) &&
    ((x === 16 && y >= 5 && y < 7) || (x === 4 && y >= 16 && y < 19) || (x === 19 && y >= 16 && y < 18))
  ) {
    return [190, 24, 32];
  }
  if (ax > 0.8 && ax < 8.4 && y < 11 && y >= 8.4 + (8 - Math.min(ax, 8)) * 0.22) return NAVY;
  if (ax < 1.6 && y >= 12 && y < 18) {
    return y >= 16.4 && ax > 0.6 ? [196, 140, 130] : shade ? [232, 176, 160] : [255, 218, 196];
  }
  const my = y - 18;
  if (my >= 0 && my < 4 && uax < 7.6) {
    const edge = my < 1 || my >= 3 || uax > 6.6 || (my === 1 && uax > 5.6);
    if (mood === 'shout' || dead) {
      return edge ? NAVY : my === 1 ? TEETH : uax < 2.4 ? [200, 60, 80] : [60, 16, 30];
    }
    if (mood === 'bad') return edge ? NAVY : x & 1 ? TEETH : [214, 100, 100];
    return edge
      ? NAVY
      : my === 2 && (x + 2) % 4 === 0
        ? [200, 210, 204]
        : my === 1 && x % 5 === 1
          ? [200, 210, 204]
          : TEETH;
  }
  if (uax < 3 && y >= 22) return [170, 118, 110];
  return skin;
}

const GUN_W = 24;
const GUN_H = 26;

function buildFaces(): Record<string, HTMLCanvasElement> {
  const out: Record<string, HTMLCanvasElement> = {};
  ['ok', 'shout', 'hurt', 'bad', 'dead'].forEach((m) => {
    [-1, 0, 1].forEach((l) => {
      const cv = document.createElement('canvas');
      const c = cv.getContext('2d');
      cv.width = 24;
      cv.height = 24;
      if (!c) return;
      const a: (Rgb | null)[] = [];
      for (let y = 0; y < 24; y++) {
        for (let x = 0; x < 24; x++) a[y * 24 + x] = facePix(x, y, m, l);
      }
      for (let y = 0; y < 24; y++) {
        for (let x = 0; x < 24; x++) {
          let p = a[y * 24 + x];
          if (
            !p &&
            ((x > 0 && a[y * 24 + x - 1]) ||
              (x < 23 && a[y * 24 + x + 1]) ||
              (y > 0 && a[(y - 1) * 24 + x]) ||
              (y < 23 && a[(y + 1) * 24 + x]))
          ) {
            p = NAVY;
          }
          if (p) {
            c.fillStyle = `rgb(${p[0]},${p[1]},${p[2]})`;
            c.fillRect(x, y, 1, 1);
          }
        }
      }
      out[`${m}${l}`] = cv;
    });
  });
  return out;
}

function buildGun(): HTMLCanvasElement {
  const cv = document.createElement('canvas');
  const c = cv.getContext('2d');
  cv.width = GUN_W;
  cv.height = GUN_H;
  if (!c) return cv;
  for (let y = 0; y < GUN_H; y++) {
    for (let x = 0; x < GUN_W; x++) {
      const dx = x - 11.5;
      const adx = Math.abs(dx);
      let col: string | null = null;
      const hand = y >= 15 && adx <= Math.min(11.5, 7.5 + (y - 15) * 1.5);
      if (hand) {
        col =
          y >= 23
            ? '#c47a4a'
            : dx > 6
              ? '#b8703c'
              : y === 18 && adx < 5.5 && dx > -5.5
                ? '#ffd9b0'
                : dx < -1 && y < 22
                  ? '#f4bd8c'
                  : '#e8a070';
        if (y === 15 || (adx > 10.4 && y > 18)) col = '#9a5a30';
        if (y >= 15 && y < 18 && dx > 3) col = '#a8663a';
      }
      const hw = 1.5 + (y - 2) * 0.43;
      if (y >= 2 && y < 19 && adx <= Math.min(hw, 6.9)) {
        const edge = adx > Math.min(hw, 6.9) - 1;
        col = edge ? '#2a2a30' : adx < 1.2 ? (y < 7 ? '#c4c4cc' : '#9a9aa2') : dx < 0 ? '#74747c' : '#5a5a62';
        if (y >= 7 && y < 9 && adx < 4.6 && adx > 1.2) col = '#3a3a40';
        if (y >= 10 && y < 12 && adx < hw - 1.6 && adx > 1.2) col = dx < 0 ? '#8a8a92' : '#6c6c74';
        if (y >= 13 && adx < 4.4) col = y < 15 ? '#2a2a30' : '#17171c';
        if (y >= 13 && y < 18 && adx >= 4.4 && adx < 5.6) col = '#3c3c42';
      }
      if (y < 2 && (x === 11 || x === 12)) col = '#17171c';
      if (col) {
        c.fillStyle = col;
        c.fillRect(x, y, 1, 1);
      }
    }
  }
  return cv;
}

function solid(x: number, y: number): boolean {
  return x < 0 || y < 0 || x >= N || y >= N || MAP[Math.floor(y)][Math.floor(x)] === '#';
}

const RIFF = [
  [0, 0, 12, 0, 0, 0, 10, 0, 0, 0, 12, 0, 0, 13, 12, 10],
  [0, 0, 12, 0, 0, 0, 10, 0, 0, 0, 8, 0, 0, 7, 6, 7],
  [0, 0, 12, 0, 0, 0, 10, 0, 0, 0, 12, 0, 0, 13, 12, 10],
  [0, 0, 3, 0, 0, 0, 5, 0, 6, 6, 7, 0, 10, 0, 7, 6],
];
const ROOT = [0, 0, 0, -4];
const LEAD: (readonly [number, number, number][] | null)[] = [
  null,
  [
    [0, 19, 3],
    [4, 17, 2],
    [6, 15, 2],
    [8, 14, 4],
  ],
  null,
  [
    [0, 15, 3],
    [4, 14, 2],
    [6, 12, 2],
    [8, 11, 4],
    [12, 12, 2],
    [14, 14, 2],
  ],
];
const SKULL = [
  '...wwwww...',
  '..wwwwwww..',
  '.wwwwwwwww.',
  '.wEEwwwEEw.',
  '.wEEwwwEEw.',
  '.wwwwdwwww.',
  '..wwwwwww..',
  '...wwwww...',
  '...wkwkw...',
  '...wwwww...',
];

function getGeistFontFamily(): string {
  try {
    const v = getComputedStyle(document.documentElement).getPropertyValue('--font-geist-mono').trim();
    if (v) return `${v}, "Geist Mono", monospace`;
  } catch {
    // ignore
  }
  return '"Geist Mono", monospace';
}

export function initEgg(): () => void {
  let at = 0;
  let word = '';
  let game: { stop: () => void } | null = null;
  let FACE: Record<string, HTMLCanvasElement> | null = null;
  let GUN: HTMLCanvasElement | null = null;

  function start() {
    const demo = document.getElementById('demo');
    if (!demo || game) return;
    FACE = FACE || buildFaces();
    GUN = GUN || buildGun();
    const faces = FACE;
    const gun = GUN;
    const geist = getGeistFontFamily();

    let W = 320;
    let PL = 0.66;

    demo.scrollIntoView({
      block: 'center',
      behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth',
    });

    const ov = document.createElement('div');
    ov.className = 'arcade';
    ov.innerHTML =
      `<div class="ar-box"><div class="ar-top"><b>ouija séance</b><span class="ar-sc"></span><span class="ar-x" title="Esc">esc</span></div>` +
      `<canvas class="ar-cv" width="${W}" height="${H}" aria-label="First-person shooter"></canvas>` +
      `<div class="ar-ft"><span>wasd / arrows move</span><span>space / click shoot</span><span>click to look with the mouse</span><span>esc leave</span></div></div>`;
    demo.appendChild(ov);

    const cv = ov.querySelector('.ar-cv') as HTMLCanvasElement;
    const gCtx = cv.getContext('2d');
    const sc = ov.querySelector('.ar-sc') as HTMLElement;
    if (!gCtx) {
      ov.remove();
      return;
    }
    const g = gCtx;

    const rc0 = cv.getBoundingClientRect();
    if (rc0.width && rc0.height) {
      W = Math.max(320, Math.min(520, Math.round((H * rc0.width) / rc0.height)));
      PL = (0.66 * W) / 320;
      cv.width = W;
    }

    const img = g.createImageData(W, H);
    const fb = new Uint32Array(img.data.buffer);
    let keys: Record<string, boolean> = {};
    const zb = new Array<number>(W);
    let raf = 0;
    let last = 0;
    let ac: AudioContext | null = null;
    let p = { x: 1.5, y: 14.5, a: -Math.PI / 2 };
    let bugs: Bug[] = [];
    let hp = 100;
    let state: 'menu' | 'play' | 'dead' | 'won' = 'menu';
    let cool = 0;
    let flash = 0;
    let hurt = 0;
    let recoil = 0;
    let grace = 0;
    let lv = 0;
    let cur = LEVELS[0];
    let endSel = 0;

    let mus: { out: GainNode; dist: WaveShaperNode; step: number; next: number; timer: ReturnType<typeof setInterval> } | null = null;
    let nbuf: AudioBuffer | null = null;
    let pixCv: HTMLCanvasElement | null = null;

    function build() {
      cur = LEVELS[lv];
      p = { x: 1.5, y: 14.5, a: -Math.PI / 2 };
      bugs = BUGS_POS.slice(0, cur.count).map((b) => ({
        x: b[0],
        y: b[1],
        hp: cur.bugHp,
        hit: 0,
        bite: 0,
        ph: Math.random() * 6,
      }));
      hp = 100;
      cool = 0;
      flash = 0;
      hurt = 0;
      recoil = 0;
      grace = cur.grace;
    }

    function getAc(): AudioContext {
      if (!ac) {
        const Ctor = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
        ac = new Ctor();
      }
      return ac;
    }

    function sfx(f0: number, f1: number, len: number, type: OscillatorType, vol: number) {
      try {
        const ctx = getAc();
        const o = ctx.createOscillator();
        const v = ctx.createGain();
        const t = ctx.currentTime;
        o.type = type;
        o.frequency.setValueAtTime(f0, t);
        o.frequency.exponentialRampToValueAtTime(f1, t + len);
        v.gain.setValueAtTime(vol, t);
        v.gain.exponentialRampToValueAtTime(0.001, t + len);
        o.connect(v);
        v.connect(ctx.destination);
        o.start(t);
        o.stop(t + len);
      } catch {
        // ignore audio block
      }
    }

    function noiseBuf(ctx: AudioContext): AudioBuffer {
      if (!nbuf) {
        nbuf = ctx.createBuffer(1, ctx.sampleRate * 0.3, ctx.sampleRate);
        const d = nbuf.getChannelData(0);
        for (let i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1;
      }
      return nbuf;
    }

    function hz(semi: number): number {
      return 82.41 * Math.pow(2, semi / 12);
    }

    function tone(ctx: AudioContext, type: OscillatorType, f: number, t: number, len: number, vol: number, dest: AudioNode) {
      const o = ctx.createOscillator();
      const v = ctx.createGain();
      o.type = type;
      o.frequency.setValueAtTime(f, t);
      v.gain.setValueAtTime(vol, t);
      v.gain.exponentialRampToValueAtTime(0.001, t + len);
      o.connect(v);
      v.connect(dest);
      o.start(t);
      o.stop(t + len + 0.02);
    }

    function hit(ctx: AudioContext, f0: number, f1: number, t: number, len: number, vol: number, dest: AudioNode) {
      const o = ctx.createOscillator();
      const v = ctx.createGain();
      o.frequency.setValueAtTime(f0, t);
      o.frequency.exponentialRampToValueAtTime(f1, t + len);
      v.gain.setValueAtTime(vol, t);
      v.gain.exponentialRampToValueAtTime(0.001, t + len);
      o.connect(v);
      v.connect(dest);
      o.start(t);
      o.stop(t + len + 0.02);
    }

    function burst(ctx: AudioContext, t: number, len: number, vol: number, type: BiquadFilterType, freq: number, dest: AudioNode) {
      const src = ctx.createBufferSource();
      const f = ctx.createBiquadFilter();
      const v = ctx.createGain();
      src.buffer = noiseBuf(ctx);
      f.type = type;
      f.frequency.value = freq;
      v.gain.setValueAtTime(vol, t);
      v.gain.exponentialRampToValueAtTime(0.001, t + len);
      src.connect(f);
      f.connect(v);
      v.connect(dest);
      src.start(t);
      src.stop(t + len + 0.02);
    }

    function musicStep(ctx: AudioContext, n: number, t: number) {
      if (!mus) return;
      const bar = (n >> 4) & 3;
      const st = n & 15;
      const note = RIFF[bar][st];
      const out = mus.out;
      tone(ctx, 'sawtooth', hz(ROOT[bar] + note), t, note === 0 ? 0.075 : 0.12, 0.55, mus.dist);
      if (st % 4 === 0) tone(ctx, 'triangle', hz(ROOT[bar] - 12), t, 0.36, 0.7, out);
      if (st === 0 || st === 8 || st === 10 || (st === 14 && bar === 3)) hit(ctx, 130, 38, t, 0.13, 0.9, out);
      if (st === 4 || st === 12) {
        burst(ctx, t, 0.13, 0.6, 'bandpass', 1900, out);
        tone(ctx, 'triangle', 190, t, 0.07, 0.4, out);
      }
      if (st % 2 === 0) burst(ctx, t, 0.03, 0.22, 'highpass', 7500, out);
      const l = LEAD[bar];
      if (l) l.forEach((e) => { if (e[0] === st) tone(ctx, 'square', hz(e[1]), t, e[2] * 0.1, 0.09, out); });
    }

    function musicTick() {
      if (!mus || !ac) return;
      while (mus.next < ac.currentTime + 0.18) {
        musicStep(ac, mus.step, mus.next);
        mus.next += 0.1;
        mus.step++;
      }
    }

    function startMusic() {
      if (mus) return;
      try {
        const ctx = getAc();
        if (ctx.state === 'suspended') ctx.resume();
        const out = ctx.createGain();
        const dist = ctx.createWaveShaper();
        const lp = ctx.createBiquadFilter();
        const curve = new Float32Array(256);
        for (let i = 0; i < 256; i++) {
          const xx = i / 128 - 1;
          curve[i] = Math.tanh(xx * 14);
        }
        dist.curve = curve;
        lp.type = 'lowpass';
        lp.frequency.value = 2400;
        dist.connect(lp);
        lp.connect(out);
        out.gain.value = 0.17;
        out.connect(ctx.destination);
        mus = { out, dist, step: 0, next: ctx.currentTime + 0.12, timer: setInterval(musicTick, 30) };
      } catch {
        mus = null;
      }
    }

    function stopMusic() {
      if (!mus) return;
      const m = mus;
      mus = null;
      clearInterval(m.timer);
      try {
        if (ac) {
          m.out.gain.setTargetAtTime(0, ac.currentTime, 0.12);
          setTimeout(() => {
            try {
              m.out.disconnect();
            } catch {
              // ignore
            }
          }, 700);
        }
      } catch {
        // ignore
      }
    }

    function duck() {
      if (!mus || !ac) return;
      const gn = mus.out.gain;
      const t = ac.currentTime;
      gn.cancelScheduledValues(t);
      gn.setTargetAtTime(0.04, t, 0.006);
      gn.setTargetAtTime(0.17, t + 0.14, 0.09);
    }

    function bang() {
      try {
        const ctx = getAc();
        burst(ctx, ctx.currentTime, 0.2, 0.9, 'lowpass', 4200, ctx.destination);
      } catch {
        // ignore
      }
      sfx(260, 40, 0.22, 'sawtooth', 0.5);
      sfx(110, 32, 0.28, 'sine', 0.8);
      duck();
    }

    function jingle(kind: 'won' | 'dead') {
      try {
        const ctx = getAc();
        const out = ctx.createGain();
        const lp = ctx.createBiquadFilter();
        const t = ctx.currentTime + 0.25;
        lp.type = 'lowpass';
        lp.frequency.value = kind === 'won' ? 5000 : 1500;
        out.gain.value = 0.22;
        lp.connect(out);
        out.connect(ctx.destination);
        if (kind === 'won') {
          const seq = [
            [24, 0, 0.16], [24, 0.2, 0.16], [28, 0.4, 0.16], [31, 0.6, 0.2],
            [36, 0.85, 1.1], [31, 0.85, 1.1], [28, 0.85, 1.1], [24, 0.85, 1.1],
          ];
          seq.forEach((n) => {
            tone(ctx, 'square', hz(n[0]), t + n[1], n[2], 0.5, lp);
            tone(ctx, 'triangle', hz(n[0] - 12), t + n[1], n[2], 0.6, lp);
          });
          hit(ctx, 150, 40, t, 0.15, 0.9, ctx.destination);
          hit(ctx, 150, 40, t + 0.85, 0.2, 0.9, ctx.destination);
        } else {
          const seq = [
            [15, 0, 0.5], [14, 0.55, 0.5], [12, 1.1, 0.5],
            [11, 1.65, 0.5], [7, 2.2, 1.8], [0, 2.2, 1.8],
          ];
          seq.forEach((n) => {
            tone(ctx, 'sawtooth', hz(n[0]), t + n[1], n[2], 0.55, lp);
            tone(ctx, 'sawtooth', hz(n[0]) * 1.01, t + n[1], n[2], 0.35, lp);
          });
          hit(ctx, 90, 28, t + 2.2, 0.6, 1, ctx.destination);
        }
      } catch {
        // ignore
      }
    }

    function unlock() {
      if (document.pointerLockElement) document.exitPointerLock();
    }

    function reset() {
      build();
      state = 'play';
      startMusic();
    }

    function menu() {
      stopMusic();
      keys = {};
      build();
      state = 'menu';
      unlock();
    }

    function pick(i: number) {
      lv = (i + LEVELS.length) % LEVELS.length;
      build();
      sfx(420 + lv * 120, 300 + lv * 120, 0.07, 'square', 0.12);
    }

    function alive() {
      return bugs.filter((b) => b.hp > 0);
    }

    function shoot() {
      if (state !== 'play' || cool > 0) return;
      cool = 0.38;
      flash = 0.07;
      recoil = 1;
      bang();
      const dx = Math.cos(p.a);
      const dy = Math.sin(p.a);
      const px = -dy * PL;
      const py = dx * PL;
      const inv = 1 / (px * dy - dx * py);
      let best: Bug | null = null;
      let bd = zb[W >> 1];
      alive().forEach((b) => {
        const sx = b.x - p.x;
        const sy = b.y - p.y;
        const tx = inv * (dy * sx - dx * sy);
        const ty = inv * (-py * sx + px * sy);
        if (ty > 0.2 && ty < bd && Math.abs(tx / ty) < 0.2) {
          best = b;
          bd = ty;
        }
      });
      if (best !== null) {
        (best as Bug).hp--;
        (best as Bug).hit = 0.12;
        sfx(140, 60, 0.12, 'square', 0.3);
      }
    }

    function update(dt: number) {
      sc.textContent =
        state === 'menu'
          ? 'pick a difficulty'
          : `${cur.name} · health ${Math.max(hp, 0)} · bugs ${bugs.length - alive().length}/${bugs.length}`;
      cool = Math.max(0, cool - dt);
      flash = Math.max(0, flash - dt);
      hurt = Math.max(0, hurt - dt);
      recoil = Math.max(0, recoil - dt * 5);
      if (state !== 'play') return;

      const turn = ((keys.ArrowRight ? 1 : 0) - (keys.ArrowLeft ? 1 : 0)) * 2.4 * dt;
      p.a += turn;
      const f = ((keys.w || keys.ArrowUp ? 1 : 0) - (keys.s || keys.ArrowDown ? 1 : 0)) * 3 * dt;
      const s = ((keys.d ? 1 : 0) - (keys.a ? 1 : 0)) * 2.4 * dt;
      const mx = Math.cos(p.a) * f - Math.sin(p.a) * s;
      const my = Math.sin(p.a) * f + Math.cos(p.a) * s;
      if (!solid(p.x + mx + Math.sign(mx) * 0.2, p.y)) p.x += mx;
      if (!solid(p.x, p.y + my + Math.sign(my) * 0.2)) p.y += my;
      if (keys[' ']) shoot();
      grace = Math.max(0, grace - dt);

      alive().forEach((b) => {
        if (grace > 0) return;
        b.hit = Math.max(0, b.hit - dt);
        b.bite = Math.max(0, b.bite - dt);
        b.ph += dt * 6;
        const dx = p.x - b.x;
        const dy = p.y - b.y;
        const d = Math.hypot(dx, dy);
        if (d < 9 && d > 0.7) {
          const sp = cur.speed * dt;
          const nx = b.x + (dx / d) * sp;
          const ny = b.y + (dy / d) * sp;
          if (!solid(nx, b.y)) b.x = nx;
          if (!solid(b.x, ny)) b.y = ny;
        }
        if (d <= 0.85 && b.bite <= 0) {
          b.bite = 0.8;
          hp -= cur.bite;
          hurt = 0.25;
          sfx(90, 40, 0.2, 'sawtooth', 0.4);
          duck();
        }
      });

      if (hp <= 0) state = 'dead';
      else if (!alive().length) state = 'won';
      if (state !== 'play') {
        endSel = 0;
        unlock();
        if (mus) {
          stopMusic();
          jingle(state);
        }
      }
    }

    function pix(txt: string, x: number, y: number, col: string, shade: string, scale: number, center: boolean | 'right', fs?: number) {
      pixCv = pixCv || document.createElement('canvas');
      pixCv.width = 220;
      pixCv.height = 14;
      const k = pixCv.getContext('2d');
      if (!k) return;
      k.font = `700 ${fs || 10}px ${geist}`;
      k.textBaseline = 'top';
      const w = Math.ceil(k.measureText(txt).width) + 2;
      k.fillStyle = shade;
      k.fillText(txt, 1, 1);
      k.fillStyle = col;
      k.fillText(txt, 0, 0);
      g.imageSmoothingEnabled = false;
      const dx = center === 'right' ? Math.round(x - w * scale) : center ? Math.round(x - (w * scale) / 2) : x;
      g.drawImage(pixCv, 0, 0, w, 13, dx, y, w * scale, 13 * scale);
    }

    function drawSkull(x: number, y: number, lit: boolean) {
      SKULL.forEach((row, ry) => {
        for (let rx = 0; rx < row.length; rx++) {
          const c = row[rx];
          if (c === '.') continue;
          g.fillStyle =
            c === 'w' ? '#e6dac0' : c === 'E' ? (lit ? '#ff2a1a' : '#2a0a06') : c === 'd' ? '#6a5a48' : '#3a2e24';
          g.fillRect(x + rx * 2, y + ry * 2, 2, 2);
        }
      });
    }

    function drawMenu() {
      const now = performance.now();
      const lit = ((now / 260) | 0) % 2 === 0;
      const ox = (W - 320) >> 1;
      g.fillStyle = '#000';
      g.fillRect(0, 0, W, H);
      const vg = g.createRadialGradient(W / 2, H / 2, 40, W / 2, H / 2, 210);
      vg.addColorStop(0, 'rgba(70,6,2,.0)');
      vg.addColorStop(1, 'rgba(90,10,4,.55)');
      g.fillStyle = vg;
      g.fillRect(0, 0, W, H);
      g.fillStyle = 'rgba(255,255,255,.05)';
      g.fillRect(0, 56, W, 1);
      g.fillRect(0, 59, W, 1);
      pix('CHOOSE YOUR SIN', W / 2, 14, '#e02a18', '#3a0500', 3, true);
      LEVELS.forEach((l, i) => {
        const y = 74 + i * 38;
        const on = i === lv;
        if (on) drawSkull(36 + ox, y, lit);
        pix(l.name.toUpperCase(), 68 + ox, y + 1, on ? '#ffb43a' : '#b02214', '#2a0400', 2, false, 8);
        if (on) {
          g.font = `500 9px ${geist}`;
          g.textAlign = 'left';
          g.fillStyle = i === 2 ? '#ff5a3a' : '#c8a070';
          g.fillText(l.sub, 69 + ox, y + 28);
        }
      });
      g.textAlign = 'center';
      g.font = `500 9px ${geist}`;
      g.fillStyle = '#7a5a40';
      g.fillText('w s or click  ·  enter  ·  esc to leave', W / 2, H - 6);
    }

    function drawEnd() {
      const won = state === 'won';
      const now = performance.now();
      const lit = ((now / 260) | 0) % 2 === 0;
      const killed = bugs.length - alive().length;
      const ox = (W - 320) >> 1;
      const col = won ? '#ffc23a' : '#e02a18';
      g.fillStyle = won ? 'rgba(0,0,0,.94)' : 'rgba(26,0,0,.94)';
      g.fillRect(0, 0, W, H);
      const vg = g.createRadialGradient(W / 2, H / 2, 40, W / 2, H / 2, 210);
      vg.addColorStop(0, 'rgba(0,0,0,0)');
      vg.addColorStop(1, won ? 'rgba(90,60,0,.5)' : 'rgba(120,6,2,.6)');
      g.fillStyle = vg;
      g.fillRect(0, 0, W, H);
      pix(won ? 'EXORCISED' : 'POSSESSED', W / 2, 12, col, won ? '#3a2400' : '#3a0500', 3, true);
      g.fillStyle = 'rgba(255,255,255,.05)';
      g.fillRect(0, 54, W, 1);
      g.fillRect(0, 57, W, 1);
      const rows: [string, string][] = [
        ['BUGS', `${killed}/${bugs.length}`],
        ['HEALTH', `${Math.max(hp, 0)}%`],
        ['MODE', cur.name.toUpperCase()],
      ];
      rows.forEach((r, n) => {
        const y = 64 + n * 19;
        pix(r[0], 34 + ox, y, '#b02214', '#2a0400', 2, false, 8);
        pix(r[1], W - 30 - ox, y, '#ffb43a', '#2a0400', 2, 'right', 8);
      });
      const opts = [won ? 'PLAY AGAIN' : 'TRY AGAIN', 'GIVE UP'];
      opts.forEach((o, n) => {
        const y = 134 + n * 22;
        const on = n === endSel;
        if (on) drawSkull(52 + ox, y - 2, lit);
        pix(o, 88 + ox, y, on ? '#ffb43a' : '#b02214', '#2a0400', 2, false, 8);
      });
      g.textAlign = 'center';
      g.font = `500 9px ${geist}`;
      if (!won && lv === 2) {
        g.fillStyle = '#ff5a3a';
        g.fillText('it was friday. it was always going to happen.', W / 2, 181);
      }
      g.fillStyle = '#7a5a40';
      g.fillText('w s or click  ·  enter  ·  esc for the menu', W / 2, H - 6);
    }

    function hud() {
      const bh = 30;
      const by = H - bh;
      const h = Math.max(hp, 0);
      const kills = bugs.length - alive().length;
      const gr = g.createLinearGradient(0, by, 0, H);
      gr.addColorStop(0, '#2a0a06');
      gr.addColorStop(1, '#0c0302');
      g.fillStyle = gr;
      g.fillRect(0, by, W, bh);
      g.fillStyle = '#9a2a18';
      g.fillRect(0, by, W, 1);
      g.fillStyle = '#000';
      g.fillRect(0, by + 1, W, 1);
      const slot = (x: number, w: number) => {
        g.fillStyle = '#000';
        g.fillRect(x, by + 4, w, 23);
        g.fillStyle = '#5a1a10';
        g.fillRect(x, by + 26, w, 1);
        g.fillRect(x + w - 1, by + 4, 1, 23);
        g.fillStyle = '#7a2216';
        g.fillRect(x, by + 4, w, 1);
        g.fillRect(x, by + 4, 1, 23);
        g.fillStyle = '#120403';
        g.fillRect(x + 1, by + 5, w - 2, 21);
      };
      slot(8, 84);
      slot(W - 92, 84);
      slot(W / 2 - 17, 34);
      g.textBaseline = 'alphabetic';
      g.textAlign = 'left';
      g.font = `700 7px ${geist}`;
      g.fillStyle = '#a83a22';
      g.fillText('HEALTH', 13, by + 19);
      g.fillText('BUGS', W - 87, by + 19);
      pix(`${h}%`, 88, by + 8, h > 50 ? '#ff5a2a' : h > 25 ? '#ffa030' : '#ff2a1a', '#2a0600', 2, 'right', 8);
      pix(`${kills}/${bugs.length}`, W - 12, by + 8, '#ffb43a', '#2a1400', 2, 'right', 8);
      const mood = state === 'dead' ? 'dead' : hurt > 0 ? 'shout' : h < 30 ? 'bad' : h < 60 ? 'hurt' : 'ok';
      const look =
        mood === 'dead' || mood === 'shout'
          ? 0
          : [0, 0, -1, 0, 0, 1, 1, 0][Math.floor(performance.now() / 650) % 8];
      g.imageSmoothingEnabled = false;
      g.drawImage(faces[`${mood}${look}`], W / 2 - 12, by + 3, 24, 24);
    }

    function render() {
      const dx = Math.cos(p.a);
      const dy = Math.sin(p.a);
      const px = -dy * PL;
      const py = dx * PL;
      const half = H >> 1;

      for (let y = half; y < H; y++) {
        const rd = (0.5 * H) / (y - half + 0.5);
        const f = Math.round(Math.max(0.1, 1 / (1 + rd * rd * 0.06)) * 12) / 12;
        let fx = p.x + rd * (dx - px);
        let fy = p.y + rd * (dy - py);
        const sx = (rd * 2 * px) / W;
        const sy = (rd * 2 * py) / W;
        for (let x = 0; x < W; x++, fx += sx, fy += sy) {
          const ti = ((fy * 64) & 63) * 64 + ((fx * 64) & 63);
          const c = FLOOR[ti];
          const c2 = CEIL[ti];
          fb[y * W + x] = rgb(((c & 255) * f) | 0, (((c >> 8) & 255) * f) | 0, (((c >> 16) & 255) * f) | 0);
          fb[(H - 1 - y) * W + x] = rgb(((c2 & 255) * f) | 0, (((c2 >> 8) & 255) * f) | 0, (((c2 >> 16) & 255) * f) | 0);
        }
      }

      for (let x = 0; x < W; x++) {
        const cx = (2 * x) / W - 1;
        const rx = dx + px * cx;
        const ry = dy + py * cx;
        let mx = Math.floor(p.x);
        let my = Math.floor(p.y);
        const ddx = Math.abs(1 / (rx || 1e-9));
        const ddy = Math.abs(1 / (ry || 1e-9));
        const stx = rx < 0 ? -1 : 1;
        const sty = ry < 0 ? -1 : 1;
        let sdx = (rx < 0 ? p.x - mx : mx + 1 - p.x) * ddx;
        let sdy = (ry < 0 ? p.y - my : my + 1 - p.y) * ddy;
        let side = 0;
        let guard = 0;
        while (guard++ < 40) {
          if (sdx < sdy) {
            sdx += ddx;
            mx += stx;
            side = 0;
          } else {
            sdy += ddy;
            my += sty;
            side = 1;
          }
          if (solid(mx, my)) break;
        }
        const dist = Math.max(side ? sdy - ddy : sdx - ddx, 0.05);
        zb[x] = dist;
        let wx = side ? p.x + dist * rx : p.y + dist * ry;
        wx -= Math.floor(wx);
        let tx = Math.floor(wx * 64);
        if ((!side && rx > 0) || (side && ry < 0)) tx = 63 - tx;
        const lh = H / dist;
        const top = (H - lh) / 2;
        const y0 = Math.max(0, Math.floor(top));
        const y1 = Math.min(H, Math.ceil(top + lh));
        const wt = (mx * 7 + my * 13) % 5 === 0 ? PANEL : BRICK;
        const sh = (Math.round(Math.max(0.1, 1 / (1 + dist * dist * 0.06)) * 12) / 12) * (side ? 0.72 : 1);
        for (let y = y0; y < y1; y++) {
          const c3 = wt[Math.min(63, Math.floor(((y - top) * 64) / lh)) * 64 + tx];
          fb[y * W + x] = rgb(((c3 & 255) * sh) | 0, (((c3 >> 8) & 255) * sh) | 0, (((c3 >> 16) & 255) * sh) | 0);
        }
      }

      const inv = 1 / (px * dy - dx * py);
      bugs
        .slice()
        .sort((a, b) => Math.hypot(b.x - p.x, b.y - p.y) - Math.hypot(a.x - p.x, a.y - p.y))
        .forEach((b) => {
          const sx = b.x - p.x;
          const sy = b.y - p.y;
          const tx = inv * (dy * sx - dx * sy);
          const ty = inv * (-py * sx + px * sy);
          if (ty < 0.15) return;
          const dead = b.hp <= 0;
          const wall = H / ty;
          const ht = wall * 1.05;
          const wd = (ht * SW) / SH;
          const scr = (W / 2) * (1 + tx / ty);
          const left = scr - wd / 2;
          const bottom = H / 2 + wall / 2 - (dead ? 0 : Math.abs(Math.sin(b.ph * 0.5)) * ht * 0.03);
          const sTop = bottom - ht;
          const art = dead ? SPLAT : BUG[((b.ph / 2) | 0) & 1];
          const shd = Math.round(Math.max(0.25, 1 / (1 + ty * ty * 0.05)) * 12) / 12;
          const x0 = Math.max(0, Math.floor(left));
          const x1 = Math.min(W, Math.ceil(left + wd));
          const yy0 = Math.max(0, Math.floor(sTop));
          const yy1 = Math.min(H, Math.ceil(bottom));
          for (let i = x0; i < x1; i++) {
            if (ty >= zb[i]) continue;
            const u = Math.min(SW - 1, Math.floor(((i - left) / wd) * SW));
            for (let j = yy0; j < yy1; j++) {
              const c4 = art[Math.min(SH - 1, Math.floor(((j - sTop) / ht) * SH)) * SW + u];
              if (!c4) continue;
              fb[j * W + i] =
                b.hit > 0 && !dead
                  ? 0xffffffff
                  : c4 === EYE
                    ? c4
                    : rgb(((c4 & 255) * shd) | 0, (((c4 >> 8) & 255) * shd) | 0, (((c4 >> 16) & 255) * shd) | 0);
            }
          }
        });

      g.putImageData(img, 0, 0);
      if (hurt > 0) {
        g.fillStyle = `rgba(255,40,40,${hurt * 1.4})`;
        g.fillRect(0, 0, W, H);
      }

      const gtop = H - 93 + recoil * 6;
      if (flash > 0) {
        g.fillStyle = '#ff9a2e';
        g.fillRect(W / 2 - 12, gtop - 20, 24, 22);
        g.fillStyle = '#ffe14a';
        g.fillRect(W / 2 - 7, gtop - 15, 14, 17);
        g.fillStyle = '#fff';
        g.fillRect(W / 2 - 3, gtop - 9, 6, 10);
      }
      g.imageSmoothingEnabled = false;
      g.drawImage(gun, W / 2 - 36, gtop, 72, GUN_H * 3);

      g.fillStyle = 'rgba(255,255,255,.75)';
      g.fillRect(W / 2 - 1, H / 2 - 5, 2, 3);
      g.fillRect(W / 2 - 1, H / 2 + 2, 2, 3);
      g.fillRect(W / 2 - 5, H / 2 - 1, 3, 2);
      g.fillRect(W / 2 + 2, H / 2 - 1, 3, 2);

      hud();
      if (state === 'menu') drawMenu();
      else if (state !== 'play') drawEnd();
    }

    function loop(t: number) {
      const dt = Math.min((t - last) / 1000 || 0, 0.05);
      last = t;
      update(dt);
      render();
      raf = requestAnimationFrame(loop);
    }

    function onKey(e: KeyboardEvent) {
      const k = e.key.length === 1 ? e.key.toLowerCase() : e.key;
      if (k === 'Escape') {
        if (document.pointerLockElement) return;
        e.preventDefault();
        if (e.type === 'keydown' && !e.repeat) {
          if (state === 'menu') stop();
          else menu();
        }
        return;
      }
      if (state === 'menu') {
        e.preventDefault();
        if (e.type !== 'keydown' || e.repeat) return;
        if (k === 'ArrowUp' || k === 'w') pick(lv - 1);
        else if (k === 'ArrowDown' || k === 's') pick(lv + 1);
        else if (k === '1' || k === '2' || k === '3') pick(+k - 1);
        else if (k === 'Enter' || k === ' ') {
          keys = {};
          reset();
        }
        return;
      }
      if (state !== 'play' && k === 'm') {
        e.preventDefault();
        if (e.type === 'keydown' && !e.repeat) menu();
        return;
      }
      if (state !== 'play' && (k === 'ArrowUp' || k === 'ArrowDown' || k === 'w' || k === 's')) {
        e.preventDefault();
        if (e.type === 'keydown' && !e.repeat) {
          endSel = 1 - endSel;
          sfx(420, 300, 0.07, 'square', 0.12);
        }
        return;
      }
      if (state !== 'play' && (k === 'Enter' || k === ' ') && endSel === 1) {
        e.preventDefault();
        if (e.type === 'keydown' && !e.repeat) menu();
        return;
      }
      if (state !== 'play' && (k === 'Enter' || k === ' ' || k === 'r')) {
        e.preventDefault();
        if (e.type === 'keydown' && !e.repeat) {
          keys = {};
          reset();
        }
        return;
      }
      keys[k] = e.type === 'keydown';
      if (['w', 'a', 's', 'd', ' ', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight'].indexOf(k) >= 0) {
        e.preventDefault();
      }
    }

    function onMove(e: MouseEvent) {
      if (document.pointerLockElement === cv && state === 'play') p.a += e.movementX * 0.0035;
    }

    function pointerY(e: MouseEvent): number {
      const rc = cv.getBoundingClientRect();
      return ((e.clientY - rc.top) / rc.height) * H;
    }

    function menuRow(e: MouseEvent): number {
      const y = pointerY(e);
      const r = Math.floor((y - 70) / 38);
      return r >= 0 && r < LEVELS.length && (y - 70) % 38 < 36 ? r : -1;
    }

    function endRow(e: MouseEvent): number {
      const y = pointerY(e);
      return y >= 128 && y < 152 ? 0 : y >= 152 && y < 180 ? 1 : -1;
    }

    cv.addEventListener('mousemove', (e) => {
      const r = state === 'menu' ? menuRow(e) : state === 'play' ? -1 : endRow(e);
      if (state === 'menu' && r >= 0 && r !== lv) pick(r);
      else if (state !== 'menu' && state !== 'play' && r >= 0 && r !== endSel) {
        endSel = r;
        sfx(420, 300, 0.07, 'square', 0.12);
      }
      cv.style.cursor = r >= 0 ? 'pointer' : 'crosshair';
    });

    cv.addEventListener('mousedown', (e) => {
      if (state === 'menu') {
        const row = menuRow(e);
        if (row >= 0) {
          lv = row;
          keys = {};
          reset();
        }
        return;
      }
      if (state !== 'play') {
        const er = endRow(e);
        if (er === 0) {
          keys = {};
          reset();
        } else if (er === 1) menu();
        return;
      }
      if (document.pointerLockElement !== cv && cv.requestPointerLock) {
        try {
          const r = cv.requestPointerLock() as unknown as Promise<void> | undefined;
          if (r && typeof r.catch === 'function') r.catch(() => {});
        } catch {
          // ignore pointer lock denial
        }
      } else {
        shoot();
      }
    });

    function stop() {
      stopMusic();
      cancelAnimationFrame(raf);
      unlock();
      window.removeEventListener('blur', unlock);
      document.removeEventListener('keydown', onKey, true);
      document.removeEventListener('keyup', onKey, true);
      document.removeEventListener('mousemove', onMove);
      if (ac) {
        try {
          ac.close();
        } catch {
          // ignore
        }
      }
      ov.remove();
      game = null;
      delete document.documentElement.dataset.arcade;
    }

    window.addEventListener('blur', unlock);
    document.addEventListener('mousemove', onMove);
    document.addEventListener('keydown', onKey, true);
    document.addEventListener('keyup', onKey, true);
    ov.querySelector('.ar-x')?.addEventListener('click', stop);

    game = { stop };
    document.documentElement.dataset.arcade = '1';
    menu();
    raf = requestAnimationFrame(loop);
  }

  const onPageKey = (e: KeyboardEvent) => {
    if (game) return;
    if (e.target instanceof Element && e.target.closest('input, textarea, [contenteditable]')) return;
    const k = e.key.length === 1 ? e.key.toLowerCase() : e.key;
    at = k === CODE[at] ? at + 1 : k === CODE[0] ? 1 : 0;
    word = (word + k).slice(-4);
    if (at === CODE.length || word === 'doom') {
      at = 0;
      word = '';
      start();
    }
  };
  window.addEventListener('keydown', onPageKey);

  try {
    console.log(
      '%cAs promised, we left something in here. 🎁\n%cThere are ten bugs loose in this page, and they bite.\nType %cdoom%c and hit enter.  (or ↑ ↑ ↓ ↓ ← → ← → b a on the page)',
      'color:#ec6737;font:700 13px monospace',
      'color:#a98bf5;font:13px monospace',
      'color:#ec6737;font:700 13px monospace',
      'color:#a98bf5;font:13px monospace',
    );
    Object.defineProperty(window, 'doom', {
      configurable: true,
      get() {
        start();
        return game ? 'rip and tear. esc to leave.' : 'not now';
      },
    });
  } catch {
    // ignore console / property restrictions
  }

  let psstEl: HTMLDivElement | null = null;
  let psstTick: ReturnType<typeof setInterval> | null = null;
  const psstTimer = setTimeout(() => {
    if (window.innerWidth <= 860) return;
    const force = /[?&]psst\b/.test(location.search);
    let visits = 0;
    try {
      if (!force) {
        if (sessionStorage.getItem('psst')) return;
        visits = Number(localStorage.getItem('ouija-psst')) || 0;
        if (visits < 0 || visits >= 3) return;
      }
    } catch {
      // ignore storage errors
    }
    if (game) return;
    const n = document.createElement('div');
    psstEl = n;
    let dwell = 0;
    let over = false;
    let counted = false;
    n.className = 'psst';
    n.setAttribute('role', 'status');
    n.innerHTML = '<b>psst…</b> open the console <kbd>F12</kbd><br>we left something in there.';
    const bye = () => {
      if (psstTick) clearInterval(psstTick);
      psstTick = null;
      n.classList.remove('on');
      setTimeout(() => n.remove(), 400);
    };
    n.addEventListener('click', () => {
      try {
        localStorage.setItem('ouija-psst', '-1');
      } catch {
        // ignore
      }
      bye();
    });
    n.addEventListener('mouseenter', () => {
      over = true;
    });
    n.addEventListener('mouseleave', () => {
      over = false;
    });
    document.body.appendChild(n);
    requestAnimationFrame(() => n.classList.add('on'));
    psstTick = setInterval(() => {
      n.style.visibility = game ? 'hidden' : '';
      if (game || document.hidden) return;
      if (!over) dwell += 500;
      if (!counted && dwell >= 4000) {
        counted = true;
        try {
          sessionStorage.setItem('psst', '1');
          localStorage.setItem('ouija-psst', String(force ? visits : visits + 1));
        } catch {
          // ignore
        }
      }
      if (dwell >= 20000) bye();
    }, 500);
  }, 2500);

  return () => {
    window.removeEventListener('keydown', onPageKey);
    clearTimeout(psstTimer);
    if (psstTick) clearInterval(psstTick);
    psstEl?.remove();
    game?.stop();
    try {
      delete (window as unknown as { doom?: unknown }).doom;
    } catch {
      // ignore
    }
  };
}
