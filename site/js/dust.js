// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// the logo and the name fall to dust under the cursor: their pixels become dots that scatter, drift and settle back
(function () {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  function dust(o) {
    var host = o.host, trig = o.trigger, PAD = o.pad, RR = 100, FS = 1, cv = document.createElement('canvas'), ctx = cv.getContext('2d');
    cv.className = 'dust'; cv.setAttribute('aria-hidden', 'true'); host.appendChild(cv);
    var P = [], ready = false, building = false, dead = false, running = false, raf = 0, rid = 0, fadeT = 0, dpr = 1, cw = 0, ch = 0;
    var mx = -999, my = -999, lx = 0, ly = 0, mvx = 0, mvy = 0, over = false;
    function sample(src, lw, lh) {
      var d = src.getContext('2d', { willReadFrequently: true }).getImageData(0, 0, lw, lh).data, gap = Math.max(2, Math.round(lw / o.cells)); P = [];
      for (var y = gap / 2; y < lh; y += gap) for (var x = gap / 2; x < lw; x += gap) {
        var i = (Math.floor(y) * lw + Math.floor(x)) * 4; if (d[i + 3] < 110) continue;
        P.push({ hx: x + PAD, hy: y + PAD, x: x + PAD, y: y + PAD, vx: 0, vy: 0, s: Math.random() < .5 ? -1 : 1, k: .6 + Math.random() * .8, c: 'rgb(' + d[i] + ',' + d[i + 1] + ',' + d[i + 2] + ')' });
      }
      P.r = gap * 0.62;
    }
    function build(done) {
      var z = o.size(); if (!z) return done(new Error('not ready'));
      var lw = z.w, lh = z.h, small = Math.min(lw, lh); dpr = Math.min(window.devicePixelRatio || 1, 2);
      PAD = Math.round(o.pad * Math.min(1, small / 140)); RR = Math.min(100, Math.max(24, small * .4)); FS = .55 + .45 * Math.min(1, small / 140);
      var org = o.origin ? o.origin() : { x: 0, y: 0 }; cw = lw + PAD * 2; ch = lh + PAD * 2;
      cv.width = cw * dpr; cv.height = ch * dpr;
      cv.style.cssText = 'display:block;left:' + (org.x - PAD) + 'px;top:' + (org.y - PAD) + 'px;width:' + cw + 'px;height:' + ch + 'px';
      var off = document.createElement('canvas'); off.width = lw; off.height = lh;
      o.paint(off.getContext('2d'), lw, lh, function (err) {
        if (err) return done(err);
        try { sample(off, lw, lh); } catch (e) { return done(e); }
        done();
      });
    }
    function frame() {
      var R = RR, R2 = R * R, e = 0, n = P.length, p, dx, dy, d2, dd, f, t, i, disp;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0); ctx.clearRect(0, 0, cw, ch);
      mvx *= 0.82; mvy *= 0.82;
      for (i = 0; i < n; i++) {
        p = P[i]; if (!(p.x === p.x && p.y === p.y && p.vx === p.vx && p.vy === p.vy)) { p.x = p.hx; p.y = p.hy; p.vx = p.vy = 0; }
        dx = p.x - mx; dy = p.y - my; d2 = dx * dx + dy * dy;
        if (over && d2 < R2 && d2 > 0.01) {
          dd = Math.sqrt(d2); t = 1 - dd / R; f = t * Math.sqrt(t) * 12 * p.k * FS;
          p.vx += dx / dd * f - dy / dd * f * .45 * p.s + mvx * t * .42 + (Math.random() - .5) * f * 2.4;
          p.vy += dy / dd * f + dx / dd * f * .45 * p.s + mvy * t * .42 + (Math.random() - .5) * f * 2.4;
        }
        p.vx += (p.hx - p.x) * 0.02; p.vy += (p.hy - p.y) * 0.02; p.vx *= 0.93; p.vy *= 0.93; p.x += p.vx; p.y += p.vy;
        dx = p.hx - p.x; dy = p.hy - p.y; disp = Math.sqrt(dx * dx + dy * dy);
        e += Math.abs(p.vx) + Math.abs(p.vy) + disp;
        ctx.globalAlpha = Math.max(0.3, 1 - disp / 220);
        ctx.fillStyle = p.c; ctx.beginPath(); ctx.arc(p.x, p.y, P.r * (1 - Math.min(disp / 260, 0.4)), 0, 6.2832); ctx.fill();
      }
      ctx.globalAlpha = 1;
      if (!over && e / n < 0.06) { running = false; fade(); return; }
      raf = requestAnimationFrame(frame);
    }
    // the dust stays where it fell while the original comes up beneath it, then it goes
    function fade() {
      host.classList.add('fading');
      fadeT = setTimeout(function () { fadeT = 0; ctx.clearRect(0, 0, cw, ch); host.classList.remove('dusting', 'fading'); }, 640);
    }
    function start() {
      if (dead || (o.ok && !o.ok())) return;
      if (fadeT) { clearTimeout(fadeT); fadeT = 0; host.classList.remove('fading'); }
      if (!ready) {
        if (building) return; building = true;
        build(function (err) { building = false; if (err) { if (err.message !== 'not ready') dead = true; return; } ready = true; if (over) start(); });
        return;
      }
      if (running) return; running = true; host.classList.add('dusting'); raf = requestAnimationFrame(frame);
    }
    function at(e) {
      var r = cv.getBoundingClientRect();
      if (!ready || !r.width || !r.height) return;
      var fresh = mx < -900;
      mx = (e.clientX - r.left) * (cw / r.width); my = (e.clientY - r.top) * (ch / r.height);
      if (fresh) { lx = mx; ly = my; mvx = mvy = 0; }
      mvx = mvx * .5 + (mx - lx) * .5; mvy = mvy * .5 + (my - ly) * .5; lx = mx; ly = my;
      if (!isFinite(mvx) || !isFinite(mvy)) mvx = mvy = 0;
    }
    trig.addEventListener('pointerenter', function (e) { over = true; lx = mx; ly = my; at(e); mvx = mvy = 0; start(); });
    trig.addEventListener('pointermove', function (e) { over = true; at(e); start(); });
    trig.addEventListener('pointerleave', function () { over = false; mx = my = -999; });
    trig.addEventListener('pointerdown', function (e) {
      at(e); start(); if (!ready) return;
      P.forEach(function (p) { var dx = p.x - mx, dy = p.y - my, dd = Math.sqrt(dx * dx + dy * dy) || 1; if (dd < RR) { var f = (1 - dd / RR) * 24 * p.k * FS; p.vx += dx / dd * f; p.vy += dy / dd * f; } });
      if (e.pointerType !== 'mouse') setTimeout(function () { over = false; mx = my = -999; }, 80);
    });
    return { stale: function () { if (!running && !fadeT) ready = false; } };
  }

  var all = [];
  // the logo
  var pw = document.querySelector('.ghost .pw'), img = pw && pw.querySelector('.planchette');
  if (pw) all.push(dust({
    host: pw, trigger: document.querySelector('.ghost'), pad: 170, cells: 70,
    size: function () { return img.complete && img.offsetWidth ? { w: img.offsetWidth, h: img.offsetHeight } : null; },
    paint: function (c, w, h, done) { c.drawImage(img, 0, 0, w, h); done(); }
  }));
  // the name: its svg is drawn to an image, with the colors of the theme put in where the page uses variables
  var wm = document.querySelector('.hero .wm'), svg = wm && wm.querySelector('svg');
  if (wm) all.push(dust({
    host: wm, trigger: svg, pad: 130, cells: 90,
    origin: function () { var a = svg.getBoundingClientRect(), b = wm.getBoundingClientRect(); return { x: a.left - b.left, y: a.top - b.top }; },
    ok: function () { return wm.classList.contains('drawn'); },
    size: function () { var r = svg.getBoundingClientRect(); return r.width ? { w: Math.round(r.width), h: Math.round(r.height) } : null; },
    paint: function (c, w, h, done) {
      var k = svg.cloneNode(true), cs = getComputedStyle(document.documentElement);
      k.setAttribute('xmlns', 'http://www.w3.org/2000/svg'); k.setAttribute('width', w); k.setAttribute('height', h);
      k.querySelectorAll('stop').forEach(function (st) {
        st.setAttribute('style', (st.getAttribute('style') || '').replace(/var\((--[a-z0-9]+)\)/g, function (_, n) { return cs.getPropertyValue(n).trim() || '#8b5cf6'; }));
      });
      var im = new Image();
      im.onload = function () { c.drawImage(im, 0, 0, w, h); done(); };
      im.onerror = function () { done(new Error('svg')); };
      im.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(new XMLSerializer().serializeToString(k));
    }
  }));
  function stale() { all.forEach(function (d) { d.stale(); }); }
  var rid;
  addEventListener('resize', function () { clearTimeout(rid); rid = setTimeout(stale, 200); });
  new MutationObserver(stale).observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });
})();
