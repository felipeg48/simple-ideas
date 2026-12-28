  /* ---------- presenter view (p): a second window synced over BroadcastChannel,
     and with si play --remote also over the relay (other devices) ---------- */
  var chans = [];
  try { if ('BroadcastChannel' in window && role !== 'tp' && role !== 'tp-local' && role !== 'thumb') chans.push(new BroadcastChannel('si:' + data.name)); } catch (e) {}
  /* A popup belongs to this deck tab, even when another tab has the same deck. */
  var presenterChannel = 'si:' + data.name + ':presenter:' + Math.random().toString(36).slice(2);
  var presenterChan = null;
  /* window.SI_RELAY is injected by si play --remote only (never in a built deck) */
  if (remoteOn && role !== 'tp' && window.SI_RELAY) chans.push(window.SI_RELAY());
  /* a page on the same origin hears a message twice (BroadcastChannel and relay): mid dedupes */
  var seen = [];
  function post(m) { m.name = data.name; m.mid = Math.random().toString(36).slice(2); chans.forEach(function (c) { try { c.postMessage(m); } catch (e) {} }); }
  function snapshot(s, k) {
    var c = s.cloneNode(true);
    /* script-laid-out parts (code window lines, callouts) sit at px measured at
       the deck's size; the previews are smaller, so they become em of each
       element's own font size and scale with it */
    var styled = s.querySelectorAll('[style*="px"]'), copies = c.querySelectorAll('[style*="px"]');
    each(copies, function (e, i) {
      var fs = styled[i] && parseFloat(getComputedStyle(styled[i]).fontSize);
      if (fs) e.setAttribute('style', e.getAttribute('style').replace(/(-?\d*\.?\d+)px/g, function (m, v) { return (v / fs).toFixed(4) + 'em'; }));
    });
    /* a build animation running on the slide: the copy shows it as it ends */
    var live = s.querySelectorAll('[data-si-live]');
    each(c.querySelectorAll('[data-si-live]'), function (e, i) { if (live[i]) e.innerHTML = live[i]._siOrig; e.removeAttribute('data-si-live'); });
    each(c.querySelectorAll('.si-fx'), function (e) { e.remove(); });
    c.classList.remove('si-past', 'si-future', 'si-tx-on', 'si-tx-a', 'si-tx-b');
    c.style.removeProperty('visibility');
    c.classList.remove('si-tilt'); c.style.removeProperty('perspective');
    each(c.querySelectorAll('.si-tilt-hero'), function (e) { e.classList.remove('si-tilt-hero'); });
    c.classList.add('si-current');
    c.removeAttribute('id');
    c.removeAttribute('aria-hidden');
    /* 3D models: a canvas copies blank, so the copy gets a picture of the model */
    var figs = s.querySelectorAll('.si-m3d');
    each(c.querySelectorAll('.si-m3d'), function (f, i) {
      var m = figs[i] && figs[i].siModel3D, url = '';
      try { url = m ? m.shot(m.gl ? null : 0) : ''; } catch (e) {}
      each(f.querySelectorAll('canvas,.si-m3d-hud,img.si-m3d-print'), function (x) { x.remove(); });
      var st = f.querySelector('.si-m3d-stage');
      if (!url || !st) return;
      var img = document.createElement('img'); img.className = 'si-m3d-print'; img.alt = ''; img.src = url;
      img.style.cssText = 'position:absolute;inset:0;width:100%;height:100%;object-fit:contain';
      st.appendChild(img); f.classList.add('is-live');
    });
    var nt = c.querySelector('.si-notes'); if (nt) nt.parentNode.removeChild(nt);
    var pt = c.querySelector('.si-points'); if (pt) pt.parentNode.removeChild(pt);
    var inner = c.querySelector('.si-inner'); if (inner) { inner.style.removeProperty('--_fit'); inner.style.removeProperty('--_figfit'); }
    if (k !== undefined) apply(c, k);
    return c.outerHTML;
  }
  function announce() {
    /* si play / si serve: tell the server where we are, for a terminal teleprompter
       (si play deck.md --terminal --notes); a built deck has no cfg.live */
    if (cfg.live && !role && cur >= 0) {
      try {
        fetch('/_si/position', { method: 'POST', keepalive: true, headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ page: location.pathname, i: cur, k: step, steps: maxStep(slides[cur]), n: n }) });
      } catch (e) {}
    }
    recMark(); /* Record your talk (05-record.js): a mark per view */
    if (!chans.length || cur < 0 || role) return; /* only the deck itself speaks for the deck */
    var s = slides[cur], max = maxStep(s), nx = null, label = 'End of deck';
    if (step < max) { nx = snapshot(s, step + 1); label = 'Next step ' + (step + 1) + '/' + max; }
    else if (cur + 1 < n) { nx = snapshot(slides[cur + 1], 0); label = 'Next: ' + (slides[cur + 1].getAttribute('data-title') || 'slide ' + (cur + 2)); }
    var notes = s.querySelector('.si-notes');
    var points = s.querySelector('.si-points');
    post({
        type: 'state', i: cur, k: step, kmax: max, n: n, title: s.getAttribute('data-title') || '',
        minutes: s.getAttribute('data-minutes') || '', total: data.minutes, plan: data.plan, notes: notes ? notes.innerHTML : '',
        points: points ? points.innerHTML : '',
        cur: snapshot(s), next: nx, label: label, dark: effectiveDark(), auto: !!(ap && ap.state === 'playing')
    });
  }
  function onMsg(e) {
    var m = e.data || {};
    if (m.name && m.name !== data.name) return;
    if (m.mid) { if (seen.indexOf(m.mid) >= 0) return; seen.push(m.mid); if (seen.length > 64) seen.shift(); }
    if (m.type === 'ink' || m.type === 'erase' || m.type === 'clear') { inkIn(m); return; }
    if (m.type === 'poll') { pollShow(m); return; }
    if (m.type === 'cloud') { cloudShow(m); return; }
    if (m.type === 'questions') { qaIn(m); return; }
    if (m.type === 'state' && role === 'clicker') { clickerState(m); return; }
    if (m.type === 'state' && (role === 'draw' || role === 'audience')) { if (m.i !== cur || m.k !== step) go(m.i, m.k); return; }
    if (m.type !== 'cmd' || role) return;
    if (m.cmd === 'next') forward();
    else if (m.cmd === 'prev') backward();
    else if (m.cmd === 'first') go(0, 0);
    else if (m.cmd === 'last') go(n - 1, 'end');
    else if (m.cmd === 'hello') { announce(); replayRoom(); if (recBtn) recSay(); }
    else if (m.cmd === 'rec') { if (recBtn) recToggle(); }
    else if (m.cmd === 'rec-pause') recPause();
    else if (m.cmd === 'go' && typeof m.i === 'number') go(m.i, 0);
  }
  chans.forEach(function (c) { c.onmessage = onMsg; });
  /* the tokens the teleprompter reads, as the deck shows them: a CSS-file theme
     may scope its tokens to the deck or set fonts on its own selectors, and the
     teleprompter page has neither, so it would fall back to the browser's serif.
     In the first cascade layer, so a token the deck's CSS defines still wins. */
  function presenterTokens() {
    var el = document.querySelector('.si-slide.si-current') || document.querySelector('.si-slide') || document.body;
    var cs = getComputedStyle(el), out = [];
    var tok = function (n) { return cs.getPropertyValue(n).trim(); };
    var p = el.querySelector('.si-content p, .si-content li, p, li') || el;
    var body = tok('--si-font-body') || getComputedStyle(p).fontFamily || 'system-ui, sans-serif';
    out.push('--si-font-body:' + body, '--si-font-heading:' + (tok('--si-font-heading') || body),
      '--si-font-mono:' + (tok('--si-font-mono') || 'ui-monospace, "SF Mono", Menlo, Consolas, monospace'));
    var dark = effectiveDark(), fall = { '--si-bg': dark ? '#111318' : '#ffffff', '--si-fg': dark ? '#eceef3' : '#16171b', '--si-muted': dark ? '#99a0ad' : '#5d626c',
      '--si-accent': dark ? '#7d9bff' : '#3657d6', '--si-on-accent': dark ? '#0f1116' : '#ffffff', '--si-surface': dark ? '#1a1d25' : '#f6f6f4',
      '--si-line': dark ? '#2c313c' : '#d9d6ce', '--si-crit': '#c8462e', '--si-warn': '#b7791f' };
    Object.keys(fall).forEach(function (n) { out.push(n + ':' + (tok(n) || fall[n])); });
    if (cfg.tpFont) out.push('--pv-font:' + cfg.tpFont);
    return '@layer si.pv{:root{' + out.join(';').replace(/</g, '') + '}}\n'; /* the first layer: the lowest, under the theme's own */
  }
  function presenterDoc(relay, channel) {
    var css = presenterTokens() + Array.prototype.map.call(document.querySelectorAll('style'), function (s) { return s.textContent; }).join('\n');
    var rl = relay && document.getElementById('si-relay');
    /* the buttons' language: the same phrasebook, run in the teleprompter (never on the script, the previews or questions) */
    var lx = cfg.l10n ? '<script>(' + siL10n.toString() + ')(document,' + JSON.stringify(cfg.l10n).replace(/</g, '\\u003c') + ',"#notes,#points,.pv-screen,.pv-q p,#title");<\/script>' : '';
    return window.SI_PRESENTER
      .split('</body>').join(lx + '</body>')
      .split('</head>').join((rl ? rl.outerHTML : '') + '</head>')
      .split('__CSS__').join(css)
      .split('__TITLE__').join(data.title.replace(/[<&]/g, ''))
      .split('__DATA__').join(JSON.stringify({ name: data.name, channel: channel, title: data.title, aspect: data.aspect, relay: relay, speakers: data.speakers || [], speakerMinutes: data.speakerMinutes || {}, turn: !!cfg.turn, path: location.protocol === 'file:' ? '' : location.pathname }).replace(/</g, '\\u003c'));
  }
  function openPresenter() {
    var w = window.open('', 'si-presenter-' + data.name, 'width=1200,height=760');
    if (!w) return;
    if (!presenterChan) {
      presenterChan = new BroadcastChannel(presenterChannel);
      presenterChan.onmessage = onMsg;
      chans.push(presenterChan);
    }
    w.document.open(); w.document.write(presenterDoc(false, presenterChannel)); w.document.close();
    setTimeout(announce, 150);
  }
  /* remote teleprompter: this page becomes the presenter view, synced over the relay */
  if (role === 'tp' || role === 'tp-local') {
    var becomeTp = function () { var doc = presenterDoc(role === 'tp'); document.open(); document.write(doc); document.close(); };
    if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', becomeTp); else setTimeout(becomeTp, 0);
    return;
  }

  /* ---------- code tabs on a slide (<!-- tabs -->): a click shows that tab ---------- */
  document.addEventListener('click', function (e) {
    var b = e.target.closest && e.target.closest('.si-tabs-bar [role="tab"]');
    if (!b) return;
    var group = b.closest('.si-tabs'), label = b.getAttribute('data-label');
    each(group.querySelectorAll(':scope > .si-tabs-bar [role="tab"]'), function (x) { x.setAttribute('aria-selected', x === b ? 'true' : 'false'); });
    each(group.querySelectorAll(':scope > .si-tab'), function (t) { t.hidden = t.getAttribute('data-label') !== label; });
    b.blur(); e.stopPropagation();
  });

  /* ---------- keys, touch, controls ---------- */
  function toggleHelp(on) { if (help) help.classList.toggle('is-open', on === undefined ? !help.classList.contains('is-open') : on); }
  function fullscreen() {
    if (document.fullscreenElement) document.exitFullscreen();
    else if (root.requestFullscreen) root.requestFullscreen();
  }
