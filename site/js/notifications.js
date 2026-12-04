(function () {
  var box = document.getElementById('notif'); if (!box) return;
  var $ = function (id) { return document.getElementById(id); };
  var bell = $('bell'), bal = $('balloon'), inbox = $('inbox'), ilist = $('ilist');
  var STAY = 8000, ENV = '<svg class="env-ic" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="5" width="18" height="14" rx="2.5"/><path d="m3.5 7.5 8.5 6 8.5-6"/></svg>';
  var KINDS = {
    done:    { g: '✓', c: '#8fd694', what: 'is done',   key: 'claude',   name: 'claude',   project: 'ouija', task: 'add free shipping over $50' },
    failed:  { g: '✗', c: '#ff5f6d', what: 'failed',    key: 'codex',    name: 'codex',    project: 'api',   task: 'fix the login test' },
    waiting: { g: '!', c: '#ffcc33', what: 'needs you', key: 'opencode', name: 'opencode', project: 'web',   task: 'approve the edit?' }
  };
  var list = [], shown = null, left = 0, last = 0, timer = null, muted = false, snd = {};
  function esc(t) { return t.replace(/&/g, '&amp;').replace(/</g, '&lt;'); }
  function sound(k) {
    if (muted) return;
    try { if (!snd[k]) { snd[k] = new Audio('assets/sounds/' + k + '.mp3'); snd[k].volume = 0.7; }
      snd[k].currentTime = 0; var p = snd[k].play(); if (p && p.catch) p.catch(function () {}); } catch (e) {}
  }
  function ago(n) { var s = (Date.now() - n.at) / 1000; return s < 60 ? 'now' : Math.floor(s / 60) + 'm'; }
  function drawBell() {
    bell.innerHTML = ENV + (list.length ? '<b>' + list.length + '</b>' : '');
    bell.classList.toggle('has', list.length > 0);
  }
  function drawBalloon() {
    if (!shown || inbox.hidden === false) { bal.hidden = true; return; }
    var k = KINDS[shown.k];
    bal.style.setProperty('--c', k.c);
    $('bg').textContent = k.g; $('bh').textContent = k.name + ' ' + k.what;
    $('bd').textContent = shown.project + ' — ' + shown.task;
    var more = list.length - 1; $('bmore').textContent = more > 0 ? '+' + more + ' more' : '';
    bal.hidden = false;
  }
  function lifeBar() { $('blife').style.transform = 'scaleX(' + Math.max(left / STAY, 0) + ')'; }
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
    list.slice().reverse().forEach(function (n, i) {
      var k = KINDS[n.k];
      rows += '<div class="ent" data-i="' + n.id + '" style="--c:' + k.c + '"><div class="e1"><i class="bar"></i><span class="g">' + k.g + '</span><span class="hd">' + esc(k.name + ' ' + k.what) + '</span><span class="age">' + ago(n) + '</span><button type="button" class="x" data-x="' + n.id + '" aria-label="Clear">×</button></div><div class="e2"><i class="bar"></i><span class="ed">&nbsp;&nbsp;&nbsp;' + esc(n.project + ' — ' + n.task) + '</span></div></div>';
    });
    ilist.innerHTML = rows || '<div class="ient">You are all caught up.<br>Agents that need you show up here.</div>';
    $('ibadge').textContent = list.length ? ' ' + list.length + ' ' : '';
    $('iwipe').hidden = !list.length;
    $('ifoot').textContent = list.length ? 'click an entry to go to its agent' : '';
  }
  function open(on) {
    inbox.hidden = !on; bell.setAttribute('aria-expanded', on ? 'true' : 'false');
    if (on) { shown = null; clearInterval(timer); drawInbox(); }
    drawBalloon();
  }
  function tell(kind) {
    var k = KINDS[kind], id = Date.now() + Math.random();
    list = list.filter(function (n) { return KINDS[n.k].key !== k.key; });
    var n = { id: id, k: kind, project: k.project, task: k.task, at: Date.now() };
    list.push(n); sound(kind);
    drawBell(); bell.classList.add('ring'); setTimeout(function () { bell.classList.remove('ring'); }, 420);
    if (!inbox.hidden) { drawInbox(); return; }
    shown = n; left = STAY; lifeBar(); bal.style.animation = 'none'; void bal.offsetWidth; bal.style.animation = '';
    drawBalloon(); tickLoop();
  }
  function remove(id) {
    list = list.filter(function (n) { return n.id !== id; });
    if (shown && shown.id === id) { shown = null; clearInterval(timer); }
    drawBell(); drawInbox(); drawBalloon();
  }
  $('ntries').addEventListener('click', function (e) {
    var b = e.target.closest('button'); if (!b) return;
    if (b.id === 'nsound') { muted = !muted; b.textContent = muted ? '♪ sound off' : '♪ sound on'; b.setAttribute('aria-pressed', muted ? 'false' : 'true'); b.style.color = muted ? '#ff7a9a' : ''; return; }
    tell(b.dataset.n);
  });
  bell.addEventListener('click', function () { open(inbox.hidden); });
  $('iclose').addEventListener('click', function () { open(false); });
  $('iwipe').addEventListener('click', function () { list = []; drawBell(); drawInbox(); });
  ilist.addEventListener('click', function (e) {
    var x = e.target.closest('[data-x]'), en = e.target.closest('.ent');
    if (x) return remove(parseFloat(x.dataset.x));
    if (en) remove(parseFloat(en.dataset.i));
  });
  $('bx').addEventListener('click', function (e) { e.stopPropagation(); shown = null; clearInterval(timer); drawBalloon(); });
  $('bmore').addEventListener('click', function (e) { e.stopPropagation(); open(true); });
  bal.addEventListener('click', function () { if (shown) remove(shown.id); });
  document.addEventListener('keydown', function (e) { if (e.key === 'Escape' && !inbox.hidden) { open(false); bell.focus(); } });
  document.addEventListener('click', function (e) { if (!inbox.hidden && !e.target.closest('#inbox') && !e.target.closest('#bell') && !e.target.closest('#ntries')) open(false); });
  drawBell();
})();
