/* si 3D models: every .si-m3d on the page (a ```3d fence, render/model3d.go).
   The figure carries the fence, read by deck.ParseModel3D, as JSON: models
   (a stack of layers, a house of blocks, a building, small models such as a
   server or a database), arrows between them, and steps. This file builds
   them with three.js (r128, inlined beside it), stands them in a row, fits
   the camera, and plays the steps: explode pulls layers or floors apart,
   lift brings one part out and dims the rest, packet sends a dot along the
   arrows, focus flies the camera to a model, spin turns it on or off.

   A WebGL context is made only while the model is on screen: on a slide,
   while that slide is the current one; in a page, once it is scrolled into
   view. Thumbnails, handouts and print get a still picture of the last step.
   On a slide the steps follow the slide's build steps (.si-m3d-mark); in a
   page the steps play once in view, with ← → and Play under the figure. */
(function () {
  'use strict';
  var figs = document.querySelectorAll('.si-m3d[data-m3d]');
  var T = window.THREE;
  if (!figs.length || !T) return;
  var reduce = !!(window.matchMedia && matchMedia('(prefers-reduced-motion: reduce)').matches);
  var still = /si-view=thumb|si-handout=/.test(location.search);
  var LAYERS = ['#e6261f', '#ff7a1a', '#ffb400', '#00a05a', '#0aa5a5', '#0a5cff', '#3346c4', '#8b3fc9', '#d63384'];
  var NAMED = { red: '#e6261f', blue: '#0a5cff', amber: '#ffb400', green: '#00a05a', orange: '#ff7a1a', teal: '#0aa5a5', purple: '#7b3fc9', pink: '#e8458b', ink: '#2b3040', white: '#f2f2ef', grey: '#9aa0aa', gray: '#9aa0aa' };
  var WALL = '#f3f3f0', SLAB = '#dcdcd8', DARK = '#5a606b', GLASS = '#2f9fd8';
  var SAND = '#ecd2a6', TRIM = '#f8f2e7', LEAF = '#7ea43f', LEAF2 = '#5f8a2e';
  var norm = document.createElement('canvas').getContext('2d');

  /* ---------- helpers ---------- */
  function css(c) { norm.fillStyle = '#888'; norm.fillStyle = c; return norm.fillStyle; }
  function mat(c, o) { var p = { color: new T.Color(css(c)), roughness: .78, metalness: 0 }; for (var k in o) p[k] = k === 'emissive' ? new T.Color(css(o[k])) : o[k]; return new T.MeshStandardMaterial(p); }
  function glass() { return mat(GLASS, { roughness: .12, metalness: .3 }); }
  function glow(c, i) { return mat(c, { emissive: c, emissiveIntensity: i == null ? .8 : i }); }
  function mesh(g, m) { var x = new T.Mesh(g, typeof m === 'string' ? mat(m) : m); x.castShadow = x.receiveShadow = true; return x; }
  function box(w, h, d, m) { return mesh(new T.BoxGeometry(w, h, d), m); }
  function cyl(r, h, m, s, r2) { return mesh(new T.CylinderGeometry(r, r2 == null ? r : r2, h, s || 32), m); }
  function ball(r, m) { return mesh(new T.SphereGeometry(r, 24, 16), m); }
  function at(o, x, y, z) { o.position.set(x, y, z); return o; }
  function rr(x, a, b, w, h, r) { x.beginPath(); x.moveTo(a + r, b); x.arcTo(a + w, b, a + w, b + h, r); x.arcTo(a + w, b + h, a, b + h, r); x.arcTo(a, b + h, a, b, r); x.arcTo(a, b, a + w, b, r); x.closePath(); }
  function textTex(text, o, font) {
    var size = o.size || 64, c = document.createElement('canvas'), x = c.getContext('2d');
    var f = (o.weight || 800) + ' ' + size + 'px ' + font;
    x.font = f;
    var pad = size * .45, w = Math.ceil(x.measureText(text).width + pad * 2), h = Math.ceil(size * 1.5);
    c.width = w; c.height = h; x.font = f;
    if (o.bg) { x.fillStyle = o.bg; rr(x, 0, 0, w, h, h / 2); x.fill(); }
    x.fillStyle = o.fg || '#fff'; x.textBaseline = 'middle'; x.fillText(text, pad, h / 2 + size * .04);
    var t = new T.CanvasTexture(c); t.anisotropy = 4;
    return { t: t, aspect: w / h };
  }
  function flat(text, h, o, font) {
    var r = textTex(text, o || {}, font);
    return new T.Mesh(new T.PlaneGeometry(h * r.aspect, h), new T.MeshBasicMaterial({ map: r.t, transparent: true, depthWrite: false }));
  }
  function tag(text, h, font) {
    var r = textTex(text, { fg: '#10131a', bg: '#ffffff', size: 52, weight: 700 }, font);
    var s = new T.Sprite(new T.SpriteMaterial({ map: r.t, transparent: true, depthTest: false }));
    s.scale.set(h * r.aspect, h, 1); s.renderOrder = 10; s.userData.base = s.scale.clone();
    return s;
  }
  function latticeTex() {
    var c = document.createElement('canvas'); c.width = c.height = 128; var x = c.getContext('2d');
    x.fillStyle = '#c4682c'; x.fillRect(0, 0, 128, 128); x.fillStyle = '#4a2410';
    for (var i = 0; i < 8; i++) for (var j = 0; j < 8; j++) { var cx = i * 16 + 8, cy = j * 16 + 8; x.beginPath(); x.moveTo(cx, cy - 5); x.lineTo(cx + 5, cy); x.lineTo(cx, cy + 5); x.lineTo(cx - 5, cy); x.fill(); }
    var t = new T.CanvasTexture(c); t.wrapS = t.wrapT = T.RepeatWrapping; t.repeat.set(2, 2); return t;
  }
  function lc(s) { return String(s).toLowerCase(); }
  function on(o, k) { return o && o[k] && o[k] !== 'off'; }

  /* ---------- models ---------- */
  function Builder(theme) { this.th = theme; this.parts = []; this.anchors = {}; this.plate = null; }
  var B = Builder.prototype;
  B.color = function (c, d) {
    if (!c) return d;
    if (c === 'accent') return this.th.accent;
    if (c === 'accent-2') return this.th.accent2;
    return NAMED[c] || c;
  };
  B.part = function (name, obj, o) {
    o = o || {};
    this.parts.push({ name: name, obj: obj, base: obj.position.clone(), to: obj.position.clone(), op: 1, opTo: 1, mats: o.mats || [], lvl: o.lvl || 0, gap: o.gap || .5, note: o.note || null, noteOn: 0 });
  };
  B.anchor = function (name, f) { this.anchors[lc(name)] = f; };

  B.stack = function (m, g) {
    var self = this, L = m.layers || [], n = L.length, W = 4.4, D = 2.6, H = .46, G = .1, font = this.th.font;
    L.forEach(function (l, i) {
      var j = n - 1 - i, p = new T.Group(), body = mat(self.color(l.color, LAYERS[i % LAYERS.length]), { transparent: true });
      p.add(box(W, H, D, body));
      var lab = at(flat(l.name, H * .46, {}, font), 0, 0, D / 2 + .003); p.add(lab);
      var mats = [body, lab.material];
      if (on(m.opts, 'numbers')) { var num = at(flat(String(j + 1), H * .46, {}, font), -W / 2 + .32, 0, D / 2 + .003); p.add(num); mats.push(num.material); }
      var note = null;
      if (l.note) { note = at(tag(l.note, .4, font), W / 2 + .2, .5, D / 2); note.scale.set(0, 0, 1); p.add(note); }
      at(p, 0, j * (H + G) + H / 2, 0); g.add(p);
      self.part(l.name, p, { lvl: j, mats: mats, note: note, gap: .55 });
      self.anchor(l.name, function () { return p.position.clone().add(new T.Vector3(0, 0, D / 2 + .32)).add(g.position); });
    });
  };
  function face(kind, w, h) {
    var f = new T.Group();
    if (kind === 'glass') { f.add(at(box(w * .84, h * .74, .05, DARK), 0, .04, .02)); f.add(at(box(w * .78, h * .66, .06, glass()), 0, .04, .03)); }
    if (kind === 'bay') { f.add(at(box(w * .8, h * .64, .36, DARK), 0, .04, .17)); f.add(at(box(w * .74, h * .56, .38, glass()), 0, .04, .18)); }
    if (kind === 'window') {
      var ww = Math.min(w * .6, .8), wh = h * .42;
      f.add(at(box(ww, wh, .05, '#e4e3de'), 0, .1, .02)); f.add(at(box(ww * .82, wh * .78, .06, '#9b5a32'), 0, .1, .025));
      f.add(at(box(.03, wh * .78, .07, '#e4e3de'), 0, .1, .03)); f.add(at(box(ww * .82, .03, .07, '#e4e3de'), 0, .1, .03));
    }
    if (kind === 'lattice') { f.add(at(box(w * .84, h * .76, .05, '#ecebe6'), 0, .02, .02)); f.add(at(box(w * .74, h * .64, .06, new T.MeshStandardMaterial({ map: latticeTex(), roughness: .8 })), 0, .02, .03)); }
    if (kind === 'door') { f.add(at(box(.44, .82, .05, '#4d535c'), 0, -h / 2 + .41, .02)); f.add(at(box(.03, .14, .04, '#cfd2d6'), .14, -h / 2 + .42, .05)); f.add(at(box(.7, .04, .25, '#d7d6d1'), 0, -h / 2 + .02, .12)); }
    return f;
  }
  function dress(p, faces, W, D, H, make) {
    var by = {};
    faces.forEach(function (f) { (by[f.side] = by[f.side] || []).push(f.kind); });
    Object.keys(by).forEach(function (side) {
      var list = by[side], span = (side === 'front' || side === 'back') ? W : D, slot = span / list.length, w = new T.Group();
      if (side === 'front') at(w, 0, 0, D / 2);
      if (side === 'back') { at(w, 0, 0, -D / 2); w.rotation.y = Math.PI; }
      if (side === 'right') { at(w, W / 2, 0, 0); w.rotation.y = Math.PI / 2; }
      if (side === 'left') { at(w, -W / 2, 0, 0); w.rotation.y = -Math.PI / 2; }
      list.forEach(function (k, i) { var t = (make || face)(k, slot, H); t.position.x = -span / 2 + slot * (i + .5); w.add(t); });
      p.add(w);
    });
  }
  B.house = function (m, g) {
    var self = this, x0 = 1e9, x1 = -1e9, z0 = 1e9, z1 = -1e9;
    (m.blocks || []).forEach(function (b, i) {
      var p = new T.Group(), H = b.h;
      p.add(at(box(b.w, H - .09, b.d, self.color(b.color, WALL)), 0, -.045, 0));
      p.add(at(box(b.w + .14, .09, b.d + .14, SLAB), 0, H / 2 - .045, 0));
      dress(p, b.faces || [], b.w, b.d, H - .09);
      at(p, b.x + b.w / 2, b.on + H / 2, b.z + b.d / 2); g.add(p);
      x0 = Math.min(x0, b.x); x1 = Math.max(x1, b.x + b.w); z0 = Math.min(z0, b.z); z1 = Math.max(z1, b.z + b.d);
      self.part('block ' + (i + 1), p, { lvl: b.on, gap: .6 });
    });
    (m.tanks || []).forEach(function (tk) {
      var p = new T.Group(), s = .62;
      p.add(at(cyl(.5, .9, '#ebe9e4', 40), 0, .45, 0));
      var rim = at(mesh(new T.TorusGeometry(.5, .07, 10, 40), '#f4f3ef'), 0, .9, 0); rim.rotation.x = Math.PI / 2; p.add(rim);
      [[-s, -s], [s, -s], [-s, s], [s, s]].forEach(function (c) { p.add(at(box(.07, .95, .07, '#d9d8d3'), c[0], .47, c[1])); });
      p.add(at(box(2 * s + .07, .07, .07, '#d9d8d3'), 0, .7, s)); p.add(at(box(2 * s + .07, .07, .07, '#d9d8d3'), 0, .7, -s));
      at(p, /right/.test(tk.at) ? x1 - .75 : x0 + .75, tk.on, /front/.test(tk.at) ? z1 - .75 : z0 + .75); g.add(p);
      self.part('tank', p, { lvl: tk.on, gap: .6 });
    });
    if (x0 < 1e9) this.plate = { x: (x0 + x1) / 2, z: (z0 + z1) / 2, w: x1 - x0 + 1.6, d: z1 - z0 + 1.6, g: g };
  };
  function tree(s) {
    var t = new T.Group();
    t.add(at(cyl(.05 * s, .42 * s, '#8a5a3c', 10), 0, .21 * s, 0));
    t.add(at(ball(.32 * s, LEAF), 0, .58 * s, 0)); t.add(at(ball(.25 * s, LEAF), .12 * s, .86 * s, .04 * s)); t.add(at(ball(.2 * s, LEAF2), -.16 * s, .76 * s, -.08 * s));
    return t;
  }
  B.building = function (m, g) {
    var self = this, o = m.opts || {}, F = Math.max(1, Math.min(12, +o.floors || 3)), N = Math.max(1, Math.min(12, +o.windows || 3));
    var W = N * .95 + .5, D = Math.max(2.4, W * .78), H = 1, base = .2, sand = this.color(o.color, SAND);
    g.add(at(box(W + 1.8, base, D + 1.8, '#efe5d4'), 0, base / 2, 0));
    var win = function (k, slot, h) {
      var f = new T.Group();
      if (k === 'door') {
        f.add(at(box(.5, .66, .06, '#7a4e2d'), 0, -h / 2 + .48, .02));
        [-.42, .42].forEach(function (x) { f.add(at(cyl(.06, .72, TRIM, 16), x, -h / 2 + .51, .42)); });
        f.add(at(box(1.08, .07, .62, TRIM), 0, -h / 2 + .9, .3));
        for (var s = 0; s < 3; s++) f.add(at(box(1.15, .05, .22, '#e9e0cf'), 0, -h / 2 + .125 - s * .05, .25 + s * .2));
        return f;
      }
      f.add(at(box(.46, .62, .05, TRIM), 0, .04, .02)); f.add(at(box(.34, .5, .06, '#2c3a48'), 0, .04, .03)); f.add(at(box(.54, .05, .12, TRIM), 0, -.3, .05));
      return f;
    };
    var sideN = Math.max(1, Math.round(D)), rep = function (n, k, side) { var a = []; for (var i = 0; i < n; i++) a.push({ kind: k, side: side }); return a; };
    for (var f = 0; f < F; f++) {
      var p = new T.Group();
      p.add(box(W, H - .08, D, sand));
      p.add(at(box(W + .14, .08, D + .14, TRIM), 0, H / 2 - .04, 0));
      var front = rep(N, 'window', 'front');
      if (f === 0 && on(o, 'entrance')) front[Math.floor(N / 2)].kind = 'door';
      dress(p, front.concat(rep(N, 'window', 'back'), rep(sideN, 'window', 'left'), rep(sideN, 'window', 'right')), W, D, H - .08, win);
      at(p, 0, base + f * H + H / 2 - .04, 0); g.add(p);
      this.part('floor ' + (f + 1), p, { lvl: f, gap: .55 });
    }
    var r = new T.Group(), t = .12, ph = .24;
    r.add(at(box(W, ph, t, TRIM), 0, ph / 2, D / 2 - t / 2)); r.add(at(box(W, ph, t, TRIM), 0, ph / 2, -D / 2 + t / 2));
    r.add(at(box(t, ph, D, TRIM), W / 2 - t / 2, ph / 2, 0)); r.add(at(box(t, ph, D, TRIM), -W / 2 + t / 2, ph / 2, 0));
    r.add(at(box(W * .5, .3, D * .5, TRIM), 0, .15, 0)); r.add(at(box(W * .5 + .1, .06, D * .5 + .1, '#e6dccb'), 0, .32, 0));
    at(r, 0, base + F * H - .08, 0); g.add(r);
    this.part('roof', r, { lvl: F, gap: .55 });
    if (on(o, 'trees')) {
      [[-(W / 2 + .55), D / 2 + .5, 1.1], [W / 2 + .55, D / 2 + .5, 1], [-(W / 2 + .55), -(D / 2 + .4), .9], [W / 2 + .6, -(D / 2 + .45), 1.15]].forEach(function (q) { g.add(at(tree(q[2]), q[0], base, q[1])); });
      for (var i = 0; i < 6; i++) { var x = -W / 2 + .3 + i * (W - .6) / 5; if (Math.abs(x) < .7 && on(o, 'entrance')) continue; g.add(at(ball(.17, LEAF2), x, base + .14, D / 2 + .35)); }
    }
  };
  /* small models: base on the floor, about one unit across */
  B.small = function (m, g) {
    var k = m.kind, th = this.th, c = this.color(m.opts && m.opts.color, null), i;
    var screen = function () { return mat(c || th.accent, { emissive: c || th.accent, emissiveIntensity: .25 }); };
    var led = function () { return glow('#00d070', .9); };
    if (k === 'laptop') { g.add(at(box(1.15, .06, .78, '#c9ccd2'), 0, .03, 0)); var s = new T.Group(); s.add(box(1.15, .74, .05, '#2a2f38')); s.add(at(box(1.02, .62, .01, screen()), 0, 0, .03)); at(s, 0, .43, -.37); s.rotation.x = -.22; g.add(s); }
    if (k === 'monitor') { g.add(at(box(.5, .04, .32, '#9aa0aa'), 0, .02, 0)); g.add(at(box(.08, .42, .06, '#9aa0aa'), 0, .23, -.06)); g.add(at(box(1.3, .78, .06, '#22262e'), 0, .78, 0)); g.add(at(box(1.2, .68, .01, screen()), 0, .78, .035)); }
    if (k === 'phone') { g.add(at(box(.46, .92, .07, '#15181e'), 0, .46, 0)); g.add(at(box(.39, .78, .01, screen()), 0, .47, .04)); }
    if (k === 'server') { g.add(at(box(.9, 1.5, .9, c || '#262b35'), 0, .75, 0)); for (i = 0; i < 4; i++) { g.add(at(box(.66, .09, .02, '#414957'), -.04, .32 + i * .28, .46)); g.add(at(ball(.035, led()), .34, .32 + i * .28, .46)); } }
    if (k === 'rack') { g.add(at(box(1, 2.1, .9, '#1f232b'), 0, 1.05, 0)); for (i = 0; i < 7; i++) { g.add(at(box(.86, .2, .04, c || '#353b47'), 0, .25 + i * .26, .45)); g.add(at(ball(.03, i % 3 ? led() : glow('#ffb400', .9)), .36, .25 + i * .26, .48)); } }
    if (k === 'database') { g.add(at(cyl(.5, 1.15, c || th.accent, 40), 0, .575, 0)); [.4, .78].forEach(function (y) { g.add(at(cyl(.515, .05, '#dbe5ff', 40), 0, y, 0)); }); g.add(at(cyl(.47, .02, '#ffffff', 40), 0, 1.16, 0)); }
    if (k === 'cloud') { var w = mat(c || '#f4f5f7'); [[0, .55, .46], [-.48, .4, .34], [.5, .42, .36], [.12, .85, .34], [-.2, .3, .3]].forEach(function (q) { g.add(at(ball(q[2], w), q[0], q[1], 0)); }); }
    if (k === 'router') { g.add(at(box(1, .22, .65, c || '#2a2f38'), 0, .11, 0)); [-.32, 0, .32].forEach(function (x, j) { var a = at(cyl(.025, .6, '#2a2f38', 8), x, .5, -.26); a.rotation.z = (j - 1) * .25; g.add(a); }); for (i = 0; i < 5; i++) g.add(at(ball(.025, led()), -.3 + i * .15, .15, .33)); }
    if (k === 'switch') { g.add(at(box(1.3, .18, .6, c || '#3a404c'), 0, .09, 0)); for (i = 0; i < 8; i++) { g.add(at(box(.1, .07, .02, '#15181e'), -.52 + i * .15, .09, .31)); g.add(at(ball(.018, led()), -.52 + i * .15, .15, .31)); } }
    if (k === 'firewall') { var red = mat(c || '#c8462e'), lite = mat('#d8613f'); for (var row = 0; row < 4; row++) for (var col = 0; col < 4; col++) { var off = row % 2 ? .16 : 0, bx = -.5 + col * .32 + off; if (bx > .55) continue; g.add(at(box(.29, .2, .3, (row + col) % 2 ? red : lite), bx, .11 + row * .23, 0)); } }
    if (k === 'antenna') { g.add(at(cyl(.04, 2, '#c9ccd2', 8, .16), 0, 1, 0)); [0, 2.1, 4.2].forEach(function (a) { var p = at(box(.12, .42, .05, '#eef0f3'), Math.sin(a) * .16, 1.55, Math.cos(a) * .16); p.rotation.y = a; g.add(p); }); g.add(at(ball(.07, glow('#e6261f', 1)), 0, 2.05, 0)); }
    if (k === 'container') { var cc = mat(c || '#e0662b'); g.add(at(box(1.7, .75, .7, cc), 0, .375, 0)); for (i = 0; i < 9; i++) { g.add(at(box(.05, .7, .73, cc), -.75 + i * .19, .375, 0)); } }
    if (k === 'lock') { g.add(at(box(.62, .52, .3, c || '#ffb400'), 0, .26, 0)); var sh = mesh(new T.TorusGeometry(.2, .05, 12, 30, Math.PI), '#9aa0aa'); at(sh, 0, .52, 0); g.add(sh); var key = at(cyl(.05, .04, '#3a3f4a', 16), 0, .3, .155); key.rotation.x = Math.PI / 2; g.add(key); }
    if (k === 'person') { var pc = mat(c || th.accent); g.add(at(cyl(.24, .62, pc, 24, .3), 0, .31, 0)); g.add(at(ball(.25, pc), 0, .62, 0)); g.add(at(ball(.2, '#f1c9a5'), 0, 1.02, 0)); }
    if (k === 'tree') g.add(tree(1.5));
    if (k === 'box') g.add(at(box(1, 1, 1, c || th.accent2), 0, .5, 0));
    if (k === 'sphere') g.add(at(ball(.5, c || th.accent), 0, .5, 0));
    if (k === 'cylinder') g.add(at(cyl(.45, 1, c || th.accent, 40), 0, .5, 0));
    if (k === 'cone') g.add(at(cyl(0, 1.1, c || th.accent, 40, .5), 0, .55, 0));
    if (k === 'pyramid') { var py = at(cyl(0, 1, c || th.accent2, 4, .72), 0, .5, 0); py.rotation.y = Math.PI / 4; g.add(py); }
  };

  /* ---------- one figure ---------- */
  function Model(fig) {
    var self = this;
    this.fig = fig;
    this.spec = JSON.parse(fig.getAttribute('data-m3d'));
    this.stage = fig.querySelector('.si-m3d-stage');
    this.n = (this.spec.steps || []).length;
    this.k = 0;
    this.slide = fig.closest('.si-slide');
    this.deck = document.querySelector('.si-deck');
    this.marks = Array.prototype.slice.call(fig.querySelectorAll('.si-m3d-mark'));
    this.userSpin = null;
    if (still) { this.k = this.n; this.freeze(); return; }
    if (this.spec.controls && this.spec.controls !== 'off') this.hud();
    if (this.slide) this.slideMode(); else this.pageMode();
    window.addEventListener('beforeprint', function () { if (self.gl) { self.snap(); self.render(); self.picture(); } });
    window.addEventListener('afterprint', function () { var img = self.stage.querySelector('img.si-m3d-print'); if (img) img.remove(); });
  }
  var M = Model.prototype;
  M.theme = function () {
    var s = getComputedStyle(this.fig), v = function (n, d) { return s.getPropertyValue(n).trim() || d; };
    return { accent: css(v('--si-accent', '#0a5cff')), accent2: css(v('--si-accent-2', '#14b8a6')), font: v('--si-font-body', 'system-ui, sans-serif') };
  };
  M.live = function () {
    if (this.gl) return;
    var self = this, r;
    try { r = new T.WebGLRenderer({ antialias: true, alpha: true }); } catch (e) { return; }
    this.gl = r;
    r.setPixelRatio(Math.min(2, window.devicePixelRatio || 1)); r.shadowMap.enabled = true; r.shadowMap.type = T.PCFSoftShadowMap;
    this.stage.appendChild(r.domElement);
    this.fig.classList.add('is-live');
    var sc = this.scene = new T.Scene();
    sc.add(new T.HemisphereLight(0xffffff, 0x9aa0aa, .72));
    var sun = this.sun = new T.DirectionalLight(0xffffff, .8); sun.castShadow = true; sun.shadow.mapSize.set(2048, 2048); sun.shadow.bias = -.0005;
    sc.add(sun); sc.add(sun.target);
    var fill = new T.DirectionalLight(0xffffff, .25); fill.position.set(-6, 4, -3); sc.add(fill);
    this.cam = new T.PerspectiveCamera(30, 1, .1, 400);
    if (T.OrbitControls) { this.ctl = new T.OrbitControls(this.cam, r.domElement); this.ctl.enableZoom = false; this.ctl.enablePan = false; this.ctl.enableDamping = true; this.ctl.minPolarAngle = .25; this.ctl.maxPolarAngle = 1.45; }
    this.build();
    this.ro = new ResizeObserver(function () { self.size(); });
    this.ro.observe(this.stage);
    this.size();
    this.set(this.k);
    this.snap();
    live.push(this);
    loop();
  };
  M.kill = function () {
    if (!this.gl) return;
    live.splice(live.indexOf(this), 1);
    this.ro.disconnect();
    if (this.ctl) this.ctl.dispose();
    this.scene.traverse(function (x) { if (x.geometry) x.geometry.dispose(); [].concat(x.material || []).forEach(function (m) { if (m.map) m.map.dispose(); m.dispose(); }); });
    this.gl.dispose(); this.gl.forceContextLoss(); this.gl.domElement.remove();
    this.gl = null;
    this.fig.classList.remove('is-live');
  };
  /* a still picture of the current state (print, thumbnails, handouts) */
  M.picture = function () {
    var img = new Image();
    img.className = 'si-m3d-print';
    img.alt = this.fig.getAttribute('aria-label') || '';
    img.src = this.gl.domElement.toDataURL('image/png');
    this.stage.appendChild(img);
    return img;
  };
  /* a picture for the teleprompter's previews (WebGL does not copy): the live
     view, or one from a short-lived context at step k, kept per step */
  M.shot = function (k) {
    if (this.gl) { this.render(); return this.gl.domElement.toDataURL('image/png'); }
    if (k == null) k = this.k;
    this.shots = this.shots || {};
    if (this.shots[k]) return this.shots[k];
    var was = this.k;
    this.k = k; this.live();
    if (!this.gl) { this.k = was; return ''; }
    this.snap(); this.render();
    var url = this.gl.domElement.toDataURL('image/png');
    this.kill(); this.k = was;
    return (this.shots[k] = url);
  };
  M.freeze = function () {
    var self = this, go = function () {
      self.live();
      if (!self.gl) return;
      self.snap(); self.render();
      self.picture();
      self.kill();
      self.fig.classList.add('is-live');
    };
    (document.fonts && document.fonts.ready ? document.fonts.ready : Promise.resolve()).then(function () { requestAnimationFrame(go); });
  };
  M.build = function () {
    var self = this, sp = this.spec, root = this.root = new T.Group(), b = this.b = new Builder(this.theme()), x = 0, z = 0, inRow = 0;
    var count = (sp.models || []).length, perRow = count > 6 ? Math.ceil(Math.sqrt(count * 1.8)) : count;
    this.scene.add(root);
    (sp.models || []).forEach(function (m) {
      if (inRow >= perRow) { inRow = 0; x = 0; z -= 2.8; }
      inRow++;
      var g = new T.Group(); root.add(g);
      if (m.kind === 'stack') b.stack(m, g); else if (m.kind === 'house') b.house(m, g); else if (m.kind === 'building') b.building(m, g); else b.small(m, g);
      var bb = new T.Box3().setFromObject(g), w = bb.isEmpty() ? 1 : bb.max.x - bb.min.x, big = m.kind === 'stack' || m.kind === 'house' || m.kind === 'building';
      g.position.x = x - (bb.isEmpty() ? 0 : bb.min.x); g.position.z = z; x += w + (big ? 2.2 : 1.5);
      if (!big) {
        var h = bb.isEmpty() ? 1 : bb.max.y, d = bb.isEmpty() ? 1 : bb.max.z;
        g.add(at(tag(m.name, .34, b.th.font), 0, -.05, Math.max(.6, d + .45)));
        b.part(m.name, g, {});
        b.anchor(m.name, function () { return g.position.clone().add(new T.Vector3(0, Math.min(h, 1.2) * .55, 0)); });
      } else b.anchor(m.name, function () { return new T.Box3().setFromObject(g).getCenter(new T.Vector3()); });
    });
    var all = new T.Box3().setFromObject(root);
    if (!all.isEmpty()) {
      var c = all.getCenter(new T.Vector3());
      root.children.forEach(function (g) { g.position.x -= c.x; g.position.z -= c.z; });
      b.parts.forEach(function (p) { if (p.obj.parent === root) { p.base.copy(p.obj.position); p.to.copy(p.base); } });
    }
    var mb = new T.Box3().setFromObject(root), sph = mb.isEmpty() ? new T.Sphere(new T.Vector3(), 2) : mb.getBoundingSphere(new T.Sphere());
    this.R = Math.max(1.5, sph.radius); this.center = sph.center.clone();
    if ((sp.steps || []).some(function (st) { return st.op === 'explode'; })) { // room for the layers or floors pulled apart
      var up = 0;
      b.parts.forEach(function (p) { up = Math.max(up, p.lvl * p.gap); });
      this.R += up / 2; this.center.y += up / 2;
    }
    (sp.links || []).forEach(function (l) {
      var fa = b.anchors[lc(l.a)], fb = b.anchors[lc(l.b)];
      if (!fa || !fb) return;
      var a = fa(), z = fb(), d = z.clone().sub(a), gap = .75, L = Math.max(.1, d.length() - 2 * gap);
      var s = a.clone().add(d.clone().setLength(gap)), arr = new T.Group(), m = mat('#8a909c');
      arr.add(at(cyl(.035, L - .2, m, 12), 0, (L - .2) / 2, 0)); arr.add(at(mesh(new T.ConeGeometry(.11, .24, 18), m), 0, L - .12, 0));
      arr.position.copy(s); arr.quaternion.setFromUnitVectors(new T.Vector3(0, 1, 0), d.clone().normalize()); root.add(arr);
    });
    var ab = new T.Box3().setFromObject(root), y0 = ab.isEmpty() ? 0 : ab.min.y;
    if (sp.ground === 'plate') {
      var p = b.plate, px = p ? p.x + p.g.position.x : 0, pz = p ? p.z + p.g.position.z : 0;
      root.add(at(box(p ? p.w : ab.max.x - ab.min.x + 1.6, .16, p ? p.d : ab.max.z - ab.min.z + 1.6, '#f1f1ed'), px, y0 - .08, pz));
    }
    if (sp.ground !== 'none') { var sh = new T.Mesh(new T.PlaneGeometry(80, 80), new T.ShadowMaterial({ opacity: .16 })); sh.rotation.x = -Math.PI / 2; sh.position.y = y0 - (sp.ground === 'plate' ? .161 : .001); sh.receiveShadow = true; root.add(sh); }
    var R = this.R, sc = this.sun.shadow.camera;
    sc.left = sc.bottom = -R * 1.6; sc.right = sc.top = R * 1.6; sc.far = 80 + R * 4; sc.updateProjectionMatrix();
    this.sun.position.set(R * 1.6, R * 3, R * 2);
    this.packets = [];
  };
  M.size = function () {
    var w = this.stage.clientWidth, h = this.stage.clientHeight;
    if (!w || !h) return;
    this.gl.setSize(w, h, false);
    this.cam.aspect = w / h;
    this.fit();
  };
  M.fit = function () {
    var iso = this.spec.camera === 'iso', cam = this.cam;
    cam.fov = iso ? 12 : 30;
    var half = T.MathUtils.degToRad(cam.fov / 2), asp = Math.min(1, cam.aspect || 1);
    var dist = this.R / Math.sin(half) / Math.max(.62, asp) * .92;
    var dir = (iso ? new T.Vector3(1, .82, 1) : new T.Vector3(1, .72, 1.3)).normalize();
    cam.near = dist / 50; cam.far = dist * 4;
    if (!this.placed) { cam.position.copy(this.center).add(dir.multiplyScalar(dist)); if (this.ctl) this.ctl.target.copy(this.center); else cam.lookAt(this.center); this.placed = true; }
    else { var off = cam.position.clone().sub(this.ctl ? this.ctl.target : this.center).setLength(dist); cam.position.copy((this.ctl ? this.ctl.target : this.center).clone().add(off)); }
    cam.updateProjectionMatrix();
    if (this.ctl) this.ctl.update();
  };
  function pathBetween(links, a, b) {
    var q = [[lc(a)]], seen = {}; seen[lc(a)] = 1;
    while (q.length) {
      var p = q.shift(), last = p[p.length - 1];
      if (last === lc(b)) return p;
      for (var i = 0; i < links.length; i++) { var nx = lc(links[i].a) === last ? lc(links[i].b) : null; if (nx && !seen[nx]) { seen[nx] = 1; q.push(p.concat(nx)); } }
    }
    return [lc(a), lc(b)];
  }
  function byName(parts, n) { n = lc(n); for (var i = 0; i < parts.length; i++) if (lc(parts[i].name) === n) return parts[i]; return null; }
  /* the state after step k: where every part goes, which packets run */
  M.set = function (k) {
    this.k = k;
    if (this.out) this.out.textContent = this.n ? k + ' / ' + this.n : '';
    if (!this.gl) return;
    var self = this, b = this.b, parts = b.parts, sp = this.spec;
    parts.forEach(function (p) { p.to.copy(p.base); p.opTo = 1; p.noteOn = 0; });
    this.packets.forEach(function (p) { self.root.remove(p.obj); p.obj.geometry.dispose(); p.obj.material.dispose(); });
    this.packets = [];
    this.spin = this.userSpin != null ? this.userSpin : sp.spin !== 'off';
    this.goal = this.center.clone(); this.zoom = 1;
    (sp.steps || []).slice(0, k).forEach(function (st) {
      if (st.op === 'explode') parts.forEach(function (p) { p.to.y = p.base.y + p.lvl * p.gap; });
      if (st.op === 'lift') { var p = byName(parts, st.a); if (p) { parts.forEach(function (q) { if (q !== p && q.mats.length) q.opTo = .28; }); p.to.z = p.base.z + 1.3; p.opTo = 1; p.noteOn = 1; } }
      if (st.op === 'spin') self.spin = !self.spin;
      if (st.op === 'focus') { var a = b.anchors[lc(st.a)] || (byName(parts, st.a) && function () { var q = byName(parts, st.a); return new T.Box3().setFromObject(q.obj).getCenter(new T.Vector3()); }); if (a) { self.goal = a(); self.zoom = 1.7; } }
      if (st.op === 'packet') {
        var pts = pathBetween(sp.links || [], st.a, st.b).map(function (n) { return b.anchors[n] ? b.anchors[n]() : null; }).filter(Boolean);
        if (pts.length > 1) { var o = ball(.13, glow('#ffb400', .8)); o.castShadow = false; self.root.add(o); self.packets.push({ obj: o, pts: pts, t0: performance.now() }); }
      }
    });
    this.spinLabel();
  };
  /* jump to the state (no tween) */
  M.snap = function () {
    if (!this.gl) return;
    this.b.parts.forEach(function (p) {
      p.obj.position.copy(p.to); p.op = p.opTo; p.mats.forEach(function (m) { m.opacity = p.op; });
      if (p.note) { var s = p.note.userData.base, g = p.noteOn; p.note.scale.set(s.x * g, s.y * g, 1); }
    });
    if (this.ctl) this.ctl.target.copy(this.goal);
    this.cam.zoom = this.zoom; this.cam.updateProjectionMatrix();
    this.packets.forEach(function (p) { p.obj.position.copy(p.pts[p.pts.length - 1]); });
  };
  M.tick = function (now, dt) {
    var f = 1 - Math.exp(-dt * 6);
    if (this.ctl) {
      this.ctl.autoRotate = this.spin && !reduce; this.ctl.autoRotateSpeed = this.spec.spin === 'on' ? 2 : .9;
      this.ctl.target.lerp(this.goal, f); this.ctl.update();
    }
    this.cam.zoom += (this.zoom - this.cam.zoom) * f; this.cam.updateProjectionMatrix();
    this.b.parts.forEach(function (p) {
      p.obj.position.lerp(p.to, f);
      p.op += (p.opTo - p.op) * f; p.mats.forEach(function (m) { m.opacity = p.op; });
      if (p.note) { var s = p.note.userData.base, g = p.noteOn; p.note.scale.x += (s.x * g - p.note.scale.x) * f; p.note.scale.y += (s.y * g - p.note.scale.y) * f; }
    });
    this.packets.forEach(function (p) {
      var per = 1600 * (p.pts.length - 1), u = reduce ? 1 : (Math.max(0, now - p.t0) % per) / per, seg = p.pts.length - 1, x = u * seg, i = Math.max(0, Math.min(seg - 1, Math.floor(x)));
      p.obj.position.copy(p.pts[i].clone().lerp(p.pts[i + 1], x - i));
    });
    this.render();
  };
  M.render = function () { this.gl.render(this.scene, this.cam); };

  /* a slide: alive while it is the current slide; steps follow its builds */
  M.markK = function () { var k = 0; this.marks.forEach(function (m) { if (m.classList.contains('is-visible')) k++; }); return k; };
  M.slideMode = function () {
    var self = this, slide = this.slide, timer = 0;
    var overview = function () { return self.deck && self.deck.classList.contains('si-overview'); };
    var sync = function () {
      var now = slide.classList.contains('si-current') && !overview(), k = overview() ? self.n : self.markK();
      if (now) { clearTimeout(timer); if (!self.gl) { self.k = k; self.live(); } else if (k !== self.k) self.set(k); }
      else if (self.gl && !timer) timer = setTimeout(function () { timer = 0; if (!slide.classList.contains('si-current')) self.kill(); }, 900);
      self.k = k;
    };
    var mo = new MutationObserver(sync);
    mo.observe(slide, { attributes: true, attributeFilter: ['class'] });
    this.marks.forEach(function (m) { mo.observe(m, { attributes: true, attributeFilter: ['class'] }); });
    if (this.deck) mo.observe(this.deck, { attributes: true, attributeFilter: ['class'] });
    sync();
  };
  /* a page: alive once in view; the steps play once, then ← → and Play */
  M.pageMode = function () {
    var self = this;
    if (this.fig.hasAttribute('data-m3d-nav')) this.nav();
    this.k = this.n;
    if (!window.IntersectionObserver) { this.live(); return; }
    var first = true;
    new IntersectionObserver(function (es) {
      if (!es.some(function (e) { return e.isIntersecting; })) return;
      self.live();
      if (first && self.n && !reduce) { first = false; self.set(0); self.snap(); self.auto(900); }
      first = false;
    }, { threshold: .3 }).observe(this.fig);
  };
  M.auto = function (wait) {
    var self = this;
    this.halt();
    if (this.playBtn) this.playBtn.setAttribute('aria-pressed', 'true');
    var next = function () { if (self.k >= self.n) { self.halt(); return; } self.set(self.k + 1); self.timer = setTimeout(next, 1800); };
    this.timer = setTimeout(next, wait || 0);
  };
  M.halt = function () { clearTimeout(this.timer); this.timer = 0; if (this.playBtn) this.playBtn.setAttribute('aria-pressed', 'false'); };
  /* the Rotate/Stop HUD: shows on hover or tap, hides 5 s after the last move */
  M.hud = function () {
    var self = this, h = document.createElement('div'), t = 0;
    h.className = 'si-m3d-hud';
    h.setAttribute('data-at', this.spec.controls);
    h.innerHTML = '<button type="button" aria-label="Stop rotating"></button>';
    var btn = this.hudBtn = h.querySelector('button');
    this.stage.appendChild(h);
    var hide = function () { h.classList.remove('is-on'); };
    var show = function () { self.spinLabel(); h.classList.add('is-on'); clearTimeout(t); t = setTimeout(hide, 5000); };
    ['pointermove', 'pointerdown', 'focusin'].forEach(function (e) { self.stage.addEventListener(e, show); });
    this.stage.addEventListener('pointerleave', function (e) { if (e.pointerType === 'mouse') { clearTimeout(t); t = setTimeout(hide, 1200); } });
    ['click', 'pointerdown', 'mousedown', 'touchstart'].forEach(function (e) { btn.addEventListener(e, function (ev) { ev.stopPropagation(); }); });
    btn.addEventListener('click', function () { self.toggleSpin(); show(); });
  };
  M.toggleSpin = function () { this.userSpin = !this.spin; this.spin = this.userSpin; this.spinLabel(); };
  M.spinLabel = function () {
    if (!this.hudBtn) return;
    var on = this.spin && !reduce;
    this.hudBtn.textContent = on ? '\u275A\u275A Stop' : '\u25B6 Rotate';
    this.hudBtn.setAttribute('aria-label', on ? 'Stop rotating' : 'Rotate');
  };
  M.nav = function () {
    var self = this, nav = document.createElement('div');
    nav.className = 'si-m3d-nav';
    nav.innerHTML = '<button type="button" data-a="prev" aria-label="Previous step">←</button><output aria-live="polite"></output><button type="button" data-a="next" aria-label="Next step">→</button><button type="button" data-a="play" aria-pressed="false">Play</button><button type="button" data-a="spin">Spin</button>';
    this.fig.appendChild(nav);
    this.out = nav.querySelector('output');
    this.playBtn = nav.querySelector('[data-a="play"]');
    nav.addEventListener('click', function (e) {
      var b = e.target.closest('button');
      if (!b) return;
      var a = b.getAttribute('data-a');
      if (a === 'spin') { self.toggleSpin(); return; }
      if (a === 'play') { if (self.timer) { self.halt(); return; } if (self.k >= self.n) self.set(0); self.auto(200); return; }
      self.halt();
      if (a === 'next' && self.k < self.n) self.set(self.k + 1);
      if (a === 'prev' && self.k > 0) self.set(self.k - 1);
    });
    this.out.textContent = this.n + ' / ' + this.n;
  };

  /* one loop for every live model */
  var live = [], running = false, last = 0;
  function loop() {
    if (running) return;
    running = true;
    last = performance.now();
    requestAnimationFrame(function frame(now) {
      if (!live.length) { running = false; return; }
      var dt = Math.min(.05, Math.max(0, (now - last) / 1000)); last = now;
      live.forEach(function (m) { m.tick(now, dt); });
      requestAnimationFrame(frame);
    });
  }
  function start() {
    Array.prototype.forEach.call(document.querySelectorAll('.si-m3d[data-m3d]'), function (f) { if (!f.siModel3D) f.siModel3D = new Model(f); });
  }
  document.addEventListener('si-patched', start); /* SI.patch brought new figures */
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', start); else start();
})();
