// Transcript pages (RULES §45): a time plays the audio from there; the line
// being heard is marked; a "Dates" item that starts with a date gets an .ics.
(() => {
  const audio = document.querySelector('.si-tr-player audio');
  const lines = [...document.querySelectorAll('.si-doc-body p > .si-tr-time:first-child')].map(b => [+b.dataset.t, b.parentElement]);
  document.addEventListener('click', e => {
    const b = e.target.closest('.si-tr-time');
    if (!b || !audio) return;
    audio.currentTime = +b.dataset.t;
    audio.play();
  });
  if (audio) {
    let now = null;
    audio.addEventListener('timeupdate', () => {
      let cur = null, best = -1;
      for (const [t, p] of lines) if (t <= audio.currentTime && t >= best) { best = t; cur = p; } // ties: the later line, the transcript's
      if (cur === now) return;
      now?.classList.remove('si-tr-now');
      cur?.classList.add('si-tr-now');
      now = cur;
    });
  }
  const dates = [...document.querySelectorAll('.si-doc-body h2')].find(h => /^dates\b/i.test(h.textContent.trim()));
  const list = dates?.nextElementSibling;
  if (!list || !/^(UL|OL)$/.test(list.tagName)) return;
  const esc = s => s.replace(/[\;,]/g, m => '\\' + m);
  for (const li of list.children) {
    const m = li.textContent.trim().match(/^(\d{4})-(\d{2})-(\d{2})\s+(.*)$/);
    if (!m) continue;
    const btn = document.createElement('button');
    btn.type = 'button'; btn.className = 'si-tr-ics'; btn.textContent = '+ Calendar';
    btn.title = 'Download an .ics event for this date';
    btn.onclick = () => {
      const d = m[1] + m[2] + m[3], next = new Date(Date.UTC(+m[1], m[2] - 1, +m[3] + 1)).toISOString().slice(0, 10).replace(/-/g, '');
      const ics = ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//si//transcript//EN', 'BEGIN:VEVENT',
        'UID:' + d + '-' + Math.random().toString(36).slice(2) + '@si', 'DTSTAMP:' + new Date().toISOString().replace(/[-:]/g, '').slice(0, 15) + 'Z',
        'DTSTART;VALUE=DATE:' + d, 'DTEND;VALUE=DATE:' + next, 'SUMMARY:' + esc(m[4]), 'DESCRIPTION:' + esc(document.title), 'END:VEVENT', 'END:VCALENDAR'].join('\r\n');
      const a = document.createElement('a');
      a.href = URL.createObjectURL(new Blob([ics], {type: 'text/calendar'}));
      a.download = m[4].slice(0, 40).replace(/[^\w -]/g, '') + '.ics';
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
    };
    li.append(btn);
  }
})();
