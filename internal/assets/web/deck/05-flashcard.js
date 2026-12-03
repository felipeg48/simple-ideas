  /* ---------- flash cards on a slide (RULES §41): turning a card is a build
   * step; a click on the card or its button takes the deck to that step (or
   * back one when it is the latest) ---------- */
  deck.addEventListener('click', function (e) {
    var t = e.target.closest('.si-slide.si-current .si-fc, .si-slide.si-current .si-fc-turn');
    if (!t || role || deck.classList.contains('si-overview')) return;
    var c = t.classList.contains('si-fc') ? t : t.parentNode.querySelector('.si-fc');
    if (!c) return;
    e.stopPropagation();
    if (c.classList.contains('si-fc-cloze')) { forward(); return; }
    var k = +c.getAttribute('data-step');
    if (!k) return;
    if (k > step) go(cur, k); else if (k === step) backward();
  });
