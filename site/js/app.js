// Copyright (c) 2026 discorgento (https://discorgento.com/)
// SPDX-License-Identifier: MIT

import { mountNotifier } from './notifications.js';
(function () {
  var still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var $ = function (id) { return document.getElementById(id); };

  // ── sparks rising over the top of the page ──
  (function () {
    if (still) return;
    var hero = $('hero');
    for (var m = 0; m < 16; m++) {
      var d = document.createElement('i'); d.className = 'mote';
      d.style.left = (3 + Math.random() * 94) + '%'; d.style.setProperty('--dx', (Math.random() * 70 - 35) + 'px');
      d.style.animationDuration = (8 + Math.random() * 8) + 's'; d.style.animationDelay = (-Math.random() * 14) + 's';
      hero.appendChild(d);
    }
  })();

  // ── the terminal in the hero: claude in one tab, opencode in another ──
  var timers = [], frames = '⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏', fi = 0;
  var COLORS = { claude: '#ee9a6c', opencode: '#7c9cff', codex: '#8fd694', zsh: '#a98bf5' };
  var tabs = [], act = 0, ag = {}, lastp = {}, inter = null, running = false, manual = false;

  // what the agents tell you, as the real workspace shows it: an envelope at the end of the tab bar, a balloon and a list
  var notes = mountNotifier($('demo'), { keep: '#tries', onGo: function (n) {
    ensure(); var i = -1; tabs.forEach(function (t, k) { if (i < 0 && t.name === n.key) i = k; });
    if (i >= 0) return go(i);
    // an agent that has no tab here yet: bring it up in a new one, or say it is not part of the demo
    if (!ANSWERS[n.key]) { flash(n.key + ' is not in this demo, but in the real app this takes you to its tab'); return; }
    newTab(); var tb = cur(); tb.kind = n.key; tb.name = n.key; tb.lines = ['<span class="c-dim">❯ ' + esc(n.task) + '</span>', '<span class="c-dim">  (back in the session)</span>']; refresh();
  } });
  var seenSt = {};
  // the envelope starts with news to open, go to, clear or let go; they stay until the visitor clears them
  [['failed', 'codex', 'api', 'fix the login test', 9], ['waiting', 'gemini', 'web', 'approve the edit?', 4],
   ['done', 'aider', 'docs', 'update the changelog', 2], ['done', 'copilot', 'site', 'rename the helpers', 0]].forEach(function (x) {
    notes.tell(x[0], { key: x[1], name: x[1], project: x[2], task: x[3] }, { quiet: true, at: Date.now() - x[4] * 60000 });
  });
  $('aghead').addEventListener('click', function (e) { if (e.target.closest('.mute')) { notes.toggleMute(); render(); } });
  // an agent that was working and stops, in a tab that is not the one in front, has news; going to it, or it going on, ends the news
  function watch() {
    var cur = {};
    tabs.forEach(function (t, i) {
      var name = t.name; if (!COLORS[name] || name === 'zsh') return;
      var s = inter ? t.st : ag[name]; cur[name] = s;
      if (i === act || s === 'working') { notes.drop(name); return; }
      if (seenSt[name] === 'working' && (s === 'done' || s === 'idle' || s === 'waiting' || s === 'error')) {
        var task = (lastp[name] || '').replace(/\s+/g, ' '); if (task.length > 28) task = task.slice(0, 27) + '…';
        notes.tell(s === 'waiting' ? 'waiting' : s === 'error' ? 'failed' : 'done', { key: name, name: name, project: 'ouija', task: task });
      }
    });
    seenSt = cur;
  }
  function at(ms, fn) { timers.push(setTimeout(fn, ms)); }
  function esc(t) { return t.replace(/&/g, '&amp;').replace(/</g, '&lt;'); }
  function typeInto(el, prefix, text, done) {
    var d = document.createElement('div'); d.className = 'l'; d.innerHTML = prefix + '<span></span><span class="caret"></span>'; el.appendChild(d);
    var s = d.children[0], i = 0;
    (function k() {
      if (i < text.length) { s.textContent += text[i++]; timers.push(setTimeout(k, still ? 0 : 50)); }
      else { var c = d.querySelector('.caret'); if (c) c.remove(); if (done) done(); }
    })();
  }
  function add(el, html) { var d = document.createElement('div'); d.className = 'l'; d.innerHTML = html; el.appendChild(d); }
  function mk(st) {
    return st === 'working' ? '<span style="color:#ee9a6c">' + frames[fi] + '</span>' : st === 'waiting' ? '<span class="c-warn b">!</span>' :
      st === 'done' ? '<span class="c-ok">✓</span>' : st === 'idle' ? '<span class="c-dim">●</span>' : '';
  }
  function dotc(name, st) { return '<span style="color:' + COLORS[name] + '">' + (st === 'working' ? frames[fi] : '●') + '</span>'; }
  function word(st) {
    return st === 'working' ? '<span class="c-claude">working</span>' : st === 'waiting' ? '<span class="c-warn b">waiting</span>' :
      st === 'done' ? '<span class="c-ok">done</span>' : '<span class="c-dim">idle</span>';
  }
  function agrow(tree, name, on) {
    var st = ag[name], r = '<div class="ar' + (on ? ' sel' : '') + '"><span class="tree">' + tree + '</span>&nbsp;<span class="wd">' + dotc(name, st) + '</span><span class="nm">' + name + '</span>' + word(st) + '</div>';
    if (st === 'working' && lastp[name]) r += '<div class="lastp">❯ ' + esc(lastp[name]) + '</div>';
    return r;
  }
  function render() {
    var cur = tabs[act] ? tabs[act].name : 'zsh', col = COLORS[cur] || COLORS.zsh;
    $('demo').style.setProperty('--acc', col);
    // tabs
    var t = '';
    tabs.forEach(function (x, i) {
      var c = COLORS[x.name] || COLORS.zsh, stt = inter ? (x.kind !== 'zsh' ? x.st : null) : ag[x.name];
      t += '<span class="tab' + (i === act ? ' on' : '') + '" data-i="' + i + '"><span class="n" style="color:' + c + '">' + (i + 1) + '</span>' + (stt ? dotc(x.name, stt) + ' ' : '') + x.name + ' <span class="flag' + (x.pin ? ' pin' : '') + '">⚑</span> <span class="c-dim tx">×</span></span>';
    });
    $('tabrow').innerHTML = t + '<span class="plus">+</span><span class="undo">↶</span><span class="split">◫ split</span>' + notes.bellButton();
    $('ptabs').textContent = tabs.length + (tabs.length === 1 ? ' tab' : ' tabs');
    var m = ''; Object.keys(ag).forEach(function (n) { m += dotc(n, ag[n]); });
    $('pmk').innerHTML = m;
    // pane header
    $('ph-t').textContent = cur; $('ph-m').innerHTML = ag[cur] ? dotc(cur, ag[cur]) : '';
    // agents
    var h = '', names = Object.keys(ag);
    if (names.length) {
      h += '<div class="grp"><span class="c-lav">▾</span> ouija</div>';
      names.forEach(function (n, i) { h += agrow(i < names.length - 1 ? '├─' : '└─', n, cur === n); });
    }
    var waiting = names.filter(function (n) { return ag[n] === 'waiting'; }).length, mu = notes.muted();
    $('aghead').innerHTML = '<em>AGENTS' + (waiting ? ' <span class="c-dim">·</span> <span class="c-warn">' + waiting + ' waiting</span>' : '') + '</em><span class="mute' + (mu ? ' off' : '') + '">♪ ' + (mu ? 'off' : 'on') + '</span>';
    $('aglist').innerHTML = h || '<div class="c-dim" style="padding:0 4px">none running</div>';
    // status
    $('sbar').innerHTML = sbarHtml();
    watch();
  }
  var MASCOT = '<svg viewBox="0 0 17 10" width="68" height="40" shape-rendering="crispEdges" fill="#d97757"><rect x="2" y="0" width="13" height="6"/><rect x="0" y="2" width="2" height="2"/><rect x="15" y="2" width="2" height="2"/><rect x="3" y="6" width="2" height="3"/><rect x="6" y="6" width="2" height="3"/><rect x="9" y="6" width="2" height="3"/><rect x="12" y="6" width="2" height="3"/><rect x="4" y="2" width="2" height="2" fill="#2a1a2e"/><rect x="11" y="2" width="2" height="2" fill="#2a1a2e"/></svg>';
  var SHELL = '<span class="pk">jonatan@machado-rog</span> <span class="pb">~/projects/ouija</span> <span class="c-dim">⎇ feat/workspace-agent…</span>\n<span class="pg">➜</span> ';
  function setBody(html, cls) { var b = $('pbody'); b.className = 'pbody' + (cls ? ' ' + cls : ''); b.innerHTML = html; }
  function shell() { setBody('<div class="out sh" id="out"></div>'); add($('out'), SHELL.split('\n')[0]); }
  function claudeHtml(o) {
    o = o || {};
    var kind = o.kind || 'claude', ph = o.placeholder || 'Try "write a test for server.go"';
    var splash = kind === 'codex'
      ? '<div class="splash"><span style="font:700 34px var(--mono);color:#8fd694;padding:0 14px 0 6px">&gt;_</span><div><b>OpenAI Codex</b><br><span class="c-dim">~/projects/ouija</span></div></div>'
      : '<div class="splash">' + MASCOT + '<div><b>Claude Code</b> <span class="c-dim">v2.1.334</span><br><span class="c-dim">Sonnet 5.5 · Claude Pro<br>~/projects/ouija</span></div></div>';
    var inp = o.typed ? '<span id="inptxt">' + esc(o.typed) + '<span class="caret"></span></span>' : '<span id="inptxt" class="c-dim">' + ph + '</span>';
    var path = '<div class="l"><span class="pk2">jonatan@machado-rog</span> <span class="pb2">~/projects/ouija</span> <span class="c-dim">⎇ feat/workspace-agent-reo…</span></div>';
    var foot = kind === 'codex' ? '<div class="foot">' + path + '</div>' :
      '<div class="foot"><div class="l"><span class="c-lav">◆</span> Sonnet 5.5 <span class="c-dim">(medium)</span> <span class="ctx"> · ctx<i></i>25% · cache <span class="cg">●</span> 59m 98%</span></div>' + path +
      '<div class="l"><span class="au">⏵⏵ auto mode on</span> (shift+tab to cycle) · ← for agents</div></div>';
    return '<div class="out" id="out">' + (o.out != null ? o.out : splash) + '</div><div class="rule"></div><div class="inp" id="inp"><span class="g">❯</span>' + inp + '</div><div class="rule"></div>' + foot;
  }
  function claudeScreen(placeholder) { setBody(claudeHtml({ placeholder: placeholder })); }
  function opencodeHtml(q) {
    return '<div class="ocwrap"><div class="octabs"><span>‹2</span><span>Greeting</span><span>Refactor cart</span><span class="on">• Fix tests</span><span>Release notes</span><span class="new">+ New session</span></div>' +
      '<div class="out" id="out"><div class="ocbox"><div class="ocw">open<b>code</b></div><div class="ocin">' + (q ? '<span id="ocq">' + esc(q) + '<span class="caret"></span></span>' : '<span id="ocq" class="c-dim">Ask anything… "What is the tech stack of this project?"</span>') + '<small><i>Code-Generator</i> · <b>Big Pickle</b> Default / OpenCode</small></div>' +
      '<div class="ocpath"><span>…/workspace-agent-reopen-and-p…</span><span class="r"><b>shift+tab</b> agents &nbsp; <b>ctrl+p</b> commands</span></div></div></div>' +
      '<div class="ocfoot"><span><span class="c-err">⊙</span> 1 MCP failed /mcps</span><span><span class="c-err">⊙</span> 1 plugin failed</span><span class="r">2.4.3</span></div></div>';
  }
  function opencodeScreen() { setBody(opencodeHtml(), 'oc'); }
  function reset() {
    timers.forEach(clearTimeout); timers = [];
    tabs = [{ name: 'zsh' }]; act = 0; ag = {}; lastp = {}; seenSt = {};
    shell(); render();
  }
  function play() {
    reset();
    var out = $('out');
    typeInto(out, '<span class="pg">➜&nbsp;</span>', 'claude', function () {
      at(350, function () {
        tabs[0].name = 'claude'; ag.claude = 'idle'; claudeScreen('Try "write a test for server.go"'); render();
        at(900, function () {
          $('inptxt').className = ''; $('inptxt').textContent = '';
          var q = 'add free shipping over $50', i = 0;
          (function k() { if (i < q.length) { $('inptxt').textContent += q[i++]; timers.push(setTimeout(k, 45)); } else go(); })();
          function go() {
            at(300, function () {
              lastp.claude = q; ag.claude = 'working'; $('inptxt').textContent = ''; $('inptxt').className = 'c-dim'; $('inptxt').textContent = 'Try "write a test for server.go"';
              var o = $('out'); o.innerHTML = '';
              add(o, '<span class="c-dim">❯ ' + q + '</span>'); render();
              at(500, function () { add(o, '● I\'ll check the cart total.'); add(o, '<span class="c-dim">  └ Read src/cart/total.ts</span>'); });
              at(1300, function () { add(o, '● Edit src/cart/total.ts'); add(o, '  <span class="c-dim">└</span> <span class="c-ok">+12</span> <span class="c-dim">-2</span>'); });
              at(2100, function () { add(o, '● Running the tests…'); });
              at(2800, function () { add(o, '  <span class="c-dim">└</span> <span class="c-ok">✓ 48 passed</span>'); ag.claude = 'idle'; render(); });
              // a second tab, a second agent
              at(3800, function () { tabs.push({ name: 'zsh' }); act = 1; shell(); render(); typeInto($('out'), '<span class="pg">➜&nbsp;</span>', 'opencode', function () {
                at(350, function () {
                  tabs[1].name = 'opencode'; ag.opencode = 'idle'; opencodeScreen(); render();
                  at(900, function () {
                    var q2 = 'What is the tech stack of this project?', j = 0; $('ocq').className = ''; $('ocq').textContent = '';
                    (function k2() { if (j < q2.length) { $('ocq').textContent += q2[j++]; timers.push(setTimeout(k2, 40)); } else done2(); })();
                    function done2() {
                      at(300, function () {
                        lastp.opencode = q2; ag.opencode = 'working'; render();
                        setBody('<div class="out" id="out"></div>'); var o2 = $('out');
                        add(o2, '<span class="c-dim">❯ ' + q2 + '</span>');
                        at(600, function () { add(o2, '<span class="c-open">●</span> Reading go.mod and cmd/ouija…'); });
                        at(1500, function () { add(o2, 'A Go 1.26 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.'); });
                        // and back to the first tab, as with Alt+Shift+←
                        at(3600, function () { act = 0; claudeScreen('Try "write a test for server.go"'); $('out').innerHTML = '<div class="l c-dim">❯ ' + q + '</div><div class="l">● Edit src/cart/total.ts</div><div class="l"><span class="c-dim">  └</span> <span class="c-ok">✓ 48 passed</span></div>'; render(); });
                        at(5600, function () { ag.opencode = 'idle'; render(); });
                        at(13000, play);
                      });
                    }
                  });
                });
              }); });
            });
          }
        });
      });
    });
  }
  function still_state() {
    tabs = [{ name: 'claude' }, { name: 'opencode' }]; act = 1; ag = { claude: 'idle', opencode: 'idle' };
    opencodeScreen(); render();
  }
  if (still) still_state(); else {
    reset();
    // the braille spinner, as in the real thing
    setInterval(function () { fi = (fi + 1) % frames.length; if (running && Object.keys(ag).some(function (k) { return ag[k] === 'working'; })) render(); }, 90);
    // play while it is on screen, pause when it is not
    if ('IntersectionObserver' in window) {
      new IntersectionObserver(function (es) {
        if (manual) return;
        if (es[0].isIntersecting && !running) { running = true; play(); }
        else if (!es[0].isIntersecting && running) { running = false; timers.forEach(clearTimeout); timers = []; }
      }, { threshold: .25 }).observe($('demo'));
    } else play();
  }


  // ── the terminal, yours to type in ──
  function sbarHtml() {
    if (!inter) return '<span class="mode">TERMINAL</span><b>ctrl+q</b> menu <span>·</span><b>alt+shift+arrows</b> switch <span>·</span><b>wheel</b> scroll';
    if (inter.mode === 'goto') return '<span class="mode menu">GO TO</span>' + esc(inter.q) + '<span class="caret"></span> <span>·</span><b>enter</b> go <span>·</span><b>esc</b> cancel';
    if (inter.mode === 'menu') return '<span class="mode menu">MENU</span>' + (inter.msg ? esc(inter.msg) :
      '<b>t</b> tab <span>·</span><b>x</b> close <span>·</span><b>p</b> pin <span>·</span><b>T</b> reopen <span>·</span><b>a</b> agent <span>·</span><b>/</b> go to <span>·</span><b>?</b> keys');
    return '<span class="mode">TERMINAL</span>' + (inter.msg ? esc(inter.msg) : '<b>esc</b> menu <span>·</span><b>alt+shift+←→</b> switch <span>·</span><b>/exit</b> leave an agent');
  }
  var PRIO = { waiting: 4, working: 3, done: 2, idle: 1 };
  function syncAg() {
    ag = {};
    tabs.forEach(function (t) { if (t.kind !== 'zsh' && (!ag[t.kind] || PRIO[t.st] > PRIO[ag[t.kind]])) ag[t.kind] = t.st; });
  }
  function mkTab(kind) { return { kind: kind, name: kind, lines: [], input: '', st: 'idle', pin: false }; }
  function paneHtml(t) {
    var lines = t.lines.slice(-13).map(function (l) { return '<div class="l">' + l + '</div>'; }).join('');
    var caret = t.st === 'working' ? '' : '<span class="caret"></span>';
    if (t.kind === 'zsh') return '<div class="out sh" id="out"><div class="l">' + SHELL.split('\n')[0] + '</div>' + lines + '<div class="l"><span class="pg">➜&nbsp;</span>' + esc(t.input) + caret + '</div></div>';
    if (t.kind === 'opencode') return t.lines.length ? '<div class="out" id="out">' + lines + '<div class="l c-dim">❯ ' + esc(t.input) + caret + '</div></div>' : opencodeHtml(t.input);
    return claudeHtml({ kind: t.kind, out: t.lines.length ? lines : null, typed: t.input });
  }
  function renderPane() { var t = tabs[act]; if (t) setBody(paneHtml(t), t.kind === 'opencode' && !t.lines.length ? 'oc' : ''); }
  function refresh() { syncAg(); render(); renderPane(); }
  function it(ms, fn) { inter.timers.push(setTimeout(fn, ms)); }
  function flash(msg) { inter.msg = msg; clearTimeout(inter.mt); inter.mt = setTimeout(function () { inter.msg = ''; render(); }, 2800); render(); }
  function cur() { return tabs[act]; }
  function go(i) { act = (i + tabs.length) % tabs.length; inter.mode = 'term'; refresh(); }
  function newTab() { tabs.push(mkTab('zsh')); act = tabs.length - 1; inter.mode = 'term'; refresh(); }
  function closeTab(i) {
    var t = tabs[i]; if (!t) return;
    if (t.pin) { flash('pinned: press p to unpin it first'); return; }
    inter.closed.push(t); if (inter.closed.length > 10) inter.closed.shift();
    tabs.splice(i, 1); if (!tabs.length) tabs.push(mkTab('zsh')); if (i < act) act--; act = Math.min(act, tabs.length - 1);
    refresh();
  }
  function reopen() {
    var t = inter.closed.pop(); if (!t) { flash('no closed tab to bring back'); return; }
    tabs.push(t); act = tabs.length - 1; inter.mode = 'term'; refresh(); flash('brought back ' + t.name);
  }
  function pin(i) {
    var t = tabs[i]; if (!t) return; t.pin = !t.pin; var c = cur();
    tabs = tabs.filter(function (x) { return x.pin; }).concat(tabs.filter(function (x) { return !x.pin; })); act = tabs.indexOf(c);
    refresh(); flash(t.pin ? 'pinned: it stays first and asks before it closes' : 'unpinned');
  }

  var ANSWERS = {
    claude: function (t, q) { var f = ((q.match(/[a-z]{3,}/i) || ['main'])[0]).toLowerCase() + '.go'; return [[500, ['● I\'ll look at the code.', '<span class="c-dim">  └ Read 3 files</span>']], [1400, ['● Edit src/' + f, '  <span class="c-dim">└</span> <span class="c-ok">+12</span> <span class="c-dim">-2</span>']], [2200, ['● Running the tests…']], [2900, ['  <span class="c-dim">└</span> <span class="c-ok">✓ 48 passed</span>', '<span class="c-warn">? Apply the changes? (y/n)</span>'], 'waiting']]; },
    codex: function (t, q) { return [[500, ['<span class="c-ok">•</span> Exploring the repo']], [1400, ['<span class="c-ok">•</span> Edited internal/workspace/view.go <span class="c-dim">(+8 −1)</span>']], [2300, ['<span class="c-ok">✓</span> tests pass', '<span class="c-warn">? Apply the patch? (y/n)</span>'], 'waiting']]; },
    opencode: function (t, q) { return [[600, ['<span class="c-open">●</span> Reading go.mod and cmd/ouija…']], [1500, ['A Go 1.26 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.'], 'idle']]; }
  };
  function submit() {
    var t = cur(), v = t.input.trim(); t.input = '';
    if (t.kind === 'zsh') {
      t.lines.push('<span class="pg">➜&nbsp;</span>' + esc(v));
      if (!v) { refresh(); return; }
      var w = v.split(/\s+/)[0];
      if (ANSWERS[w]) { t.kind = w; t.name = w; t.lines = []; t.st = 'idle'; }
      else if (v === 'clear') t.lines = [];
      else if (v === 'ls') t.lines.push('README.md  cmd  docs  go.mod  internal  site');
      else if (v === 'help') t.lines.push('<span class="c-dim">claude · codex · opencode · ls · clear · and Esc for the ouija menu</span>');
      else if (w === 'ouija') t.lines.push('<span class="c-dim">you are already inside it</span>');
      else if (w === 'cd') t.lines.push('<span class="c-dim">(the demo stays in ~/projects/ouija)</span>');
      else t.lines.push('<span class="c-err">zsh: command not found: ' + esc(w) + '</span>');
      refresh(); return;
    }
    if (!v || t.st === 'working') { refresh(); return; }
    if (v === '/exit') { t.kind = 'zsh'; t.name = 'zsh'; t.lines = []; t.st = 'idle'; refresh(); return; }
    if (t.st === 'waiting') {
      t.lines.push('<span class="c-dim">❯ ' + esc(v) + '</span>', /^n/i.test(v) ? '<span class="c-dim">  discarded</span>' : '<span class="c-ok">✓ applied</span>');
      t.st = 'done'; refresh(); return;
    }
    t.lines.push('<span class="c-dim">❯ ' + esc(v) + '</span>'); t.st = 'working'; lastp[t.kind] = v; refresh();
    ANSWERS[t.kind](t, v).forEach(function (step) {
      it(step[0], function () { step[1].forEach(function (l) { t.lines.push(l); }); if (step[2]) t.st = step[2]; refresh(); });
    });
  }

  // each button plays a short scene on the replica
  var scene = 0;
  function say(t, text, done) {
    var n = 0; (function k() {
      if (!inter || inter.scene !== scene) return;
      if (n < text.length) { t.input += text[n++]; renderPane(); it(55, k); } else if (done) it(250, done);
    })();
  }
  function ensure() {
    if (inter) return;
    manual = true; running = false; timers.forEach(clearTimeout); timers = []; seenSt = {};
    inter = { mode: 'term', msg: '', q: '', closed: [], timers: [], scene: 0 };
    var a = mkTab('claude'); a.lines = ['<span class="c-dim">❯ add free shipping over $50</span>', '● Edit src/cart/total.ts', '  <span class="c-dim">└</span> <span class="c-ok">+12</span> <span class="c-dim">-2</span>', '  <span class="c-dim">└</span> <span class="c-ok">✓ 48 passed</span>', '<span class="c-warn">? Apply the changes? (y/n)</span>']; a.st = 'waiting'; lastp = {};
    var b = mkTab('opencode'); b.lines = ['<span class="c-dim">❯ What is the tech stack of this project?</span>', 'A Go 1.26 project: Bubble Tea for the TUI, Chroma for highlighting, Landlock for the sandbox.'];
    tabs = [a, b]; act = 1; fi = 0; refresh();
  }
  function stopScenes() { scene++; tabs.forEach(function (t) { if (t.st === 'working') t.st = 'idle'; }); if (inter) { inter.timers.forEach(clearTimeout); inter.timers = []; inter.mode = 'term'; inter.q = ''; } }
  var SCENES = {
    need: function () { it(300, function () { flash('a: jump to the agent that is waiting'); inter.mode = 'menu'; render(); it(900, function () { var w = -1; tabs.forEach(function (x, i) { if (w < 0 && x.st === 'waiting') w = i; }); if (w >= 0) go(w); inter.mode = 'term'; render(); }); }); },
    pin: function () { inter.mode = 'menu'; render(); it(700, function () { var t = cur(); if (!t.pin) pin(act); else flash('already pinned'); inter.mode = 'menu'; render(); }); },
    close: function () {
      if (cur().pin) { inter.mode = 'menu'; flash('pinned: x asks you to unpin it first'); it(1800, function () { pin(act); it(700, function () { closeTab(act); it(1100, reopen); }); }); return; }
      inter.mode = 'menu'; render(); it(700, function () { closeTab(act); inter.mode = 'menu'; render(); it(1200, function () { reopen(); }); });
    },
    goto: function () {
      inter.mode = 'goto'; inter.q = ''; render(); var q = 'open', n = 0;
      (function k() { if (n < q.length) { inter.q += q[n++]; render(); it(220, k); } else it(600, function () { var hit = -1; tabs.forEach(function (x, i) { if (hit < 0 && x.name.indexOf(inter.q) >= 0) hit = i; }); inter.q = ''; if (hit >= 0) go(hit); else { inter.mode = 'term'; render(); } }); })();
    },
    sound: function () {
      if (notes.muted()) { flash('the sound is off: click ♪ off in the sidebar to hear them'); return; }
      flash('the three sounds: done, failed, needs you');
      [['done', 'aider', 'docs', 'update the changelog'], ['failed', 'codex', 'api', 'fix the login test'], ['waiting', 'gemini', 'web', 'approve the edit?']].forEach(function (x, i) {
        it(i * 1500, function () { notes.tell(x[0], { key: x[1], name: x[1], project: x[2], task: x[3] }); });
      });
    },
    tab: function () { inter.mode = 'menu'; render(); it(600, function () { var from = act; newTab(); say(cur(), 'codex', function () { cur().input = 'codex'; submit(); it(500, function () { say(cur(), 'fix the flaky test', function () { submit(); it(900, function () { go(from); }); }); }); }); }); },
    replay: function () {
      inter.timers.forEach(clearTimeout); inter = null; manual = false; tabs = []; reset();
      if (still) still_state(); else if (!running) { running = true; play(); }
    }
  };
  (function () {
    var box = $('tries'); if (!box) return;
    box.addEventListener('click', function (e) {
      var b = e.target.closest('button'); if (!b) return;
      var name = b.dataset.try;
      if (name === 'replay') { if (inter) SCENES.replay(); return; }
      ensure(); stopScenes(); inter.scene = scene;
      box.querySelectorAll('button').forEach(function (x) { x.classList.toggle('busy', x === b); });
      $('demo').scrollIntoView({ block: 'nearest', behavior: still ? 'auto' : 'smooth' });
      SCENES[name]();
    });
  })();

  // tabs: each tab list switches the panels beside it
  document.querySelectorAll('.tabs').forEach(function (list) {
    var panels = list.parentElement.querySelectorAll('.panel');
    list.addEventListener('click', function (e) {
      var b = e.target.closest('button'); if (!b) return;
      list.querySelectorAll('button').forEach(function (x) { x.setAttribute('aria-selected', x === b); });
      panels.forEach(function (p) { p.hidden = p.dataset.panel !== b.dataset.tab; });
    });
  });
  var plat0 = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || navigator.userAgent || '';
  var mine0 = /Win/i.test(plat0) ? 'win' : /Mac|iPhone|iPad/i.test(plat0) ? 'mac' : 'linux';
  var mineTab = document.querySelector('.ostabs [data-tab="' + mine0 + '"]'); if (mineTab) mineTab.click();

  // copy: the block's commands, without comments, prompts or the button
  document.querySelectorAll('.copy').forEach(function (btn) {
    btn.addEventListener('click', function () {
      var pre = btn.parentElement.cloneNode(true);
      pre.querySelectorAll('.copy, .cm, .p').forEach(function (n) { n.remove(); });
      var text = pre.textContent.split('\n').map(function (l) { return l.replace(/\s+$/, ''); })
        .join('\n').replace(/\n{3,}/g, '\n\n').trim();
      navigator.clipboard.writeText(text).then(function () {
        btn.textContent = 'Copied'; setTimeout(function () { btn.textContent = 'Copy'; }, 1400);
      }).catch(function () {});
    });
  });

  // theme: follows the system until the visitor picks one
  var root = document.documentElement, tb = $('theme');
  var mq = window.matchMedia('(prefers-color-scheme: light)');
  function theme() { return root.dataset.theme || (mq.matches ? 'light' : 'dark'); }
  function label() { var to = theme() === 'light' ? 'dark' : 'light'; [tb, $('theme2')].forEach(function (b) { if (b) { b.dataset.to = to; b.setAttribute('aria-label', 'Switch to ' + to + ' theme'); } }); }
  label();
  if ($('theme2')) $('theme2').addEventListener('click', function (e) { tb.dispatchEvent(new MouseEvent('click', { clientX: e.clientX, clientY: e.clientY, bubbles: true })); });
  tb.addEventListener('click', function (e) {
    function flip() {
      root.dataset.theme = theme() === 'light' ? 'dark' : 'light';
      try { localStorage.setItem('ouija-theme', root.dataset.theme); } catch (err) {}
      label();
    }
    if (still || !document.startViewTransition) { flip(); return; }
    var x = e.clientX, y = e.clientY, r = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
    var t = document.startViewTransition(flip);
    t.ready.then(function () {
      document.documentElement.animate({ clipPath: ['circle(0px at ' + x + 'px ' + y + 'px)', 'circle(' + r + 'px at ' + x + 'px ' + y + 'px)'] },
        { duration: 650, easing: 'cubic-bezier(.2,.7,.2,1)', pseudoElement: '::view-transition-new(root)' });
    }).catch(function () {});
  });



  // ── boot: once per visit, skippable ──
  var bootDone = new Promise(function (resolve) {
    var b = $('boot'), seen = false;
    try { seen = sessionStorage.getItem('ouija-booted'); sessionStorage.setItem('ouija-booted', '1'); } catch (e) {}
    if (still || seen || location.hash || window.innerWidth <= 860) { b.remove(); resolve(); return; }
    document.documentElement.style.overflow = 'hidden';
    var lines = [].slice.call(b.querySelectorAll('.ln')), tm = [], over = false;
    function end() {
      if (over) return; over = true; tm.forEach(clearTimeout);
      lines.forEach(function (l) { l.classList.add('on'); });
      b.classList.add('out'); document.documentElement.style.overflow = '';
      setTimeout(function () { b.remove(); }, 800); setTimeout(resolve, 200);
    }
    lines.forEach(function (l, i) { tm.push(setTimeout(function () { l.classList.add('on'); }, 100 + i * 120)); });
    tm.push(setTimeout(end, 100 + lines.length * 120 + 300));
    b.addEventListener('click', end); addEventListener('keydown', end, { once: true });
  });

  // for whoever opens the console
  try {
    console.log('%c ouija ', 'background:#8b5cf6;color:#fff;font:700 18px monospace;padding:4px 10px;border-radius:6px');
    console.log('%cYou looked under the hood. Good.\n%ccurl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh\n%cPRs welcome: https://github.com/discorgento/ouija', 'color:#a98bf5;font:13px monospace', 'color:#8fd694;font:13px monospace', 'color:#8a82a8;font:13px monospace');
  } catch (e) {}

  // ── motion ──
  (function () {
    var bar = $('progress');
    var h = 0;
    function measure() { h = document.documentElement.scrollHeight - innerHeight; prog(); }
    function prog() { bar.style.transform = 'scaleX(' + (h > 0 ? Math.min(1, scrollY / h) : 0) + ')'; }
    addEventListener('scroll', prog, { passive: true }); addEventListener('resize', measure); addEventListener('load', measure);
    if ('ResizeObserver' in window) new ResizeObserver(measure).observe(document.body);
    measure();

    // spotlight follows the cursor inside each card
    document.querySelectorAll('.tile, .key').forEach(function (c) {
      c.addEventListener('pointermove', function (e) { var r = c.getBoundingClientRect(); c.style.setProperty('--mx', (e.clientX - r.left) + 'px'); c.style.setProperty('--my', (e.clientY - r.top) + 'px'); });
    });

    // press a key on the page, its card lights up in the Keys section
    var keyCards = [].slice.call(document.querySelectorAll('.key'));
    addEventListener('keydown', function (e) {
      if (/INPUT|TEXTAREA/.test(e.target.tagName) || (e.target.closest && e.target.closest('#demo'))) return;
      var k = e.key.length === 1 ? e.key : e.key.replace('Arrow', '').replace(/^(Up|Down|Left|Right)$/, function (m) { return { Up: '↑', Down: '↓', Left: '←', Right: '→' }[m]; });
      keyCards.forEach(function (c) {
        var hit = [].some.call(c.querySelectorAll('kbd'), function (kb) { return kb.textContent === k; });
        if (hit) { c.classList.add('hit'); setTimeout(function () { c.classList.remove('hit'); }, 500); }
      });
    });

    if (still) return;
    document.documentElement.classList.add('js');

    // the top of the page arrives in sequence
    var introEls = [['.starrow', 0], ['.ghost', 0], ['.wm', .1], ['.tag', .2], ['.hero-text .pun', .3], ['.hero-text .lede', .38], ['.hero .install-box', .48], ['.hero .meta', .58]];
    introEls.forEach(function (x) { var el = document.querySelector(x[0]); if (el) { el.style.opacity = 0; } });
    bootDone.then(function () {
      introEls.forEach(function (x) { var el = document.querySelector(x[0]); if (el) { el.style.opacity = ''; el.classList.add('intro'); el.style.setProperty('--d', x[1] + 's'); } });
      var wm = document.querySelector('.wm'); if (wm) {
        wm.classList.add('draw'); setTimeout(function () { wm.classList.add('drawn'); }, 1900);
        // the wobble always plays to its end, so leaving never cuts it short
        var ht; wm.addEventListener('pointerenter', function () {
          if (!wm.classList.contains('drawn')) return;
          wm.classList.remove('hov'); void wm.offsetWidth; wm.classList.add('hov');
          clearTimeout(ht); ht = setTimeout(function () { wm.classList.remove('hov'); }, 1500);
        });
      }
    });

    // everything else rises as it comes into view, staggered inside a group
    var groups = ['.tiles', '.keys', '.limits'];
    var targets = [].slice.call(document.querySelectorAll('section h2, section .sub, .tile, .key, .limit, .card, .row, .works, .shot'));
    targets.forEach(function (el) {
      if (el.closest('.hero') || el.closest('.term')) return;
      el.classList.add('rv');
      var par = el.parentElement, i = par ? [].indexOf.call(par.children, el) : 0;
      if (groups.some(function (g) { return par && par.matches(g); })) el.style.setProperty('--d', Math.min(i, 8) * .06 + 's');
    });
    var io = new IntersectionObserver(function (es) {
      es.forEach(function (en) { if (en.isIntersecting) { en.target.classList.add('in'); io.unobserve(en.target); } });
    }, { threshold: .12, rootMargin: '0px 0px -6% 0px' });
    document.querySelectorAll('.rv').forEach(function (el) { io.observe(el); });

    // the hero's loops rest while it is off screen
    if ('IntersectionObserver' in window) new IntersectionObserver(function (es) { $('hero').classList.toggle('off', !es[0].isIntersecting); }).observe($('hero'));
    // and so do the star button's, which sits far down the page
    var sc = document.querySelector('.starcta');
    if (sc && 'IntersectionObserver' in window) new IntersectionObserver(function (es) { sc.classList.toggle('off', !es[0].isIntersecting); }).observe(sc);

    // the logo leans toward the cursor, a little
    var g = document.querySelector('.ghost'), hero = $('hero');
    if (g && matchMedia('(pointer: fine)').matches) {
      hero.addEventListener('pointermove', function (e) {
        if (g.querySelector('.pw.dusting')) return;
        var r = g.getBoundingClientRect(), x = (e.clientX - (r.left + r.width / 2)) / innerWidth, y = (e.clientY - (r.top + r.height / 2)) / innerHeight;
        g.style.transform = 'translate(' + x * 26 + 'px,' + y * 20 + 'px)';
      });
      hero.addEventListener('pointerleave', function () { g.style.transform = ''; });
    }
  })();


  // the screenshots tilt toward the cursor; the copy and tries buttons lean in
  (function () {
    if (still || !matchMedia('(hover: hover)').matches) return;
    document.querySelectorAll('.shot').forEach(function (el) {
      el.addEventListener('pointermove', function (e) {
        var r = el.getBoundingClientRect(), x = (e.clientX - r.left) / r.width - .5, y = (e.clientY - r.top) / r.height - .5;
        el.style.transform = 'perspective(900px) rotateY(' + x * 7 + 'deg) rotateX(' + -y * 7 + 'deg) scale(1.015)';
      });
      el.addEventListener('pointerleave', function () { el.style.transform = ''; });
    });
    document.querySelectorAll('.copy, .tries button, .tbtn').forEach(function (b) {
      b.addEventListener('pointermove', function (e) {
        var r = b.getBoundingClientRect();
        b.style.translate = ((e.clientX - r.left - r.width / 2) * .18) + 'px ' + ((e.clientY - r.top - r.height / 2) * .25) + 'px';
      });
      b.addEventListener('pointerleave', function () { b.style.translate = ''; });
    });
  })();


  // one install command per system; it opens on the visitor's own
  (function () {
    var box = $('ibox'); if (!box) return;
    var CMD = { linux: ['$ ', 'curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh'],
      mac: ['$ ', 'curl -fsSL https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.sh | sh'],
      win: ['PS> ', 'irm https://raw.githubusercontent.com/discorgento/ouija/main/scripts/install.ps1 | iex'] };
    var tabs = box.querySelectorAll('.os');
    function pick(os, animate) {
      tabs.forEach(function (t) { t.setAttribute('aria-selected', t.dataset.os === os); });
      $('oscp').textContent = CMD[os][0]; var c = $('oscmd'); c.textContent = CMD[os][1];
      if (animate && !still) { c.classList.remove('sw'); void c.offsetWidth; c.classList.add('sw'); }
    }
    var plat = (navigator.userAgentData && navigator.userAgentData.platform) || navigator.platform || navigator.userAgent || '';
    var mine = /Win/i.test(plat) ? 'win' : /Mac|iPhone|iPad/i.test(plat) ? 'mac' : 'linux';
    box.querySelector('[data-os="' + mine + '"]').classList.add('mine');
    pick(mine, false);
    box.querySelector('.os-tabs').addEventListener('click', function (e) { var b = e.target.closest('.os'); if (!b) return; pick(b.dataset.os, true); var t = document.querySelector('.ostabs [data-tab="' + b.dataset.os + '"]'); if (t) t.click(); });
  })();

  // stars and version: the last answer is kept for 6 hours, so a visit costs no call to the API and a refusal costs nothing
  (function () {
    var KEY = 'ouija-gh', TTL = 6 * 3600 * 1000, saved = null;
    try { saved = JSON.parse(localStorage.getItem(KEY) || 'null'); } catch (e) {}
    function show(d) {
      if (typeof d.stars === 'number') {
        var st = $('stars'); st.textContent = '\u2605 ' + d.stars + (d.stars === 1 ? ' star' : ' stars'); st.hidden = false;
        var sn = $('starn'); if (sn && d.stars >= 10) { sn.textContent = d.stars; sn.hidden = false; }
      }
      if (d.tag) { $('ver').textContent = d.tag; $('ver2').textContent = d.tag; }
    }
    function get(u) { return fetch(u).then(function (r) { return r.ok ? r.json() : null; }).catch(function () { return null; }); }
    if (saved) show(saved);
    if (saved && Date.now() - saved.t < TTL) return;
    Promise.all([get('https://api.github.com/repos/discorgento/ouija'), get('https://api.github.com/repos/discorgento/ouija/releases/latest')]).then(function (r) {
      var d = { t: Date.now(), stars: r[0] && typeof r[0].stargazers_count === 'number' ? r[0].stargazers_count : saved && saved.stars, tag: r[1] && r[1].tag_name || saved && saved.tag };
      if (d.stars === undefined && !d.tag) return;
      show(d);
      if (r[0] || r[1]) { try { localStorage.setItem(KEY, JSON.stringify(d)); } catch (e) {} }
    });
  })();
  // ── the terminal keeps its desktop layout on a small screen: the real workspace has no phone version, so the replica is scaled down to fit, like a screenshot ──
  (function () {
    var d = $('demo'), W = 880; if (!d) return;
    function fit() {
      var s = d.parentElement, cs = getComputedStyle(s), avail = s.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight);
      d.style.cssText = d.style.cssText.replace(/(width|max-width|transform|transform-origin|margin-bottom|flex)[^;]*;?/g, '');
      if (avail >= W) return;
      var k = avail / W, h = d.offsetHeight;
      d.style.width = W + 'px'; d.style.maxWidth = 'none'; d.style.transformOrigin = '0 0'; d.style.transform = 'scale(' + k + ')'; d.style.marginBottom = (-(1 - k) * h) + 'px';
    }
    fit(); addEventListener('resize', fit); if (document.fonts && document.fonts.ready) document.fonts.ready.then(fit);
  })();
})();
