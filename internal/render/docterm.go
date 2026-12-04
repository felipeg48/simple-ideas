package render

import (
	"encoding/json"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// docTermJS is the terminal drawer on a lab page in si play and on a class
// seat (RULES §37): a Terminal button and the ` key open it (xterm.js and
// term.js load on first use from /_si/term/assets/, as in a deck), and each
// shell code block gets a Run button that types it into the drawer's shell.
// Never in a built page: Options.Terminal is false there.
const docTermJS = `(function () {
  var loaded = false, then = [];
  function load(f) {
    if (window.siTerm) { if (f) f(); return; }
    if (f) then.push(f);
    if (loaded) return;
    loaded = true;
    var css = document.createElement('link'); css.rel = 'stylesheet'; css.href = '/_si/term/assets/xterm.css'; document.head.appendChild(css);
    function add(src, next) { var s = document.createElement('script'); s.src = src; s.onload = next; document.head.appendChild(s); }
    add('/_si/term/assets/xterm.js', function () { add('/_si/term/assets/addon-fit.js', function () { add('/_si/term/assets/term.js', function () {
      if (window.siTerm) then.splice(0).forEach(function (g) { g(); });
    }); }); });
  }
  window.siDocTermLoad = load; // the lab workspace loads the drawer without opening a default shell
  function toggle() { load(function () { window.siTerm.toggle(); }); }
  var st = document.createElement('style');
  st.textContent = '.si-doc-term{position:fixed;right:1rem;bottom:1rem;z-index:8999;font:600 .85rem/1 system-ui,sans-serif;padding:.65em 1em;border-radius:2em;border:0;background:#0b0e14;color:#e6e6e6;box-shadow:0 4px 16px rgba(0,0,0,.3);cursor:pointer}' +
    '.si-doc-term:hover{background:#1d2536}.si-run{float:right;margin:-.2em -.2em 0 .6em;font:600 .75rem/1 system-ui,sans-serif;padding:.35em .7em;border-radius:.4em;border:1px solid currentColor;background:transparent;color:inherit;opacity:.7;cursor:pointer}.si-run:hover{opacity:1}';
  document.head.appendChild(st);
  var b = document.createElement('button');
  b.type = 'button'; b.className = 'si-doc-term'; b.textContent = '>_ Terminal'; b.title = 'Terminal (\x60)';
  b.addEventListener('click', toggle);
  document.body.appendChild(b);
  document.addEventListener('keydown', function (e) {
    var t = e.target;
    if (e.key !== '\x60' || e.metaKey || e.ctrlKey || e.altKey) return;
    if (t && (t.isContentEditable || /INPUT|TEXTAREA|SELECT/.test(t.tagName) || (t.closest && t.closest('.si-term')))) return;
    e.preventDefault(); toggle();
  });
  try { if ((JSON.parse(sessionStorage.getItem('si-term-state') || '{}').tabs || []).length) load(); } catch (e) {}
  var shells = /^(bash|sh|shell|zsh|console|terminal)$/;
  Array.prototype.forEach.call(document.querySelectorAll('pre[data-lang]'), function (pre) {
    if (!shells.test(pre.getAttribute('data-lang')) || pre.closest('.si-check')) return;
    var code = pre.querySelector('code'); if (!code) return;
    var run = document.createElement('button');
    run.type = 'button'; run.className = 'si-run'; run.textContent = pre.getAttribute('data-tab') ? 'Run in ' + pre.getAttribute('data-tab') : 'Run'; run.title = 'Type it into the terminal';
    run.addEventListener('click', function () {
      var text = code.textContent.split('\n').map(function (l) { return l.replace(/^\$ /, ''); }).join('\n').replace(/\s+$/, '');
      load(function () {
        var api = window.siTerm.api, n = pre.getAttribute('data-tab') || api.names()[0] || 'lab';
        api.open(n).then(function () { return api.run(n, text); }).then(function () {
          if (window.siLabAfterRun) window.siLabAfterRun(pre); // a lab: the step's checks, a moment later
        });
      });
    });
    pre.insertBefore(run, pre.firstChild);
  });
  /* a lab's code for a file (file= line= lines= after=): Put it there */
  Array.prototype.forEach.call(document.querySelectorAll('pre[data-file]'), function (pre) {
    var code = pre.querySelector('code'); if (!code) return;
    var d = pre.dataset, f = d.file, where = d.lines || d.line || (d.after ? 'after ' + d.after : '');
    var put = document.createElement('button');
    put.type = 'button'; put.className = 'si-run si-put'; put.textContent = 'Put in ' + f + (where ? ':' + where : '');
    put.title = where ? 'Write this into ' + f + (d.after ? ', after line ' + d.after : ', line ' + where) : 'Write this as ' + f;
    put.addEventListener('click', function () {
      var add = code.textContent.replace(/\n$/, '').split('\n');
      fetch('/_si/term/api/cat?edit=1&path=' + encodeURIComponent(f)).then(function (r) { return r.ok ? r.json() : { text: '', mtime: '' }; }).then(function (j) {
        var cur = j.text != null && j.text !== '' ? j.text.replace(/\n$/, '').split('\n') : [], nl = /\n$/.test(j.text || '\n');
        if (d.lines) { var ab = d.lines.split('-').map(Number); Array.prototype.splice.apply(cur, [ab[0] - 1, (ab[1] || ab[0]) - ab[0] + 1].concat(add)); }
        else if (d.line) Array.prototype.splice.apply(cur, [Number(d.line) - 1, 1].concat(add));
        else if (d.after) Array.prototype.splice.apply(cur, [Number(d.after), 0].concat(add));
        else cur = add;
        return fetch('/_si/term/api/save', { method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ path: f, text: cur.join('\n') + (nl ? '\n' : ''), mtime: j.mtime || '', force: !j.mtime }) });
      }).then(function (r) {
        if (!r.ok) return r.text().then(function (t) { throw new Error(t); });
        put.textContent = '✓ Put in ' + f;
        var at = Number((d.lines || d.line || d.after || '1').split('-')[0]) + (d.after ? 1 : 0);
        load(function () { window.siTerm.openFile(f, at, true); });
        if (window.siLabAfterRun) window.siLabAfterRun(pre); /* the step's checks */
      }).catch(function (e) { put.textContent = 'Could not write ' + f; put.title = e.message; });
    });
    pre.insertBefore(put, pre.firstChild);
  });
})();
`

// labConfig is window.SI_LAB: where the workspace starts and its first tabs.
func labConfig(m deck.Meta, server bool) string {
	type tab struct {
		Kind string `json:"kind"` // shell or file
		Name string `json:"name"`
		Cmd  string `json:"cmd,omitempty"`
	}
	var tabs []tab
	for _, t := range strings.Split(m.LabTabs, ",") {
		t = strings.TrimSpace(t)
		kind, rest, _ := strings.Cut(t, " ")
		name, cmd, _ := strings.Cut(strings.TrimSpace(rest), " · ")
		switch kind {
		case "shell":
			tabs = append(tabs, tab{"shell", strings.TrimSpace(name), strings.TrimSpace(cmd)})
		case "file":
			if name = strings.TrimSpace(name); name != "" {
				tabs = append(tabs, tab{Kind: "file", Name: name})
			}
		}
	}
	b, _ := json.Marshal(map[string]any{"layout": m.LabLayout, "tabs": tabs, "lab": server})
	return string(b)
}

// labWorkspaceJS docks the drawer where the lab wants it (RULES §37, lab
// pages): drawer (at the bottom), split (on the right, the lesson beside
// it), focus (the whole window, the step in a bar on top) or ide (on the
// right, files open); the learner switches with the dock buttons in the
// drawer's bar and the choice is kept. It opens lab-tabs: and a step's
// <!-- open: --> and <!-- shell: --> tabs, runs a step's checks after its
// Run, and in si lab keeps the checks that passed (/_si/lab/progress).
const labWorkspaceJS = `(function () {
  var L = window.SI_LAB || {}, key = 'si-lab-layout:' + location.pathname, names = ['drawer', 'split', 'focus', 'ide'];
  var layout = '';
  try { layout = localStorage.getItem(key) || ''; } catch (e) {}
  if (names.indexOf(layout) < 0) layout = names.indexOf(L.layout) >= 0 ? L.layout : (L.lab ? 'split' : 'drawer');
  var st = document.createElement('style');
  st.textContent = '.si-term.si-dock-side{left:auto;top:0;width:var(--si-lab-w,46vw);height:100vh}' +
    '.si-term.si-dock-side:not(.is-open){transform:translateX(100%)}' +
    'body.si-lab-side{padding-right:var(--si-lab-w,46vw)}body.si-lab-side .si-doc-term{display:none}' +
    '.si-term.si-dock-full{top:2.9rem;height:calc(100vh - 2.9rem)}' +
    '.si-lab-dock{display:inline-flex;gap:2px;margin:0 6px 0 2px}' +
    '.si-lab-dock button{font:600 10px/1 system-ui,sans-serif;padding:2px 5px;border-radius:4px;border:1px solid #2b3445;background:transparent;color:#9aa4b8;cursor:pointer}' +
    '.si-lab-dock button.on{background:#2f55d4;border-color:#2f55d4;color:#fff}' +
    '.si-lab-bar{position:fixed;left:0;right:0;top:0;height:2.9rem;z-index:9001;display:flex;align-items:center;gap:.7rem;padding:0 1rem;background:#e3e9fb;color:#16181d;border-bottom:1px solid #c6d1f3;font:500 .88rem/1.2 system-ui,sans-serif}' +
    '.si-lab-bar[hidden]{display:none}.si-lab-bar b{white-space:nowrap}.si-lab-bar code{flex:0 1 auto;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;max-width:40vw;font:12px ui-monospace,Menlo,monospace;background:#1b1e25;color:#e6e8ee;padding:3px 8px;border-radius:5px}' +
    '.si-lab-bar button{font:600 11px system-ui,sans-serif;padding:3px 8px;border-radius:5px;border:1px solid #2f55d4;background:#fff;color:#2f55d4;cursor:pointer}.si-lab-bar button.pri{background:#2f55d4;color:#fff}' +
    '.si-lab-bar .res{color:#4a4f5a;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}.si-lab-bar .sp{flex:1}' +
    '.si-check.si-check-passed .si-check-run::after{content:" ✓";}' +
    '.si-hint{margin:.6em 0;padding:.5em .8em;border:1px dashed #2f55d4;border-radius:8px}.si-hint summary{cursor:pointer;font-weight:600;color:#2f55d4}' +
    'body.si-lab .si-check-run{padding:.18rem .5rem;font-size:.72rem;border-radius:5px}body.si-lab .si-run{font-size:.7rem;padding:.3em .6em}' +
    '.si-check-as{font-weight:600}.si-check-cmd summary{cursor:pointer;color:#7a7f8a;font-size:.85em}' +
    /* the activity bar on the left, as in an editor: contents, lesson, terminal, text size */
    'body.si-lab{padding-left:36px}body.si-lab .si-term:not(.si-dock-side){left:36px}body.si-lab .si-lab-bar{left:36px}' +
    '.si-lab-acts{position:fixed;left:0;top:0;bottom:0;width:36px;z-index:9002;display:flex;flex-direction:column;align-items:center;gap:2px;padding:6px 0;background:#141821;border-right:1px solid #232a37}' +
    '.si-lab-acts button{width:28px;height:28px;display:grid;place-items:center;border:0;border-radius:6px;background:transparent;color:#8892a6;cursor:pointer;font:700 10.5px/1 system-ui,sans-serif}.si-lab-acts svg{width:16px;height:16px}' +
    '.si-lab-acts button:hover{color:#e6e8ee;background:#1f2633}.si-lab-acts button.on{color:#fff;box-shadow:inset 2px 0 0 #7b9bff}' +
    '.si-lab-acts button:focus-visible{outline:2px solid #7b9bff;outline-offset:1px}.si-lab-acts hr{width:22px;border:0;border-top:1px solid #2a3140;margin:4px 0}' +
    '.si-lab-acts .fs{font:600 9px ui-monospace,Menlo,monospace;color:#6b7488}' +
    'body.si-lab-notoc .si-doc-toc{display:none}body.si-lab-notoc .si-doc-layout{grid-template-columns:minmax(0,1fr)!important}' +
    'body.si-lab .si-doc-layout,body.si-lab .si-doc-head{zoom:var(--si-lab-fs,1)}' +
    'body.si-lab-nolesson .si-doc-layout,body.si-lab-nolesson .si-doc-head,body.si-lab-nolesson .si-doc-foot{display:none}' +
    'body.si-lab-nolesson .si-term.is-open{left:36px!important;right:0!important;width:auto!important;top:0!important;height:100vh!important}' +
    'body.si-lab-nolesson .si-term.is-open.si-dock-full{top:2.9rem!important;height:calc(100vh - 2.9rem)!important}' +
    'body.si-lab-nolesson.si-lab-side{padding-right:0}' +
    '.si-lab-grip{position:absolute;left:-3px;top:0;bottom:0;width:7px;cursor:ew-resize;z-index:3}.si-lab-grip:hover,.si-lab-grip.is-drag{background:#7dd3fc55}' +
    '.si-term:not(.si-dock-side) .si-lab-grip{display:none}';
  document.head.appendChild(st);
  /* the steps: each ## with its runs, its checks and its tab markers */
  var body = document.querySelector('.si-doc-body') || document.body, steps = [];
  Array.prototype.forEach.call(body.children, function (el) {
    if (el.tagName === 'H2') steps.push({ h: el, els: [] });
    else if (steps.length) steps[steps.length - 1].els.push(el);
  });
  function within(s, sel) { var out = []; s.els.forEach(function (e) { if (e.matches && e.matches(sel)) out.push(e); Array.prototype.push.apply(out, e.querySelectorAll ? e.querySelectorAll(sel) : []); }); return out; }
  function stepOf(el) { for (var i = steps.length - 1; i >= 0; i--) if (steps[i].h.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) return i; return -1; }
  var cur = 0;
  function load(f) { if (window.siTerm) f(); else window.siDocTermLoad(f); }
  /* a step's tabs: <!-- open: --> and <!-- shell: -->, once each */
  function once(id) { try { if (sessionStorage.getItem(id)) return false; sessionStorage.setItem(id, '1'); } catch (e) {} return true; }
  function stepTabs(i) {
    var s = steps[i]; if (!s) return;
    within(s, '.si-lab-open').forEach(function (m) { if (once('si-lab-o:' + location.pathname + ':' + m.dataset.arg)) load(function () { window.siTerm.openFile(m.dataset.arg, 0, false, true); }); });
    within(s, '.si-lab-shell').forEach(function (m) { if (once('si-lab-s:' + location.pathname + ':' + m.dataset.arg)) load(function () {
      var api = window.siTerm.api; api.open(m.dataset.arg).then(function () { if (m.dataset.cmd) return api.run(m.dataset.arg, m.dataset.cmd); }); }); });
  }
  /* after a Run: that step's checks */
  window.siLabAfterRun = function (pre) {
    var i = stepOf(pre); if (i < 0) return; cur = i; paintBar();
    setTimeout(function () { within(steps[i], '.si-check-run').forEach(function (b) { b.click(); }); }, 1200);
  };
  /* focus: the step in a bar on top */
  var bar = document.createElement('div'); bar.className = 'si-lab-bar'; bar.hidden = true; document.body.appendChild(bar);
  function paintBar() {
    if (bar.hidden) return;
    var s = steps[cur]; if (!s) { bar.innerHTML = ''; return; }
    var pre = within(s, 'pre[data-lang]').filter(function (p) { return p.querySelector('.si-run'); })[0];
    var checks = within(s, '.si-check'), res = checks.map(function (c) { var r = c.querySelector('.si-check-result'); return r ? r.textContent : ''; }).filter(Boolean).join(' · ');
    bar.innerHTML = '<b></b>' + (pre ? '<code></code><button class="pri" data-a="run">▶ Run</button>' : '') + (checks.length ? '<button data-a="check">✓ Check</button><span class="res"></span>' : '') +
      '<span class="sp"></span><button data-a="prev" title="The step before">◀</button><button data-a="next" title="The next step">▶</button><button data-a="lesson" title="Back to the lesson">Lesson</button>';
    bar.querySelector('b').textContent = 'Step ' + (cur + 1) + ' · ' + s.h.textContent.replace(/#$/, '');
    if (pre) bar.querySelector('code').textContent = pre.querySelector('code').textContent.split('\n')[0];
    var r = bar.querySelector('.res'); if (r) r.textContent = res;
  }
  bar.addEventListener('click', function (e) {
    var a = e.target.dataset && e.target.dataset.a, s = steps[cur]; if (!a) return;
    if (a === 'run' && s) { var b = within(s, '.si-run')[0]; if (b) b.click(); }
    else if (a === 'check' && s) { within(s, '.si-check-run').forEach(function (b) { b.click(); }); setTimeout(paintBar, 1500); }
    else if (a === 'prev' && cur > 0) { cur--; stepTabs(cur); paintBar(); }
    else if (a === 'next' && cur < steps.length - 1) { cur++; stepTabs(cur); paintBar(); }
    else if (a === 'lesson') { set('split'); steps[cur] && steps[cur].h.scrollIntoView(); }
  });
  new MutationObserver(paintBar).observe(body, { subtree: true, childList: true, characterData: true });
  /* the activity bar: contents, lesson, terminal, text size (kept per lab) */
  var pk = 'si-lab-prefs:' + location.pathname, prefs = {};
  try { prefs = JSON.parse(localStorage.getItem(pk) || '{}'); } catch (e) {}
  if (prefs.notoc === undefined) prefs.notoc = true; /* On this page: hidden until asked for */
  function savePrefs() { try { localStorage.setItem(pk, JSON.stringify(prefs)); } catch (e) {} }
  document.body.classList.add('si-lab');
  var acts = document.createElement('nav'); acts.className = 'si-lab-acts'; acts.setAttribute('aria-label', 'Lab tools');
  var I = {
    toc: '<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><path d="M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01"/></svg>',
    lesson: '<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="M4 5.5A2.5 2.5 0 0 1 6.5 3H20v15H6.5A2.5 2.5 0 0 0 4 20.5z"/><path d="M4 20.5A2.5 2.5 0 0 0 6.5 23H20v-5"/></svg>',
    term: '<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 9l3 3-3 3M13 15h4"/></svg>'
  };
  function act(id, html, title, on) { var b = document.createElement('button'); b.type = 'button'; b.dataset.a = id; b.innerHTML = html; b.title = title; b.setAttribute('aria-label', title); b.addEventListener('click', on); acts.appendChild(b); return b; }
  var hasToc = !!document.querySelector('.si-doc-toc');
  var bToc = hasToc ? act('toc', I.toc, 'On this page: show or hide', function () { prefs.notoc = !prefs.notoc; savePrefs(); paintActs(); }) : null;
  var bLesson = act('lesson', I.lesson, 'The lesson: show or hide', function () { prefs.nolesson = !prefs.nolesson; savePrefs(); paintActs(); });
  var bTerm = act('term', I.term, 'The terminal and files: show or hide (\x60)', function () { load(function () { window.siTerm.toggle(); }); });
  acts.appendChild(document.createElement('hr'));
  function fs(d) { prefs.fs = Math.max(0.7, Math.min(1.8, Math.round(((prefs.fs || 1) + d) * 10) / 10)); savePrefs(); paintActs(); }
  act('smaller', 'A−', 'Smaller lesson text', function () { fs(-0.1); });
  var bFs = document.createElement('span'); bFs.className = 'fs'; bFs.title = 'Lesson text size; click for 100%'; bFs.style.cursor = 'pointer'; bFs.addEventListener('click', function () { prefs.fs = 1; savePrefs(); paintActs(); }); acts.appendChild(bFs);
  act('larger', 'A+', 'Larger lesson text', function () { fs(0.1); });
  document.body.appendChild(acts);
  function paintActs() {
    document.body.classList.toggle('si-lab-notoc', !!prefs.notoc);
    document.body.classList.toggle('si-lab-nolesson', !!prefs.nolesson);
    document.documentElement.style.setProperty('--si-lab-fs', prefs.fs || 1);
    if (prefs.w) document.documentElement.style.setProperty('--si-lab-w', prefs.w + 'px');
    bFs.textContent = Math.round((prefs.fs || 1) * 100) + '%';
    if (bToc) bToc.classList.toggle('on', !prefs.notoc);
    bLesson.classList.toggle('on', !prefs.nolesson);
    var t = document.querySelector('.si-term'); bTerm.classList.toggle('on', !!(t && t.classList.contains('is-open')));
  }
  paintActs();
  /* the side dock resizes from its left edge */
  function grip(t) {
    if (t.querySelector('.si-lab-grip')) return;
    var g = document.createElement('div'); g.className = 'si-lab-grip'; g.setAttribute('role', 'separator'); g.setAttribute('aria-label', 'Drag to resize the lesson and the terminal');
    g.addEventListener('pointerdown', function (ev) {
      ev.preventDefault(); g.setPointerCapture(ev.pointerId); g.classList.add('is-drag'); window.siTermHold = true; /* the shell hears the size once, on release */
      function move(e) { var w = Math.max(280, Math.min(window.innerWidth - 300, window.innerWidth - e.clientX)); prefs.w = Math.round(w); document.documentElement.style.setProperty('--si-lab-w', prefs.w + 'px'); }
      function up() { window.siTermHold = false; g.classList.remove('is-drag'); g.removeEventListener('pointermove', move); g.removeEventListener('pointerup', up); savePrefs(); window.dispatchEvent(new Event('resize')); }
      g.addEventListener('pointermove', move); g.addEventListener('pointerup', up);
    });
    t.appendChild(g);
  }
  /* a pill in the lesson: [SQL](tab:SQL) jumps to that shell, [the editor](file:app.py#33) opens the file there */
  document.addEventListener('click', function (e) {
    var a = e.target.closest && e.target.closest('.si-lab-pill'); if (!a) return;
    e.preventDefault();
    var k = a.dataset.kind, t = a.dataset.target || '';
    load(function () {
      var api = window.siTerm.api;
      if (k === 'file') { var m = t.split('#'); window.siTerm.openFile(decodeURIComponent(m[0]), Number(m[1]) || 0); }
      else { var n = decodeURIComponent(t) || 'lab'; if (/^\d+$/.test(n)) n = api.names()[Number(n) - 1] || 'lab'; api.open(n); }
      api.state('restore');
    });
  });
  /* docking */
  function sync() {
    var t = document.querySelector('.si-term'), open = t && t.classList.contains('is-open'), side = layout === 'split' || layout === 'ide';
    document.body.classList.toggle('si-lab-side', !!(side && open));
    bar.hidden = !(layout === 'focus' && open); paintBar();
    var d = t && t.querySelector('.si-lab-dock'); if (d) Array.prototype.forEach.call(d.children, function (b) { b.classList.toggle('on', b.dataset.l === layout); });
    paintActs();
  }
  function apply() {
    load(function () {
      var t = document.querySelector('.si-term');
      if (!t.querySelector('.si-lab-dock')) {
        var d = document.createElement('span'); d.className = 'si-lab-dock'; d.setAttribute('role', 'group'); d.setAttribute('aria-label', 'Where the terminal sits');
        [['drawer', '▁', 'At the bottom'], ['split', '▐', 'Beside the lesson'], ['focus', '■', 'The whole window, the step on top'], ['ide', '⧉', 'Beside the lesson, files open']].forEach(function (x) {
          var b = document.createElement('button'); b.type = 'button'; b.dataset.l = x[0]; b.textContent = x[1]; b.title = x[2]; b.setAttribute('aria-label', x[2]);
          b.addEventListener('click', function () { set(x[0]); }); d.appendChild(b);
        });
        if (L.lab) { /* si lab: start the whole lab again */
          var rs = document.createElement('button'); rs.type = 'button'; rs.textContent = '↺'; rs.title = 'Reset the lab: your files back as they were, progress cleared'; rs.setAttribute('aria-label', rs.title);
          rs.addEventListener('click', function () {
            if (!window.confirm('Reset the lab? Your files go back to how the lab started, your progress is cleared and the shells restart.')) return;
            fetch('/_si/lab/reset', { method: 'POST' }).then(function (r) { return r.text().then(function (t) { if (!r.ok) throw new Error(t); }); })
              .then(function () { try { sessionStorage.clear(); } catch (e) {} location.reload(); }, function (e) { window.alert('Reset failed: ' + e.message); });
          });
          d.appendChild(rs);
        }
        var bt = t.querySelector('.si-term-bar'); bt.insertBefore(d, bt.querySelector('.si-term-tabs'));
        new MutationObserver(sync).observe(t, { attributes: true, attributeFilter: ['class'] });
      }
      grip(t);
      t.classList.toggle('si-dock-side', layout === 'split' || layout === 'ide');
      t.classList.toggle('si-dock-full', layout === 'focus');
      window.siTerm.api.state('restore');
      if (!window.siTerm.api.names().length && !(L.tabs || []).some(function (tb) { return tb.kind === 'shell'; })) window.siTerm.api.open('lab'); /* a lab always has a shell */
      if (layout === 'ide' && !document.querySelector('.si-fs-pane')) window.siTerm.viewer();
      sync();
    });
  }
  function set(l) { layout = l; try { localStorage.setItem(key, l); } catch (e) {} apply(); }
  /* the first tabs (lab-tabs:), once per visit */
  function firstTabs() {
    if (!(L.tabs || []).length || !once('si-lab-tabs:' + location.pathname)) return;
    load(function () {
      var api = window.siTerm.api;
      L.tabs.forEach(function (tb) {
        if (tb.kind === 'file') window.siTerm.openFile(tb.name);
        else { var n = tb.name || 'lab'; api.open(n).then(function () { if (tb.cmd) return api.run(n, tb.cmd); }); }
      });
    });
  }
  /* si lab: the checks that passed, kept in the lab folder */
  if (L.lab) {
    fetch('/_si/lab/progress').then(function (r) { return r.ok ? r.json() : {}; }).then(function (p) {
      var done = (p.pages || {})[location.pathname] || {};
      Array.prototype.forEach.call(document.querySelectorAll('.si-check'), function (c) {
        if (done[c.dataset.cmd]) { c.classList.add('si-check-passed'); var r = c.querySelector('.si-check-result'); if (r && !r.textContent) r.textContent = 'Passed earlier'; }
      });
    }).catch(function () {});
    Array.prototype.forEach.call(document.querySelectorAll('.si-check'), function (c) {
      var r = c.querySelector('.si-check-result'); if (!r) return;
      new MutationObserver(function () {
        var pass = /^Passed/.test(r.textContent); if (!/^(Passed|Failed|Not)/.test(r.textContent) || r.textContent === 'Passed earlier') return;
        c.classList.toggle('si-check-passed', pass);
        fetch('/_si/lab/progress', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ page: location.pathname, cmd: c.dataset.cmd, pass: pass }) }).catch(function () {});
      }).observe(r, { childList: true, characterData: true, subtree: true });
    });
  }
  /* the step on screen (lesson views) opens its tabs */
  if ('IntersectionObserver' in window) {
    var io = new IntersectionObserver(function (es) { es.forEach(function (e) { if (e.isIntersecting) { var i = steps.map(function (s) { return s.h; }).indexOf(e.target); if (i >= 0) { cur = i; stepTabs(i); paintBar(); } } }); }, { rootMargin: '0px 0px -60% 0px' });
    steps.forEach(function (s) { io.observe(s.h); });
  }
  if (layout !== 'drawer' || L.lab || (L.tabs || []).length) { apply(); firstTabs(); }
})();
`
