/* <!-- arrange: NAME [· one by one] --> (render/arrange.go): a list laid out
   as cards in one of twelve arrangements. Each item gets its place as CSS
   properties (x, y, z in cqi/cqb; rotations; scale), so the box reflows.
   The items start as a stack and move into place: on a slide when its build
   step shows (one item per step with "one by one"), in a page once when it
   is scrolled into view. An item written all in bold is the highlight. */
(function () {
'use strict';
/* thumbnails and handouts get the placed cards at once; films (headless, si-still) keep the motion */
var still = /si-view=thumb|si-handout=/.test(location.search);
/* where item i of n goes for arrangement k */
function place(k, i, n) {
  var m = (n - 1) / 2, c = i - m, p = { zi: i + 1 };
  switch (k) {
    case 'fan': p.o = '50% 190%'; p.rz = c * Math.min(13, 64 / n); p.y = 4; p.w = 21; break;
    case 'stairs': var st = Math.min(20, 74 / n); p.x = c * st; p.y = -c * st * .9; p.w = Math.min(20, 64 / n); break;
    case 'spiral':
      /* the golden rectangle: a square cut off each turn (left, top, right, bottom) */
      var R = { x: 0, y: 0, w: 1.618, h: 1 }, sq;
      for (var j = 0; j <= i; j++) {
        var d = j % 4;
        if (d === 0) { sq = { x: R.x, y: R.y, s: R.h }; R = { x: R.x + R.h, y: R.y, w: R.w - R.h, h: R.h }; }
        else if (d === 1) { sq = { x: R.x, y: R.y, s: R.w }; R = { x: R.x, y: R.y + R.w, w: R.w, h: R.h - R.w }; }
        else if (d === 2) { sq = { x: R.x + R.w - R.h, y: R.y, s: R.h }; R = { x: R.x, y: R.y, w: R.w - R.h, h: R.h }; }
        else { sq = { x: R.x, y: R.y + R.h - R.w, s: R.w }; R = { x: R.x, y: R.y, w: R.w, h: R.h - R.w }; }
      }
      var u = 74 / 1.618; /* cqi per unit; the box is 16:10, so 1cqi = 1.6cqb */
      p.w = sq.s * u * .9; p.ar = 1; p.x = (sq.x + sq.s / 2 - .809) * u; p.y = (sq.y + sq.s / 2 - .5) * u * 1.6; break;
    case 'iso': p.rx = 58; p.rz = -45; p.y = -c * Math.min(14, 56 / n) + 6; p.w = 30; p.zi = n - i; break;
    case 'zigzag': var zs = Math.min(18, 80 / n); p.x = c * zs; p.y = (i % 2 ? 16 : -16); p.w = Math.min(19, 70 / n); break;
    case 'ring':
      p.w = Math.min(15, 100 / n); p.ar = 1;
      if (i === 0) { p.zi = n + 1; p.s = 1.25; break; }
      var a = ((i - 1) / (n - 1)) * 2 * Math.PI - Math.PI / 2; p.x = Math.cos(a) * 30; p.y = Math.sin(a) * 36; p.s = .85; break;
    case 'flip': p.o = '0% 50%'; p.ry = -(n - 1 - i) * Math.min(40, 165 / Math.max(1, n - 1)); p.w = 28; p.x = 14; p.zi = p.ry < -90 ? n - i : i + 1; p.back = p.ry < -90; break;
    case 'ripple':
      var cols = Math.ceil(Math.sqrt(n * 1.6)), rows = Math.ceil(n / cols), cx = i % cols, cy = Math.floor(i / cols),
        gx = 80 / cols, gy = 80 / rows, dx = cx - (cols - 1) / 2, dy = cy - (rows - 1) / 2;
      p.x = dx * gx; p.y = dy * gy; p.w = Math.min(gx, gy / 1.6) * .7; p.d = Math.sqrt(dx * dx + dy * dy) * 110; break;
    case 'tunnel': p.s = Math.pow(.74, i); p.w = 76; p.op = 1 - i * .06; break;
    case 'fold': var fw = Math.min(17, 82 / n); p.w = fw; p.x = c * fw * .86; p.ry = (i % 2 ? -32 : 32); p.ar = .45; break;
    case 'blinds': var bw = 84 / n; p.w = bw * .92; p.x = c * bw; p.ar = p.w / 50; break;
    case 'fall':
      var fc = Math.ceil(Math.sqrt(n * 1.6)), fr = Math.ceil(n / fc), ix = i % fc, iy = Math.floor(i / fc), sx = 76 / fc, sy = 80 / fr;
      p.x = (ix - (fc - 1) / 2) * sx; p.y = (iy - (fr - 1) / 2) * sy; p.w = Math.min(sx, sy / 1.6) * .82; p.d = (fr - 1 - iy) * 160 + ix * 70; break;
  }
  return p;
}
/* where it waits before it moves */
function start(k, i, n) {
  if (k === 'fall') return { y: -90, op: 0 };
  if (k === 'blinds') return { ry: 90, op: .2 };
  if (k === 'ripple') return { s: .2, op: .3 };
  if (k === 'tunnel') return { s: .15, op: 0 };
  return { rz: (i - (n - 1) / 2) * 2.5, y: -i * .6, s: .85 };
}
var VARS = ['x', 'y', 'z', 'rx', 'ry', 'rz', 's', 'op'];
function apply(li, p, at, up) {
  VARS.forEach(function (v) { li.style.setProperty('--' + v, p[v] == null ? (v === 's' || v === 'op' ? 1 : 0) : p[v]); });
  li.style.setProperty('--o', at.o || '50% 50%');
  li.style.setProperty('--zi', at.zi + (up || 0));
}
function Arrange(ul) {
  var self = this;
  this.ul = ul; this.k = ul.getAttribute('data-arrange');
  this.items = [].filter.call(ul.children, function (li) { return li.tagName === 'LI'; });
  this.n = this.items.length;
  this.each = ul.hasAttribute('data-arrange-each');
  this.places = this.items.map(function (li, i) {
    var p = place(self.k, i, self.n), b = li.querySelector('strong');
    li.style.setProperty('--w', p.w + 'cqi');
    if (p.ar) li.style.setProperty('--ar', p.ar);
    if (b && b.textContent.trim() === li.textContent.trim()) li.classList.add('si-ar-hl');
    return p;
  });
  ul.classList.add('is-live');
  if (still) ul.classList.add('is-still');
  this.show(still ? this.n : 0, true);
  if (still) return;
  var slide = ul.closest('.si-slide');
  if (slide) this.slideMode(slide); else this.pageMode();
}
var A = Arrange.prototype;
/* k items in place, the rest on the stack */
A.show = function (k, now) {
  var self = this;
  if (k === this.shown) return;
  this.shown = k;
  this.ul.classList.toggle('is-on', k > 0);
  this.items.forEach(function (li, i) {
    var p = self.places[i], on = i < k;
    li.style.setProperty('--d', now || !on ? '0ms' : (self.each ? 0 : (p.d != null ? p.d : i * 70)) + 'ms');
    apply(li, on ? p : start(self.k, i, self.n), p, on ? self.n : 0);
    li.classList.toggle('si-ar-back', on && !!p.back);
  });
};
A.slideMode = function (slide) {
  var self = this, want = (this.ul.getAttribute('data-arrange-steps') || '').split(' '), deck = document.querySelector('.si-deck');
  var marks = [].filter.call(slide.querySelectorAll('.si-arrange-mark'), function (m) { return want.indexOf(m.getAttribute('data-step')) >= 0; });
  var sync = function () {
    var ov = deck && deck.classList.contains('si-overview'), k = 0;
    marks.forEach(function (m) { if (m.classList.contains('is-visible')) k++; });
    if (ov) k = marks.length;
    self.show(self.each ? Math.min(self.n, k) : (k ? self.n : 0));
  };
  var mo = new MutationObserver(sync);
  marks.forEach(function (m) { mo.observe(m, { attributes: true, attributeFilter: ['class'] }); });
  if (deck) mo.observe(deck, { attributes: true, attributeFilter: ['class'] });
  sync();
};
A.pageMode = function () {
  var self = this;
  if (!window.IntersectionObserver) { this.show(this.n, true); return; }
  var io = new IntersectionObserver(function (es) {
    if (!es.some(function (e) { return e.isIntersecting; })) return;
    io.disconnect();
    setTimeout(function () { self.show(self.n); }, 250);
  }, { threshold: .35 });
  io.observe(this.ul);
};
function startAll() { [].forEach.call(document.querySelectorAll('ul.si-arrange,ol.si-arrange'), function (ul) { if (!ul._si) ul._si = new Arrange(ul); }); }
document.addEventListener('si-patched', startAll); /* SI.patch brought new lists */
if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', startAll); else startAll();
})();
