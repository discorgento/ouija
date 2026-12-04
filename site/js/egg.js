// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// ↑ ↑ ↓ ↓ ← → ← → b a : the hero terminal turns into a tiny first-person shooter, one level, a few bugs.
// Everything is drawn here, nothing comes from another game. WASD or arrows move and turn, space or click shoots,
// the mouse looks around once you click the screen, Enter starts again, Esc leaves.
var CODE = ['ArrowUp', 'ArrowUp', 'ArrowDown', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'ArrowLeft', 'ArrowRight', 'b', 'a'];
var MAP = [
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
  '################'
];
var N = 16, W = 320, H = 200, PL = 0.66; // PL is the camera plane: it grows with the width so the pixels stay square when the screen is wider
var BUGS = [[13.5, 1.5], [9.5, 1.5], [7.5, 3.5], [13.5, 6.5], [3.5, 7.5], [6.5, 10.5], [13.5, 10.5], [9.5, 12.5], [12.5, 13.5], [3.5, 13.5]];
// three difficulties. The last one cannot be won: the bugs shrug off every bullet and are faster than you.
var LEVELS = [
  { name: 'intern, day one', sub: 'the bugs are as lost as you', count: 6, bugHp: 2, speed: 0.7, bite: 5, grace: 2.5 },
  { name: 'legacy code, no docs', sub: 'nobody knows why it works', count: 10, bugHp: 4, speed: 1.3, bite: 11, grace: 1.5 },
  { name: 'deploy on friday, 6pm', sub: 'rollback is not an option', count: 10, bugHp: 9999, speed: 3.4, bite: 16, grace: 0.6 }
];
var at = 0, word = '', game = null;

// pixel art, all generated here: 64x64 textures and 16x16 sprites, packed as ABGR for the framebuffer
function rgb(r, g, b) { return (0xff000000 | (b << 16) | (g << 8) | r) >>> 0; }
function noise(x, y) { var h = (Math.imul(x, 374761393) + Math.imul(y, 668265263)) | 0; h = Math.imul(h ^ (h >>> 13), 1274126177); return ((h ^ (h >>> 16)) & 255) / 255; }
function tex(fn) { var t = new Uint32Array(4096), x, y; for (y = 0; y < 64; y++) for (x = 0; x < 64; x++) { var c = fn(x, y), n = (noise(x, y) - 0.5) * 22; t[y * 64 + x] = rgb(clamp(c[0] + n), clamp(c[1] + n), clamp(c[2] + n)); } return t; }
function clamp(v) { return v < 0 ? 0 : v > 255 ? 255 : v | 0; }
var BRICK = tex(function (x, y) {
  var row = y >> 4, bx = (x + (row & 1) * 16) & 31, id = (((x + (row & 1) * 16) >> 5) + row * 3) & 3;
  if ((y & 15) === 0 || bx === 0) return [28, 22, 46];
  if ((y & 15) === 1 || bx === 1) return [138, 122, 188];
  if ((y & 15) === 15 || bx === 31) return [64, 54, 96];
  var t = [0, 10, -8, 6][id]; return [104 + t, 90 + t, 146 + t];
});
var PANEL = tex(function (x, y) {
  var px = x & 31, py = y & 31;
  if (px < 2 || py < 2) return [58, 26, 18];
  if (px > 29 || py > 29) return [124, 58, 34];
  if (py >= 24 && py < 29) return ((x + y) >> 2) & 1 ? [236, 190, 52] : [36, 28, 24];
  if ((px === 4 || px === 27) && (py === 4 || py === 20)) return [250, 190, 140];
  return [176, 84, 48];
});
var FLOOR = tex(function (x, y) { return (x & 31) === 0 || (y & 31) === 0 ? [20, 15, 36] : ((x >> 5) + (y >> 5)) & 1 ? [48, 38, 78] : [40, 31, 66]; });
var CEIL = tex(function (x, y) { return (x & 63) < 2 || (y & 63) < 2 ? [12, 9, 22] : (x > 22 && x < 42 && y > 26 && y < 38) ? [150, 128, 220] : [30, 24, 52]; });
var SW = 32, SH = 48, EYE = rgb(255, 232, 60), EYE_RGB = [255, 232, 60], BONE = [244, 236, 206];
function sprite(fn) {
  var a = new Uint32Array(SW * SH), x, y;
  for (y = 0; y < SH; y++) for (x = 0; x < SW; x++) { var c = fn(x, y); a[y * SW + x] = c ? rgb(c[0], c[1], c[2]) : 0; }
  var o = a.slice(); // one pixel dark outline, the thing that makes it read as pixel art
  for (y = 0; y < SH; y++) for (x = 0; x < SW; x++) {
    if (a[y * SW + x]) continue;
    if ((x > 0 && a[y * SW + x - 1]) || (x < SW - 1 && a[y * SW + x + 1]) || (y > 0 && a[(y - 1) * SW + x]) || (y < SH - 1 && a[(y + 1) * SW + x])) o[y * SW + x] = rgb(22, 3, 8);
  }
  return o;
}
var BAYER = [[0, 8, 2, 10], [12, 4, 14, 6], [3, 11, 1, 9], [15, 7, 13, 5]];
var SKIN = [[62, 8, 14], [118, 16, 22], [170, 34, 26], [222, 78, 40]];
function flesh(x, y, light) { // 4 tone dithered shading
  var v = light + (BAYER[y & 3][x & 3] / 16 - 0.5) * 0.55 + (noise(x, y) - 0.5) * 0.25;
  return SKIN[v < 0.25 ? 0 : v < 0.5 ? 1 : v < 0.75 ? 2 : 3];
}
function ell(x, y, cx, cy, rx, ry) { return Math.pow((x - cx) / rx, 2) + Math.pow((y - cy) / ry, 2); }
// the head is drawn in its own 32x32 space and then shrunk onto the top of the body
function headPix(x, y, open) {
  var mx = Math.abs(x - 15.5), side = x < 16 ? 0 : 1;
  var hx = 5 + y * 0.5, hw = 0.9 + y * 0.22, hxx = side ? 31 - x : x;
  if (y >= 0 && y < 9 && Math.abs(hxx - hx) < hw) return y < 3 ? BONE : hxx < hx ? [200, 186, 150] : BONE;
  var d = ell(x, y, 15.5, 16.5, 12.5, 11.5);
  if (d > 1) return null;
  var light = 0.55 - (x - 15.5) * 0.018 - (y - 16.5) * 0.02 - d * 0.35;
  if (mx > 2.5 && mx < 11.5 && Math.abs(y - (9.5 - (mx - 3) * 0.375)) < 1.1) return [40, 4, 10]; // brow
  if (mx > 3.5 && mx < 9.5 && y >= 10 && y < 15) {                                            // eyes, full bright with a slit
    if (Math.abs(mx - 6.5) < 0.7) return [24, 2, 6];
    return y === 10 || y === 14 || mx > 8.8 || mx < 4.2 ? [236, 120, 30] : EYE_RGB;
  }
  if (y === 16 && mx > 1.2 && mx < 2.6) return [30, 3, 8];                                    // nostrils
  var mt = 19, mh = 5 + open * 6, my = y - mt;
  if (my >= 0 && my < mh && mx < 9.5 * Math.sqrt(Math.max(0, 1 - Math.pow(my / mh - 0.15, 2)))) {
    var teethTop = my < 4 && ((x & 3) === 1 || (x & 3) === 2) && my < ((x & 3) === 1 ? 3 : 4);
    var teethBot = my >= mh - 3 && ((x & 3) === 3 || (x & 3) === 0) && my >= mh - ((x & 3) === 3 ? 2 : 3);
    if (teethTop || teethBot) return my > 1 || teethBot ? [240, 232, 196] : [216, 206, 170];
    if (open && my > mh - 5 && mx < 3.2) return [214, 64, 88];
    return [58, 3, 10];
  }
  if (open && y >= mt + mh && y < mt + mh + 3 + ((x * 5) & 3) && (x === 9 || x === 22 || x === 13 || x === 18)) return [190, 18, 22]; // blood
  if (noise(x * 3, y * 3) > 0.93 && d > 0.2) return [48, 4, 12];                              // veins and sores
  return flesh(x, y, light);
}
// a hunched demon: head pushed forward, a V shaped chest, arms bent at the elbow, hind legs bent at the knee, a tail. Limbs are capsules along a bent path.
function limb(x, y, pts, rad) { // how deep inside the limb (0 centre .. 1 edge), or 2 when outside; also which part of the path it is
  var best = 2, part = 0, k;
  for (k = 0; k < pts.length - 1; k++) {
    var ax = pts[k][0], ay = pts[k][1], vx = pts[k + 1][0] - ax, vy = pts[k + 1][1] - ay, t = ((x - ax) * vx + (y - ay) * vy) / (vx * vx + vy * vy);
    t = t < 0 ? 0 : t > 1 ? 1 : t;
    var d = Math.hypot(ax + vx * t - x, ay + vy * t - y) / (rad[k] + (rad[k + 1] - rad[k]) * t);
    if (d < best) { best = d; part = k + t; }
  }
  return [best, part];
}
function demon(step, open) {
  return sprite(function (x, y) {
    var dx = x - 15.5, mx = Math.abs(dx), s = dx < 0 ? -1 : 1, S = 0.7, sw = step ? 1 : -1;
    // the head sits low and forward on the shoulders, the jaw narrows into a chin
    var hx = Math.round(15.5 + dx / S), hy = Math.round(16.5 + (y - 13.5) / S);
    if (hy > 16 && Math.abs(hx - 15.5) > 12.2 - (hy - 16) * 1.05) hx = -99;
    var h = hx === -99 ? null : headPix(hx, hy, open);
    if (h) return h;
    // claws first, they stick out past the hands
    var side = s < 0 ? 0 : 1, armSw = s * sw, hand = [15.5 + s * (13.4 - armSw * 0.8), 38.6 + armSw * 1.4];
    var arm = limb(x, y, [[15.5 + s * 8.4, 22.8], [15.5 + s * (13.8 + armSw * 0.3), 30 + armSw * 0.8], hand], [3.4, 2.7, 2.1]);
    if (arm[0] < 1) return flesh(x, y, 0.42 + (s > 0 ? -0.1 : 0.06) - arm[0] * 0.2 + (arm[1] > 1.05 ? -0.04 : 0));
    var cx = x - hand[0], cy = y - hand[1], k;
    for (k = -1; k <= 1; k++) if (cy > 0.5 && cy < 5.2 - Math.abs(k) && Math.abs(cx - (k * 1.7 + s * k * cy * 0.15)) < 0.8 - cy * 0.09) return cy < 3 ? [150, 130, 100] : BONE;
    // a hunched, V shaped chest: broad trapezius rising to the neck, narrowing to the waist
    var tw = 9.3 - Math.max(0, y - 22) * 0.42, top = 19.6 + Math.max(0, mx - 3) * 0.55;
    if (y >= top && y < 33 && mx < tw) {
      var lit = 0.58 - dx * 0.03 - Math.max(0, y - 28) * 0.02;
      if (y >= 23 && y < 29 && mx > 1 && mx < 6.6 && Math.abs(y - (27 - Math.abs(mx - 3.8) * 0.4)) < 0.6) return [50, 6, 12];  // the underside of each pec
      if (mx < 0.7 && y > 22) return [90, 10, 18];
      if (y >= 29 && mx > 0.9 && mx < 4.2 && (y & 1) === 0) return [58, 5, 12];
      return flesh(x, y, lit);
    }
    if (y >= 32 && y < 35.5 && mx < 7.2) return mx < 1.4 ? BONE : [60, 36, 50];       // belt
    // hind legs: thigh forward, knee out, shin back, a hoof pointing out. The leg that steps lifts its knee.
    var lift = s * sw > 0 ? -1.6 : 0.4, leg = limb(x, y, [[15.5 + s * 4.4, 34.2], [15.5 + s * 7.6, 39.2 + lift], [15.5 + s * 4.8, 44.2], [15.5 + s * 8.2, 46.3]], [4, 3.3, 2.1, 2.1]);
    if (leg[0] < 1) return leg[1] > 2.4 ? [30, 20, 28] : flesh(x, y, 0.4 - leg[0] * 0.22 - (s > 0 ? 0.08 : 0));
    // the tail curls out behind, ending in a bone spike
    var tail = limb(x, y, [[15.5, 34.5], [20.5, 41.5 + sw * 0.5], [27, 39.5], [29.2, 33.6]], [2.2, 1.7, 1.2, 0.5]);
    if (tail[0] < 1) return tail[1] > 2.5 ? BONE : flesh(x, y, 0.3 - tail[0] * 0.1);
    return null;
  });
}
var BUG = [demon(0, 0), demon(1, 1)];
var SPLAT = sprite(function (x, y0) {
  var y = y0 - 20; // the old 32 row splat, moved down to the floor of the taller sprite
  var pool = Math.pow((x - 15.5) / 14, 2) + Math.pow((y - 27.5) / 3.6, 2);
  var sd = Math.hypot(x - 15.5, (y - 23.5) * 1.1);
  if (sd < 4.6 && y < 27) {
    if ((x === 13 || x === 14 || x === 17 || x === 18) && (y === 22 || y === 23)) return [20, 2, 6];
    if (y === 26 && (x & 1)) return [90, 80, 60];
    return sd > 3.4 ? [170, 158, 124] : [240, 232, 196];
  }
  if (pool < 1) {
    var n = noise(x, y0);
    if (n > 0.92) return [255, 120, 120];
    if (pool > 0.65) return [96, 10, 18];
    return n > 0.6 ? [150, 20, 26] : [118, 12, 20];
  }
  if (((x - 5) * (x - 5) + (y - 26) * (y - 26) < 3) || ((x - 26) * (x - 26) + (y - 25) * (y - 25) < 4)) return [176, 34, 30];
  return null;
});

// the status bar face: a square-jawed blond in aviators, angry. Five moods and three glances, drawn once.
var NAVY = [26, 24, 92], SK_L = [255, 200, 168], SK_D = [192, 138, 132], HAIR = [252, 208, 140], HAIR_D = [204, 160, 100], TEETH = [250, 250, 246];
function facePix(x, y, mood, look) {
  var ux = x - 11.5, uax = Math.abs(ux), cx = ux - look * 1.2, ax = Math.abs(cx), dead = mood === 'dead', hurt = mood === 'hurt' || mood === 'bad' || mood === 'shout';
  // the head: nearly the full width, flat top, the jaw tapers into a flat chin
  var jaw = y >= 19 ? (y - 19) * 1.25 : 0, inFace = x >= 1 + jaw && x <= 22 - jaw && y >= 1 && y <= 22 && !(y < 2 && uax > 7.6);
  var shade = ux < -1.7;
  // wraparound shades: one solid navy band edge to edge, a V under each lens, the nose pokes through the bridge
  var lensBottom = 15.3 - Math.abs(ax - 5.6) * 0.4, inShades = y >= 11 && y < lensBottom && !(ax < 1.3 && y >= 12.6);
  if (inShades) {
    if (mood === 'bad' && ux > 0 && ((x + y) % 4 === 0)) return [150, 160, 215];       // one lens cracked
    if (dead && ((x - y) % 5 === 0)) return [150, 160, 215];
    if (y === 12 && ax > 4.6 && ax < 6.6) return [74, 78, 150];                        // a faint glint
    return NAVY;
  }
  if (!inFace) return null;
  // blond quiff: wide and flat, long sides down to the shades, a point dipping into the middle of the forehead
  var cut = 4.2 + (ax < 2.6 ? (2.6 - ax) * 0.8 : 0);
  if (y < cut || (uax > 9 && y < 11)) {
    if (y === 3 && uax > 2 && uax < 8) return [255, 238, 196];                         // the shine
      return shade ? HAIR_D : HAIR;
  }
  var skin = shade ? SK_D : SK_L;
  // blood stays on the forehead and the cheeks, never across the glasses
  if (hurt && x === 15 && y >= 5 && y < 8) return [190, 24, 32];
  if ((mood === 'bad' || dead) && ((x === 16 && y >= 5 && y < 7) || (x === 4 && y >= 16 && y < 19) || (x === 19 && y >= 16 && y < 18))) return [190, 24, 32];
  // angry brows: thick navy wedges sitting right on the shades, the inner end lower
  if (ax > 0.8 && ax < 8.4 && y < 11 && y >= 8.4 + (8 - Math.min(ax, 8)) * 0.22) return NAVY;
  // nose: a light block under the bridge, two small nostrils
  if (ax < 1.6 && y >= 12 && y < 18) return y >= 16.4 && ax > 0.6 ? [196, 140, 130] : (shade ? [232, 176, 160] : [255, 218, 196]);
  // mouth: the huge gritted grin, shouting when hurt
  var my = y - 18;
  if (my >= 0 && my < 4 && uax < 7.6) {
    var edge = my < 1 || my >= 3 || uax > 6.6 || (my === 1 && uax > 5.6);
    if (mood === 'shout' || dead) return edge ? NAVY : (my === 1 ? TEETH : (uax < 2.4 ? [200, 60, 80] : [60, 16, 30]));
    if (mood === 'bad') return edge ? NAVY : ((x & 1) ? TEETH : [214, 100, 100]);
    return edge ? NAVY : (my === 2 && (x + 2) % 4 === 0 ? [200, 210, 204] : (my === 1 && (x % 5) === 1 ? [200, 210, 204] : TEETH));
  }
  if (uax < 3 && y >= 22) return [170, 118, 110];                                      // under the lip
  return skin;
}
var FACE = (function () {
  var out = {};
  ['ok', 'shout', 'hurt', 'bad', 'dead'].forEach(function (m) {
    [-1, 0, 1].forEach(function (l) {
      var cv = document.createElement('canvas'), c = cv.getContext('2d'), a = [], x, y;
      cv.width = 24; cv.height = 24;
      for (y = 0; y < 24; y++) for (x = 0; x < 24; x++) a[y * 24 + x] = facePix(x, y, m, l);
      for (y = 0; y < 24; y++) for (x = 0; x < 24; x++) {
        var p = a[y * 24 + x];
        if (!p && ((x > 0 && a[y * 24 + x - 1]) || (x < 23 && a[y * 24 + x + 1]) || (y > 0 && a[(y - 1) * 24 + x]) || (y < 23 && a[(y + 1) * 24 + x]))) p = NAVY; // a navy outline all around
        if (p) { c.fillStyle = 'rgb(' + p[0] + ',' + p[1] + ',' + p[2] + ')'; c.fillRect(x, y, 1, 1); }
      }
      out[m + l] = cv;
    });
  });
  return out;
})();

// the pistol seen head on, pointing at you: a tapering grey barrel with a front sight, a black bore, and the fist under it
var GUN_W = 24, GUN_H = 26;
var GUN = (function () {
  var cv = document.createElement('canvas'), c = cv.getContext('2d'), x, y;
  cv.width = GUN_W; cv.height = GUN_H;
  function put(x, y, col) { c.fillStyle = col; c.fillRect(x, y, 1, 1); }
  for (y = 0; y < GUN_H; y++) for (x = 0; x < GUN_W; x++) {
    var dx = x - 11.5, adx = Math.abs(dx), col = null;
    // the fist: a block that widens under the barrel, lit from the left
    var hand = y >= 15 && adx <= Math.min(11.5, 7.5 + (y - 15) * 1.5);
    if (hand) {
      col = y >= 23 ? '#c47a4a' : dx > 6 ? '#b8703c' : (y === 18 && adx < 5.5 && dx > -5.5) ? '#ffd9b0' : dx < -1 && y < 22 ? '#f4bd8c' : '#e8a070';
      if (y === 15 || (adx > 10.4 && y > 18)) col = '#9a5a30';
      if (y >= 15 && y < 18 && dx > 3) col = '#a8663a';
    }
    // the barrel: a cone with a pointed top, dark edges, a bright ridge down the middle
    var hw = 1.5 + (y - 2) * 0.43;
    if (y >= 2 && y < 19 && adx <= Math.min(hw, 6.9)) {
      var edge = adx > Math.min(hw, 6.9) - 1;
      col = edge ? '#2a2a30' : adx < 1.2 ? (y < 7 ? '#c4c4cc' : '#9a9aa2') : dx < 0 ? '#74747c' : '#5a5a62';
      if (y >= 7 && y < 9 && adx < 4.6 && adx > 1.2) col = '#3a3a40';                   // the dark notch under the sight
      if (y >= 10 && y < 12 && adx < hw - 1.6 && adx > 1.2) col = dx < 0 ? '#8a8a92' : '#6c6c74'; // a lighter step on the slide
      if (y >= 13 && adx < 4.4) col = y < 15 ? '#2a2a30' : '#17171c';                    // the bore
      if (y >= 13 && y < 18 && adx >= 4.4 && adx < 5.6) col = '#3c3c42';
    }
    if (y < 2 && (x === 11 || x === 12)) col = '#17171c';                                 // the front sight
    if (col) put(x, y, col);
  }
  return cv;
})();

function solid(x, y) { return x < 0 || y < 0 || x >= N || y >= N || MAP[Math.floor(y)][Math.floor(x)] === '#'; }

function start() {
  var demo = document.getElementById('demo');
  if (!demo || game) return;
  demo.scrollIntoView({ block: 'center', behavior: matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth' });
  var ov = document.createElement('div');
  ov.className = 'arcade';
  ov.innerHTML = '<div class="ar-box"><div class="ar-top"><b>ouija séance</b><span class="ar-sc"></span><span class="ar-x" title="Esc">esc</span></div><canvas class="ar-cv" width="' + W + '" height="' + H + '" aria-label="First-person shooter"></canvas><div class="ar-ft"><span>wasd / arrows move</span><span>space / click shoot</span><span>click to look with the mouse</span><span>esc leave</span></div></div>';
  demo.appendChild(ov);
  var cv = ov.querySelector('.ar-cv'), g = cv.getContext('2d'), sc = ov.querySelector('.ar-sc');
  // the screen takes the shape of the terminal it sits in, so the game fills it without stretching the pixels
  var rc0 = cv.getBoundingClientRect();
  if (rc0.width && rc0.height) { W = Math.max(320, Math.min(520, Math.round(H * rc0.width / rc0.height))); PL = 0.66 * W / 320; cv.width = W; }
  var img = g.createImageData(W, H), fb = new Uint32Array(img.data.buffer), keys = {}, zb = new Array(W), raf = 0, last = 0, ac = null;
  var p, bugs, hp, state, cool, flash, hurt, recoil, grace, lv = 0, cur = LEVELS[0], endSel = 0;

  function build() { // the level as it stands, with the chosen difficulty
    cur = LEVELS[lv];
    p = { x: 1.5, y: 14.5, a: -Math.PI / 2 };
    bugs = BUGS.slice(0, cur.count).map(function (b) { return { x: b[0], y: b[1], hp: cur.bugHp, hit: 0, bite: 0, ph: Math.random() * 6 }; });
    hp = 100; cool = 0; flash = 0; hurt = 0; recoil = 0; grace = cur.grace;
  }
  function reset() { build(); state = 'play'; startMusic(); }
  function menu() { stopMusic(); keys = {}; build(); state = 'menu'; unlock(); }
  function pick(i) { lv = (i + LEVELS.length) % LEVELS.length; build(); sfx(420 + lv * 120, 300 + lv * 120, 0.07, 'square', 0.12); }
  function sfx(f0, f1, len, type, vol) {
    try {
      ac = ac || new (window.AudioContext || window.webkitAudioContext)();
      var o = ac.createOscillator(), v = ac.createGain(), t = ac.currentTime;
      o.type = type; o.frequency.setValueAtTime(f0, t); o.frequency.exponentialRampToValueAtTime(f1, t + len);
      v.gain.setValueAtTime(vol, t); v.gain.exponentialRampToValueAtTime(0.001, t + len);
      o.connect(v); v.connect(ac.destination); o.start(t); o.stop(t + len);
    } catch (e) {}
  }
  // the music: an original four bar metal riff, made here with oscillators and noise, so there is nothing to license.
  // A 16th note step sequencer: palm muted guitar through a distortion curve, a bass, a kick, a snare and a hat, and a thin lead in the last two bars.
  var RIFF = [
    [0, 0, 12, 0, 0, 0, 10, 0, 0, 0, 12, 0, 0, 13, 12, 10],
    [0, 0, 12, 0, 0, 0, 10, 0, 0, 0, 8, 0, 0, 7, 6, 7],
    [0, 0, 12, 0, 0, 0, 10, 0, 0, 0, 12, 0, 0, 13, 12, 10],
    [0, 0, 3, 0, 0, 0, 5, 0, 6, 6, 7, 0, 10, 0, 7, 6]
  ];
  var ROOT = [0, 0, 0, -4], LEAD = [null, [[0, 19, 3], [4, 17, 2], [6, 15, 2], [8, 14, 4]], null, [[0, 15, 3], [4, 14, 2], [6, 12, 2], [8, 11, 4], [12, 12, 2], [14, 14, 2]]];
  var mus = null, nbuf = null;
  function noiseBuf() {
    if (!nbuf) { nbuf = ac.createBuffer(1, ac.sampleRate * 0.3, ac.sampleRate); var d = nbuf.getChannelData(0), i; for (i = 0; i < d.length; i++) d[i] = Math.random() * 2 - 1; }
    return nbuf;
  }
  function hz(semi) { return 82.41 * Math.pow(2, semi / 12); } // E2 is semitone 0
  function startMusic() {
    if (mus) return;
    try {
      ac = ac || new (window.AudioContext || window.webkitAudioContext)();
      if (ac.state === 'suspended') ac.resume();
      var out = ac.createGain(), dist = ac.createWaveShaper(), lp = ac.createBiquadFilter(), curve = new Float32Array(256), i;
      for (i = 0; i < 256; i++) { var xx = i / 128 - 1; curve[i] = Math.tanh(xx * 14); }
      dist.curve = curve; lp.type = 'lowpass'; lp.frequency.value = 2400; dist.connect(lp); lp.connect(out);
      out.gain.value = 0.17; out.connect(ac.destination);
      mus = { out: out, dist: dist, step: 0, next: ac.currentTime + 0.12, timer: setInterval(musicTick, 30) };
    } catch (e) { mus = null; }
  }
  function stopMusic() {
    if (!mus) return;
    var m = mus; mus = null; clearInterval(m.timer);
    try { m.out.gain.setTargetAtTime(0, ac.currentTime, 0.12); setTimeout(function () { try { m.out.disconnect(); } catch (e) {} }, 700); } catch (e) {}
  }
  function musicTick() {
    if (!mus || !ac) return;
    while (mus.next < ac.currentTime + 0.18) { musicStep(mus.step, mus.next); mus.next += 0.1; mus.step++; }
  }
  function tone(type, f, t, len, vol, dest) {
    var o = ac.createOscillator(), v = ac.createGain();
    o.type = type; o.frequency.setValueAtTime(f, t); v.gain.setValueAtTime(vol, t); v.gain.exponentialRampToValueAtTime(0.001, t + len);
    o.connect(v); v.connect(dest); o.start(t); o.stop(t + len + 0.02);
  }
  function hit(f0, f1, t, len, vol, dest) { // a falling sine, the kick
    var o = ac.createOscillator(), v = ac.createGain();
    o.frequency.setValueAtTime(f0, t); o.frequency.exponentialRampToValueAtTime(f1, t + len);
    v.gain.setValueAtTime(vol, t); v.gain.exponentialRampToValueAtTime(0.001, t + len);
    o.connect(v); v.connect(dest); o.start(t); o.stop(t + len + 0.02);
  }
  function burst(t, len, vol, type, freq, dest) { // filtered noise, the snare and the hat
    var src = ac.createBufferSource(), f = ac.createBiquadFilter(), v = ac.createGain();
    src.buffer = noiseBuf(); f.type = type; f.frequency.value = freq; v.gain.setValueAtTime(vol, t); v.gain.exponentialRampToValueAtTime(0.001, t + len);
    src.connect(f); f.connect(v); v.connect(dest); src.start(t); src.stop(t + len + 0.02);
  }
  function musicStep(n, t) {
    var bar = (n >> 4) & 3, st = n & 15, note = RIFF[bar][st], out = mus.out;
    // the guitar chugs on every 16th, the riff notes ring a little longer
    tone('sawtooth', hz(ROOT[bar] + note), t, note === 0 ? 0.075 : 0.12, 0.55, mus.dist);
    if (st % 4 === 0) tone('triangle', hz(ROOT[bar] - 12), t, 0.36, 0.7, out);          // bass on the beat
    if (st === 0 || st === 8 || st === 10 || (st === 14 && bar === 3)) hit(130, 38, t, 0.13, 0.9, out); // kick
    if (st === 4 || st === 12) { burst(t, 0.13, 0.6, 'bandpass', 1900, out); tone('triangle', 190, t, 0.07, 0.4, out); } // snare
    if (st % 2 === 0) burst(t, 0.03, 0.22, 'highpass', 7500, out);                                                         // hat
    var l = LEAD[bar];
    if (l) l.forEach(function (e) { if (e[0] === st) tone('square', hz(e[1]), t, e[2] * 0.1, 0.09, out); });
  }
  function duck() { // the music dips for a moment so the shots and the bites are heard
    if (!mus || !ac) return;
    var g = mus.out.gain, t = ac.currentTime;
    g.cancelScheduledValues(t); g.setTargetAtTime(0.04, t, 0.006); g.setTargetAtTime(0.17, t + 0.14, 0.09);
  }
  function bang() {
    try { ac = ac || new (window.AudioContext || window.webkitAudioContext)(); burst(ac.currentTime, 0.2, 0.9, 'lowpass', 4200, ac.destination); } catch (e) {}
    sfx(260, 40, 0.22, 'sawtooth', 0.5); sfx(110, 32, 0.28, 'sine', 0.8); duck();
  }
  // the endings: a slow falling phrase when you die, a short rising fanfare when you win
  function jingle(kind) {
    try {
      var out = ac.createGain(), lp = ac.createBiquadFilter(), t = ac.currentTime + 0.25, seq, i;
      lp.type = 'lowpass'; lp.frequency.value = kind === 'won' ? 5000 : 1500; out.gain.value = 0.22; lp.connect(out); out.connect(ac.destination);
      if (kind === 'won') {
        seq = [[24, 0, 0.16], [24, 0.2, 0.16], [28, 0.4, 0.16], [31, 0.6, 0.2], [36, 0.85, 1.1], [31, 0.85, 1.1], [28, 0.85, 1.1], [24, 0.85, 1.1]];
        seq.forEach(function (n) { tone('square', hz(n[0]), t + n[1], n[2], 0.5, lp); tone('triangle', hz(n[0] - 12), t + n[1], n[2], 0.6, lp); });
        hit(150, 40, t, 0.15, 0.9, ac.destination); hit(150, 40, t + 0.85, 0.2, 0.9, ac.destination);
      } else {
        seq = [[15, 0, 0.5], [14, 0.55, 0.5], [12, 1.1, 0.5], [11, 1.65, 0.5], [7, 2.2, 1.8], [0, 2.2, 1.8]];
        seq.forEach(function (n) { tone('sawtooth', hz(n[0]), t + n[1], n[2], 0.55, lp); tone('sawtooth', hz(n[0]) * 1.01, t + n[1], n[2], 0.35, lp); });
        hit(90, 28, t + 2.2, 0.6, 1, ac.destination);
      }
    } catch (e) {}
  }
  function alive() { return bugs.filter(function (b) { return b.hp > 0; }); }

  function shoot() {
    if (state !== 'play' || cool > 0) return;
    cool = 0.38; flash = 0.07; recoil = 1; bang();
    var dx = Math.cos(p.a), dy = Math.sin(p.a), px = -dy * PL, py = dx * PL, inv = 1 / (px * dy - dx * py), best = null, bd = zb[W >> 1];
    alive().forEach(function (b) {
      var sx = b.x - p.x, sy = b.y - p.y, tx = inv * (dy * sx - dx * sy), ty = inv * (-py * sx + px * sy);
      if (ty > 0.2 && ty < bd && Math.abs(tx / ty) < 0.2) { best = b; bd = ty; }
    });
    if (best) { best.hp--; best.hit = 0.12; sfx(140, 60, 0.12, 'square', 0.3); }
  }

  function update(dt) {
    sc.textContent = state === 'menu' ? 'pick a difficulty' : cur.name + ' · health ' + Math.max(hp, 0) + ' · bugs ' + (bugs.length - alive().length) + '/' + bugs.length;
    cool = Math.max(0, cool - dt); flash = Math.max(0, flash - dt); hurt = Math.max(0, hurt - dt); recoil = Math.max(0, recoil - dt * 5);
    if (state !== 'play') return;
    var turn = ((keys.ArrowRight ? 1 : 0) - (keys.ArrowLeft ? 1 : 0)) * 2.4 * dt;
    p.a += turn;
    var f = ((keys.w || keys.ArrowUp ? 1 : 0) - (keys.s || keys.ArrowDown ? 1 : 0)) * 3 * dt, s = ((keys.d ? 1 : 0) - (keys.a ? 1 : 0)) * 2.4 * dt;
    var mx = Math.cos(p.a) * f - Math.sin(p.a) * s, my = Math.sin(p.a) * f + Math.cos(p.a) * s;
    if (!solid(p.x + mx + Math.sign(mx) * 0.2, p.y)) p.x += mx;
    if (!solid(p.x, p.y + my + Math.sign(my) * 0.2)) p.y += my;
    if (keys[' ']) shoot();
    grace = Math.max(0, grace - dt);
    alive().forEach(function (b) {
      if (grace > 0) return;
      b.hit = Math.max(0, b.hit - dt); b.bite = Math.max(0, b.bite - dt); b.ph += dt * 6;
      var dx = p.x - b.x, dy = p.y - b.y, d = Math.hypot(dx, dy);
      if (d < 9 && d > 0.7) {
        var sp = cur.speed * dt, nx = b.x + dx / d * sp, ny = b.y + dy / d * sp;
        if (!solid(nx, b.y)) b.x = nx; if (!solid(b.x, ny)) b.y = ny;
      }
      if (d <= 0.85 && b.bite <= 0) { b.bite = 0.8; hp -= cur.bite; hurt = 0.25; sfx(90, 40, 0.2, 'sawtooth', 0.4); duck(); }
    });
    if (hp <= 0) state = 'dead';
    else if (!alive().length) state = 'won';
    if (state !== 'play') { endSel = 0; unlock(); if (mus) { stopMusic(); jingle(state); } }
  }

  function render() {
    var dx = Math.cos(p.a), dy = Math.sin(p.a), px = -dy * PL, py = dx * PL, x, y, i, half = H >> 1;
    // floor and ceiling, one texture lookup per pixel
    for (y = half; y < H; y++) {
      var rd = (0.5 * H) / (y - half + 0.5), f = Math.round(Math.max(0.1, 1 / (1 + rd * rd * 0.06)) * 12) / 12;
      var fx = p.x + rd * (dx - px), fy = p.y + rd * (dy - py), sx = rd * 2 * px / W, sy = rd * 2 * py / W;
      for (x = 0; x < W; x++, fx += sx, fy += sy) {
        var ti = ((fy * 64) & 63) * 64 + ((fx * 64) & 63), c = FLOOR[ti], c2 = CEIL[ti];
        fb[y * W + x] = rgb(((c & 255) * f) | 0, (((c >> 8) & 255) * f) | 0, (((c >> 16) & 255) * f) | 0);
        fb[(H - 1 - y) * W + x] = rgb(((c2 & 255) * f) | 0, (((c2 >> 8) & 255) * f) | 0, (((c2 >> 16) & 255) * f) | 0);
      }
    }
    // walls
    for (x = 0; x < W; x++) {
      var cx = 2 * x / W - 1, rx = dx + px * cx, ry = dy + py * cx, mx = Math.floor(p.x), my = Math.floor(p.y);
      var ddx = Math.abs(1 / (rx || 1e-9)), ddy = Math.abs(1 / (ry || 1e-9)), stx = rx < 0 ? -1 : 1, sty = ry < 0 ? -1 : 1;
      var sdx = (rx < 0 ? p.x - mx : mx + 1 - p.x) * ddx, sdy = (ry < 0 ? p.y - my : my + 1 - p.y) * ddy, side = 0, guard = 0;
      while (guard++ < 40) {
        if (sdx < sdy) { sdx += ddx; mx += stx; side = 0; } else { sdy += ddy; my += sty; side = 1; }
        if (solid(mx, my)) break;
      }
      var dist = Math.max(side ? sdy - ddy : sdx - ddx, 0.05); zb[x] = dist;
      var wx = side ? p.x + dist * rx : p.y + dist * ry; wx -= Math.floor(wx);
      var tx = Math.floor(wx * 64); if ((!side && rx > 0) || (side && ry < 0)) tx = 63 - tx;
      var lh = H / dist, top = (H - lh) / 2, y0 = Math.max(0, Math.floor(top)), y1 = Math.min(H, Math.ceil(top + lh));
      var wt = ((mx * 7 + my * 13) % 5 === 0) ? PANEL : BRICK, sh = Math.round(Math.max(0.1, 1 / (1 + dist * dist * 0.06)) * 12) / 12 * (side ? 0.72 : 1);
      for (y = y0; y < y1; y++) {
        var c3 = wt[(Math.min(63, Math.floor((y - top) * 64 / lh))) * 64 + tx];
        fb[y * W + x] = rgb(((c3 & 255) * sh) | 0, (((c3 >> 8) & 255) * sh) | 0, (((c3 >> 16) & 255) * sh) | 0);
      }
    }
    // bugs: 16x16 pixel art scaled to the distance, standing on the floor line
    var inv = 1 / (px * dy - dx * py);
    bugs.slice().sort(function (a, b) { return Math.hypot(b.x - p.x, b.y - p.y) - Math.hypot(a.x - p.x, a.y - p.y); }).forEach(function (b) {
      var sx = b.x - p.x, sy = b.y - p.y, tx = inv * (dy * sx - dx * sy), ty = inv * (-py * sx + px * sy);
      if (ty < 0.15) return;
      var dead = b.hp <= 0, wall = H / ty, ht = wall * 1.05, wd = ht * SW / SH, scr = (W / 2) * (1 + tx / ty), left = scr - wd / 2;
      var bottom = H / 2 + wall / 2 - (dead ? 0 : Math.abs(Math.sin(b.ph * 0.5)) * ht * 0.03), sTop = bottom - ht;
      var art = dead ? SPLAT : BUG[(b.ph / 2 | 0) & 1], shd = Math.round(Math.max(0.25, 1 / (1 + ty * ty * 0.05)) * 12) / 12;
      var j, x0 = Math.max(0, Math.floor(left)), x1 = Math.min(W, Math.ceil(left + wd)), yy0 = Math.max(0, Math.floor(sTop)), yy1 = Math.min(H, Math.ceil(bottom));
      for (i = x0; i < x1; i++) {
        if (ty >= zb[i]) continue;
        var u = Math.min(SW - 1, Math.floor((i - left) / wd * SW));
        for (j = yy0; j < yy1; j++) {
          var c4 = art[Math.min(SH - 1, Math.floor((j - sTop) / ht * SH)) * SW + u];
          if (!c4) continue;
          fb[j * W + i] = b.hit > 0 && !dead ? 0xffffffff : c4 === EYE ? c4 : rgb(((c4 & 255) * shd) | 0, (((c4 >> 8) & 255) * shd) | 0, (((c4 >> 16) & 255) * shd) | 0);
        }
      }
    });
    g.putImageData(img, 0, 0);
    if (hurt > 0) { g.fillStyle = 'rgba(255,40,40,' + (hurt * 1.4) + ')'; g.fillRect(0, 0, W, H); }
    // the pistol: pixel art scaled 3x, sits half under the status bar
    var gtop = H - 93 + recoil * 6;
    if (flash > 0) { g.fillStyle = '#ff9a2e'; g.fillRect(W / 2 - 12, gtop - 20, 24, 22); g.fillStyle = '#ffe14a'; g.fillRect(W / 2 - 7, gtop - 15, 14, 17); g.fillStyle = '#fff'; g.fillRect(W / 2 - 3, gtop - 9, 6, 10); }
    g.imageSmoothingEnabled = false; g.drawImage(GUN, W / 2 - 36, gtop, 72, GUN_H * 3);
    // crosshair
    g.fillStyle = 'rgba(255,255,255,.75)'; g.fillRect(W / 2 - 1, H / 2 - 5, 2, 3); g.fillRect(W / 2 - 1, H / 2 + 2, 2, 3); g.fillRect(W / 2 - 5, H / 2 - 1, 3, 2); g.fillRect(W / 2 + 2, H / 2 - 1, 3, 2);
    hud();
    if (state === 'menu') drawMenu();
    else if (state !== 'play') drawEnd();
  }

  // the end screens, in the same style: a tally like a level intermission when you win, a blood red screen when you lose
  function drawEnd() {
    var won = state === 'won', now = performance.now(), lit = (now / 260 | 0) % 2 === 0, killed = bugs.length - alive().length, ox = (W - 320) >> 1, col = won ? '#ffc23a' : '#e02a18';
    g.fillStyle = won ? 'rgba(0,0,0,.94)' : 'rgba(26,0,0,.94)'; g.fillRect(0, 0, W, H);
    var vg = g.createRadialGradient(W / 2, H / 2, 40, W / 2, H / 2, 210); vg.addColorStop(0, 'rgba(0,0,0,0)'); vg.addColorStop(1, won ? 'rgba(90,60,0,.5)' : 'rgba(120,6,2,.6)');
    g.fillStyle = vg; g.fillRect(0, 0, W, H);
    pix(won ? 'EXORCISED' : 'POSSESSED', W / 2, 12, col, won ? '#3a2400' : '#3a0500', 3, true);
    g.fillStyle = 'rgba(255,255,255,.05)'; g.fillRect(0, 54, W, 1); g.fillRect(0, 57, W, 1);
    var rows = [['BUGS', killed + '/' + bugs.length], ['HEALTH', Math.max(hp, 0) + '%'], ['MODE', cur.name.toUpperCase()]];
    rows.forEach(function (r, n) {
      var y = 64 + n * 19;
      pix(r[0], 34 + ox, y, '#b02214', '#2a0400', 2, false, 8);
      pix(r[1], W - 30 - ox, y, '#ffb43a', '#2a0400', 2, 'right', 8);
    });
    var opts = [won ? 'PLAY AGAIN' : 'TRY AGAIN', 'GIVE UP'];
    opts.forEach(function (o, n) {
      var y = 134 + n * 22, on = n === endSel;
      if (on) drawSkull(52 + ox, y - 2, lit);
      pix(o, 88 + ox, y, on ? '#ffb43a' : '#b02214', '#2a0400', 2, false, 8);
    });
    g.textAlign = 'center'; g.font = '500 9px "Geist Mono", monospace';
    if (!won && lv === 2) { g.fillStyle = '#ff5a3a'; g.fillText('it was friday. it was always going to happen.', W / 2, 181); }
    g.fillStyle = '#7a5a40'; g.fillText('w s or click  ·  enter  ·  esc for the menu', W / 2, H - 6);
  }

  // the difficulty menu, the way a 90s shooter did it: black screen, big chunky red letters, a skull that blinks beside the choice
  var SKULL = ['...wwwww...', '..wwwwwww..', '.wwwwwwwww.', '.wEEwwwEEw.', '.wEEwwwEEw.', '.wwwwdwwww.', '..wwwwwww..', '...wwwww...', '...wkwkw...', '...wwwww...'];
  var pixCv = null;
  function pix(txt, x, y, col, shade, scale, center, fs) { // text drawn small and scaled up without smoothing, so the letters come out chunky
    pixCv = pixCv || document.createElement('canvas'); pixCv.width = 220; pixCv.height = 14;
    var k = pixCv.getContext('2d'); k.font = '700 ' + (fs || 10) + 'px "Geist Mono", monospace'; k.textBaseline = 'top';
    var w = Math.ceil(k.measureText(txt).width) + 2;
    k.fillStyle = shade; k.fillText(txt, 1, 1); k.fillStyle = col; k.fillText(txt, 0, 0);
    g.imageSmoothingEnabled = false; g.drawImage(pixCv, 0, 0, w, 13, center === 'right' ? Math.round(x - w * scale) : center ? Math.round(x - w * scale / 2) : x, y, w * scale, 13 * scale);
  }
  function drawSkull(x, y, lit) {
    SKULL.forEach(function (row, ry) {
      for (var rx = 0; rx < row.length; rx++) {
        var c = row[rx]; if (c === '.') continue;
        g.fillStyle = c === 'w' ? '#e6dac0' : c === 'E' ? (lit ? '#ff2a1a' : '#2a0a06') : c === 'd' ? '#6a5a48' : '#3a2e24';
        g.fillRect(x + rx * 2, y + ry * 2, 2, 2);
      }
    });
  }
  function drawMenu() {
    var now = performance.now(), lit = (now / 260 | 0) % 2 === 0, n, ox = (W - 320) >> 1;
    g.fillStyle = '#000'; g.fillRect(0, 0, W, H);
    var vg = g.createRadialGradient(W / 2, H / 2, 40, W / 2, H / 2, 210); vg.addColorStop(0, 'rgba(70,6,2,.0)'); vg.addColorStop(1, 'rgba(90,10,4,.55)');
    g.fillStyle = vg; g.fillRect(0, 0, W, H);
    g.fillStyle = 'rgba(255,255,255,.05)'; g.fillRect(0, 56, W, 1); g.fillRect(0, 59, W, 1);                       // a thin ruled line under the title
    pix('CHOOSE YOUR SIN', W / 2, 14, '#e02a18', '#3a0500', 3, true);
    LEVELS.forEach(function (l, i) {
      var y = 74 + i * 38, on = i === lv;
      if (on) drawSkull(36 + ox, y, lit);
      pix(l.name.toUpperCase(), 68 + ox, y + 1, on ? '#ffb43a' : '#b02214', '#2a0400', 2, false, 8);
      if (on) { g.font = '500 9px "Geist Mono", monospace'; g.textAlign = 'left'; g.fillStyle = i === 2 ? '#ff5a3a' : '#c8a070'; g.fillText(l.sub, 69 + ox, y + 28); }
    });
    g.textAlign = 'center'; g.font = '500 9px "Geist Mono", monospace'; g.fillStyle = '#7a5a40';
    g.fillText('w s or click  ·  enter  ·  esc to leave', W / 2, H - 6);
  }

  // status bar, in the same black and red as the menu: recessed slots, chunky numbers, the face in the middle
  function hud() {
    var bh = 30, by = H - bh, h = Math.max(hp, 0), kills = bugs.length - alive().length;
    var gr = g.createLinearGradient(0, by, 0, H); gr.addColorStop(0, '#2a0a06'); gr.addColorStop(1, '#0c0302');
    g.fillStyle = gr; g.fillRect(0, by, W, bh);
    g.fillStyle = '#9a2a18'; g.fillRect(0, by, W, 1); g.fillStyle = '#000'; g.fillRect(0, by + 1, W, 1);
    function slot(x, w) { g.fillStyle = '#000'; g.fillRect(x, by + 4, w, 23); g.fillStyle = '#5a1a10'; g.fillRect(x, by + 26, w, 1); g.fillRect(x + w - 1, by + 4, 1, 23); g.fillStyle = '#7a2216'; g.fillRect(x, by + 4, w, 1); g.fillRect(x, by + 4, 1, 23); g.fillStyle = '#120403'; g.fillRect(x + 1, by + 5, w - 2, 21); }
    slot(8, 84); slot(W - 92, 84); slot(W / 2 - 17, 34);
    g.textBaseline = 'alphabetic'; g.textAlign = 'left';
    g.font = '700 7px "Geist Mono", monospace'; g.fillStyle = '#a83a22'; g.fillText('HEALTH', 13, by + 19); g.fillText('BUGS', W - 87, by + 19);
    pix(h + '%', 88, by + 8, h > 50 ? '#ff5a2a' : h > 25 ? '#ffa030' : '#ff2a1a', '#2a0600', 2, 'right', 8);
    pix(kills + '/' + bugs.length, W - 12, by + 8, '#ffb43a', '#2a1400', 2, 'right', 8);
    var mood = state === 'dead' ? 'dead' : hurt > 0 ? 'shout' : h < 30 ? 'bad' : h < 60 ? 'hurt' : 'ok';
    var look = mood === 'dead' || mood === 'shout' ? 0 : [0, 0, -1, 0, 0, 1, 1, 0][Math.floor(performance.now() / 650) % 8];
    g.imageSmoothingEnabled = false; g.drawImage(FACE[mood + look], W / 2 - 12, by + 3, 24, 24);
  }

  function loop(t) {
    var dt = Math.min((t - last) / 1000 || 0, 0.05); last = t;
    update(dt); render(); raf = requestAnimationFrame(loop);
  }
  function onKey(e) {
    var k = e.key.length === 1 ? e.key.toLowerCase() : e.key;
    if (k === 'Escape') { if (document.pointerLockElement) return; e.preventDefault(); if (e.type === 'keydown' && !e.repeat) { if (state === 'menu') stop(); else menu(); } return; }
    if (state === 'menu') {
      e.preventDefault();
      if (e.type !== 'keydown' || e.repeat) return;
      if (k === 'ArrowUp' || k === 'w') pick(lv - 1); else if (k === 'ArrowDown' || k === 's') pick(lv + 1);
      else if (k === '1' || k === '2' || k === '3') pick(+k - 1);
      else if (k === 'Enter' || k === ' ') { keys = {}; reset(); }
      return;
    }
    if (state !== 'play' && k === 'm') { e.preventDefault(); if (e.type === 'keydown' && !e.repeat) menu(); return; }
    if (state !== 'play' && (k === 'ArrowUp' || k === 'ArrowDown' || k === 'w' || k === 's')) { e.preventDefault(); if (e.type === 'keydown' && !e.repeat) { endSel = 1 - endSel; sfx(420, 300, 0.07, 'square', 0.12); } return; }
    if (state !== 'play' && (k === 'Enter' || k === ' ') && endSel === 1) { e.preventDefault(); if (e.type === 'keydown' && !e.repeat) menu(); return; }
    if (state !== 'play' && (k === 'Enter' || k === ' ' || k === 'r')) { e.preventDefault(); if (e.type === 'keydown' && !e.repeat) { keys = {}; reset(); } return; }
    if (e.type === 'keydown') keys[k] = true; else keys[k] = false;
    if (['w', 'a', 's', 'd', ' ', 'ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight'].indexOf(k) >= 0) e.preventDefault();
  }
  function onMove(e) { if (document.pointerLockElement === cv && state === 'play') p.a += e.movementX * 0.0035; }
  function unlock() { if (document.pointerLockElement) document.exitPointerLock(); }
  // the menus answer to the mouse: hovering picks, a click confirms. These give the row under the pointer, or -1.
  function pointerY(e) { var rc = cv.getBoundingClientRect(); return (e.clientY - rc.top) / rc.height * H; }
  function menuRow(e) { var y = pointerY(e), r = Math.floor((y - 70) / 38); return r >= 0 && r < LEVELS.length && (y - 70) % 38 < 36 ? r : -1; }
  function endRow(e) { var y = pointerY(e); return y >= 128 && y < 152 ? 0 : y >= 152 && y < 180 ? 1 : -1; }
  cv.addEventListener('mousemove', function (e) {
    var r = state === 'menu' ? menuRow(e) : state === 'play' ? -1 : endRow(e);
    if (state === 'menu' && r >= 0 && r !== lv) pick(r);
    else if (state !== 'menu' && state !== 'play' && r >= 0 && r !== endSel) { endSel = r; sfx(420, 300, 0.07, 'square', 0.12); }
    cv.style.cursor = r >= 0 ? 'pointer' : 'crosshair';
  });
  cv.addEventListener('mousedown', function (e) {
    if (state === 'menu') { var row = menuRow(e); if (row >= 0) { lv = row; keys = {}; reset(); } return; }
    if (state !== 'play') {
      var er = endRow(e);
      if (er === 0) { keys = {}; reset(); } else if (er === 1) menu();
      return;
    }
    if (document.pointerLockElement !== cv && cv.requestPointerLock) { try { var r = cv.requestPointerLock(); if (r && r.catch) r.catch(function () {}); } catch (e) {} } else shoot();
  });
  window.addEventListener('blur', unlock);
  document.addEventListener('mousemove', onMove);
  document.addEventListener('keydown', onKey, true); document.addEventListener('keyup', onKey, true);
  ov.querySelector('.ar-x').addEventListener('click', function () { stop(); });
  function stop() {
    stopMusic(); cancelAnimationFrame(raf); unlock(); window.removeEventListener('blur', unlock);
    document.removeEventListener('keydown', onKey, true); document.removeEventListener('keyup', onKey, true); document.removeEventListener('mousemove', onMove);
    if (ac) try { ac.close(); } catch (e) {}
    ov.remove(); game = null; delete document.documentElement.dataset.arcade;
  }
  game = { stop: stop }; document.documentElement.dataset.arcade = '1';
  menu(); raf = requestAnimationFrame(loop);
}

addEventListener('keydown', function (e) {
  if (game) return;
  if (e.target.closest && e.target.closest('input, textarea, [contenteditable]')) return;
  var k = e.key.length === 1 ? e.key.toLowerCase() : e.key;
  at = k === CODE[at] ? at + 1 : (k === CODE[0] ? 1 : 0);
  word = (word + k).slice(-4);
  if (at === CODE.length || word === 'doom') { at = 0; word = ''; start(); }
});

// for whoever opens the console: app.js already says hi. This is the "something" the psst promised, and it starts from here too
console.log('%cAs promised, we left something in here. 🎁\n%cThere are ten bugs loose in this page, and they bite.\nType %cdoom%c and hit enter.  (or ↑ ↑ ↓ ↓ ← → ← → b a on the page)', 'color:#ec6737;font:700 13px monospace', 'color:#a98bf5;font:13px monospace', 'color:#ec6737;font:700 13px monospace', 'color:#a98bf5;font:13px monospace');
Object.defineProperty(window, 'doom', { configurable: true, get: function () { start(); return game ? 'rip and tear. esc to leave.' : 'not now'; } });

// the psst: a note that points people at the console. Visitors leave fast, so it shows up within seconds.
// It only counts as shown after ~4s with the tab visible, so a visitor who looks away still gets it (it waits for them, and
// comes back on the next visit if they left before seeing it). Up to three visits, once per visit, until they click it.
// The time on screen only runs while the tab is visible and the mouse is not on it. Add ?psst to the address to see it always.
setTimeout(function () {
  var force = /[?&]psst\b/.test(location.search), visits = 0;
  try {
    if (!force) {
      if (sessionStorage.getItem('psst')) return;
      visits = +localStorage.getItem('ouija-psst') || 0;
      if (visits < 0 || visits >= 3) return;
    }
  } catch (e) {}
  if (game) return;
  var n = document.createElement('div'), tick = 0, dwell = 0, over = false, counted = false;
  n.className = 'psst'; n.setAttribute('role', 'status');
  n.innerHTML = '<b>psst…</b> open the console <kbd>F12</kbd><br>we left something in there.';
  function bye() { clearInterval(tick); n.classList.remove('on'); setTimeout(function () { n.remove(); }, 400); }
  n.addEventListener('click', function () { try { localStorage.setItem('ouija-psst', '-1'); } catch (e) {} bye(); });
  n.addEventListener('mouseenter', function () { over = true; }); n.addEventListener('mouseleave', function () { over = false; });
  document.body.appendChild(n);
  requestAnimationFrame(function () { n.classList.add('on'); });
  tick = setInterval(function () {
    n.style.visibility = game ? 'hidden' : '';
    if (game || document.hidden) return;                       // nobody is looking: wait
    if (!over) dwell += 500;
    if (!counted && dwell >= 4000) {
      counted = true;
      try { sessionStorage.setItem('psst', '1'); localStorage.setItem('ouija-psst', String(force ? visits : visits + 1)); } catch (e) {}
    }
    if (dwell >= 20000) bye();
  }, 500);
}, 2500);
