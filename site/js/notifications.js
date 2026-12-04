// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

// What an agent tells you, as the workspace shows it: an envelope at the end of the tab bar that
// counts, a balloon under it, and a list under it. It is mounted on any terminal replica of the
// page: the one in the hero, and the one that sends news by hand in the alerts section.
var STAY = 8000;
var ENV = '<svg class="env-ic" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="m3.5 7.5 8.5 6 8.5-6"/></svg>';
var KINDS = {
  done:    { g: '✓', c: '#8fd694', what: 'is done' },
  failed:  { g: '✗', c: '#ff5f6d', what: 'failed' },
  waiting: { g: '!', c: '#ffcc33', what: 'needs you' }
};
// the bundler hashes these and ships them with the page
var SOUNDS = {
  done: new URL('../assets/sounds/done.mp3', import.meta.url).href,
  failed: new URL('../assets/sounds/failed.mp3', import.meta.url).href,
  waiting: new URL('../assets/sounds/waiting.mp3', import.meta.url).href
};
var MARKUP =
  '<div class="balloon" role="status" aria-live="polite" hidden>' +
    '<span class="tail">▲</span>' +
    '<div class="b1"><i class="bar"></i><span class="g bg"></span><b class="bh"></b><span class="x bx" title="Hide">×</span></div>' +
    '<div class="b2"><i class="bar"></i><span class="d bd"></span><span class="more bmore"></span></div>' +
    '<div class="life"><i class="blife"></i></div>' +
  '</div>' +
  '<div class="inbox" hidden>' +
    '<div class="ih"><span class="ico">' + ENV + '</span><b>Notifications</b><span class="badge ibadge"></span><span class="sp"></span><button type="button" class="wipe iwipe">clear all</button><button type="button" class="ix iclose" aria-label="Close">×</button></div>' +
    '<div class="irule"></div>' +
    '<div class="ilist"></div>' +
    '<div class="ifoot"></div>' +
  '</div>';

var snd = {};
function esc(t) { return t.replace(/&/g, '&amp;').replace(/</g, '&lt;'); }
function ago(n) { var s = (Date.now() - n.at) / 1000; return s < 60 ? 'now' : Math.floor(s / 60) + 'm'; }

// root: the terminal the news belongs to. opts.keep: a selector whose clicks do not close the list.
// opts.onGo(n): what to do when the visitor goes to the agent that told (a balloon or an entry clicked).
export function mountNotifier(root, opts) {
  opts = opts || {};
  root.insertAdjacentHTML('beforeend', MARKUP);
  var q = function (c) { return root.querySelector(c); };
  var bal = q('.balloon'), inbox = q('.inbox'), ilist = q('.ilist');
  var list = [], shown = null, left = 0, last = 0, timer = null, muted = false;

  function sound(k) {
    if (muted || document.documentElement.dataset.arcade) return; // the game has its own sounds, so the demo stays quiet while it runs
    try {
      if (!snd[k]) { snd[k] = new Audio(SOUNDS[k]); snd[k].volume = 0.7; }
      snd[k].currentTime = 0; var p = snd[k].play(); if (p && p.catch) p.catch(function () {});
    } catch (e) {}
  }
  function bellInner() { return ENV + (list.length ? '<b>' + list.length + '</b>' : ''); }
  function bellButton() {
    return '<button class="bell' + (list.length ? ' has' : '') + '" type="button" aria-label="Notifications" aria-expanded="' + (inbox.hidden ? 'false' : 'true') + '">' + bellInner() + '</button>';
  }
  function drawBell() {
    var b = q('.bell'); if (!b) return;
    b.innerHTML = bellInner(); b.classList.toggle('has', list.length > 0);
  }
  function drawBalloon() {
    if (!shown || inbox.hidden === false) { bal.hidden = true; return; }
    var k = KINDS[shown.k];
    bal.style.setProperty('--c', k.c);
    q('.bg').textContent = k.g; q('.bh').textContent = shown.name + ' ' + k.what;
    q('.bd').textContent = shown.project + ' — ' + shown.task;
    var more = list.length - 1; q('.bmore').textContent = more > 0 ? '+' + more + ' more' : '';
    bal.hidden = false;
  }
  function lifeBar() { q('.blife').style.transform = 'scaleX(' + Math.max(left / STAY, 0) + ')'; }
  function tickLoop() {
    clearInterval(timer); last = Date.now();
    timer = setInterval(function () {
      var now = Date.now(), d = now - last; last = now;
      if (bal.matches(':hover')) return;
      left -= d; lifeBar();
      if (left <= 0) { clearInterval(timer); shown = null; drawBalloon(); }
    }, 60);
  }
  function drawInbox() {
    var rows = '';
    list.slice().reverse().forEach(function (n) {
      var k = KINDS[n.k];
      rows += '<div class="ent" data-i="' + n.id + '" style="--c:' + k.c + '"><div class="e1"><i class="bar"></i><span class="g">' + k.g + '</span><span class="hd">' + esc(n.name + ' ' + k.what) + '</span><span class="age">' + ago(n) + '</span><button type="button" class="x" data-x="' + n.id + '" aria-label="Clear">×</button></div><div class="e2"><i class="bar"></i><span class="ed">&nbsp;&nbsp;&nbsp;' + esc(n.project + ' — ' + n.task) + '</span></div></div>';
    });
    ilist.innerHTML = rows || '<div class="ient">You are all caught up.<br>Agents that need you show up here.</div>';
    q('.ibadge').textContent = list.length ? ' ' + list.length + ' ' : '';
    q('.iwipe').hidden = !list.length;
    q('.ifoot').textContent = list.length ? 'click an entry to go to its agent' : '';
  }
  function open(on) {
    inbox.hidden = !on;
    var b = q('.bell'); if (b) b.setAttribute('aria-expanded', on ? 'true' : 'false');
    if (on) { shown = null; clearInterval(timer); drawInbox(); }
    drawBalloon();
  }
  function change() { drawBell(); drawInbox(); drawBalloon(); }
  function removeWhere(fn) {
    var had = list.length; list = list.filter(function (n) { return !fn(n); });
    if (shown && !list.some(function (n) { return n.id === shown.id; })) { shown = null; clearInterval(timer); }
    if (list.length !== had) change();
  }

  // who: { key, name, project, task }. A news from an agent takes the place of what it told before.
  function tell(kind, who, o) {
    o = o || {};
    list = list.filter(function (n) { return n.key !== who.key; });
    var n = { id: Date.now() + Math.random(), k: kind, key: who.key, name: who.name, project: who.project, task: who.task, at: o.at || Date.now() };
    list.push(n); if (!o.quiet) sound(kind);
    drawBell(); var b = q('.bell'); if (b) { b.classList.add('ring'); setTimeout(function () { b.classList.remove('ring'); }, 420); }
    if (!inbox.hidden) { drawInbox(); return; }
    shown = n; left = STAY; lifeBar(); bal.style.animation = 'none'; void bal.offsetWidth; bal.style.animation = '';
    drawBalloon(); tickLoop();
  }
  function go(n) { removeWhere(function (x) { return x.id === n.id; }); if (opts.onGo) opts.onGo(n); }

  root.addEventListener('click', function (e) { if (e.target.closest('.bell')) open(inbox.hidden); });
  q('.iclose').addEventListener('click', function () { open(false); });
  q('.iwipe').addEventListener('click', function () { list = []; shown = null; clearInterval(timer); change(); });
  ilist.addEventListener('click', function (e) {
    var x = e.target.closest('[data-x]'), en = e.target.closest('.ent');
    if (x) return removeWhere(function (n) { return n.id === parseFloat(x.dataset.x); });
    if (en) { var id = parseFloat(en.dataset.i); list.forEach(function (n) { if (n.id === id) go(n); }); }
  });
  q('.bx').addEventListener('click', function (e) { e.stopPropagation(); shown = null; clearInterval(timer); drawBalloon(); });
  q('.bmore').addEventListener('click', function (e) { e.stopPropagation(); open(true); });
  bal.addEventListener('click', function () { if (shown) go(shown); });
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape' && !inbox.hidden) { open(false); var b = q('.bell'); if (b) b.focus(); } });
  document.addEventListener('click', function (e) {
    if (inbox.hidden || e.target.closest('.inbox') || e.target.closest('.bell')) return;
    if (opts.keep && e.target.closest(opts.keep)) return;
    open(false);
  });
  drawBell();

  return {
    tell: tell,
    bellButton: bellButton,
    redraw: drawBell,
    // the agent went on, or the visitor went to it: what it told is no longer news
    drop: function (key) { removeWhere(function (n) { return n.key === key; }); },
    clear: function () { list = []; shown = null; clearInterval(timer); open(false); change(); },
    toggleMute: function () { muted = !muted; return muted; },
    muted: function () { return muted; }
  };
}
