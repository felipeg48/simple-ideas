/* Greeting cards (RULES §44): each occasion's motion on the front's canvas
   (snow, bats, confetti, fireworks, leaves, petals, stars, sparkles,
   hearts, bubbles, balloons), the
   card opening on a click (a page; on a slide opening is a build step), and
   the printed sides: ?si-fold prints the fold layout whatever print: says. */
(function () {
  if (window.siGreeting) return;
  window.siGreeting = true;
  var still = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  var root = document.documentElement;
  if (/[?&]si-fold\b/.test(location.search)) root.setAttribute('data-si-print', 'fold');
  if (root.getAttribute('data-si-print') === 'fold') {
    var st = document.createElement('style');
    st.textContent = '@page{size:210mm 297mm;margin:0}';
    document.head.appendChild(st);
  }
  function rnd(a, b) { return a + Math.random() * (b - a); }
  function pick(a) { return a[Math.floor(Math.random() * a.length)]; }

  /* each motion: how many, how one starts (y given: anywhere on the card,
     for the first frame), how it moves (false: it left), how it is drawn */
  var kinds = {
    christmas: { n: 70, make: function (W, H, y) { return { x: rnd(0, W), y: y == null ? rnd(-H * .2, 0) : y, r: rnd(.8, 2.6) * W / 500, v: rnd(.25, .7), ph: rnd(0, 6) }; },
      step: function (p, W, H, t) { p.y += p.v; p.x += Math.sin(t / 900 + p.ph) * .3; return p.y < H + 4; },
      draw: function (g, p) { g.globalAlpha = .85; g.fillStyle = '#ffffff'; g.beginPath(); g.arc(p.x, p.y, p.r, 0, 7); g.fill(); } },
    halloween: { n: 7, make: function (W, H, y) { return { x: y == null ? rnd(-W * .3, -10) : rnd(0, W), y: rnd(H * .08, H * .55), s: rnd(5, 10) * W / 500, v: rnd(.5, 1.1), ph: rnd(0, 6) }; },
      step: function (p, W) { p.x += p.v; p.y += Math.sin(p.x / 40 + p.ph) * .35; return p.x < W + 30; },
      draw: function (g, p, t) { var f = Math.sin(t / 90 + p.ph) * p.s * .6, s = p.s; g.globalAlpha = 1; g.fillStyle = '#0a0610';
        g.beginPath(); g.moveTo(p.x, p.y); g.quadraticCurveTo(p.x - s, p.y - f - s * .3, p.x - s * 2, p.y - f); g.quadraticCurveTo(p.x - s, p.y - f * .2 + s * .3, p.x, p.y + s * .3);
        g.quadraticCurveTo(p.x + s, p.y - f * .2 + s * .3, p.x + s * 2, p.y - f); g.quadraticCurveTo(p.x + s, p.y - f - s * .3, p.x, p.y); g.fill(); } },
    birthday: { n: 60, make: function (W, H, y) { var k = W / 500; return { x: rnd(0, W), y: y == null ? rnd(-H * .2, 0) : y, w: rnd(4, 8) * k, h: rnd(2, 4) * k, v: rnd(.6, 1.4), a: rnd(0, 6), va: rnd(-.08, .08), col: pick(['#ff5c6c', '#ffc93c', '#4a7bd1', '#3fbf8f', '#b06bd6']) }; },
      step: function (p, W, H) { p.y += p.v; p.a += p.va; p.x += Math.sin(p.a) * .4; return p.y < H + 8; },
      draw: function (g, p) { g.globalAlpha = 1; g.save(); g.translate(p.x, p.y); g.rotate(p.a); g.scale(1, Math.cos(p.a * 2)); g.fillStyle = p.col; g.fillRect(-p.w / 2, -p.h / 2, p.w, p.h); g.restore(); } },
    thanks: { n: 16, make: function (W, H, y) { return { x: rnd(0, W), y: y == null ? rnd(-H * .2, 0) : y, s: rnd(4, 8) * W / 500, v: rnd(.35, .8), a: rnd(0, 6), ph: rnd(0, 6), col: pick(['#e7a43c', '#c9622a', '#d98b2b', '#9bb08a']) }; },
      step: function (p, W, H, t) { p.y += p.v; p.x += Math.sin(t / 700 + p.ph) * .7; p.a += .02; return p.y < H + 10; },
      draw: function (g, p) { g.globalAlpha = .95; g.save(); g.translate(p.x, p.y); g.rotate(p.a); g.fillStyle = p.col; g.beginPath(); g.ellipse(0, 0, p.s, p.s / 2.2, 0, 0, 7); g.fill(); g.restore(); } },
    wedding: { n: 26, make: function (W, H, y) { return { x: y == null ? rnd(-W * .3, W) : rnd(0, W), y: y == null ? rnd(-H * .2, 0) : y, s: rnd(3, 6) * W / 500, v: rnd(.3, .6), a: rnd(0, 6), col: pick(['#e7b9bf', '#f2cfd3', '#d99aa3', '#ffffff']) }; },
      step: function (p, W, H) { p.y += p.v; p.x += .35; p.a += .015; return p.y < H + 8 && p.x < W + 8; },
      draw: function (g, p) { g.globalAlpha = .9; g.save(); g.translate(p.x, p.y); g.rotate(p.a); g.fillStyle = p.col; g.beginPath(); g.ellipse(0, 0, p.s, p.s / 1.8, 0, 0, 7); g.fill(); g.restore(); } },
    baby: { n: 22, make: function (W, H) { return { x: rnd(0, W * .6), y: rnd(0, H * .55), s: rnd(2, 4.5) * W / 500, ph: rnd(0, 6), sp: rnd(600, 1400) }; },
      step: function () { return true; },
      draw: function (g, p, t) { var k = .35 + .65 * Math.abs(Math.sin(t / p.sp + p.ph)), s = p.s * k; g.globalAlpha = k; g.fillStyle = '#f5c45e';
        g.beginPath(); g.moveTo(p.x, p.y - s * 2); g.lineTo(p.x + s * .5, p.y - s * .5); g.lineTo(p.x + s * 2, p.y); g.lineTo(p.x + s * .5, p.y + s * .5); g.lineTo(p.x, p.y + s * 2); g.lineTo(p.x - s * .5, p.y + s * .5); g.lineTo(p.x - s * 2, p.y); g.lineTo(p.x - s * .5, p.y - s * .5); g.fill(); } },
    graduation: { n: 40, make: function (W, H, y) { return { x: rnd(0, W), y: y == null ? H + rnd(0, 20) : y, r: rnd(.8, 2.2) * W / 500, v: rnd(.2, .55) }; },
      step: function (p) { p.y -= p.v; return p.y > -6; },
      draw: function (g, p, t, H) { g.globalAlpha = Math.max(0, Math.min(1, p.y / H)) * .9; g.fillStyle = '#d7b24a'; g.beginPath(); g.arc(p.x, p.y, p.r, 0, 7); g.fill(); } },
    valentine: { n: 18, make: function (W, H, y) { return { x: rnd(0, W * .6), y: y == null ? H + rnd(0, 20) : y, s: rnd(3, 7) * W / 500, v: rnd(.3, .7), ph: rnd(0, 6), col: pick(['#ff8fa8', '#f7c6d0', '#ffffff', '#e4577a']) }; },
      step: function (p, W, H, t) { p.y -= p.v; p.x += Math.sin(t / 800 + p.ph) * .3; return p.y > -10; },
      draw: function (g, p, t, H) { var s = p.s; g.globalAlpha = Math.max(0, Math.min(1, p.y / H)) * .9; g.fillStyle = p.col; g.beginPath(); g.moveTo(p.x, p.y + s);
        g.bezierCurveTo(p.x - s * 1.6, p.y - s * .2, p.x - s * .8, p.y - s * 1.4, p.x, p.y - s * .5); g.bezierCurveTo(p.x + s * .8, p.y - s * 1.4, p.x + s * 1.6, p.y - s * .2, p.x, p.y + s); g.fill(); } },
    'get-well': { n: 20, make: function (W, H, y) { return { x: rnd(0, W * .6), y: y == null ? H + rnd(0, 20) : y, r: rnd(3, 9) * W / 500, v: rnd(.2, .45), ph: rnd(0, 6) }; },
      step: function (p, W, H, t) { p.y -= p.v; p.x += Math.sin(t / 1100 + p.ph) * .25; return p.y > -12; },
      draw: function (g, p, t, H) { g.globalAlpha = Math.max(0, Math.min(1, p.y / H)) * .7; g.strokeStyle = '#f2a33a'; g.lineWidth = 1.2; g.beginPath(); g.arc(p.x, p.y, p.r, 0, 7); g.stroke(); } },
    farewell: { n: 9, make: function (W, H, y) { return { x: rnd(0, W * .6), y: y == null ? H + rnd(10, 60) : y, r: rnd(7, 12) * W / 500, v: rnd(.35, .6), ph: rnd(0, 6), col: pick(['#f2b84b', '#9cc5c9', '#e98a6b', '#f2ede4']) }; },
      step: function (p, W, H, t) { p.y -= p.v; p.x += Math.sin(t / 1000 + p.ph) * .2; return p.y > -p.r * 6; },
      draw: function (g, p) { g.globalAlpha = .9; g.strokeStyle = 'rgba(242,237,228,.5)'; g.lineWidth = 1; g.beginPath(); g.moveTo(p.x, p.y + p.r * 1.2); g.quadraticCurveTo(p.x - p.r * .4, p.y + p.r * 2.5, p.x, p.y + p.r * 3.8); g.stroke();
        g.fillStyle = p.col; g.beginPath(); g.ellipse(p.x, p.y, p.r * .85, p.r * 1.1, 0, 0, 7); g.fill(); } }
  };

  function burst(c) {
    var x = rnd(c.W * .1, c.W * .55), y = rnd(c.H * .12, c.H * .45), col = pick(['#ffd36b', '#8fc2ff', '#fff1c9', '#ff9db0', '#b9f2c5']), n = 44, k = c.W / 500;
    for (var i = 0; i < n; i++) { var a = i / n * Math.PI * 2 + rnd(-.05, .05), v = rnd(2.2, 3.4) * k; c.ps.push({ x: x, y: y, vx: Math.cos(a) * v, vy: Math.sin(a) * v, life: 1, col: col }); }
  }

  function draw(c, t) {
    var g = c.g;
    g.clearRect(0, 0, c.W, c.H);
    if (c.k === 'new-year') {
      /* a spark: a bright head and a short tail along its way, added light */
      var k = c.W / 500;
      g.globalCompositeOperation = 'lighter'; g.lineCap = 'round';
      c.ps.forEach(function (p) {
        g.globalAlpha = Math.max(0, Math.min(1, p.life * 1.4)); g.strokeStyle = g.fillStyle = p.col;
        g.lineWidth = 1.8 * k; g.beginPath(); g.moveTo(p.x - p.vx * 4, p.y - p.vy * 4); g.lineTo(p.x, p.y); g.stroke();
        g.beginPath(); g.arc(p.x, p.y, 2.2 * k, 0, 7); g.fill();
      });
      g.globalCompositeOperation = 'source-over';
    } else {
      var K = kinds[c.k];
      c.ps.forEach(function (p) { K.draw(g, p, t, c.H); });
    }
    g.globalAlpha = 1;
  }

  function move(c, t) {
    if (c.k === 'new-year') {
      if (Math.random() < .03 || !c.ps.length) burst(c);
      c.ps = c.ps.filter(function (p) { p.x += p.vx; p.y += p.vy; p.vx *= .955; p.vy = p.vy * .955 + .02 * c.W / 500; p.life -= .011; return p.life > 0; });
      return;
    }
    var K = kinds[c.k];
    c.ps = c.ps.filter(function (p) { return K.step(p, c.W, c.H, t); });
    while (c.ps.length < K.n) c.ps.push(K.make(c.W, c.H));
  }

  var cards = [];
  function start(fig) {
    if (fig.siGreeting) return;
    fig.siGreeting = true;
    var leaf = fig.querySelector('.si-gc-leaf'), btn = fig.querySelector('.si-gc-open');
    if (!fig.hasAttribute('data-step') && leaf) { /* a page: a click opens and closes it */
      var toggle = function () {
        var open = fig.classList.toggle('is-open');
        leaf.setAttribute('aria-pressed', open ? 'true' : 'false');
        if (btn) btn.textContent = open ? btn.getAttribute('data-close') : btn.getAttribute('data-open');
      };
      leaf.addEventListener('click', toggle);
      leaf.addEventListener('keydown', function (e) { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); toggle(); } });
      if (btn) btn.addEventListener('click', toggle);
      Array.prototype.forEach.call(fig.querySelectorAll('.si-gc-qr a'), function (a) { a.addEventListener('click', function (e) { e.stopPropagation(); }); });
    }
    var cv = fig.querySelector('.si-gc-sky'), k = fig.getAttribute('data-occasion');
    if (!cv || (!kinds[k] && k !== 'new-year')) return;
    var c = { fig: fig, cv: cv, g: cv.getContext('2d'), k: k, ps: [], W: 0, H: 0, on: true };
    var size = function () {
      var r = cv.getBoundingClientRect(), d = window.devicePixelRatio || 1;
      if (!r.width) return;
      c.W = r.width; c.H = r.height; cv.width = Math.round(r.width * d); cv.height = Math.round(r.height * d);
      c.g.setTransform(d, 0, 0, d, 0, 0);
      c.ps = [];
      if (k === 'new-year') { burst(c); burst(c); c.ps.forEach(function (p) { for (var i = 0; i < 14; i++) { p.x += p.vx; p.y += p.vy; p.vx *= .955; p.vy *= .955; } p.life = .8; }); }
      else for (var i = 0; i < kinds[k].n; i++) c.ps.push(kinds[k].make(c.W, c.H, rnd(0, c.H)));
      draw(c, performance.now());
    };
    if (window.ResizeObserver) new ResizeObserver(size).observe(cv); else size();
    if (window.IntersectionObserver) new IntersectionObserver(function (es) { c.on = es[0].isIntersecting; }).observe(fig);
    cards.push(c);
  }

  /* the motions move in 60 Hz steps of the page's clock: as fast on a 120 Hz
     screen, and in step when si build films the card on a slowed clock */
  var last = 0, acc = 0;
  function tick(t) {
    acc = Math.min(acc + (last ? t - last : 16.7), 5 * 16.7);
    last = t;
    var n = 0;
    while (acc >= 16.7) { acc -= 16.7; n++; }
    cards.forEach(function (c) { if (c.on && c.W) { for (var i = 0; i < n; i++) move(c, t); if (n) draw(c, t); } });
    requestAnimationFrame(tick);
  }
  function all() { Array.prototype.forEach.call(document.querySelectorAll('.si-gc'), start); }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', all); else all();
  var printing = location.hash === '#print' || /[?&]si-handout=/.test(location.search);
  if (!still && !printing) requestAnimationFrame(tick);
})();
