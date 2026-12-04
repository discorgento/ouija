// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

(function () {
  var bar = document.getElementById('appbar'); if (!bar) return;
  var links = [].slice.call(bar.querySelectorAll('[data-s]')), tick = false;
  function mark() {
    tick = false; var cur = '', line = innerHeight * 0.4;
    links.forEach(function (a) { var el = document.getElementById(a.dataset.s); if (el && el.getBoundingClientRect().top <= line) cur = a.dataset.s; });
    links.forEach(function (a) { var on = a.dataset.s === cur; a.classList.toggle('on', on); if (on) a.setAttribute('aria-current', 'true'); else a.removeAttribute('aria-current'); });
  }
  addEventListener('scroll', function () { if (!tick) { tick = true; requestAnimationFrame(mark); } }, { passive: true });
  mark();
})();
