/* Flash cards in a page (render/flashcard.go, RULES §41): a card turns on a
   click or Space; a cloze card opens its next gap. A study set
   (.si-fcs, a type: flashcard page) shows one card at a time, rated Again,
   Hard, Good, Easy (keys 1-4) on an SM-2-like schedule kept in localStorage;
   G switches to the grid of the whole set; a pomodoro timer dims the cards
   during a break. */
(function () {
  'use strict';
  var DAY = 864e5;
  function each(l, f) { Array.prototype.forEach.call(l, f); }
  function load(k) { try { return JSON.parse(localStorage.getItem(k) || 'null'); } catch (e) { return null; } }
  function save(k, v) { try { localStorage.setItem(k, JSON.stringify(v)); } catch (e) {} }
  function done(card) { return card.classList.contains('si-fc-cloze') ? !card.querySelector('.si-fc-gap:not(.is-open)') : card.classList.contains('is-turned'); }
  function turn(card) {
    if (card.classList.contains('si-fc-cloze')) {
      var g = card.querySelector('.si-fc-gap:not(.is-open)');
      if (g) g.classList.add('is-open');
      else each(card.querySelectorAll('.si-fc-gap'), function (x) { x.classList.remove('is-open'); });
    } else card.classList.toggle('is-turned');
    card.dispatchEvent(new CustomEvent('si-fc-turn', { bubbles: true }));
  }
  function reset(card) { card.classList.remove('is-turned'); each(card.querySelectorAll('.si-fc-gap'), function (x) { x.classList.remove('is-open'); }); }

  /* every card outside a slide turns on a click or Space / Enter */
  each(document.querySelectorAll('.si-fc:not(.si-fcp-cell)'), function (c) {
    if (c.closest('.si-slide')) return;
    c.addEventListener('click', function (e) { if (!e.target.closest('a,button,.si-copy')) turn(c); });
    c.addEventListener('keydown', function (e) { if (e.key === ' ' || e.key === 'Enter') { e.preventDefault(); turn(c); } });
  });

  each(document.querySelectorAll('.si-fcs'), function (set) {
    var cards = Array.prototype.slice.call(set.querySelectorAll('.si-fcs-cards>.si-fc'));
    if (!cards.length) return;
    var key = 'si-fc:' + set.getAttribute('data-key');
    var st = load(key) || {};
    var list = set.querySelector('.si-fcs-cards'), rate = set.querySelector('.si-fcs-rate'), fin = set.querySelector('.si-fcs-done');
    var bar = set.querySelector('.si-fcs-bar>i'), queue = [], now = null, today = 0, total = 0;
    each(set.querySelectorAll('[hidden]'), function (e) { if (!e.classList.contains('si-fcs-done') && !e.classList.contains('si-fcs-pomo')) e.hidden = false; });
    function id(c) { return c.getAttribute('data-id'); }
    function due(c) { var s = st[id(c)]; return !s || s.d <= Date.now(); }
    function shuffle(a) { for (var i = a.length - 1; i > 0; i--) { var j = Math.floor(Math.random() * (i + 1)), t = a[i]; a[i] = a[j]; a[j] = t; } return a; }
    /* read aloud: the side in view, through si play's voices (/_si/t2s) when
       served, else the browser's own voice; a gap not open yet is "blank" */
    var voiceOn = false, audio = null;
    function sideText(c) {
      var el = c.querySelector(c.classList.contains('si-fc-cloze') ? '.si-fc-q' : c.classList.contains('is-turned') ? '.si-fc-a' : '.si-fc-q');
      if (!el) return '';
      var cl = el.cloneNode(true);
      each(cl.querySelectorAll('.si-fc-gap:not(.is-open)'), function (g) { g.textContent = 'blank'; });
      return (cl.textContent || '').replace(/\s+/g, ' ').trim();
    }
    function hush() { if (audio) { audio.pause(); audio = null; } try { speechSynthesis.cancel(); } catch (e) {} }
    function say(t) {
      hush();
      if (!voiceOn || !t) return;
      var browser = function () { try { var u = new SpeechSynthesisUtterance(t); u.lang = document.documentElement.lang || 'en'; speechSynthesis.speak(u); } catch (e) {} };
      if (!set.hasAttribute('data-voice-server')) { browser(); return; }
      audio = new Audio('/_si/t2s?page=' + encodeURIComponent(location.pathname) + '&t=' + encodeURIComponent(t));
      audio.onerror = browser;
      audio.play().catch(function () {});
    }
    function counts() {
      var d = 0, n = 0;
      cards.forEach(function (c) { var s = st[id(c)]; if (!s) n++; else if (s.d <= Date.now()) d++; });
      set.querySelector('[data-c="due"]').textContent = d;
      set.querySelector('[data-c="new"]').textContent = n;
      set.querySelector('[data-c="done"]').textContent = today;
      bar.style.inlineSize = total ? Math.round(100 * today / (today + queue.length + (now ? 1 : 0)) ) + '%' : '0%';
    }
    function show() {
      cards.forEach(function (c) { c.classList.remove('is-now'); });
      now = queue.shift() || null;
      fin.hidden = !!now;
      rate.hidden = !now;
      if (now) { reset(now); now.classList.add('is-now'); rate.setAttribute('aria-disabled', 'true'); say(sideText(now)); }
      else {
        var next = Infinity;
        cards.forEach(function (c) { var s = st[id(c)]; if (s && s.d < next) next = s.d; });
        var days = next === Infinity ? 0 : Math.max(1, Math.round((next - Date.now()) / DAY));
        if (today) set.dispatchEvent(new CustomEvent('si-fc-studied', { bubbles: true })); /* a course lesson is done */
        set.querySelector('.si-fcs-next').textContent = next === Infinity ? '' : 'The next card is due in ' + days + (days === 1 ? ' day.' : ' days.');
      }
      counts();
    }
    function start(all) {
      queue = cards.filter(function (c) { return all || due(c); });
      if (set.hasAttribute('data-shuffle')) shuffle(queue);
      total = queue.length; today = 0;
      show();
    }
    function grade(r) {
      if (!now || !done(now)) return;
      var s = st[id(now)] || { n: 0, i: 0, e: 2.5 };
      if (r === 0) { s.n = 0; s.i = 0; s.e = Math.max(1.3, s.e - .2); queue.splice(Math.min(3, queue.length), 0, now); }
      else {
        if (r === 1) { s.i = Math.max(1, Math.round(s.i * 1.2)); s.e = Math.max(1.3, s.e - .15); }
        else if (r === 2) s.i = s.n === 0 ? 1 : s.n === 1 ? 3 : Math.round(s.i * s.e);
        else { s.i = s.n === 0 ? 3 : Math.round(s.i * s.e * 1.3); s.e += .15; }
        s.n++;
        today++;
      }
      s.d = Date.now() + s.i * DAY;
      st[id(now)] = s;
      save(key, st);
      show();
    }
    function toggleVoice() {
      voiceOn = !voiceOn;
      set.querySelector('[data-fc="voice"]').setAttribute('aria-pressed', String(voiceOn));
      if (voiceOn && now && set.getAttribute('data-mode') === 'study') say(sideText(now)); else hush();
    }
    function mode(m) {
      set.setAttribute('data-mode', m);
      each(set.querySelectorAll('[data-fc="study"],[data-fc="grid"]'), function (b) { b.setAttribute('aria-pressed', String(b.getAttribute('data-fc') === m)); });
      set.querySelector('[data-fc="all"]').hidden = m !== 'grid';
      set.querySelector('.si-fcs-keys').hidden = m !== 'study';
      if (m === 'grid') { rate.hidden = true; fin.hidden = true; cards.forEach(reset); }
      else start(false);
    }
    set.addEventListener('si-fc-turn', function (e) {
      if (e.target === now && set.getAttribute('data-mode') === 'study') { rate.setAttribute('aria-disabled', String(!done(now))); say(sideText(now)); }
    });
    set.addEventListener('click', function (e) {
      var b = e.target.closest('button'); if (!b) return;
      var a = b.getAttribute('data-fc');
      if (b.hasAttribute('data-r')) grade(+b.getAttribute('data-r'));
      else if (a === 'study' || a === 'grid') mode(a);
      else if (a === 'shuffle') { shuffle(cards).forEach(function (c) { list.appendChild(c); }); if (set.getAttribute('data-mode') === 'study') { set.setAttribute('data-shuffle', ''); start(false); } }
      else if (a === 'all') { var on = !cards.every(done); cards.forEach(function (c) { reset(c); if (on) { c.classList.add('is-turned'); each(c.querySelectorAll('.si-fc-gap'), function (g) { g.classList.add('is-open'); }); } }); }
      else if (a === 'again') start(true);
      else if (a === 'voice') toggleVoice();
    });
    document.addEventListener('keydown', function (e) {
      if (e.metaKey || e.ctrlKey || e.altKey || /input|textarea|select/i.test((e.target.tagName || '')) || e.target.isContentEditable) return;
      if (e.key === 'r' || e.key === 'R') { toggleVoice(); return; }
      if (e.key === 'g' || e.key === 'G') { mode(set.getAttribute('data-mode') === 'grid' ? 'study' : 'grid'); return; }
      if (set.getAttribute('data-mode') !== 'study' || !now) return;
      if ((e.key === ' ' || e.key === 'Enter') && !e.target.closest('.si-fc,button')) { e.preventDefault(); turn(now); }
      else if (/^[1-4]$/.test(e.key)) grade(+e.key - 1);
    });

    /* pomodoro: focus/break minutes; a long break (15) after four rounds */
    var pomo = set.querySelector('.si-fcs-pomo');
    if (pomo) {
      var pm = (set.getAttribute('data-pomodoro') || '25/5').split('/'), focus = +pm[0] * 60, rest = +pm[1] * 60;
      var phase = 'focus', left = focus, len = focus, round = 0, timer = 0;
      var btn = pomo.querySelector('[data-fc="pomo"]'), prg = pomo.querySelector('.si-fcs-prg');
      pomo.hidden = false;
      var draw = function () {
        pomo.querySelector('.si-fcs-time').textContent = Math.floor(left / 60) + ':' + ('0' + left % 60).slice(-2);
        pomo.querySelector('.si-fcs-pmode').textContent = phase === 'focus' ? 'Focus' : round % 4 === 0 ? 'Long break' : 'Break';
        prg.setAttribute('stroke-dashoffset', String(100 - 100 * left / len));
        pomo.setAttribute('data-state', phase);
        each(pomo.querySelectorAll('.si-fcs-ticks>i'), function (t, i) { t.classList.toggle('is-on', i < round % 4 || (round > 0 && round % 4 === 0 && phase === 'break')); });
        set.classList.toggle('is-resting', phase === 'break' && !!timer);
      };
      var next = function () {
        if (phase === 'focus') { round++; phase = 'break'; len = left = round % 4 === 0 ? 15 * 60 : rest; }
        else { phase = 'focus'; len = left = focus; }
        draw();
      };
      btn.addEventListener('click', function () {
        if (timer) { clearInterval(timer); timer = 0; btn.textContent = 'Start'; }
        else { timer = setInterval(function () { if (--left <= 0) next(); draw(); }, 1000); btn.textContent = 'Pause'; }
        draw();
      });
      pomo.querySelector('[data-fc="skip"]').addEventListener('click', next);
      draw();
    }
    mode('study');
  });
})();
