  /* ---------- Record your talk (si play only): ● Record, Pause and Stop in the
     deck bar. The microphone goes to the server in two-second chunks (a crash
     loses at most one) with a mark per slide and step; the teleprompter's
     Record button drives this recorder over the channel and shows the live
     transcript the server makes when a local transcriber is installed. The
     audio clock leaves pauses out. ---------- */
  var rec = null, recState = 'off', recT0 = 0, recPausedMs = 0, recPausedAt = 0, recQ = Promise.resolve(),
    recLast = null, recTick = 0, recLive = false, recBtn = null, recPauseBtn = null, recMsg = '';
  function recPost(p, body, type) { return fetch('/_si/record/' + p, { method: 'POST', headers: { 'Content-Type': type || 'application/json' }, body: body }); }
  function recT() { return Math.round(((recPausedAt || Date.now()) - recT0 - recPausedMs) / 10) / 100; }
  function recClock() { var s = Math.floor(recT()); return Math.floor(s / 60) + ':' + (s % 60 < 10 ? '0' : '') + s % 60; }
  function recMark() {
    if (!rec || cur < 0 || (recLast && recLast[0] === cur && recLast[1] === step)) return;
    recLast = [cur, step];
    var m = JSON.stringify({ t: recT(), slide: cur, step: step });
    recQ = recQ.then(function () { return recPost('mark', m); }).catch(function () {});
  }
  function recPaint() {
    if (!recBtn) return;
    recBtn.textContent = recState === 'off' ? '● Record' : '■ Stop ' + recClock();
    recBtn.setAttribute('aria-pressed', recState === 'off' ? 'false' : 'true');
    recBtn.title = recMsg || (recState === 'off' ? 'Record your voice with the slide timings; saved beside the talk in recordings/' : 'Stop and save the recording');
    recPauseBtn.hidden = recState === 'off';
    recPauseBtn.textContent = recState === 'paused' ? '▶ Resume' : '❚❚ Pause';
  }
  /* the teleprompter shows the same state (and polls the live transcript) */
  function recSay() { recPaint(); post({ type: 'rec', state: recState, t: recT(), live: recLive, msg: recMsg }); }
  function recStart() {
    var types = [['audio/webm;codecs=opus', 'webm'], ['audio/mp4', 'm4a'], ['audio/ogg;codecs=opus', 'ogg']], pick = null;
    for (var i = 0; i < types.length; i++) if (window.MediaRecorder && MediaRecorder.isTypeSupported(types[i][0])) { pick = types[i]; break; }
    if (!pick || !navigator.mediaDevices) { recMsg = 'This browser cannot record audio here'; recSay(); return; }
    recState = 'starting';
    navigator.mediaDevices.getUserMedia({ audio: true }).then(function (stream) {
      return recPost('start', JSON.stringify({ path: location.pathname, ext: pick[1], lang: document.documentElement.lang || '' })).then(function (r) {
        if (!r.ok) { stream.getTracks().forEach(function (tr) { tr.stop(); }); throw new Error(r.status === 409 ? 'another recording is running' : 'start ' + r.status); }
        rec = new MediaRecorder(stream, { mimeType: pick[0] });
        rec.ondataavailable = function (e) {
          if (!e.data || !e.data.size) return;
          var t = recT();
          recQ = recQ.then(function () { return recPost('chunk?t=' + t, e.data, 'application/octet-stream'); }).catch(function () {});
        };
        rec.onstop = function () {
          var t = recT();
          stream.getTracks().forEach(function (tr) { tr.stop(); });
          clearInterval(recTick);
          rec = null; recState = 'off'; recPausedAt = 0;
          setTimeout(function () {
            recQ = recQ.then(function () { return recPost('stop', JSON.stringify({ t: t })); }).then(function (r) { return r.json(); })
              .then(function (m) { recMsg = 'Saved in ' + m.dir; recSay(); }).catch(function () {});
          }, 50);
          recSay();
        };
        recT0 = Date.now(); recPausedMs = 0; recPausedAt = 0; recLast = null; recMsg = '';
        rec.start(2000);
        recState = 'rec';
        recTick = setInterval(recPaint, 1000);
        recMark();
        recSay();
      });
    }).catch(function (e) { rec = null; recState = 'off'; recMsg = 'Could not record: ' + e.message; recSay(); });
  }
  function recToggle() { if (rec) rec.stop(); else if (recState === 'off') recStart(); }
  function recPause() {
    if (!rec) return;
    if (recState === 'rec') { rec.pause(); recPausedAt = Date.now(); recState = 'paused'; }
    else { rec.resume(); recPausedMs += Date.now() - recPausedAt; recPausedAt = 0; recState = 'rec'; recMark(); }
    recSay();
  }
  /* the buttons, beside Auto-play, only where the server records (si play on loopback) */
  if (cfg.live && !role && window.fetch) fetch('/_si/record').then(function (r) { return r.ok ? r.json() : null; }).then(function (st) {
    if (!st || !st.ok) return;
    recLive = !!st.live;
    var after = document.querySelector('[data-si-action="autoplay"]');
    if (!after) return;
    recBtn = document.createElement('button'); recBtn.type = 'button'; recBtn.setAttribute('data-si-action', 'record');
    recPauseBtn = document.createElement('button'); recPauseBtn.type = 'button'; recPauseBtn.setAttribute('data-si-action', 'record-pause');
    after.parentNode.insertBefore(recPauseBtn, after.nextSibling);
    after.parentNode.insertBefore(recBtn, after.nextSibling);
    recBtn.addEventListener('click', function () { recToggle(); recBtn.blur(); });
    recPauseBtn.addEventListener('click', function () { recPause(); recPauseBtn.blur(); });
    recPaint();
    post({ type: 'rec', state: recState, t: 0, live: recLive, ready: true });
  }).catch(function () {});
