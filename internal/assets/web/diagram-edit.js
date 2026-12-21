/* The Studio's Diagram view, inside its canvas (si --web only, never in a
   built page). The Studio sends the figure (si-dg-data); a click selects a
   box, a drag from one box to another connects them, a drag of a flowchart
   box to an empty place moves it there (Go writes `· at col,row`), Delete
   removes, F2 or a double-click renames, Cmd/Ctrl+Z undoes. Every change goes back as an op; Go
   rewrites the fence text and the Studio sends the new figure. */
(function () {
  'use strict';
  var host = document.getElementById('si-dg-host');
  var NODE = /\bsi-dg-(node|cls|actor|ucactor|ent|note)\b/;
  var sel = '', drag = null, shown = '';
  var st = document.createElement('style');
  st.textContent = 'body.si-dg-edit{margin:0}#si-dg-host{padding:1.2em 1.4em;min-height:100vh;box-sizing:border-box}' +
    '.si-dg-edit .si-dg-e{cursor:pointer}.si-dg-edit .si-dg-edge,.si-dg-edit .si-dg-rel,.si-dg-edit .si-dg-msg{cursor:default}' +
    '.si-dg-selbox{fill:none;stroke:var(--si-accent);stroke-width:2;stroke-dasharray:5 3;pointer-events:none}' +
    '.si-dg-tmp{stroke:var(--si-accent);stroke-width:2;stroke-dasharray:6 4;pointer-events:none}' +
    '.si-dg-hint{position:fixed;inset:auto 1em 1em auto;font:12px system-ui,sans-serif;color:var(--si-muted)}';
  document.head.appendChild(st);
  var post = function (m) { parent.postMessage(m, '*'); };
  var svg = function () { return host.querySelector('svg.si-dg-svg'); };
  var nameOf = function (g) { var t = g && g.querySelector('.t'); return t ? t.textContent.trim() : ''; };
  var nodeAt = function (el) {
    var g = el && el.closest ? el.closest('g.si-dg-e') : null;
    return g && NODE.test(g.getAttribute('class') || '') && nameOf(g) ? g : null;
  };
  var findNode = function (name) {
    var gs = host.querySelectorAll('g.si-dg-e');
    for (var i = 0; i < gs.length; i++) if (NODE.test(gs[i].getAttribute('class') || '') && nameOf(gs[i]) === name) return gs[i];
    return null;
  };
  var toSvg = function (x, y) {
    var s = svg(), p = s.createSVGPoint();
    p.x = x; p.y = y;
    return p.matrixTransform(s.getScreenCTM().inverse());
  };
  /* the selection: a dashed box over the element, kept in the SVG */
  function outline() {
    var s = svg();
    if (!s) return;
    var box = s.querySelector('.si-dg-selbox');
    var g = sel && findNode(sel);
    if (!g) { if (box) box.remove(); return; }
    if (!box) { box = document.createElementNS('http://www.w3.org/2000/svg', 'rect'); box.setAttribute('class', 'si-dg-selbox'); box.setAttribute('rx', '6'); s.appendChild(box); }
    var b = g.getBBox(), m = g.transform.baseVal.consolidate(), dx = m ? m.matrix.e : 0, dy = m ? m.matrix.f : 0;
    box.setAttribute('x', b.x + dx - 5); box.setAttribute('y', b.y + dy - 5);
    box.setAttribute('width', b.width + 10); box.setAttribute('height', b.height + 10);
  }
  function select(name, tell) {
    sel = name || '';
    outline();
    if (tell) post({ type: 'si-dg-select', name: sel });
  }
  addEventListener('message', function (e) {
    var m = e.data || {};
    if (e.source !== parent || m.type !== 'si-dg-data') return; /* only the Studio, which sends si's own escaped render */
    if (m.html !== shown) { /* the same figure again (a selection): keep it */
      shown = m.html;
      host.innerHTML = m.html;
      if (window.siDiagramStart) window.siDiagramStart();
      var f = host.querySelector('.si-dg[data-dg]');
      if (f && f.siDiagram && f.siDiagram.set) f.siDiagram.set(f.siDiagram.n); /* every element shown */
    }
    if (m.select !== undefined) sel = m.select || '';
    outline();
  });
  /* the step controls redraw the figure: put the selection back after */
  host.addEventListener('click', function (e) { if (e.target.closest && e.target.closest('.si-dg-nav')) setTimeout(outline, 700); });

  host.addEventListener('pointerdown', function (e) {
    if (e.button !== 0) return;
    window.focus(); /* the keys (Delete, F2, Cmd/Ctrl+Z) come here; preventDefault below would keep the focus outside */
    var g = nodeAt(e.target);
    if (!g) { if (!(e.target.closest && e.target.closest('.si-dg-nav'))) select('', true); return; }
    var p = toSvg(e.clientX, e.clientY), b = g.getBBox(), m = g.transform.baseVal.consolidate();
    var bx = b.x + (m ? m.matrix.e : 0), by = b.y + (m ? m.matrix.f : 0);
    drag = { name: nameOf(g), x: p.x, y: p.y, cx: e.clientX, cy: e.clientY, line: null, ghost: null,
      bx: bx, by: by, bw: b.width, bh: b.height, mid: [bx + b.width / 2, by + b.height / 2] };
    e.preventDefault();
  });
  addEventListener('pointermove', function (e) {
    if (!drag) return;
    if (!drag.line && Math.hypot(e.clientX - drag.cx, e.clientY - drag.cy) < 6) return;
    var p = toSvg(e.clientX, e.clientY);
    if (!drag.line) {
      drag.line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
      drag.line.setAttribute('class', 'si-dg-tmp');
      drag.line.setAttribute('x1', drag.x); drag.line.setAttribute('y1', drag.y);
      svg().appendChild(drag.line);
    }
    drag.line.setAttribute('x2', p.x); drag.line.setAttribute('y2', p.y);
    if (placeable()) { /* where the box would go when dropped on no other box */
      if (!drag.ghost) { drag.ghost = document.createElementNS('http://www.w3.org/2000/svg', 'rect'); drag.ghost.setAttribute('class', 'si-dg-selbox'); drag.ghost.setAttribute('rx', '6'); svg().appendChild(drag.ghost); }
      var over = boxUnder(e.clientX, e.clientY);
      drag.ghost.style.display = over && nameOf(over) !== drag.name ? 'none' : '';
      drag.ghost.setAttribute('x', drag.bx + p.x - drag.x); drag.ghost.setAttribute('y', drag.by + p.y - drag.y);
      drag.ghost.setAttribute('width', drag.bw); drag.ghost.setAttribute('height', drag.bh);
    }
  });
  /* flowchart and activity boxes take a place (· at col,row) */
  function placeable() { return !!host.querySelector('.si-dg-flowchart, .si-dg-activity'); }
  function boxUnder(x, y) {
    var gs = host.querySelectorAll('g.si-dg-e'); /* the box under the pointer, by its bounds */
    for (var i = gs.length - 1; i >= 0; i--) {
      if (!NODE.test(gs[i].getAttribute('class') || '') || !nameOf(gs[i])) continue;
      var r = gs[i].getBoundingClientRect();
      if (x >= r.left && x <= r.right && y >= r.top && y <= r.bottom) return gs[i];
    }
    return null;
  }
  addEventListener('pointerup', function (e) {
    if (!drag) return;
    var d = drag;
    drag = null;
    if (!d.line) { select(d.name, true); return; }
    d.line.remove();
    if (d.ghost) d.ghost.remove();
    var to = boxUnder(e.clientX, e.clientY), p = toSvg(e.clientX, e.clientY);
    if (to && nameOf(to) !== d.name) post({ type: 'si-dg-op', op: { kind: 'connect', name: d.name, to: nameOf(to) } });
    else if (!to && placeable()) post({ type: 'si-dg-op', op: { kind: 'place', name: d.name, x: d.mid[0] + p.x - d.x, y: d.mid[1] + p.y - d.y } });
  });
  host.addEventListener('dblclick', function (e) {
    var g = nodeAt(e.target);
    if (g) { select(nameOf(g), true); post({ type: 'si-dg-rename', name: nameOf(g) }); }
  });
  addEventListener('keydown', function (e) {
    var mod = e.metaKey || e.ctrlKey;
    if (mod && (e.key === 'z' || e.key === 'Z')) { e.preventDefault(); post({ type: 'si-dg-undo', redo: e.shiftKey }); return; }
    if (mod && e.key === 'y') { e.preventDefault(); post({ type: 'si-dg-undo', redo: true }); return; }
    if (!sel) return;
    if (e.key === 'Delete' || e.key === 'Backspace') { e.preventDefault(); post({ type: 'si-dg-op', op: { kind: 'delete', name: sel } }); }
    else if (e.key === 'F2' || e.key === 'Enter') { e.preventDefault(); post({ type: 'si-dg-rename', name: sel }); }
    else if (e.key === 'Escape') select('', true);
  });
  post({ type: 'si-dg-ready' });
})();
