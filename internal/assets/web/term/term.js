/* simple-ideas play terminal drawer.
 *
 * Play-only (never shipped in a built deck) and loopback-only: deck.js lazy-
 * loads this file the first time the terminal is toggled, after xterm.js and
 * the fit addon are on the page. Each tab is one PTY-backed shell on the
 * presenter's machine; output streams in over fetch(), keystrokes go back out
 * over POST. See internal/serve/terminal.go.
 *
 * Styles live here (not in the themed layout/theme CSS), so the terminal stays
 * outside the si-* styling contract and a terminal is always a terminal —
 * dark, monospace — regardless of the deck's theme. */
(function () {
  'use strict';
  var MOD = /Mac|iP/.test(navigator.platform) ? '⌘' : 'Ctrl+'; /* key hints: ⌘ on macOS, Ctrl elsewhere */
  if (window.siTerm) return;
  var API = '/_si/term/api/';
  var Term = window.Terminal, Fit = window.FitAddon && window.FitAddon.FitAddon;
  if (!Term || !Fit) { console.error('si terminal: xterm.js failed to load'); return; }

  // FitAddon divides by the fractional measured cell height. The DOM renderer
  // rounds each row up to whole CSS pixels, which can place the prompt below
  // the pane. Cap the proposal against the height rows actually occupy.
  var propose = Fit.prototype.proposeDimensions;
  Fit.prototype.proposeDimensions = function () {
    var dims = propose.call(this), term = this._terminal;
    if (!dims || !term || !term.element || !term.element.parentElement) return dims;
    var cell = term._core && term._core._renderService && term._core._renderService.dimensions.css.cell.height;
    var row = term.element.querySelector('.xterm-rows > div');
    var rowHeight = Math.max(row ? row.getBoundingClientRect().height : 0, Math.ceil(cell || 0));
    if (!rowHeight) return dims;
    var style = window.getComputedStyle(term.element);
    var room = term.element.getBoundingClientRect().height - parseFloat(style.paddingTop || 0) - parseFloat(style.paddingBottom || 0);
    dims.rows = Math.max(1, Math.min(dims.rows, Math.floor(room / rowHeight)));
    return dims;
  };

  var style = document.createElement('style');
  style.textContent =
    '.si-term{position:fixed;left:0;right:0;bottom:0;height:var(--si-term-h,55vh);z-index:9000;' +
    'display:flex;flex-direction:column;background:rgba(11,14,20,var(--si-term-a,1));color:#e6e6e6;' +
    'font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;' +
    'box-shadow:0 -12px 40px rgba(0,0,0,.5);transform:translateY(100%);' +
    'transition:transform .22s ease;border-top:1px solid #1d2536}' +
    '.si-term.is-open{transform:translateY(0)}' +
    '.si-term.is-max{height:100vh;transition:transform .22s ease,height .22s ease}' +
    /* opacity below 100 %: the backgrounds go translucent (--si-term-a), the
       slide behind is dimmed (and blurred with si.conf terminal.blur) so the
       text, always opaque, keeps its contrast over a light slide */
    '.si-term.is-glass{-webkit-backdrop-filter:brightness(.55) blur(var(--si-term-blur,0px));backdrop-filter:brightness(.55) blur(var(--si-term-blur,0px))}' +
    '.si-term.is-glass .xterm-rows{text-shadow:0 0 2px #000}' +
    '.si-term-op{display:flex;align-items:center;flex:0 0 auto;margin:0 4px;padding-right:6px;border-right:1px solid #1d2536}' +
    '.si-term-op input{width:64px;accent-color:#7dd3fc;cursor:pointer;margin:0}' +
    /* the top edge sets the drawer height */
    '.si-term-vgrip{position:absolute;left:0;right:0;top:-3px;height:7px;cursor:ns-resize;z-index:5}' +
    '.si-term-vgrip:hover,.si-term-vgrip.is-drag{background:#7dd3fc55}.si-term.is-sizing{transition:none}.si-term.is-sizing .xterm{pointer-events:none}' +
    /* the active tab's text size: − 100% + (as in the browser windows) */
    '.si-term-zoom{display:flex;align-items:center;gap:2px;flex:0 0 auto;margin:0 6px 0 4px;padding-right:6px;border-right:1px solid #1d2536}' +
    '.si-term-zoom .pct{min-width:3.2em;text-align:center;color:#9aa7c0;font:11px ui-monospace,Menlo,monospace;cursor:pointer;align-self:center}' +
    '.si-term-win{display:flex;gap:2px;flex:0 0 auto;margin-right:6px;padding-right:6px;border-right:1px solid #1d2536}' +
    '.si-term-bar{display:flex;align-items:stretch;gap:2px;background:rgba(17,21,31,var(--si-term-a,1));' +
    'padding:4px 6px;border-bottom:1px solid #1d2536;flex:0 0 auto}' +
    '.si-term-tabs{display:flex;gap:2px;overflow:auto;flex:1 1 auto}' +
    '.si-term-tab{display:flex;align-items:center;gap:8px;padding:4px 10px;' +
    'border-radius:6px 6px 0 0;background:#171c28;color:#9aa6bf;cursor:pointer;' +
    'font-size:13px;white-space:nowrap;border:0}' +
    '.si-term-tab.is-active{background:rgba(11,14,20,var(--si-term-a,1));color:#e6e6e6}' +
    '.si-term-tab .x{opacity:.5;font-size:15px;line-height:1}' +
    '.si-term-tab .x:hover{opacity:1;color:#ff8a8a}' +
    '.si-term-btn{background:#171c28;color:#9aa6bf;border:0;border-radius:6px;' +
    'cursor:pointer;font-size:15px;padding:4px 12px;line-height:1}' +
    '.si-term-btn:hover{color:#e6e6e6;background:#1d2536}' +
    '.si-term-body{display:flex;flex:1 1 auto;min-height:0}' +
    '.si-term-main{position:relative;flex:1 1 auto;min-width:0;min-height:0}' +
    '.si-term-pane{position:absolute;inset:0;display:none;padding:6px 8px}' +
    '.si-term-pane.is-active{display:block}' +
    '.si-term .xterm{height:100%}' +
    /* split view: two tabs side by side (or stacked), a divider between them */
    '.si-term-div{position:absolute;z-index:4;display:none;box-sizing:border-box;background:#1d2536;background-clip:content-box}.si-term-div.is-on{display:block}' +
    '.si-term-div.v{width:7px;margin-left:-3px;padding:0 3px;cursor:ew-resize}.si-term-div.h{height:7px;margin-top:-3px;padding:3px 0;cursor:ns-resize}' +
    '.si-term-div:hover,.si-term-div.is-drag{background-color:#7dd3fc}.si-term-div.v:hover,.si-term-div.v.is-drag{padding:0 2px}.si-term-div.h:hover,.si-term-div.h.is-drag{padding:2px 0}' +
    '.si-term-main.is-split .si-term-pane.is-focus{box-shadow:inset 0 2px 0 #7dd3fc}' +
    '.si-term-pane.is-drop{outline:2px dashed #7dd3fc;outline-offset:-6px}' +
    '.si-term-tab.is-shown{background:#0f131c;color:#c8d0e0;box-shadow:inset 0 -2px 0 #3d4760}' +
    '.si-term-tab.is-active.in-split{box-shadow:inset 0 -2px 0 #7dd3fc}' +
    /* quick open (⌘P) */
    '.si-qo{position:absolute;left:50%;top:44px;transform:translateX(-50%);width:min(680px,94%);max-height:70%;z-index:20;display:flex;flex-direction:column;' +
    'background:#11151f;border:1px solid #2a3550;border-radius:8px;box-shadow:0 14px 44px rgba(0,0,0,.65);font:13px ui-sans-serif,system-ui,sans-serif;color:#c8d0e0}' +
    '.si-qo input{margin:8px;background:#0b0e14;color:#e6e6e6;border:1px solid #7dd3fc;border-radius:6px;padding:7px 10px;font:14px ui-monospace,Menlo,monospace;outline:none}' +
    '.si-qo-list{overflow:auto;padding:0 0 4px}.si-qo-row{display:flex;gap:10px;align-items:baseline;padding:4px 12px;cursor:pointer;white-space:nowrap}' +
    '.si-qo-row .nm{color:#e6e6e6}.si-qo-row .dir{color:#5b6680;overflow:hidden;text-overflow:ellipsis;font-size:12px}' +
    '.si-qo-row b{color:#7dd3fc;font-weight:700}.si-qo-row.is-on{background:#1b2436}' +
    '.si-qo-hint{padding:5px 12px;color:#5b6680;font-size:11px;border-top:1px solid #1d2536;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}' +
    /* search in files (⌘⇧F) */
    '.si-sr{min-width:0}.si-sr .si-rb-head{display:flex;gap:4px;align-items:center}.si-sr .si-rb-find{flex:1 1 auto;min-width:0}' +
    '.si-sr-t{flex:0 0 auto;background:#11151f;color:#7d8aa5;border:1px solid #1d2536;border-radius:5px;padding:4px 6px;font:12px ui-monospace,Menlo,monospace;cursor:pointer}' +
    '.si-sr-t.is-on{color:#0b0e14;background:#7dd3fc;border-color:#7dd3fc}' +
    '.si-sr-sum{padding:4px 10px;font:11px ui-sans-serif,system-ui,sans-serif;color:#7f8bab;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}' +
    '.si-sr-file{padding:6px 10px 2px;font:600 12px ui-sans-serif,system-ui,sans-serif;color:#e6e6e6;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}' +
    '.si-sr-file .n{color:#5b6680;font-weight:400;margin-left:6px}' +
    '.si-sr-line{display:flex;gap:8px;padding:2px 10px 2px 18px;cursor:pointer;font:12px/1.45 ui-monospace,Menlo,monospace;color:#9aa7c0;white-space:pre;overflow:hidden;border-left:2px solid transparent}' +
    '.si-sr-line:hover{background:#141a26;border-left-color:#7dd3fc}.si-sr-line .no{flex:0 0 auto;color:#3d4760;min-width:2.5em;text-align:right}' +
    '.si-sr-line .tx{overflow:hidden;text-overflow:ellipsis}.si-sr-line mark{background:#5a4a10;color:#ffd080;border-radius:2px}' +
    /* runbook drawer */
    '.si-term-btn.is-on{color:#0b0e14;background:#7dd3fc}' +
    '.si-term-acts{flex:0 0 42px;display:flex;flex-direction:column;align-items:center;gap:4px;padding:6px 0;background:rgba(17,21,31,var(--si-term-a,1));border-left:1px solid #1d2536;order:9}' +
    '.si-term-act{position:relative;width:34px;height:34px;display:grid;place-items:center;background:transparent;color:#7d8aa5;border:0;border-radius:6px;cursor:pointer}' +
    '.si-term-act:hover{color:#e6e6e6;background:#1d2536}.si-term-act:focus-visible{outline:2px solid #7dd3fc}' +
    '.si-term-act.is-on{color:#e6e6e6}.si-term-act.is-on::before{content:"";position:absolute;right:-4px;top:6px;bottom:6px;width:2px;border-radius:2px;background:#7dd3fc}' +
    /* side panels resize from their left edge */
    '.si-rb,.si-dm{position:relative}.si-term-grip{position:absolute;left:-3px;top:0;bottom:0;width:6px;cursor:ew-resize;z-index:3}' +
    '.si-term-grip:hover,.si-term-grip.is-drag{background:#7dd3fc55}.si-term.is-resizing .xterm{pointer-events:none}' +
    '.si-rb{flex:0 0 340px;display:none;flex-direction:column;min-height:0;' +
    'background:#0d1017;border-left:1px solid #1d2536}' +
    '.si-rb.is-open{display:flex}' +
    '.si-rb-head{flex:0 0 auto;padding:6px 8px;border-bottom:1px solid #1d2536}' +
    '.si-rb-find{width:100%;box-sizing:border-box;background:#11151f;color:#e6e6e6;' +
    'border:1px solid #1d2536;border-radius:6px;padding:5px 8px;font:inherit;font-size:13px}' +
    '.si-rb-find::placeholder{color:#5b6680}' +
    '.si-rb-list{flex:1 1 auto;overflow:auto;padding:4px 0}' +
    '.si-rb-cat{font-size:11px;letter-spacing:.08em;text-transform:uppercase;' +
    'color:#7f8bab;padding:10px 10px 4px}' +
    '.si-rb-item{position:relative;padding:6px 10px;cursor:pointer;border-left:2px solid transparent}' +
    '.si-rb-acts{float:right;display:flex;gap:4px;margin-left:6px}' +
    '.si-rb-acts button,.si-dm-acts button{background:#1b2436;color:#c8d0e0;border:1px solid #2a3550;border-radius:4px;' +
    'padding:1px 8px;font:600 11px ui-sans-serif,system-ui,sans-serif;cursor:pointer}' +
    '.si-rb-acts button:hover,.si-dm-acts button:hover{border-color:#7dd3fc;color:#fff}' +
    '.si-rb-acts button.run,.si-dm-acts button.run{background:#14532d;border-color:#1f7a44;color:#d9fbe5}' +
    '.si-rb-acts button.done,.si-dm-acts button.done{background:#1b3a2a;border-color:#3fb47a;color:#d9fbe5}' +
    /* demos panel: a drop-down of demo scripts, the chosen one as a document */
    '.si-dm{flex:0 0 min(620px,50%);display:none;flex-direction:column;min-height:0;' +
    'background:#0d1017;border-left:1px solid #1d2536}' +
    '.si-dm.is-open{display:flex}' +
    '.si-dm-head{flex:0 0 auto;display:flex;gap:6px;padding:6px 8px;border-bottom:1px solid #1d2536}' +
    '.si-dm-pick{flex:1 1 auto;min-width:0;background:#11151f;color:#e6e6e6;border:1px solid #1d2536;' +
    'border-radius:6px;padding:5px 8px;font:13px ui-sans-serif,system-ui,sans-serif}' +
    '.si-dm-doc{flex:1 1 auto;overflow:auto;padding:4px 14px 40px;font:13px/1.5 ui-sans-serif,system-ui,sans-serif;color:#c8d0e0}' +
    '.si-dm-doc h1{font-size:17px;color:#fff;margin:12px 0 8px}.si-dm-doc h2{font-size:15px;color:#fff;margin:18px 0 6px;' +
    'padding-top:10px;border-top:1px solid #1d2536}.si-dm-doc h3{font-size:13px;color:#e6e6e6;margin:14px 0 4px}' +
    '.si-dm-doc p,.si-dm-doc li{margin:4px 0}.si-dm-doc ul,.si-dm-doc ol{padding-left:20px;margin:4px 0}' +
    '.si-dm-doc a{color:#7dd3fc}.si-dm-doc strong{color:#fff}' +
    '.si-dm-doc :not(pre)>code{font:12px ui-monospace,Menlo,monospace;background:#171c28;border:0;border-radius:3px;padding:0 3px;color:#e6e6e6}' +
    '.si-dm-doc blockquote{margin:8px 0;padding:4px 10px;border-left:3px solid #f59e0b;background:#17140c;color:#f1e3c4}' +
    '.si-dm-doc table{border-collapse:collapse;margin:6px 0;font-size:12px}' +
    '.si-dm-doc td,.si-dm-doc th{border:1px solid #1d2536;padding:3px 6px;text-align:left;vertical-align:top}' +
    '.si-dm-view{flex:0 0 auto;background:#11151f;color:#e6e6e6;border:1px solid #1d2536;border-radius:6px;' +
    'padding:5px 9px;font:12px ui-sans-serif,system-ui,sans-serif;cursor:pointer}.si-dm-view:hover{border-color:#7dd3fc}' +
    /* Commands view (the default): headings and runnable blocks only; the full script is one click away */
    '.si-dm-doc.si-dm-cmds>:not(h1,h2,h3,h4,h5,h6,.si-dm-block),.si-dm-doc.si-dm-cmds>.si-dm-bare{display:none}' +
    '.si-dm-block{position:relative;margin:6px 0}' +
    '.si-dm-acts{position:absolute;top:4px;right:4px;display:flex;gap:4px}' +
    '.si-dm-code{margin:0;font:12px/1.45 ui-monospace,Menlo,monospace;white-space:pre-wrap;word-break:break-word;' +
    'background:#11151f;border:1px solid #1d2536;border-radius:5px;padding:6px 8px;color:#c7d0e0}' +
    '.si-dm-code.si-dm-run{border-left:3px solid #3fb47a;padding-right:110px}' +
    '.si-dm-code code{all:unset;font:inherit;white-space:inherit;color:inherit}' +
    '.si-dm-code:not(.si-dm-run){color:#8f9bb3;background:#0f131b}' +
    '.si-rb-item:hover{background:#141a26;border-left-color:#7dd3fc}' +
    '.si-rb-item.flash{background:#1b3a2a}' +
    '.si-rb-label{font-family:ui-sans-serif,system-ui,sans-serif;font-size:13px;color:#e6e6e6}' +
    '.si-rb-desc{font-family:ui-sans-serif,system-ui,sans-serif;font-size:11px;color:#7f8bab;margin:1px 0 3px}' +
    '.si-rb-cmd{font-size:12px;white-space:pre-wrap;word-break:break-word;color:#c7d0e0;' +
    'background:#11151f;border-radius:5px;padding:4px 6px}' +
    '.si-rb-title{padding:6px 10px 0;font:600 12px ui-sans-serif,system-ui,sans-serif;color:#9aa7c0}' +
    '.si-rb-var{background:#2a2410;color:#ffd080;border-radius:3px;padding:0 3px}' +
    '.si-rb-form{flex:0 0 auto;padding:8px 10px;border-bottom:1px solid #1d2536;background:#11151f;' +
    'font-family:ui-sans-serif,system-ui,sans-serif;font-size:12px;color:#c8d0e0}' +
    '.si-rb-form label{display:block;margin:4px 0 2px;color:#9aa7c0}' +
    '.si-rb-form input{width:100%;box-sizing:border-box;background:#0b0e14;color:#e6e6e6;' +
    'border:1px solid #2a3550;border-radius:4px;padding:4px 6px;font:12px ui-monospace,Menlo,monospace}' +
    '.si-rb-form input:focus{outline:none;border-color:#7dd3fc}' +
    '.si-rb-form .si-rb-fcmd{margin:6px 0;font:11px ui-monospace,Menlo,monospace;color:#7d8aa5;word-break:break-word}' +
    '.si-rb-form button{background:#1b2436;color:#e6e6e6;border:1px solid #2a3550;border-radius:4px;' +
    'padding:3px 10px;margin-right:6px;font-size:12px;cursor:pointer}' +
    '.si-rb-form button.pri{background:#7dd3fc;color:#0b0e14;border-color:#7dd3fc}' +
    '.si-rb-hint{font-size:11px;color:#5b6680;padding:6px 10px}' +
    /* files panel: a read-only tree of a folder and a viewer for one file */
    '.si-fs-pane{padding:0}.si-fs{display:flex;flex-direction:column;height:100%;min-height:0;background:#0d1017;' +
    'font:calc(12px*var(--si-z,1)) ui-sans-serif,system-ui,sans-serif;color:#c8d0e0}' +
    '.si-fs-head{flex:0 0 auto;display:flex;gap:4px;padding:6px 8px;border-bottom:1px solid #1d2536}' +
    '.si-fs-head input{flex:1 1 auto;min-width:0;background:#11151f;color:#e6e6e6;border:1px solid #1d2536;border-radius:6px;padding:5px 8px;font:calc(12px*var(--si-z,1)) ui-monospace,Menlo,monospace}' +
    '.si-fs-head input:focus{outline:none;border-color:#7dd3fc}' +
    '.si-fs-head button,.si-fs-vh button{flex:0 0 auto;background:#11151f;color:#e6e6e6;border:1px solid #1d2536;border-radius:6px;padding:4px 8px;font:calc(12px*var(--si-z,1)) ui-sans-serif,system-ui,sans-serif;cursor:pointer}' +
    '.si-fs-head button:hover,.si-fs-vh button:hover{border-color:#7dd3fc}' +
    '.si-fs-split{flex:1 1 auto;display:flex;min-height:0}' +
    '.si-fs-side{flex:0 0 min(340px,32%);display:flex;flex-direction:column;min-height:0;border-right:1px solid #1d2536}' +
    '.si-fs-tree{flex:1 1 auto;overflow:auto;padding:4px 0}.si-fs-tree:focus{outline:none}' +
    '.si-fs-tb{flex:0 0 auto;display:flex;gap:2px;padding:3px 6px;border-bottom:1px solid #1d2536}' +
    '.si-fs-tb button{width:26px;height:24px;display:grid;place-items:center;background:transparent;color:#7d8aa5;border:0;border-radius:4px;cursor:pointer;padding:0}' +
    '.si-fs-tb button:hover{color:#e6e6e6;background:#1d2536}.si-fs-tb button:disabled{opacity:.3;cursor:default;background:transparent;color:#7d8aa5}' +
    '.si-fs-tb button:focus-visible{outline:2px solid #7dd3fc}' +
    '.si-fs-row input{flex:1 1 auto;min-width:0;background:#0b0e14;color:#e6e6e6;border:1px solid #7dd3fc;border-radius:3px;padding:0 4px;font:inherit;outline:none}' +
    '.si-fs-row input.bad{border-color:#ff8a8a}' +
    '.si-fs-menu{position:fixed;z-index:9100;min-width:170px;padding:4px;background:#11151f;border:1px solid #2a3550;border-radius:6px;' +
    'box-shadow:0 8px 24px rgba(0,0,0,.55);font:calc(12px*var(--si-z,1)) ui-sans-serif,system-ui,sans-serif;color-scheme:dark}' +
    '.si-fs-menu button{display:block;width:100%;text-align:left;background:transparent;color:#c8d0e0;border:0;border-radius:4px;padding:5px 10px;cursor:pointer;font:inherit}' +
    '.si-fs-menu button:hover,.si-fs-menu button:focus{background:#1b2436;color:#fff;outline:none}.si-fs-menu button.danger{color:#ff8a8a}' +
    '.si-fs-menu hr{border:0;border-top:1px solid #1d2536;margin:4px 2px}' +
    '.si-fs-ask button.danger{background:#5a1d1d;border-color:#a33a3a;color:#ffd6d6}.si-fs-ask .p{font:calc(12px*var(--si-z,1)) ui-monospace,Menlo,monospace;user-select:all;color:#e6e6e6}' +
    '.si-fs-vh button.is-on{background:#14532d;border-color:#3fb47a;color:#d9fbe5}' +
    '.si-fs-row{display:flex;align-items:center;gap:5px;padding:2px 8px;white-space:nowrap;cursor:pointer;color:#c8d0e0}' +
    '.si-fs-row:hover{background:#151b27}.si-fs-row.is-on{background:#1b2436;color:#fff}' +
    '.si-fs-row .ic{flex:0 0 1em;color:#7d8aa5;text-align:center}.si-fs-row.dot{opacity:.6}' +
    '.si-fs-row .nm{overflow:hidden;text-overflow:ellipsis}.si-fs-row .sz{margin-left:auto;padding-left:8px;color:#5b6680;font-size:calc(11px*var(--si-z,1))}' +
    '.si-fs-view{flex:1 1 auto;display:flex;flex-direction:column;min-width:0}' +
    '.si-fs-vh{flex:0 0 auto;display:flex;align-items:center;gap:6px;padding:5px 8px;border-bottom:1px solid #1d2536;color:#9aa7c0}' +
    '.si-fs-vh .nm{flex:1 1 auto;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#e6e6e6;font-weight:600}' +
    '.si-fs-body{flex:1 1 auto;overflow:auto;margin:0}' +
    '.si-fs-code{margin:0;padding:6px 0;font:calc(12px*var(--si-z,1))/1.5 ui-monospace,Menlo,monospace;color:#c7d0e0;counter-reset:ln;white-space:pre;tab-size:4}' +
    '.si-fs-code .ln{display:block;padding:0 10px 0 0}.si-fs-code .ln::before{counter-increment:ln;content:counter(ln);display:inline-block;width:var(--si-lnw,3.2em);min-width:3.2em;margin-right:10px;text-align:right;color:#3d4760;user-select:none}' +
    '.si-fs-vh{flex-wrap:wrap}.si-fs-vh .nm{min-width:6em}.si-fs-vh .in{white-space:nowrap}' +
    '.si-fs-vh button.pri{background:#7dd3fc;color:#0b0e14;border-color:#7dd3fc}.si-fs-vh button[hidden]{display:none}' +
    '.si-fs-vh .ok{color:#3fb47a;font-weight:600}.si-fs-ed{height:100%}.si-fs-body.is-edit{overflow:hidden}' +
    '.si-fs-ask{flex:0 0 auto;display:flex;flex-wrap:wrap;align-items:center;gap:6px;padding:6px 8px;background:#2a2410;color:#ffd080;border-bottom:1px solid #4a3d14}' +
    '.si-fs-ask span{flex:1 1 auto}.si-fs-ask button{background:#1b2436;color:#e6e6e6;border:1px solid #2a3550;border-radius:4px;padding:3px 10px;font:calc(12px*var(--si-z,1)) ui-sans-serif,system-ui,sans-serif;cursor:pointer}' +
    '.si-fs-ask button.pri{background:#7dd3fc;color:#0b0e14;border-color:#7dd3fc}.si-fs-ask button:hover{border-color:#7dd3fc}' +
    /* a line opened from a search; lines spotlit for the audience (click / shift-click the numbers) */
    '.si-fs-body{position:relative}.si-fs-body:focus{outline:none}.si-fs-code .ln::before{cursor:pointer}' +
    '.si-fs-code .ln.hit{background:#5a4a1055;box-shadow:inset 3px 0 0 #ffd080}' +
    '.si-fs-code .ln{transition:opacity .2s}.si-fs-code.is-spot .ln:not(.on){opacity:.28}' +
    '.si-fs-code.is-spot .ln.on{background:#7dd3fc14;box-shadow:inset 4px 0 0 #7dd3fc;font-weight:600;color:#fff}' +
    '.si-fs-code.is-spot .ln.on::before{color:#7dd3fc}' +
    '.si-fs-msg{padding:14px;color:#7d8aa5}.si-fs-img{max-width:100%;display:block;margin:10px auto;background:#fff}' +
    ':is(.si-fs-code) .si-tk-k{color:#7dd3fc}:is(.si-fs-code) .si-tk-s{color:#a5e075}:is(.si-fs-code) .si-tk-n{color:#f5a05a}' +
    ':is(.si-fs-code) .si-tk-c{color:#5b6680;font-style:italic}:is(.si-fs-code) .si-tk-m{color:#c792ea}:is(.si-fs-code) .si-tk-f{color:#f5a05a}' +
    ':is(.si-fs-code) .si-tk-v{color:#ffd080}:is(.si-fs-code) .si-tk-y{color:#7dd3fc}' +
    '.si-fs-ed .cm-editor{font-size:calc(12px*var(--si-z,1))!important}' +
    /* highlighter tokens, scoped dark for the drawer (deck theme must not leak in) */
    ':is(.si-rb-cmd,.si-dm-code) .si-tk-k{color:#7dd3fc}:is(.si-rb-cmd,.si-dm-code) .si-tk-s{color:#a5e075}' +
    ':is(.si-rb-cmd,.si-dm-code) .si-tk-n{color:#f5a05a}:is(.si-rb-cmd,.si-dm-code) .si-tk-c{color:#5b6680;font-style:italic}' +
    ':is(.si-rb-cmd,.si-dm-code) .si-tk-m{color:#c792ea}:is(.si-rb-cmd,.si-dm-code) .si-tk-f{color:#f5a05a}' +
    ':is(.si-rb-cmd,.si-dm-code) .si-tk-v{color:#ffd080}:is(.si-rb-cmd,.si-dm-code) .si-tk-y{color:#7dd3fc}';
  document.head.appendChild(style);

  var root = document.createElement('div');
  root.className = 'si-term';
  var hasRunbook = window.SI_RUNBOOK && window.SI_RUNBOOK.categories && window.SI_RUNBOOK.categories.length;
  var hasDemos = window.SI_DEMOS && window.SI_DEMOS.length;
  root.innerHTML =
    '<div class="si-term-bar">' +
    '<span class="si-term-win"><button class="si-term-btn" data-act="min" title="Minimise (` brings it back)">–</button>' +
    '<button class="si-term-btn" data-act="max" title="Maximise: the whole window (double-click the bar too)">□</button></span>' +
    '<div class="si-term-tabs"></div>' +
    '<label class="si-term-op" title="Drawer opacity: the slide shows through"><input type="range" min="40" max="100" step="5" value="100" aria-label="Drawer opacity"></label>' +
    '<span class="si-term-zoom"><button class="si-term-btn" data-act="zout" title="Smaller (this tab only; ' + MOD + '-)">−</button>' +
    '<span class="pct" title="Text size of this tab; click for 100% (' + MOD + '0)">100%</span>' +
    '<button class="si-term-btn" data-act="zin" title="Larger (this tab only; ' + MOD + '=)">+</button></span>' +
    '<button class="si-term-btn" data-act="split" title="Split right: this tab beside the next one (right-click a tab for more)" aria-label="Split right">◫</button>' +
    '<button class="si-term-btn" data-act="new" title="New shell tab">+</button>' +
    '<button class="si-term-btn" data-act="hide" title="Hide (`)">✕</button>' +
    '</div><div class="si-term-body"><div class="si-term-main"></div>' +
    /* the activity bar on the right: one icon per tool, as in an editor */
    '<div class="si-term-acts" role="toolbar" aria-label="Terminal tools" aria-orientation="vertical">' +
    (hasDemos ? '<button class="si-term-act" data-act="demos" title="Demos: the demo scripts"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"><path d="M7 4.5v15l12-7.5z"/></svg></button>' : '') +
    (hasRunbook ? '<button class="si-term-act" data-act="runbook" title="Runbook: the command cheat-sheet"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 4h11a3 3 0 0 1 3 3v13H8a3 3 0 0 1-3-3z"/><path d="M5 17a3 3 0 0 1 3-3h11"/><path d="M9 8h6"/></svg></button>' : '') +
    '<button class="si-term-act" data-act="files" title="Viewer: a new tab with a folder\'s files, to read and edit"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5"/><path d="M9 13h6M9 17h4"/></svg></button>' +
    '<button class="si-term-act" data-act="open" title="Go to file (' + (/Mac|iP/.test(navigator.platform) ? '⌘P' : 'Ctrl+P') + ')"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h4"/><path d="M14 3v5h5v3"/><circle cx="16.5" cy="16.5" r="3"/><path d="M18.7 18.7L21 21"/></svg></button>' +
    '<button class="si-term-act" data-act="search" title="Search in files (' + (/Mac|iP/.test(navigator.platform) ? '⌘⇧F' : 'Ctrl+Shift+F') + ')"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="6"/><path d="M15.5 15.5L20 20"/></svg></button>' +
    '<button class="si-term-act" data-act="web" title="Browser window over the slides (w outside the terminal)" aria-label="Browser window"><svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4.5" width="18" height="15" rx="2"/><path d="M3 9h18M6 6.8h.01M8.5 6.8h.01"/></svg></button>' +
    '</div></div>';
  document.body.appendChild(root);
  var tabsEl = root.querySelector('.si-term-tabs');
  var bodyEl = root.querySelector('.si-term-main');

  /* the drawer's opacity, 40-100 %: si.conf terminal.opacity, else 100; the
     bar's slider, siPlay.terminal.opacity and a cue's · opacity set it and it
     is remembered (until si.conf's value changes) */
  var cfg = window.SI_CONFIG || {}, opEl = root.querySelector('.si-term-op input');
  function clampOp(v) { v = Math.round(+v || 100); return Math.max(40, Math.min(100, v)); }
  var confOp = clampOp(cfg.termOpacity), opacity = confOp;
  try { var so = JSON.parse(localStorage.getItem('si-term-opacity') || 'null'); if (so && so.conf === confOp) opacity = clampOp(so.v); } catch (e) {}
  if (cfg.termBlur) root.style.setProperty('--si-term-blur', cfg.termBlur + 'px');
  function setOpacity(v, keep) {
    opacity = clampOp(v);
    root.style.setProperty('--si-term-a', opacity / 100);
    root.classList.toggle('is-glass', opacity < 100);
    root.dataset.opacity = opacity; opEl.value = opacity; opEl.parentNode.title = 'Drawer opacity ' + opacity + '%: the slide shows through';
    if (keep !== false) try { localStorage.setItem('si-term-opacity', JSON.stringify({ v: opacity, conf: confOp })); } catch (e) {}
    return opacity;
  }
  setOpacity(opacity, false);
  opEl.addEventListener('input', function () { setOpacity(opEl.value); });
  opEl.addEventListener('keydown', function (ev) { ev.stopPropagation(); }); // arrows move the slider, not the deck

  var tabs = []; // { id, term, fit, pane, tabEl, zoom } or a Viewer { viewer, pane, tabEl, zoom, snap }
  var active = -1;
  var seq = 0;
  var restoring = false; // tabs being brought back after a reload: no focus

  function post(path) { return fetch(API + path, { method: 'POST' }).catch(function () {}); }

  /* split view: null, or {dir: 'right'|'down', rx, ry (the dividers, 0-1),
     panes: [tab, ...] (2 to 4), focus: the focused pane's index}. Two panes sit
     side by side (dir right) or stacked (down); three: one big pane and two
     beside it; four: a 2×2 grid. The focused pane shows the active tab, a
     click on a tab shows it there */
  var split = null, MAXP = 4;
  var divV = document.createElement('div'); divV.className = 'si-term-div v'; divV.title = 'Drag to resize the panes';
  var divH = document.createElement('div'); divH.className = 'si-term-div h'; divH.title = 'Drag to resize the panes';
  bodyEl.appendChild(divV); bodyEl.appendChild(divH);
  function shownTabs() { return split ? split.panes.filter(Boolean) : tabs[active] ? [tabs[active]] : []; }
  function paneOf(t) { return split ? split.panes.indexOf(t) : -1; }
  /* each shown shell fitted to its pane and the shell told the size; a pane
     with no box (display:none, 0-sized) is never fitted: it would read a
     stale or default size. Resolves once the shells have the new sizes. */
  function refit() {
    return Promise.all(shownTabs().map(fitTab));
  }
  function fitTab(t) {
    if (t.viewer || !t.pane.clientWidth || !t.pane.clientHeight) return Promise.resolve();
    try { t.fit.fit(); } catch (e) {}
    return sendResize(t);
  }
  /* any change of the drawer's box (window, height drag, maximise, a side
     panel, a split's divider, a dock) refits the picture once per frame, but
     tells the shell its size only once the box has been still for 200 ms: a
     shell redraws its prompt on each new size, and a drag or an animation
     would stack dozens of them */
  if (window.ResizeObserver) {
    var roRaf = 0, roSettle = 0;
    new ResizeObserver(function () {
      if (!roRaf) roRaf = requestAnimationFrame(function () {
        roRaf = 0;
        shownTabs().forEach(function (t) { if (!t.viewer && t.pane.clientWidth && t.pane.clientHeight) { try { t.fit.fit(); } catch (e) {} } });
        clearTimeout(roSettle);
        roSettle = setTimeout(function settle() { if (held()) { roSettle = setTimeout(settle, 200); return; } shownTabs().forEach(sendResize); }, 220);
      });
    }).observe(bodyEl);
  }
  /* each pane's box as insets in % [top, right, bottom, left], and the
     dividers: v {x, y0, y1}, h {y, x0, x1}. A drawer too narrow for columns
     (a phone) stacks the panes */
  function geometry() {
    var n = split.panes.length, x = split.rx * 100, y = split.ry * 100, narrow = bodyEl.clientWidth < 560, full = { y0: 0, y1: 100 }, wide = { x0: 0, x1: 100 };
    var v = function (o) { return { x: x, y0: o.y0, y1: o.y1 }; }, h = function (o) { return { y: y, x0: o.x0, x1: o.x1 }; };
    if (n === 2 && (split.dir === 'down' || narrow)) return { r: [[0, 0, 100 - y, 0], [y, 0, 0, 0]], h: h(wide) };
    if (n === 2) return { r: [[0, 100 - x, 0, 0], [0, 0, 0, x]], v: v(full) };
    if (narrow) return { r: split.panes.map(function (_, k) { return [k * 100 / n, 0, 100 - (k + 1) * 100 / n, 0]; }) };
    if (n === 3 && split.dir === 'down') return { r: [[0, 0, 100 - y, 0], [y, 100 - x, 0, 0], [y, 0, 0, x]], h: h(wide), v: v({ y0: y, y1: 100 }) };
    if (n === 3) return { r: [[0, 100 - x, 0, 0], [0, 0, 100 - y, x], [y, 0, 0, x]], v: v(full), h: h({ x0: x, x1: 100 }) };
    return { r: [[0, 100 - x, 100 - y, 0], [0, 0, 100 - y, x], [y, 100 - x, 0, 0], [y, 0, 0, x]], v: v(full), h: h(wide) };
  }
  function layout() {
    var g = split ? geometry() : { r: [] };
    bodyEl.classList.toggle('is-split', !!split); bodyEl.classList.toggle('is-down', !!split && !g.v);
    tabs.forEach(function (t, k) {
      var at = paneOf(t), shown = split ? at >= 0 : k === active;
      t.pane.classList.toggle('is-active', shown);
      t.pane.classList.toggle('is-focus', !!split && k === active);
      t.tabEl.classList.toggle('is-active', k === active);
      t.tabEl.classList.toggle('in-split', !!split && k === active);
      t.tabEl.classList.toggle('is-shown', !!split && shown && k !== active);
      t.pane.style.inset = at >= 0 ? g.r[at].map(function (p) { return p + '%'; }).join(' ') : '';
    });
    divV.classList.toggle('is-on', !!g.v); divH.classList.toggle('is-on', !!g.h);
    if (g.v) { divV.style.left = g.v.x + '%'; divV.style.top = g.v.y0 + '%'; divV.style.height = g.v.y1 - g.v.y0 + '%'; }
    if (g.h) { divH.style.top = g.h.y + '%'; divH.style.left = g.h.x0 + '%'; divH.style.width = g.h.x1 - g.h.x0 + '%'; }
    var b = root.querySelector('[data-act="split"]');
    b.classList.toggle('is-on', !!split);
    b.title = split ? 'Close the split (Shift-click: one more pane, up to 4)' : 'Split right: this tab beside the next one (right-click a tab for more)';
    shownTabs().forEach(function (t) { if (t.onShow) t.onShow(); });
    refit();
  }
  /* quiet: no focus (a restore into a closed drawer must leave the deck's keys alone) */
  function select(i, quiet) {
    var t = tabs[i]; if (!t) return;
    if (split) {
      var at = paneOf(t);
      if (at < 0) { at = split.focus; split.panes[at] = t; }
      split.focus = at;
    }
    active = i;
    layout();
    if (!t.viewer) { lastShell = t; if (!quiet) t.term.focus(); }
    else { lastViewer = t; if (!quiet) focusTab(); }
    pctEl.textContent = Math.round(t.zoom * 100) + '%';
  }
  /* split the drawer: the active tab on one side, other (or the next tab, or a
     new shell) on the other; already split, other (the same choice) goes into
     a new pane, up to four */
  function splitOpen(dir, other) {
    var a = tabs[active]; if (!a) return;
    if (split && split.panes.length >= MAXP) return;
    if (!other || paneOf(other) >= 0 || other === a) {
      other = null;
      for (var k = 1; k < tabs.length && !other; k++) { var c = tabs[(active + k) % tabs.length]; if (paneOf(c) < 0 && c !== a) other = c; }
    }
    if (split) { if (dir && split.panes.length === 2) split.dir = dir; split.panes.push(other); split.focus = split.panes.length - 1; }
    else split = { dir: dir || 'right', rx: 0.5, ry: 0.5, panes: [a, other], focus: 1 };
    if (other) select(tabs.indexOf(other)); else newTab();
  }
  function splitClose() {
    if (!split) return;
    var keep = tabs[active]; split = null;
    select(Math.max(0, tabs.indexOf(keep)));
  }
  /* take a tab out of the split (its pane closes; one pane left ends the split) */
  function unpane(t) {
    var at = paneOf(t); if (at < 0) return null;
    split.panes.splice(at, 1);
    var keep = split.panes[Math.min(at, split.panes.length - 1)];
    if (split.panes.length < 2) split = null; else split.focus = split.panes.indexOf(keep);
    return keep;
  }
  /* put a tab in one pane (a dragged tab, "Show in pane N"); a tab shown in
     another pane swaps with it */
  function placeIn(t, at) {
    if (!split || !split.panes[at] && split.panes[at] !== null) return;
    var was = paneOf(t);
    if (was >= 0) split.panes[was] = split.panes[at];
    split.panes[at] = t; split.focus = at;
    select(tabs.indexOf(t));
  }
  [divV, divH].forEach(function (d) {
    d.addEventListener('pointerdown', function (ev) {
      if (ev.button !== 0 || !split) return;
      ev.preventDefault(); d.setPointerCapture(ev.pointerId); d.classList.add('is-drag'); root.classList.add('is-resizing');
      var box = bodyEl.getBoundingClientRect(), raf = 0, vert = d === divV;
      function mv(e) {
        var f = vert ? (e.clientX - box.left) / box.width : (e.clientY - box.top) / box.height;
        split[vert ? 'rx' : 'ry'] = Math.round(Math.max(0.15, Math.min(0.85, f)) * 1000) / 1000;
        if (!raf) raf = requestAnimationFrame(function () { raf = 0; layout(); });
      }
      function up() {
        d.removeEventListener('pointermove', mv); d.removeEventListener('pointerup', up);
        d.classList.remove('is-drag'); root.classList.remove('is-resizing'); layout();
      }
      d.addEventListener('pointermove', mv); d.addEventListener('pointerup', up);
    });
  });
  /* a tab's own handlers: click shows it (× closes), right-click a menu, drag it onto a pane */
  var dragTab = null;
  function wireTab(t) {
    t.tabEl.draggable = true;
    t.tabEl.addEventListener('click', function (e) {
      if (e.target.classList.contains('x')) { closeTab(t); return; }
      select(tabs.indexOf(t));
    });
    t.tabEl.addEventListener('dragstart', function (e) { dragTab = t; e.dataTransfer.effectAllowed = 'move'; try { e.dataTransfer.setData('text/plain', 'si-tab'); } catch (x) {} });
    t.tabEl.addEventListener('dragend', function () { dragTab = null; dropMark(-1); });
    t.tabEl.addEventListener('contextmenu', function (e) {
      e.preventDefault();
      var items = [], at = paneOf(t), n = split ? split.panes.length : 0;
      if (!split) {
        items.push(['Split right', function () { if (t === tabs[active]) splitOpen('right'); else splitOpen('right', t); }]);
        items.push(['Split down', function () { if (t === tabs[active]) splitOpen('down'); else splitOpen('down', t); }]);
      } else {
        if (n < MAXP) items.push([at < 0 ? 'Show in a new pane' : 'Add a pane', function () { splitOpen(null, at < 0 ? t : null); }]);
        split.panes.forEach(function (_, k) { if (k !== at) items.push([n === 2 ? 'Show in the other pane' : 'Show in pane ' + (k + 1), function () { placeIn(t, k); }]); });
        items.push([n === 2 ? 'Swap the panes' : 'Rotate the panes', function () {
          var f = split.panes[split.focus]; split.panes.unshift(split.panes.pop()); split.focus = split.panes.indexOf(f); layout();
        }]);
        if (n < 4) items.push([split.dir === 'down' ? 'Side by side' : 'Stacked', function () { split.dir = split.dir === 'down' ? 'right' : 'down'; layout(); }]);
        if (at >= 0 && n > 2) items.push(['Close this pane', function () { var keep = unpane(t); select(tabs.indexOf(keep)); }]);
        items.push(['Close the split', splitClose]);
      }
      items.push(null, ['Close tab', function () { closeTab(t); }, 'danger']);
      showMenu(e.clientX, e.clientY, items);
    });
    /* a click inside a pane of the split makes it the focused one */
    t.pane.addEventListener('pointerdown', function () {
      if (split && tabs[active] !== t && paneOf(t) >= 0) select(tabs.indexOf(t), true);
    }, true);
  }
  function paneAt(e) {
    var box = bodyEl.getBoundingClientRect(), g = geometry();
    var fx = (e.clientX - box.left) / box.width * 100, fy = (e.clientY - box.top) / box.height * 100;
    for (var k = 0; k < g.r.length; k++) { var r = g.r[k]; if (fy >= r[0] && fy <= 100 - r[2] && fx >= r[3] && fx <= 100 - r[1]) return k; }
    return split.focus;
  }
  function dropMark(at) { tabs.forEach(function (t) { t.pane.classList.toggle('is-drop', at >= 0 && !!split && split.panes[at] === t); }); }
  bodyEl.addEventListener('dragover', function (e) {
    if (!dragTab || !split) return;
    e.preventDefault(); e.dataTransfer.dropEffect = 'move'; dropMark(paneAt(e));
  });
  bodyEl.addEventListener('dragleave', function (e) { if (!bodyEl.contains(e.relatedTarget)) dropMark(-1); });
  bodyEl.addEventListener('drop', function (e) {
    if (!dragTab || !split) return;
    e.preventDefault(); dropMark(-1); placeIn(dragTab, paneAt(e)); dragTab = null;
  });

  /* text size per tab: a shell's xterm font, a Viewer's tree, view and editor;
     the last size used is the default for the next tab of that kind */
  var pctEl = root.querySelector('.si-term-zoom .pct');
  function zkey(viewer) { return viewer ? 'si-fs-zoom' : 'si-term-zoom'; }
  function defZoom(viewer) { try { return +localStorage.getItem(zkey(viewer)) || 1; } catch (e) { return 1; } }
  function applyZoom(t) {
    if (t.viewer) t.pane.style.setProperty('--si-z', t.zoom);
    else { t.term.options.fontSize = Math.round(14 * t.zoom); fitTab(t); }
    if (tabs[active] === t) pctEl.textContent = Math.round(t.zoom * 100) + '%';
  }
  function zoomBy(k) {
    var t = tabs[active]; if (!t) return;
    t.zoom = Math.max(0.5, Math.min(3, Math.round((k ? t.zoom * k : 1) * 100) / 100));
    applyZoom(t);
    try { localStorage.setItem(zkey(t.viewer), String(t.zoom)); } catch (e) {}
  }
  root.querySelector('[data-act="zin"]').addEventListener('click', function () { zoomBy(1.1); });
  root.querySelector('[data-act="zout"]').addEventListener('click', function () { zoomBy(1 / 1.1); });
  pctEl.addEventListener('click', function () { zoomBy(0); });
  /* ⌘= ⌘- ⌘0 (Ctrl elsewhere) anywhere in the drawer size the active tab, not
     the page: the key is cancelled before the browser zooms (Chrome, Edge and
     Firefox let a page keep these keys; the e2e test checks the page's side) */
  var mac = /Mac|iP/.test(navigator.platform);
  root.addEventListener('keydown', function (ev) {
    if (POLL || !(mac ? ev.metaKey : ev.ctrlKey) || ev.altKey) return;
    var k = ev.key, f = k === '=' || k === '+' ? 1.1 : k === '-' || k === '_' ? 1 / 1.1 : k === '0' ? 0 : null;
    if (f === null) return;
    ev.preventDefault(); ev.stopPropagation(); zoomBy(f);
  }, true);

  /* keystrokes to a shell, in order: one POST at a time, what is typed
     meanwhile goes in the next one (separate fetches can arrive out of order) */
  function sendIn(t, d) {
    if (t.ws && t.ws.readyState === 1) { t.ws.send(d); return; } /* the shell's WebSocket: in order, no connection of its own */
    t.inbuf = (t.inbuf || '') + d;
    if (t.inflight) return;
    (function flush() {
      var b = t.inbuf; t.inbuf = '';
      t.inflight = !!b; if (!b) return;
      fetch(API + 'in?id=' + t.id, { method: 'POST', body: b }).catch(function () {}).then(flush);
    })();
  }
  /* the shell's size is xterm's: sent when it changes (t.sent), the Promise
     resolves when the server has set it */
  /* the size, once the box has been still for 200 ms (a drag, a dock, an animation) */
  /* a drag is on (the lab's grip, the drawer's height, a divider, a panel): the shell waits for the release */
  function held() { return !!window.siTermHold || root.classList.contains('is-resizing') || root.classList.contains('is-sizing'); }
  function resizeLater(t) { clearTimeout(t.rsTimer); t.rsTimer = setTimeout(function () { if (held()) { resizeLater(t); return; } sendResize(t); }, 200); }
  function sendResize(t) {
    if (t.viewer || !t.id || !t.term.cols || !t.term.rows) return Promise.resolve();
    var s = t.term.cols + 'x' + t.term.rows;
    if (t.sent === s) return t.sizing || Promise.resolve();
    t.sent = s;
    return (t.sizing = post('resize?id=' + t.id + '&cols=' + t.term.cols + '&rows=' + t.term.rows));
  }

  /* the shell's output; on a reattach the server first replays the recent
     output (X-Si-Replay bytes): while xterm parses it, its answers to old
     terminal queries in it are not sent to the shell */
  /* off this machine (a class seat through a tunnel that holds a stream back)
     the output comes by long poll instead: read answers as soon as there is
     some (internal/serve/terminal.go) */
  var POLL = !/^(localhost|127\.\d+\.\d+\.\d+|\[::1\])$/.test(location.hostname);
  function poll(t) {
    var from = -1;
    (function next() {
      if (t.gone) return;
      fetch(API + 'read?id=' + t.id + '&from=' + from).then(function (res) {
        if (res.status === 404) { t.ended = true; t.term.write('\r\n\x1b[90m[process exited]\x1b[0m\r\n'); return; }
        if (!res.ok) throw new Error(res.status);
        var replay = res.headers.has('X-Si-Replay'), ended = res.headers.get('X-Si-Ended'), nxt = res.headers.get('X-Si-Next');
        return res.arrayBuffer().then(function (buf) {
          var b = new Uint8Array(buf);
          if (b.length) {
            if (replay) { t.mute = true; t.term.write(b, function () { t.mute = false; }); } else t.term.write(b);
            t.lastOut = Date.now();
          }
          if (nxt !== null) from = +nxt;
          if (ended) { t.ended = true; t.term.write('\r\n\x1b[90m[process exited]\x1b[0m\r\n'); return; }
          next();
        });
      }).catch(function () { setTimeout(next, 1000); });
    })();
  }
  /* the shell's end: gone for good, or open in another page */
  function ended(t) {
    if (t.gone) return;
    fetch(API + 'list').then(function (x) { return x.json(); }).then(function (l) {
      var alive = (l || []).some(function (x) { return x.id === t.id; });
      if (!alive) t.ended = true;
      t.term.write(alive ? '\r\n\x1b[90m[this shell is open in another page]\x1b[0m\r\n' : '\r\n\x1b[90m[process exited]\x1b[0m\r\n');
    }).catch(function () {});
  }
  /* on this machine: one WebSocket per shell for output and keystrokes. A
     page may hold only six HTTP connections to the server, and the Studio,
     its preview, a deck tab and each shell's output stream would share them
     (a keystroke's POST then waits forever); WebSockets are not counted.
     Without one (an old browser, a proxy): the output stream below. */
  function stream(t) {
    if (POLL) { poll(t); return; }
    if (window.WebSocket && !t.noWS) {
      var ws, opened = false;
      try { ws = new WebSocket((location.protocol === 'https:' ? 'wss://' : 'ws://') + location.host + API + 'ws?id=' + t.id); } catch (e) { t.noWS = true; stream(t); return; }
      ws.binaryType = 'arraybuffer';
      var replay = 0, seen = 0;
      ws.onopen = function () { opened = true; t.ws = ws; if (t.inbuf) { var b = t.inbuf; t.inbuf = ''; ws.send(b); } };
      ws.onmessage = function (e) {
        if (typeof e.data === 'string') { var m = /^replay (\d+)$/.exec(e.data); if (m) { replay = +m[1]; t.mute = replay > 0; } return; }
        var b = new Uint8Array(e.data);
        seen += b.length;
        if (t.mute && seen >= replay) t.term.write(b, function () { t.mute = false; });
        else t.term.write(b);
        t.lastOut = Date.now();
      };
      ws.onclose = function () {
        if (t.ws === ws) t.ws = null;
        if (!opened) { t.noWS = true; stream(t); return; } /* refused: the stream instead */
        ended(t);
      };
      t.stopWS = function () { try { ws.close(); } catch (e) {} };
      return;
    }
    fetch(API + 'out?id=' + t.id).then(function (res) {
      if (!res.body) return;
      var replay = +res.headers.get('X-Si-Replay') || 0, seen = 0;
      t.mute = replay > 0;
      var reader = res.body.getReader();
      (function pump() {
        reader.read().then(function (r) {
          if (r.done) { ended(t); return; }
          seen += r.value.length;
          if (t.mute && seen >= replay) t.term.write(r.value, function () { t.mute = false; });
          else t.term.write(r.value);
          t.lastOut = Date.now();
          pump();
        }).catch(function () {});
      })();
    }).catch(function () {});
  }

  /* saved: a shell from before a reload ({id, label, zoom}): attach to it */
  function newTab(saved) {
    if (saved && saved.type) saved = null; // a click event
    var label = saved && saved.label || 'shell ' + (++seq), m = /(\d+)$/.exec(label);
    if (m) seq = Math.max(seq, +m[1]);
    var tabEl = document.createElement('button');
    tabEl.className = 'si-term-tab';
    tabEl.innerHTML = '<span class="label"></span><span class="x" title="Close">×</span>';
    tabEl.firstChild.textContent = label;
    tabsEl.appendChild(tabEl);
    var pane = document.createElement('div');
    pane.className = 'si-term-pane';
    bodyEl.appendChild(pane);

    var zoom = saved && saved.zoom || defZoom(false);
    var term = new Term({ cursorBlink: true, fontSize: Math.round(14 * zoom), scrollback: 5000,
      fontFamily: '"MesloLGS NF","MesloLGS Nerd Font","Meslo LG S Nerd Font","FiraCode Nerd Font","Hack Nerd Font","JetBrainsMono Nerd Font","SauceCodePro Nerd Font",ui-monospace,Menlo,Consolas,monospace',
      allowTransparency: true, // the drawer's own background shows (its opacity)
      theme: { background: 'rgba(0,0,0,0)', foreground: '#e6e6e6', cursor: '#7dd3fc', cursorAccent: '#0b0e14' } });
    var fit = new Fit();
    term.loadAddon(fit);
    term.open(pane);

    var t = { id: null, term: term, fit: fit, pane: pane, tabEl: tabEl, born: Date.now(), zoom: zoom };
    tabs.push(t); wireTab(t);
    var idx = tabs.length - 1;
    select(idx, restoring);

    function attach(id) {
      t.id = id;
      fitTab(t);
      stream(t);
      term.onData(function (d) { if (t.id && !t.mute) sendIn(t, d); });
      term.onResize(function () { if (t.pane.clientWidth) resizeLater(t); });
    }
    if (saved && saved.id) { t.everBP = true; attach(saved.id); } // a shell that was ready before the reload
    else (function () {
      /* the shell starts at the pane's size (a hidden pane: the server's default, then a resize when shown) */
      var q = '';
      if (pane.clientWidth && pane.clientHeight) { try { fit.fit(); } catch (e) {} q = '?cols=' + term.cols + '&rows=' + term.rows; t.sent = term.cols + 'x' + term.rows; }
      return fetch(API + 'new' + q, { method: 'POST' });
    })().then(function (r) { return r.text(); }).then(attach)
      .catch(function () { term.write('\r\n\x1b[31msi: could not start a shell\x1b[0m\r\n'); });

  }

  function closeTab(t) {
    if (t.leave && !t.leave(function () { t.leave = null; closeTab(t); })) return; // a Viewer with unsaved edits asks first
    if (t.editor) try { t.editor.destroy(); } catch (e) {}
    if (t.stop) t.stop();
    t.gone = true;
    if (t.stopWS) t.stopWS();
    if (t.id) post('close?id=' + t.id);
    if (t.term) try { t.term.dispose(); } catch (e) {}
    t.pane.remove(); t.tabEl.remove();
    var i = tabs.indexOf(t), keep = null;
    if (paneOf(t) >= 0) keep = unpane(t);
    if (i >= 0) tabs.splice(i, 1);
    if (tabs.length === 0) { active = -1; hide(); return; }
    select(keep && tabs.indexOf(keep) >= 0 ? tabs.indexOf(keep) : Math.min(active, tabs.length - 1));
  }

  function show(noShell) {
    root.classList.add('is-open');
    if (noShell === true) return;
    if (tabs.length === 0) newTab();
    else select(active < 0 ? 0 : active);
  }
  /* hidden, the drawer gives the keys back to the deck (→ must not go to a shell no one sees) */
  function hide() {
    root.classList.remove('is-open');
    var a = document.activeElement; if (a && a !== document.body && root.contains(a)) { a.blur(); try { window.focus(); } catch (e) {} }
  }
  function toggle() { if (root.classList.contains('is-open')) hide(); else show(); }

  root.querySelector('[data-act="new"]').addEventListener('click', newTab);
  root.querySelector('[data-act="split"]').addEventListener('click', function (ev) { if (split && !ev.shiftKey) splitClose(); else splitOpen(split ? null : 'right'); });
  root.querySelector('[data-act="hide"]').addEventListener('click', hide);
  root.querySelector('[data-act="min"]').addEventListener('click', hide);
  /* maximise: the drawer takes the whole window; remembered */
  function setMax(on) {
    root.classList.toggle('is-max', on);
    var b = root.querySelector('[data-act="max"]'); b.textContent = on ? '❐' : '□'; b.title = on ? 'Restore the drawer size' : 'Maximise: the whole window (double-click the bar too)';
    try { localStorage.setItem('si-term-max', on ? '1' : ''); } catch (e) {}
    setTimeout(refit, 260);
  }
  root.querySelector('[data-act="max"]').addEventListener('click', function () { setMax(!root.classList.contains('is-max')); });
  root.querySelector('.si-term-bar').addEventListener('dblclick', function (ev) { if (ev.target.closest('button,.si-term-tab')) return; setMax(!root.classList.contains('is-max')); });
  try { if (localStorage.getItem('si-term-max')) setMax(true); } catch (e) {}
  window.addEventListener('resize', function () { if (split) layout(); else refit(); });
  /* the drawer height: drag its top edge (20%-100% of the window); remembered.
     Maximise still works and comes back to this height. */
  var drawerH = 0; try { drawerH = +localStorage.getItem('si-term-h') || 0; } catch (e) {}
  function setH() { if (drawerH) root.style.setProperty('--si-term-h', drawerH + 'vh'); }
  setH();
  var vgrip = document.createElement('div'); vgrip.className = 'si-term-vgrip'; vgrip.title = 'Drag to set the drawer height';
  root.appendChild(vgrip);
  vgrip.addEventListener('pointerdown', function (ev) {
    if (ev.button !== 0) return;
    ev.preventDefault(); vgrip.setPointerCapture(ev.pointerId); vgrip.classList.add('is-drag'); root.classList.add('is-sizing');
    if (root.classList.contains('is-max')) setMax(false);
    function mv(e) { drawerH = Math.round(Math.max(20, Math.min(100, (innerHeight - e.clientY) / innerHeight * 100)) * 10) / 10; setH(); }
    function up() {
      vgrip.removeEventListener('pointermove', mv); vgrip.removeEventListener('pointerup', up); vgrip.classList.remove('is-drag'); root.classList.remove('is-sizing');
      try { localStorage.setItem('si-term-h', String(drawerH)); } catch (e) {}
      refit();
    }
    vgrip.addEventListener('pointermove', mv); vgrip.addEventListener('pointerup', up);
  });

  /* one width for the side panels, dragged from their left edge, remembered */
  var panelW = 0; try { panelW = +localStorage.getItem('si-panel-w') || 0; } catch (e) {}
  function sizePanel(p) { if (panelW) p.style.flex = '0 0 ' + panelW + 'px'; }
  function addGrip(p) {
    sizePanel(p);
    var g = document.createElement('div'); g.className = 'si-term-grip'; g.title = 'Drag to resize';
    p.appendChild(g);
    g.addEventListener('pointerdown', function (ev) {
      if (ev.button !== 0) return;
      ev.preventDefault(); g.setPointerCapture(ev.pointerId); g.classList.add('is-drag'); root.classList.add('is-resizing');
      var right = p.getBoundingClientRect().right, body = root.querySelector('.si-term-body').getBoundingClientRect();
      function mv(e) {
        panelW = Math.round(Math.max(240, Math.min(body.width * 0.8, right - e.clientX)));
        [rbPanel, dmPanel, srPanel].forEach(function (x) { if (x) sizePanel(x); });
      }
      function up() {
        g.removeEventListener('pointermove', mv); g.removeEventListener('pointerup', up); g.classList.remove('is-drag'); root.classList.remove('is-resizing');
        try { localStorage.setItem('si-panel-w', String(panelW)); } catch (e) {}
        refit();
      }
      g.addEventListener('pointermove', mv); g.addEventListener('pointerup', up);
    });
  }

  /* ---------- runbook drawer: a command cheat-sheet that types into the shell ---------- */
  var rbPanel = null;
  /* Put a command at the prompt (run: also press Enter); Copy also puts it on
     the clipboard. The ready signal is bracketed-paste mode: zsh and bash 5.1+
     turn it on when the prompt is ready to edit (and off while a command runs),
     so the text goes in as a paste, shown whole (multi-line included) and run
     only on Enter. Typing earlier (while .zshrc loads) would echo it above the
     prompt and run a multi-line block line by line; a heavy .zshrc can take
     several seconds and print nothing meanwhile. So: prompt ready → paste now;
     the tab was ready before but a command runs now → type into that command;
     still starting → wait (up to 20 s; after 15 s a shell that never turns
     bracketed paste on, like sh or macOS bash 3.2, gets plain keystrokes once
     quiet). done() runs when the text has been sent. */
  function sendToShell(text, run, done) {
    text = String(text).replace(/\n+$/, '');
    if (!run && navigator.clipboard) navigator.clipboard.writeText(text).catch(function () {});
    var t = tabs[active];
    if (t && t.viewer) { t = lastShell && tabs.indexOf(lastShell) >= 0 ? lastShell : null; if (t) select(tabs.indexOf(t)); }
    if (!t) return;
    var start = Date.now();
    (function wait() {
      var bp = !!(t.term.modes && t.term.modes.bracketedPasteMode), now = Date.now();
      if (bp) t.everBP = true;
      var quiet = function (ms) { return t.lastOut && now - t.lastOut > ms; };
      var ready = t.id && (bp ? quiet(80) : t.everBP || (now - t.born > 15000 && quiet(250)));
      if (!ready && now - start < 20000) { setTimeout(wait, 60); return; }
      if (!t.id) return; // the shell never started
      var body = (bp ? '\x1b[200~' + text + '\x1b[201~' : text) + (run ? '\r' : '');
      sendIn(t, body);
      if (done) done();
    })();
    t.term.focus();
  }
  function flash(b, label) {
    if (!b._label) b._label = b.textContent;
    b.textContent = label; b.classList.add('done');
    clearTimeout(b._t); b._t = setTimeout(function () { b.textContent = b._label; b.classList.remove('done'); }, 900);
  }
  function actButtons(cls, getText, before) {
    var box = document.createElement('div'); box.className = cls;
    [['Copy', false], ['Run', true]].forEach(function (a) {
      var b = document.createElement('button'); b.type = 'button'; b.textContent = a[0];
      b.title = a[1] ? 'Put it at the prompt and press Enter' : 'Put it at the prompt (not run) and on the clipboard';
      if (a[1]) b.className = 'run';
      b.addEventListener('click', function (ev) {
        ev.stopPropagation();
        if (before && before(a[1])) return;
        if (!b._label) b._label = b.textContent;
        b.textContent = 'Waiting…';
        sendToShell(getText(), a[1], function () { flash(b, a[1] ? 'Sent' : 'Copied'); }); b.blur();
      });
      box.appendChild(b);
    });
    return box;
  }
  var RB_VAR = /\{\{([A-Za-z_][A-Za-z0-9_-]*)(?::([^}]*))?\}\}/g; // same as Go
  var RB_TPL = { end: 1, else: 1, break: 1, continue: 1, nil: 1, true: 1, false: 1 }; // Go-template keywords, not placeholders (same as Go)
  function rbSaved() { try { return JSON.parse(sessionStorage.getItem('si-rb-vars') || '{}') || {}; } catch (e) { return {}; } }
  function rbFill(cmd, vals) {
    return cmd.replace(RB_VAR, function (m, n) { return !RB_TPL[n] && Object.prototype.hasOwnProperty.call(vals, n) ? vals[n] : m; });
  }
  var rbForm = null;
  function closeForm() { if (rbForm) { rbForm.remove(); rbForm = null; } }
  function openForm(e, ref) {
    closeForm();
    var saved = rbSaved(), f = document.createElement('div');
    f.className = 'si-rb-form';
    var inputs = [];
    e.vars.forEach(function (v) {
      var l = document.createElement('label'), i = document.createElement('input');
      l.textContent = v.name; i.type = 'text'; i.spellcheck = false;
      i.value = Object.prototype.hasOwnProperty.call(saved, v.name) ? saved[v.name] : (v.default || '');
      l.appendChild(i); f.appendChild(l); inputs.push([v.name, i]);
    });
    var pv = document.createElement('div'); pv.className = 'si-rb-fcmd'; f.appendChild(pv);
    function vals() { var o = {}; inputs.forEach(function (p) { o[p[0]] = p[1].value; }); return o; }
    function upd() { pv.textContent = rbFill(e.cmd, vals()); }
    function go(run) {
      var o = vals(), all = rbSaved();
      for (var k in o) all[k] = o[k];
      try { sessionStorage.setItem('si-rb-vars', JSON.stringify(all)); } catch (x) {}
      sendToShell(rbFill(e.cmd, o), run);
      closeForm();
    }
    function btn(txt, cls, fn) {
      var b = document.createElement('button'); b.type = 'button'; b.textContent = txt;
      if (cls) b.className = cls; b.addEventListener('click', fn); return b;
    }
    var row = document.createElement('div');
    row.appendChild(btn('Copy', 'pri', function () { go(false); }));
    row.appendChild(btn('Run', '', function () { go(true); }));
    row.appendChild(btn('Cancel', '', closeForm));
    f.appendChild(row);
    f.addEventListener('input', upd);
    f.addEventListener('keydown', function (ev) {
      ev.stopPropagation();
      if (ev.key === 'Escape') { ev.preventDefault(); closeForm(); if (active >= 0 && tabs[active] && tabs[active].term) tabs[active].term.focus(); }
      // Enter submits from a field only; on a button it does that button's own click
      else if (ev.key === 'Enter' && ev.target.tagName === 'INPUT') { ev.preventDefault(); go(ev.shiftKey || ev.metaKey || ev.ctrlKey); }
    });
    upd();
    rbPanel.insertBefore(f, rbPanel.querySelector('.si-rb-list'));
    rbForm = f;
    inputs[0][1].focus(); inputs[0][1].select();
  }
  function buildRunbook() {
    if (!hasRunbook) return;
    rbPanel = document.createElement('div');
    rbPanel.className = 'si-rb';
    var open = true;
    try { open = JSON.parse(localStorage.getItem('si-runbook-open') || 'true'); } catch (e) {}
    rbPanel.classList.toggle('is-open', open);
    var btn = root.querySelector('[data-act="runbook"]');
    if (btn) btn.classList.toggle('is-on', open);

    var head = document.createElement('div');
    head.className = 'si-rb-head';
    var find = document.createElement('input');
    find.className = 'si-rb-find'; find.type = 'search'; find.placeholder = 'Filter commands…';
    head.appendChild(find);
    var list = document.createElement('div');
    list.className = 'si-rb-list';
    var hint = document.createElement('div');
    hint.className = 'si-rb-hint';
    hint.textContent = 'Copy puts a command at the prompt (and on the clipboard) · Run also presses Enter';

    window.SI_RUNBOOK.categories.forEach(function (cat) {
      var ch = document.createElement('div');
      ch.className = 'si-rb-cat'; ch.textContent = cat.name;
      list.appendChild(ch);
      cat._catEl = ch; cat._items = [];
      (cat.entries || []).forEach(function (e) {
        var it = document.createElement('div');
        it.className = 'si-rb-item';
        it.innerHTML = '<div class="si-rb-label"></div>' +
          (e.desc ? '<div class="si-rb-desc"></div>' : '') +
          '<div class="si-rb-cmd">' + (e.html || '') + '</div>';
        it.querySelector('.si-rb-label').textContent = e.label || e.cmd;
        it.insertBefore(actButtons('si-rb-acts', function () { return e.cmd; }, function (run) {
          if (e.vars && e.vars.length) { openForm(e, it); return true; } // the form has its own Copy / Run
          return false;
        }), it.firstChild);
        if (e.desc) it.querySelector('.si-rb-desc').textContent = e.desc;
        it._hay = ((e.label || '') + ' ' + (e.desc || '') + ' ' + (e.cmd || '')).toLowerCase();
        it.addEventListener('click', function (ev) {
          if (e.vars && e.vars.length) { openForm(e, it); return; }
          sendToShell(e.cmd, ev.shiftKey || ev.metaKey || ev.ctrlKey); // the row itself: Copy (Shift: Run)
          it.classList.add('flash'); setTimeout(function () { it.classList.remove('flash'); }, 220);
        });
        list.appendChild(it); cat._items.push(it);
      });
    });

    find.addEventListener('input', function () {
      var q = find.value.trim().toLowerCase();
      window.SI_RUNBOOK.categories.forEach(function (cat) {
        var any = false;
        cat._items.forEach(function (it) {
          var ok = !q || it._hay.indexOf(q) >= 0;
          it.style.display = ok ? '' : 'none';
          if (ok) any = true;
        });
        cat._catEl.style.display = any ? '' : 'none';
      });
    });

    if (window.SI_RUNBOOK.name) {
      var ttl = document.createElement('div');
      ttl.className = 'si-rb-title'; ttl.textContent = window.SI_RUNBOOK.name;
      rbPanel.appendChild(ttl);
    }
    rbPanel.appendChild(head); rbPanel.appendChild(list); rbPanel.appendChild(hint);
    addGrip(rbPanel); root.querySelector('.si-term-body').appendChild(rbPanel);
  }
  /* ---------- demos panel: pick a demo script, read it, Copy / Run its commands ---------- */
  var dmPanel = null;
  function buildDemos() {
    if (!hasDemos) return;
    dmPanel = document.createElement('div'); dmPanel.className = 'si-dm';
    var head = document.createElement('div'); head.className = 'si-dm-head';
    var pick = document.createElement('select'); pick.className = 'si-dm-pick'; pick.setAttribute('aria-label', 'Demo');
    window.SI_DEMOS.forEach(function (d, i) { var o = document.createElement('option'); o.value = i; o.textContent = d.title; pick.appendChild(o); });
    head.appendChild(pick);
    var doc = document.createElement('div'); doc.className = 'si-dm-doc';
    // Commands (default) shows only headings and runnable blocks, so the Say
    // lines and notes stay in the speaker's own window; Full shows the script.
    var full = false; try { full = localStorage.getItem('si-demos-view') === 'full'; } catch (e) {}
    var view = document.createElement('button'); view.type = 'button'; view.className = 'si-dm-view';
    function setView() {
      doc.classList.toggle('si-dm-cmds', !full);
      view.textContent = full ? 'Commands only' : 'Full script';
      view.title = full ? 'Show only the commands' : 'Show the whole script, with its notes';
    }
    view.addEventListener('click', function () {
      full = !full; setView();
      try { localStorage.setItem('si-demos-view', full ? 'full' : 'cmds'); } catch (e) {}
    });
    head.appendChild(view);
    function showDemo(i) {
      var d = window.SI_DEMOS[i] || window.SI_DEMOS[0];
      doc.innerHTML = d.html; doc.scrollTop = 0;
      Array.prototype.forEach.call(doc.querySelectorAll('pre.si-dm-run'), function (pre) {
        var wrap = document.createElement('div'); wrap.className = 'si-dm-block';
        pre.parentNode.insertBefore(wrap, pre); wrap.appendChild(pre);
        wrap.appendChild(actButtons('si-dm-acts', function () { return pre.textContent; }));
      });
      // a heading whose section (up to the next heading of its level or higher)
      // has no command is hidden in the Commands view
      var kids = Array.prototype.slice.call(doc.children), lvl = function (el) { var m = /^H(\d)$/.exec(el.tagName); return m ? +m[1] : 0; };
      kids.forEach(function (el, k) {
        var n = lvl(el); if (!n) return;
        var has = false;
        for (var j = k + 1; j < kids.length; j++) {
          var m = lvl(kids[j]); if (m && m <= n) break;
          if (kids[j].classList.contains('si-dm-block')) { has = true; break; }
        }
        if (!has) el.classList.add('si-dm-bare');
      });
      setView();
      try { localStorage.setItem('si-demo-pick', d.file); } catch (e) {}
    }
    var saved = null; try { saved = localStorage.getItem('si-demo-pick'); } catch (e) {}
    var at = 0; window.SI_DEMOS.forEach(function (d, i) { if (d.file === saved) at = i; });
    pick.value = at; showDemo(at);
    pick.addEventListener('change', function () { showDemo(+pick.value); });
    // keys typed in the panel (the drop-down, find-in-page) must not drive the deck
    dmPanel.addEventListener('keydown', function (ev) { ev.stopPropagation(); });
    dmPanel.appendChild(head); dmPanel.appendChild(doc);
    var open = false; try { open = JSON.parse(localStorage.getItem('si-demos-open') || 'false'); } catch (e) {}
    addGrip(dmPanel); root.querySelector('.si-term-body').appendChild(dmPanel);
    if (open) setPanel('demos', true);
  }
  /* one side panel at a time: demos or runbook */
  function setPanel(which, open) {
    [['demos', dmPanel, 'si-demos-open'], ['runbook', rbPanel, 'si-runbook-open'], ['search', srPanel, 'si-search-open']].forEach(function (p) {
      if (!p[1]) return;
      var on = p[0] === which ? open : (open ? false : p[1].classList.contains('is-open'));
      p[1].classList.toggle('is-open', on);
      var b = root.querySelector('[data-act="' + p[0] + '"]'); if (b) b.classList.toggle('is-on', on);
      try { localStorage.setItem(p[2], JSON.stringify(on)); } catch (e) {}
    });
    refit();
  }
  function toggleDemos() { if (dmPanel) setPanel('demos', !dmPanel.classList.contains('is-open')); }
  function toggleRunbook() { if (rbPanel) setPanel('runbook', !rbPanel.classList.contains('is-open')); }
  /* ---------- Viewer tabs: a folder as a tree, one file read-only or in the editor, as many as you like ---------- */
  var viewerSeq = 0, lastShell = null, lastViewer = null;
  function size(n) { return n < 1024 ? n + ' B' : n < 1048576 ? (n / 1024).toFixed(n < 10240 ? 1 : 0) + ' KB' : (n / 1048576).toFixed(1) + ' MB'; }
  function join(d, n) { return d.replace(/\/+$/, '') + '/' + n; }
  function tb(f, title, path) {
    return '<button type="button" data-f="' + f + '" title="' + title + '" aria-label="' + title + '"><svg viewBox="0 0 24 24" width="15" height="15" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">' + path + '</svg></button>';
  }
  /* one context menu at a time, on the page (the drawer's transform would
     shift a fixed menu inside it); items: [label, fn, class] or null for a rule */
  var menuEl = null;
  function closeMenu() { if (menuEl) { menuEl.remove(); menuEl = null; } }
  function showMenu(x, y, items) {
    closeMenu();
    var m = menuEl = document.createElement('div'); m.className = 'si-fs-menu'; m.setAttribute('role', 'menu');
    items.forEach(function (it) {
      if (!it) { m.appendChild(document.createElement('hr')); return; }
      var b = document.createElement('button'); b.type = 'button'; b.setAttribute('role', 'menuitem'); b.textContent = it[0]; if (it[2]) b.className = it[2];
      b.addEventListener('click', function () { closeMenu(); it[1](); });
      m.appendChild(b);
    });
    document.body.appendChild(m);
    m.style.left = Math.max(4, Math.min(x, innerWidth - m.offsetWidth - 4)) + 'px';
    m.style.top = Math.max(4, Math.min(y, innerHeight - m.offsetHeight - 4)) + 'px';
    m.addEventListener('keydown', function (ev) {
      ev.stopPropagation();
      var bs = Array.prototype.slice.call(m.querySelectorAll('button')), i = bs.indexOf(document.activeElement);
      if (ev.key === 'Escape') { ev.preventDefault(); closeMenu(); }
      else if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') { ev.preventDefault(); bs[(i + (ev.key === 'ArrowDown' ? 1 : bs.length - 1)) % bs.length].focus(); }
    });
    m.querySelector('button').focus();
  }
  document.addEventListener('pointerdown', function (ev) { if (menuEl && !menuEl.contains(ev.target)) closeMenu(); }, true);
  window.addEventListener('blur', closeMenu);
  var editorLoad = null; // editor.js (CodeMirror), fetched the first time Edit is pressed
  function loadEditor() {
    if (window.SiEditor) return Promise.resolve();
    return editorLoad || (editorLoad = new Promise(function (ok, fail) {
      var s = document.createElement('script'); s.src = '/_si/term/assets/editor.js';
      s.onload = function () { window.SiEditor ? ok() : fail(); }; s.onerror = function () { editorLoad = null; fail(); };
      document.head.appendChild(s);
    }));
  }
  function fsList(dir) { return fetch(API + 'ls?dir=' + encodeURIComponent(dir)).then(function (r) { if (!r.ok) return r.text().then(function (t) { throw new Error(t); }); return r.json(); }); }
  /* saved: a Viewer from before a reload ({n, dir, file, name, edit, draft, mtime, follow, zoom}) */
  function newViewer(saved) {
    var start = ''; try { start = localStorage.getItem('si-files-dir') || ''; } catch (e) {}
    if (saved && saved.dir) start = saved.dir;
    var n = saved && saved.n || ++viewerSeq; viewerSeq = Math.max(viewerSeq, n);
    var tabEl = document.createElement('button'); tabEl.className = 'si-term-tab';
    tabEl.innerHTML = '<span class="label">Viewer ' + n + '</span><span class="x" title="Close">×</span>';
    tabsEl.appendChild(tabEl);
    var pane = document.createElement('div'); pane.className = 'si-term-pane si-fs-pane';
    bodyEl.appendChild(pane);
    var t = { viewer: true, pane: pane, tabEl: tabEl, zoom: saved && saved.zoom || defZoom(true) };
    pane.style.setProperty('--si-z', t.zoom);
    tabs.push(t); wireTab(t);

    var root0 = '', cur = '';
    pane.innerHTML = '<div class="si-fs"><div class="si-fs-head"><button type="button" data-f="up" title="Parent folder">↑</button>' +
      '<input spellcheck="false" aria-label="Folder" placeholder="Folder"><button type="button" data-f="shell" title="The folder the last shell you used is in">⌂ Shell</button>' +
      '<button type="button" data-f="reload" title="Reload">↻</button></div>' +
      '<div class="si-fs-split"><div class="si-fs-side"><div class="si-fs-tb" role="toolbar" aria-label="Files">' +
      tb('newfile', 'New file', '<path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z"/><path d="M14 3v5h5M12 11v6M9 14h6"/>') +
      tb('newdir', 'New folder', '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M12 10v6M9 13h6"/>') +
      tb('rename', 'Rename (F2)', '<path d="M4 20h4L19 9l-4-4L4 16z"/><path d="M13.5 6.5l4 4"/>') +
      tb('delete', 'Delete', '<path d="M4 7h16M10 11v6M14 11v6M6 7l1 13h10l1-13M9 7V4h6v3"/>') +
      tb('copysel', 'Copy path', '<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V5a2 2 0 0 1 2-2h8"/>') +
      '</div><div class="si-fs-tree" tabindex="-1"></div></div><div class="si-fs-view"><div class="si-fs-vh"><span class="nm">No file open</span><span class="in"></span>' +
      '<span class="ok"></span><button type="button" data-f="follow" title="Follow: show the file as it changes on disk, scrolled to the end (for logs)" hidden>Follow</button>' +
      '<button type="button" data-f="edit" title="Edit this file" hidden>Edit</button>' +
      '<button type="button" data-f="spot" title="Spotlight the selected lines for the audience (Esc clears)" hidden>Spotlight</button>' +
      '<button type="button" data-f="save" class="pri" title="Save (' + MOD + 'S)" hidden>Save</button><button type="button" data-f="revert" title="Back to the file as saved" hidden>Revert</button>' +
      '<button type="button" data-f="done" title="Back to the read-only view" hidden>Done</button>' +
      '<button type="button" data-f="copy" title="Copy the path">Copy path</button></div><div class="si-fs-ask" hidden></div><div class="si-fs-body" tabindex="-1"><div class="si-fs-msg">Pick a file in the tree. Double-click a folder to make it the top.</div></div></div></div></div>';
    var pathEl = pane.querySelector('input'), tree = pane.querySelector('.si-fs-tree');
    var vName = pane.querySelector('.si-fs-vh .nm'), vInfo = pane.querySelector('.si-fs-vh .in'), body = pane.querySelector('.si-fs-body');
    var label = tabEl.querySelector('.label'), askEl = pane.querySelector('.si-fs-ask'), okEl = pane.querySelector('.si-fs-vh .ok');
    var btn = function (f) { return pane.querySelector('[data-f="' + f + '"]'); };
    var file = null, dirty = false, curName = ''; // file: the cat answer for cur (text, mtime)
    var following = !!(saved && saved.follow), noticed = '', polling = false; // Follow, and the changed-on-disk notice while editing
    function setDirty(on) { dirty = on; label.textContent = 'Viewer · ' + curName + (on ? ' ●' : ''); }
    function editing() { return !!t.editor; }
    function buttons() {
      btn('edit').hidden = editing() || !file || typeof file.text !== 'string';
      btn('follow').hidden = editing() || !file || !!file.image || !!file.binary;
      btn('follow').classList.toggle('is-on', following);
      ['save', 'revert', 'done', 'spot'].forEach(function (f) { btn(f).hidden = !editing(); });
    }
    /* a question inside the panel (no confirm()): [label, fn, primary] choices */
    function ask(msg, choices) {
      askEl.innerHTML = '<span></span>'; askEl.firstChild.textContent = msg;
      choices.forEach(function (c) {
        var b = document.createElement('button'); b.type = 'button'; b.textContent = c[0]; if (c[2]) b.className = c[2] === true ? 'pri' : c[2];
        b.addEventListener('click', function () { askEl.hidden = true; c[1](); });
        askEl.appendChild(b);
      });
      askEl.hidden = false;
      var first = askEl.querySelector('button.pri') || askEl.querySelector('button'); if (first) first.focus();
    }
    /* unsaved edits: Save / Discard / Keep editing; then() runs once they are saved or dropped */
    t.leave = function (then) {
      if (!editing() || !dirty) return true;
      ask(curName + ' has unsaved changes.', [
        ['Save', function () { save(false, then); }, true],
        ['Discard', function () { setDirty(false); then(); }],
        ['Keep editing', function () { t.editor.focus(); }],
      ]);
      return false;
    };
    function stopEditing() { if (t.editor) { try { t.editor.destroy(); } catch (e) {} t.editor = null; } body.classList.remove('is-edit'); askEl.hidden = true; setDirty(false); }
    function startEditing(then) {
      if (!file || typeof file.text !== 'string') return;
      loadEditor().then(function () {
        if (editing() || !file) return;
        body.innerHTML = ''; body.classList.add('is-edit');
        var holder = document.createElement('div'); holder.className = 'si-fs-ed'; body.appendChild(holder);
        t.editor = window.SiEditor.create(holder, { doc: file.text, file: cur,
          onChange: function () { var d = t.editor && t.editor.getText() !== file.text; if (d !== dirty) setDirty(d); },
          onSave: function () { save(false); } });
        buttons();
        if (typeof then === 'function') then(); else t.editor.focus();
      }, function () { ask('The editor did not load.', [['OK', function () {}]]); });
    }
    function save(force, then) {
      if (!t.editor) return;
      var text = t.editor.getText(), p = cur;
      fetch(API + 'save', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ path: p, text: text, mtime: file.mtime, force: !!force }) }).then(function (r) {
        if (r.status === 409) {
          ask(curName + ' changed on disk since you opened it.', [
            ['Reload', function () { reload(); }],
            ['Overwrite', function () { save(true, then); }, true],
            ['Keep editing', function () { t.editor && t.editor.focus(); }],
          ]);
          return;
        }
        if (!r.ok) return r.text().then(function (m) { ask('Not saved: ' + m.trim(), [['OK', function () { t.editor && t.editor.focus(); }]]); });
        return r.json().then(function (j) {
          if (cur !== p) return;
          file.mtime = j.mtime; file.text = text; file.size = j.size; askEl.hidden = true;
          setDirty(t.editor ? t.editor.getText() !== text : false);
          vInfo.textContent = size(j.size) + ' · ' + (text.split('\n').length) + ' lines';
          okEl.textContent = 'Saved'; clearTimeout(okEl._t); okEl._t = setTimeout(function () { okEl.textContent = ''; }, 1500);
          if (then) then();
        });
      }, function (err) { ask('Not saved: ' + err.message, [['OK', function () {}]]); });
    }
    /* the file as it is on disk now, into the editor */
    function reload() {
      fetchFile(cur).then(function (j) {
        if (typeof j.text !== 'string') { stopEditing(); openFile(cur, curName); return; }
        file = j; if (t.editor) t.editor.setText(j.text); setDirty(false); askEl.hidden = true;
      });
    }
    /* the tree: holders[dir] is the element a listed folder's rows are in, opened
       the folders shown open (kept across a refresh), sel the row picked last */
    var holders = {}, opened = {}, expanders = {}, sel = null;
    /* a reload brings the folders back open and the tree where it was scrolled */
    var treeTop = saved && saved.treeTop || 0, treeReady = false; // ready: the folders kept open are listed
    if (saved && saved.open) saved.open.forEach(function (p) { opened[p] = true; });
    t.onShow = function () { if (treeTop && treeReady && tree.clientHeight) { tree.scrollTop = treeTop; treeTop = 0; } };
    function tbState() {
      ['rename', 'delete', 'copysel'].forEach(function (f) { btn(f).disabled = !sel; });
    }
    function pick(row, p, isDir) {
      Array.prototype.forEach.call(tree.querySelectorAll('.is-on'), function (x) { x.classList.remove('is-on'); });
      if (row) row.classList.add('is-on');
      sel = row ? { path: p, dir: isDir, row: row } : null; tbState();
    }
    /* the rows of one folder; resolves once the folders kept open below it are listed */
    function rows(holder, dir, entries, depth) {
      holders[dir] = { el: holder, depth: depth };
      holder.innerHTML = '';
      var pend = [];
      entries.forEach(function (e) {
        var row = document.createElement('div'); row.className = 'si-fs-row' + (e.name.charAt(0) === '.' ? ' dot' : '');
        row.style.paddingLeft = (8 + depth * 14) + 'px';
        var p = join(dir, e.name); row.title = p;
        row.innerHTML = '<span class="ic">' + (e.dir ? '▸' : '·') + '</span><span class="nm"></span>' + (e.dir ? '' : '<span class="sz">' + size(e.size) + '</span>');
        row.querySelector('.nm').textContent = e.name + (e.dir ? '/' : '');
        holder.appendChild(row);
        row.addEventListener('contextmenu', function (ev) {
          ev.preventDefault(); ev.stopPropagation(); pick(row, p, e.dir); treeMenu(ev.clientX, ev.clientY, true);
        });
        if (e.dir) {
          var kids = document.createElement('div'); kids.hidden = true; holder.appendChild(kids);
          var expand = expanders[p] = function (open) {
            kids.hidden = !open; row.querySelector('.ic').textContent = open ? '▾' : '▸';
            if (open) opened[p] = true; else delete opened[p];
            if (!open || holders[p] && holders[p].el === kids && kids.childNodes.length) return Promise.resolve();
            return fsList(p).then(function (j) { return rows(kids, j.dir, j.entries, depth + 1); }, function (err) { kids.textContent = String(err.message); });
          };
          row.addEventListener('click', function () { if (row.querySelector('input')) return; pick(row, p, true); expand(kids.hidden); });
          row.addEventListener('dblclick', function () { go(p); });
          if (opened[p]) pend.push(expand(true));
        } else {
          row.addEventListener('click', function () { if (row.querySelector('input')) return; pick(row, p, false); openFile(p, e.name); });
        }
        if (sel && sel.path === p) pick(row, p, e.dir);
      });
      return Promise.all(pend);
    }
    function refresh(dir) {
      var h = holders[dir];
      if (!h || dir === root0) return go(root0);
      return fsList(dir).then(function (j) { rows(h.el, j.dir, j.entries, h.depth); });
    }
    function go(dir) {
      return fsList(dir).then(function (j) {
        if (root0 && j.dir !== root0) { opened = {}; sel = null; }
        root0 = j.dir; pathEl.value = j.dir; holders = {}; expanders = {};
        try { localStorage.setItem('si-files-dir', j.dir); } catch (e) {}
        var done = rows(tree, j.dir, j.entries, 0); tbState();
        if (j.more) { var m = document.createElement('div'); m.className = 'si-fs-msg'; m.textContent = 'Showing the first 2000 entries.'; tree.appendChild(m); }
        return done;
      }, function (err) { tree.innerHTML = '<div class="si-fs-msg"></div>'; tree.firstChild.textContent = 'Cannot open ' + dir + ': ' + err.message; });
    }
    /* file operations: POST a JSON body; an error's text is the message */
    function op(name, body) {
      return fetch(API + name, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then(function (r) {
        if (!r.ok) return r.text().then(function (m) { throw new Error(m.trim()); });
        return r.status === 204 ? {} : r.json();
      });
    }
    function parentOf(p) { return p.replace(/\/[^\/]+\/?$/, '') || '/'; }
    function targetDir() { return !sel ? root0 : sel.dir ? sel.path : parentOf(sel.path); }
    /* a name typed in place: Enter commits (commit returns a promise; a refusal
       keeps the field, marked), Escape or leaving the field cancels */
    function nameInput(row, value, commit, cancel) {
      var inp = document.createElement('input'); inp.spellcheck = false; inp.value = value; inp.setAttribute('aria-label', 'Name');
      var nm = row.querySelector('.nm'); if (nm) nm.hidden = true;
      row.insertBefore(inp, nm ? nm.nextSibling : null);
      var done = false;
      function end() { done = true; inp.remove(); if (nm) nm.hidden = false; }
      inp.addEventListener('keydown', function (ev) {
        if (ev.key === 'Escape') { ev.preventDefault(); end(); cancel(); tree.focus(); }
        else if (ev.key === 'Enter') {
          ev.preventDefault();
          var v = inp.value.trim();
          if (!v || v === value) { end(); cancel(); return; }
          done = true;
          commit(v).then(function () { inp.remove(); if (nm) nm.hidden = false; }, function (err) {
            done = false; inp.classList.add('bad'); inp.title = err.message;
            ask(err.message, [['OK', function () { inp.focus(); }, true]]);
          });
        } else inp.classList.remove('bad');
      });
      inp.addEventListener('blur', function () { setTimeout(function () { if (!done && document.activeElement !== inp && askEl.hidden) { end(); cancel(); } }, 0); });
      inp.focus();
      var dot = value.lastIndexOf('.'); inp.setSelectionRange(0, dot > 0 ? dot : value.length);
    }
    function newItem(folder) {
      var d = targetDir();
      (d === root0 || !expanders[d] ? Promise.resolve() : expanders[d](true)).then(function () {
        var h = holders[d] || holders[root0]; if (!h) return;
        var row = document.createElement('div'); row.className = 'si-fs-row'; row.style.paddingLeft = (8 + h.depth * 14) + 'px';
        row.innerHTML = '<span class="ic">' + (folder ? '▸' : '·') + '</span>';
        h.el.insertBefore(row, h.el.firstChild);
        nameInput(row, '', function (name) {
          return op('create', { dir: d, name: name, folder: folder }).then(function (j) {
            row.remove(); sel = { path: j.path, dir: folder };
            return refresh(d).then(function () { if (!folder) openFile(j.path, name, true); });
          });
        }, function () { row.remove(); });
      });
    }
    function renameSel() {
      if (!sel || !sel.row) return;
      var old = sel.path, isDir = sel.dir, base = old.split(/[\\/]/).pop();
      nameInput(sel.row, base, function (name) {
        return op('rename', { path: old, name: name }).then(function (j) {
          if (opened[old]) { opened[j.path] = true; delete opened[old]; }
          if (cur === old || cur.indexOf(old + '/') === 0) { // the open file moved with it
            cur = j.path + cur.slice(old.length); if (cur === j.path) curName = name;
            vName.textContent = curName; vName.title = cur; tabEl.title = cur; setDirty(dirty);
          }
          sel = { path: j.path, dir: isDir };
          return refresh(parentOf(old));
        });
      }, function () {});
    }
    function deleteSel() {
      if (!sel) return;
      var p = sel.path, isDir = sel.dir;
      fetch(API + 'stat?count=1&path=' + encodeURIComponent(p)).then(function (r) { return r.ok ? r.json() : {}; }).then(function (s) {
        var what = s.link ? 'the link ' + p + ' (what it points to stays)' : s.dir || isDir ?
          'the folder ' + p + (s.items ? ' and the ' + s.items + (s.items === 1 ? ' item' : ' items') + ' in it' : ' (empty)') : p;
        ask('Delete ' + what + '? This cannot be undone.', [
          ['Cancel', function () { tree.focus(); }],
          ['Delete', function () {
            op('delete', { path: p }).then(function () {
              delete opened[p]; if (sel && sel.path === p) sel = null;
              if (cur === p || cur.indexOf(p + '/') === 0) { // the open file went with it
                stopEditing(); cur = ''; curName = ''; file = null; following = false; buttons();
                vName.textContent = 'No file open'; vInfo.textContent = ''; label.textContent = 'Viewer ' + n;
                body.innerHTML = '<div class="si-fs-msg"></div>'; body.firstChild.textContent = 'Deleted ' + p + '.';
              }
              return refresh(parentOf(p));
            }).catch(function (err) { ask('Not deleted: ' + err.message, [['OK', function () {}]]); });
          }, 'danger'],
        ]);
      });
    }
    function copySel() { var p = sel ? sel.path : cur; if (p && navigator.clipboard) navigator.clipboard.writeText(p).catch(function () {}); }
    function revealSel() {
      var p = sel ? sel.path : cur; if (!p) return;
      ask('', [['Copy path', copySel], ['OK', function () {}, true]]);
      var sp = askEl.firstChild; sp.innerHTML = '<span class="p"></span>'; sp.firstChild.textContent = p;
    }
    function treeMenu(x, y, onRow) {
      var items = [['New file…', function () { newItem(false); }], ['New folder…', function () { newItem(true); }]];
      if (onRow) items.push(null, ['Rename…', renameSel], ['Copy path', copySel], ['Reveal path', revealSel], null, ['Delete…', deleteSel, 'danger']);
      showMenu(x, y, items);
    }
    tree.addEventListener('contextmenu', function (ev) { ev.preventDefault(); pick(null); treeMenu(ev.clientX, ev.clientY, false); });
    tree.addEventListener('keydown', function (ev) {
      if (ev.target.tagName === 'INPUT') return;
      if (ev.key === 'F2') { ev.preventDefault(); renameSel(); }
      else if ((ev.key === 'Delete' || (ev.key === 'Backspace' && ev.metaKey)) && sel) { ev.preventDefault(); deleteSel(); }
    });
    btn('newfile').addEventListener('click', function () { newItem(false); });
    btn('newdir').addEventListener('click', function () { newItem(true); });
    btn('rename').addEventListener('click', renameSel);
    btn('delete').addEventListener('click', deleteSel);
    btn('copysel').addEventListener('click', copySel);
    function fetchFile(p, tail) { return fetch(API + 'cat?edit=1' + (tail ? '&tail=1' : '') + '&path=' + encodeURIComponent(p)).then(function (r) { if (!r.ok) return r.text().then(function (t) { throw new Error(t); }); return r.json(); }); }
    function atEnd() { return body.scrollHeight - body.scrollTop - body.clientHeight < 24; }
    /* a text file into the read-only view; scroll: 'end', 'keep' or the top */
    function showText(j, scroll) {
      vInfo.textContent = size(j.size) + (j.first > 1 ? ' · lines ' + j.first + '–' + (j.first + j.lines - 1) : j.lines ? ' · ' + j.lines + ' lines' : '') + (j.truncated ? (j.tail ? ' · last 1 MB' : ' · first 1 MB') : '');
      if (j.image) { body.innerHTML = '<img class="si-fs-img" alt="">'; body.firstChild.src = API + 'raw?path=' + encodeURIComponent(j.path) + '&m=' + j.mtime; return; }
      if (j.binary) { body.innerHTML = '<div class="si-fs-msg">A binary file: nothing to show as text.</div>'; return; }
      var top = body.scrollTop, pre = document.createElement('pre'); pre.className = 'si-fs-code';
      if (j.first > 1) { pre.style.counterReset = 'ln ' + (j.first - 1); pre.style.setProperty('--si-lnw', String(j.first + j.lines).length + 1.2 + 'ch'); } // the tail of a big file: its real line numbers
      pre.innerHTML = j.html.split('\n').map(function (l) { return '<span class="ln">' + (l || ' ') + '</span>'; }).join('');
      body.innerHTML = ''; body.appendChild(pre);
      /* a press on a line number spotlights that line, Shift extends, the same line again clears */
      pre.addEventListener('mousedown', function (ev) {
        var ln = ev.target.closest && ev.target.closest('.ln'); if (!ln || ev.button !== 0) return;
        var gut = ln.getBoundingClientRect().left + (parseFloat(getComputedStyle(ln, '::before').width) || 0) + 10;
        if (ev.clientX > gut) return;
        ev.preventDefault(); body.focus({ preventScroll: true });
        var n = Array.prototype.indexOf.call(pre.children, ln) + 1;
        if (ev.shiftKey && spot) spot = { a: spot.a, from: Math.min(spot.a, n), to: Math.max(spot.a, n) };
        else if (spot && spot.from === n && spot.to === n) spot = null;
        else spot = { a: n, from: n, to: n };
        paintSpot();
      });
      paintSpot();
      if (hitLine && scroll !== 'end') markLine(hitLine, scroll === 'keep');
      else body.scrollTop = scroll === 'end' ? body.scrollHeight : scroll === 'keep' ? top : 0;
    }
    /* spot: the lines spotlit ({a: the anchor, from, to}), purely on screen */
    var spot = null, hitLine = 0;
    function paintSpot() {
      var pre = body.querySelector('.si-fs-code'); if (!pre) return;
      pre.classList.toggle('is-spot', !!spot);
      Array.prototype.forEach.call(pre.children, function (ln, k) { ln.classList.toggle('on', !!spot && k + 1 >= spot.from && k + 1 <= spot.to); });
    }
    /* the line a search opened: marked and scrolled to a third of the view */
    function markLine(n, noScroll) {
      hitLine = n;
      var pre = body.querySelector('.si-fs-code'); if (!pre) return;
      Array.prototype.forEach.call(pre.querySelectorAll('.ln.hit'), function (x) { x.classList.remove('hit'); });
      var ln = pre.children[n - 1]; if (!ln) return;
      ln.classList.add('hit');
      if (!noScroll) body.scrollTop = Math.max(0, ln.offsetTop - body.clientHeight / 3);
    }
    function openFile(p, name, edit, then, line) {
      if (!t.leave(function () { openFile(p, name, edit, then, line); })) return;
      if (p === cur && file && !edit && !editing() && line) { markLine(line); return; } // already showing: just go to the line
      stopEditing();
      if (p !== cur) spot = null;
      hitLine = line || 0;
      cur = p; curName = name; file = null; buttons(); vName.textContent = name; vName.title = p; vInfo.textContent = ''; setDirty(false); tabEl.title = p;
      body.innerHTML = '<div class="si-fs-msg">Loading…</div>';
      fetchFile(p, following).then(function (j) {
        if (cur !== p) return;
        file = j; buttons(); showText(j, following ? 'end' : 0);
        if (edit) startEditing(then);
      }, function (err) { body.innerHTML = '<div class="si-fs-msg"></div>'; body.firstChild.textContent = String(err.message); });
    }
    /* Follow: once a second (while this tab shows), a cheap stat; when the file
       changed, the read-only view is read again and stays at the end if it was
       there. The editor is never refreshed under you: a notice instead. */
    function poll() {
      if (polling || !cur || !file || document.hidden || !root.classList.contains('is-open') || !pane.classList.contains('is-active')) return;
      if (!editing() && !following) return;
      polling = true;
      var p = cur, done = function () { polling = false; };
      fetch(API + 'stat?path=' + encodeURIComponent(p)).then(function (r) { return r.ok ? r.json() : null; }).then(function (s) {
        if (!s || cur !== p || !file || (s.mtime === file.mtime && s.size === file.size)) return;
        if (editing()) {
          if (noticed !== s.mtime) {
            noticed = s.mtime;
            ask(curName + ' changed on disk.', [['Reload', function () { reload(); }], ['Keep editing', function () { t.editor && t.editor.focus(); }, true]]);
          }
          return;
        }
        return fetchFile(p, true).then(function (j) {
          if (cur !== p || editing() || !following) return;
          var end = atEnd(); file = j; buttons(); showText(j, end ? 'end' : 'keep');
        });
      }).then(done, done);
    }
    var timer = setInterval(poll, 1000);
    t.stop = function () { clearInterval(timer); };
    btn('follow').addEventListener('click', function () {
      following = !following; buttons();
      if (!following || !file) return;
      if (file.truncated && !file.tail) fetchFile(cur, true).then(function (j) { if (following && !editing()) { file = j; buttons(); showText(j, 'end'); } });
      else body.scrollTop = body.scrollHeight;
    });
    pathEl.addEventListener('keydown', function (ev) { if (ev.key === 'Enter') go(pathEl.value); });
    pane.addEventListener('keydown', function (ev) {
      ev.stopPropagation(); // keys typed here never drive the deck
      if (ev.key === 'Escape' && spot && !editing()) { ev.preventDefault(); spot = null; paintSpot(); return; }
      if ((ev.metaKey || ev.ctrlKey) && (ev.key === 's' || ev.key === 'S') && editing()) { ev.preventDefault(); save(false); }
    });
    btn('edit').addEventListener('click', startEditing);
    btn('spot').addEventListener('click', function () { if (t.editor && t.editor.spotlight) { t.editor.spotlight(); t.editor.focus(); } });
    btn('save').addEventListener('click', function () { save(false); });
    btn('revert').addEventListener('click', function () { if (t.editor && file) { t.editor.setText(file.text); setDirty(false); askEl.hidden = true; t.editor.focus(); } });
    btn('done').addEventListener('click', function () { if (t.leave(function () { openFile(cur, curName); })) openFile(cur, curName); });
    pane.querySelector('[data-f="up"]').addEventListener('click', function () { go(root0.replace(/\/[^\/]+\/?$/, '') || '/'); });
    pane.querySelector('[data-f="reload"]').addEventListener('click', function () { go(root0); if (cur && !editing()) openFile(cur, curName); });
    pane.querySelector('[data-f="shell"]').addEventListener('click', function () {
      var sh = lastShell && tabs.indexOf(lastShell) >= 0 ? lastShell : null; if (!sh || !sh.id) return;
      fetch(API + 'cwd?id=' + sh.id).then(function (r) { return r.json(); }).then(function (j) { go(j.dir); });
    });
    pane.querySelector('[data-f="copy"]').addEventListener('click', function () { if (cur && navigator.clipboard) navigator.clipboard.writeText(cur); });
    /* for quick open and search: the tree's folder, and a file (at a line) here */
    t.dir = function () { return root0; };
    t.open = function (p, line, fresh) { if (fresh) cur = null; openFile(p, p.split(/[\\/]/).pop(), false, null, line); }; /* a Windows path too; fresh: read it again */
    /* what a reload needs to bring this tab back, unsaved edits included */
    t.snap = function () {
      return { k: 'v', n: n, dir: root0, file: cur || null, name: curName, edit: editing(), follow: following, zoom: t.zoom,
        open: Object.keys(opened), treeTop: tree.clientHeight ? tree.scrollTop : treeTop,
        draft: editing() && dirty ? t.editor.getText() : null, mtime: file && file.mtime };
    };
    go(start).then(function () {
      treeReady = true; t.onShow();
      if (!saved || !saved.file) return;
      openFile(saved.file, saved.name || saved.file.split(/[\\/]/).pop(), saved.edit, function () {
        if (saved.draft == null || !t.editor) return;
        t.editor.setText(saved.draft); file.mtime = saved.mtime; setDirty(true); // a save still checks the file against the version the edits began from
      }, saved.line);
    });
    select(tabs.length - 1, restoring);
  }
  /* ---------- quick open (⌘P) and search in files (⌘⇧F): over the active Viewer's folder, else the deck's ---------- */
  function esc(x) { return String(x).replace(/[&<>"]/g, function (c) { return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' }[c]; }); }
  function activeViewer() { var t = tabs[active]; return t && t.viewer ? t : null; }
  function searchDir() { var v = activeViewer(); return v ? v.dir() : ''; }
  function alive(t) { return t && tabs.indexOf(t) >= 0 ? t : null; }
  /* a file into a Viewer at a line: v, else a new Viewer on dir */
  function openAt(v, path, line, dir, fresh) {
    show(true);
    if (v) { select(tabs.indexOf(v)); v.open(path, line, fresh); return; }
    newViewer({ dir: dir, file: path, line: line });
  }
  function focusTab() { var t = tabs[active]; if (!t) return; if (!t.viewer) t.term.focus(); else if (t.editor) t.editor.focus(); else { var b = t.pane.querySelector('.si-fs-body'); if (b) b.focus({ preventScroll: true }); } }
  var qo = null;
  function quickOpen() {
    show(true);
    if (qo) { qo.focus(); qo.select(); return; }
    var dir = searchDir(), viewer = activeViewer();
    var el = document.createElement('div'); el.className = 'si-qo'; el.setAttribute('role', 'dialog'); el.setAttribute('aria-label', 'Go to file');
    el.innerHTML = '<input spellcheck="false" placeholder="Go to file…" aria-label="Go to file"><div class="si-qo-list" role="listbox"></div><div class="si-qo-hint"></div>';
    root.appendChild(el);
    var input = qo = el.firstChild, list = el.children[1], hint = el.children[2], files = [], at = 0, n = 0, timer = 0, base = '';
    function say(x) { hint.textContent = x; }
    var help = '⏎ open' + (viewer ? '' : ' in a new Viewer') + ' · ' + (mac ? '⌘' : 'Ctrl+') + '⏎ in a new Viewer · Esc close';
    function close() { clearTimeout(timer); el.remove(); qo = null; focusTab(); }
    function marked(rel, q) {
      var k = rel.lastIndexOf('/') + 1, lq = q.toLowerCase(), lr = rel.toLowerCase();
      var pick = function (from) { var on = {}, qi = 0; for (var i = from; i < lr.length && qi < lq.length; i++) if (lr[i] === lq[qi]) { on[i] = 1; qi++; } return qi === lq.length ? on : null; };
      var on = pick(k) || pick(0) || {}; // the file name alone first, as the server scores it
      var h = function (a, b) { var o = ''; for (var i = a; i < b; i++) o += on[i] ? '<b>' + esc(rel[i]) + '</b>' : esc(rel[i]); return o; };
      return '<span class="nm">' + h(k, rel.length) + '</span><span class="dir">' + h(0, k) + '</span>';
    }
    function paint(q) {
      list.innerHTML = files.map(function (f, i) { return '<div class="si-qo-row' + (i === at ? ' is-on' : '') + '" role="option" data-i="' + i + '">' + marked(f.rel, q) + '</div>'; }).join('');
      var on = list.children[at]; if (on) on.scrollIntoView({ block: 'nearest' });
    }
    function find() {
      var q = input.value.replace(/\s+/g, ''), my = ++n;
      fetch(API + 'find?dir=' + encodeURIComponent(dir) + '&q=' + encodeURIComponent(q)).then(function (r) {
        if (!r.ok) return r.text().then(function (m) { throw new Error(m.trim()); });
        return r.json();
      }).then(function (j) {
        if (my !== n || qo !== input) return;
        base = j.dir; files = j.files || []; at = 0; paint(q);
        say((files.length ? '' : 'No file matches. ') + help + ' · in ' + base + (j.more ? ' · top 50' : ''));
      }, function (err) { if (my === n) say(err.message); });
    }
    function go(fresh) {
      var f = files[at]; if (!f) return;
      close(); openAt(fresh ? null : viewer, f.path, 0, base);
    }
    input.addEventListener('input', function () { clearTimeout(timer); timer = setTimeout(find, 60); });
    el.addEventListener('keydown', function (ev) {
      ev.stopPropagation();
      if (ev.key === 'Escape') { ev.preventDefault(); close(); }
      else if (ev.key === 'ArrowDown' || ev.key === 'ArrowUp') {
        ev.preventDefault(); if (!files.length) return;
        at = (at + (ev.key === 'ArrowDown' ? 1 : files.length - 1)) % files.length; paint(input.value.replace(/\s+/g, ''));
      } else if (ev.key === 'Enter') { ev.preventDefault(); go(mac ? ev.metaKey : ev.ctrlKey); }
    });
    list.addEventListener('mousedown', function (ev) {
      var row = ev.target.closest('.si-qo-row'); if (!row) return;
      ev.preventDefault(); at = +row.dataset.i; go(mac ? ev.metaKey : ev.ctrlKey);
    });
    input.addEventListener('blur', function () { setTimeout(function () { if (qo === input && !el.contains(document.activeElement)) close(); }, 0); });
    say(help); input.focus(); find();
  }
  var srPanel = null, srInput = null;
  function buildSearch() {
    srPanel = document.createElement('div'); srPanel.className = 'si-rb si-sr';
    srPanel.innerHTML = '<div class="si-rb-head"><input class="si-rb-find" type="search" placeholder="Search in files…" spellcheck="false" aria-label="Search in files">' +
      '<button type="button" class="si-sr-t" data-o="case" title="Match case" aria-pressed="false">Aa</button>' +
      '<button type="button" class="si-sr-t" data-o="re" title="Regular expression" aria-pressed="false">.*</button>' +
      '<button type="button" class="si-sr-t si-sr-stop" title="Stop the search" hidden>Stop</button></div>' +
      '<div class="si-sr-sum"></div><div class="si-rb-list"></div>';
    var input = srInput = srPanel.querySelector('input'), sum = srPanel.querySelector('.si-sr-sum'), list = srPanel.querySelector('.si-rb-list');
    var opt = { case: false, re: false }, timer = 0, n = 0;
    Array.prototype.forEach.call(srPanel.querySelectorAll('.si-sr-t[data-o]'), function (b) {
      b.addEventListener('click', function () {
        opt[b.dataset.o] = !opt[b.dataset.o]; b.classList.toggle('is-on', opt[b.dataset.o]); b.setAttribute('aria-pressed', String(opt[b.dataset.o]));
        run(); input.focus();
      });
    });
    /* the results stream in (newline-delimited JSON, flushed file by file) and
       are drawn as they come; Stop, or a new search, cancels the walk */
    var ctl = null, stopB = srPanel.querySelector('.si-sr-stop');
    function stop() { if (ctl) { ctl.abort(); ctl = null; } stopB.hidden = true; }
    stopB.addEventListener('click', function () { var was = !!ctl; stop(); n++; if (was) sum.textContent += ' · stopped'; input.focus(); });
    function run() {
      clearTimeout(timer); stop();
      var q = input.value, my = ++n;
      if (!q) { list.innerHTML = ''; sum.textContent = ''; return; }
      var dir = searchDir(), from = activeViewer() || alive(lastViewer);
      var c = ctl = new AbortController(), base = '', files = 0, hits = 0, last = null, buf = '', finished = false;
      sum.textContent = 'Searching…'; list.innerHTML = ''; stopB.hidden = false;
      function tally(more, done) {
        sum.textContent = (done ? '' : 'Searching… ') + hits + (hits === 1 ? ' match' : ' matches') + ' in ' + files + (files === 1 ? ' file' : ' files') + (more ? ' (the first 1000)' : '') + (base ? ' · ' + base : '');
        sum.title = base;
      }
      function line(l) {
        if (!last || last.path !== l.path) {
          files++;
          var h = document.createElement('div'); h.className = 'si-sr-file'; h.title = l.path;
          h.innerHTML = esc(l.rel) + '<span class="n">0</span>';
          list.appendChild(h); last = { path: l.path, n: h.lastChild, count: 0 };
        }
        last.n.textContent = ++last.count;
        var row = document.createElement('div'), tx = '', k = 0; row.className = 'si-sr-line'; row.title = l.rel + ':' + l.line;
        (l.hits || []).forEach(function (hh) { tx += esc(l.text.slice(k, hh[0])) + '<mark>' + esc(l.text.slice(hh[0], hh[1])) + '</mark>'; k = hh[1]; hits++; });
        tx += esc(l.text.slice(k));
        row.innerHTML = '<span class="no">' + l.line + '</span><span class="tx">' + tx + '</span>';
        row.addEventListener('click', function () { var v = activeViewer() || alive(lastViewer) || alive(from); openAt(v, l.path, l.line, base); });
        list.appendChild(row);
      }
      function take(o) {
        if (o.done) { hits = o.hits; finished = true; tally(o.more, true); return; }
        if (o.path) line(o); else if (o.dir) base = o.dir;
      }
      fetch(API + 'grep?stream=1&dir=' + encodeURIComponent(dir) + '&q=' + encodeURIComponent(q) + (opt.case ? '&case=1' : '') + (opt.re ? '&re=1' : ''), { signal: c.signal }).then(function (r) {
        if (!r.ok) return r.text().then(function (m) { throw new Error(m.trim()); });
        var reader = r.body.getReader(), dec = new TextDecoder();
        return (function pump() {
          return reader.read().then(function (x) {
            if (my !== n) { reader.cancel().catch(function () {}); return; }
            buf += x.done ? dec.decode() : dec.decode(x.value, { stream: true });
            var k; while ((k = buf.indexOf('\n')) >= 0) { var ln = buf.slice(0, k); buf = buf.slice(k + 1); if (ln) take(JSON.parse(ln)); }
            if (x.done) { if (ctl === c) { ctl = null; stopB.hidden = true; } return; }
            if (!finished) tally(false, false);
            return pump();
          });
        })();
      }).catch(function (err) {
        if (my !== n || err.name === 'AbortError') return;
        stop(); sum.textContent = err.message; list.innerHTML = '';
      });
    }
    input.addEventListener('input', function () { clearTimeout(timer); timer = setTimeout(run, 250); });
    srPanel.addEventListener('keydown', function (ev) {
      ev.stopPropagation();
      if (ev.key === 'Enter' && ev.target === input) { ev.preventDefault(); run(); }
      else if (ev.key === 'Escape') { ev.preventDefault(); if (ctl) { stopB.click(); return; } setPanel('search', false); focusTab(); }
    });
    addGrip(srPanel); root.querySelector('.si-term-body').appendChild(srPanel);
    var open = false; try { open = JSON.parse(localStorage.getItem('si-search-open') || 'false'); } catch (e) {}
    if (open) setPanel('search', true);
  }
  function openSearch(toggle) {
    show(true);
    if (toggle && srPanel.classList.contains('is-open')) { setPanel('search', false); return; }
    setPanel('search', true); srInput.focus(); srInput.select();
  }
  /* ⌘P and ⌘⇧F (Ctrl elsewhere) anywhere in the drawer; on Linux and Windows
     Ctrl+P in a shell stays the shell's (previous command) */
  root.addEventListener('keydown', function (ev) {
    if (!(mac ? ev.metaKey : ev.ctrlKey) || ev.altKey) return;
    var k = (ev.key || '').toLowerCase();
    if (k === 'p' && !ev.shiftKey) {
      var t = tabs[active]; if (!mac && t && !t.viewer && t.pane.contains(ev.target)) return;
      ev.preventDefault(); ev.stopPropagation(); quickOpen();
    } else if (k === 'f' && ev.shiftKey) { ev.preventDefault(); ev.stopPropagation(); openSearch(); }
  }, true);
  buildRunbook();
  buildDemos();
  buildSearch();
  root.querySelector('[data-act="open"]').addEventListener('click', quickOpen);
  root.querySelector('[data-act="search"]').addEventListener('click', function () { openSearch(true); });
  /* browser windows come from the deck runtime (si play); a lab page has none */
  var webBtn = root.querySelector('[data-act="web"]');
  if (window.SI && SI.run && document.querySelector('[data-si-action="browser"]')) webBtn.addEventListener('click', function () { SI.run('browser'); });
  else webBtn.remove();
  root.querySelector('[data-act="files"]').addEventListener('click', function () { show(true); newViewer(); });
  var rbBtn = root.querySelector('[data-act="runbook"]');
  if (rbBtn) rbBtn.addEventListener('click', toggleRunbook);
  var dmBtn = root.querySelector('[data-act="demos"]');
  if (dmBtn) dmBtn.addEventListener('click', toggleDemos);
  if (POLL) { /* a class seat: the shells are in the learner's box; the Viewer and the file tools read this machine's folder, so they are not there */
    ['files', 'open', 'search'].forEach(function (a) { root.querySelector('[data-act="' + a + '"]').style.display = 'none'; });
    if (!rbBtn && !dmBtn) root.querySelector('.si-term-acts').style.display = 'none';
  }

  /* ---------- a live reload rebuilds the page: the shells live on in si play,
     and this brings the drawer back as it was (sessionStorage, this browser tab) ---------- */
  var SKEY = 'si-term-state';
  // until this page has brought the saved drawer back, it must not save its own
  // (still empty) one over it: a second reload landing during the restore would
  // otherwise lose every shell and Viewer
  var restored = false, markRestored;
  // the API waits for it: a web demo's embed-terminal must find a restored
  // tab, not open a second, empty one beside it
  var restoredP = new Promise(function (ok) { markRestored = function () { restored = true; ok(); }; });
  function saveState() {
    if (!restored) return;
    var st = { open: root.classList.contains('is-open'), active: active,
      split: split && split.panes.every(Boolean) ? { dir: split.dir, rx: split.rx, ry: split.ry, panes: split.panes.map(function (t) { return tabs.indexOf(t); }), focus: split.focus } : null,
      tabs: tabs.map(function (t) {
      if (t.viewer) return t.snap();
      return t.id && !t.ended ? { k: 'sh', id: t.id, label: t.tabEl.querySelector('.label').textContent, zoom: t.zoom } : {};
    }) };
    try { sessionStorage.setItem(SKEY, JSON.stringify(st)); } catch (e) {}
  }
  window.addEventListener('pagehide', saveState);
  window.addEventListener('beforeunload', saveState);
  (function restore() {
    var st = null; try { st = JSON.parse(sessionStorage.getItem(SKEY) || 'null'); } catch (e) {}
    if (!st || !st.tabs || !st.tabs.length) { markRestored(); return; }
    fetch(API + 'list').then(function (r) { return r.json(); }).catch(function () { return []; }).then(function (live) {
      var alive = {}; (live || []).forEach(function (x) { alive[x.id] = true; });
      var at = -1, map = {};
      restoring = true;
      st.tabs.forEach(function (s, i) {
        if (s.k === 'sh' && alive[s.id]) newTab(s); // a shell whose process ended is dropped
        else if (s.k === 'v') newViewer(s);
        else return;
        map[i] = tabs[tabs.length - 1];
        if (i === st.active) at = tabs.length - 1;
      });
      restoring = false;
      markRestored();
      if (!tabs.length) return;
      var sp = st.split;
      if (sp && !sp.panes && sp.a != null) sp = { dir: sp.dir, rx: sp.ratio, ry: sp.ratio, panes: [sp.a, sp.b], focus: sp.focus === 'a' ? 0 : 1 }; // saved before v3.14.0
      var ps = sp && sp.panes ? sp.panes.map(function (i) { return map[i]; }).filter(Boolean).slice(0, MAXP) : [];
      var rr = function (v) { return Math.max(0.15, Math.min(0.85, +v || 0.5)); };
      if (ps.length >= 2) split = { dir: sp.dir === 'down' ? 'down' : 'right', rx: rr(sp.rx), ry: rr(sp.ry), panes: ps, focus: Math.min(ps.length - 1, Math.max(0, +sp.focus || 0)) };
      if (st.open) show(true);
      select(at >= 0 ? at : 0, !st.open);
    });
  })();

  /* shell tabs by name, for window.siPlay.terminal (the public API in the deck
     runtime, docs/terminal.md): web demos and a deck's [TERM …] cues drive the
     drawer through these, never through its markup */
  function labelOf(t) { return t.tabEl.querySelector('.label').textContent; }
  function byName(n) { for (var i = 0; i < tabs.length; i++) if (!tabs[i].viewer && !tabs[i].ended && labelOf(tabs[i]) === n) return tabs[i]; return null; }
  /* resolves once the tab's shell has printed something (its prompt); quiet:
     and gone quiet too, or kept talking for 3 s (a command still running) */
  function shellReady(n, quiet) { return restoredP.then(function () { return shellNow(n, quiet); }); }
  function shellNow(n, quiet) {
    var t = byName(n);
    if (!t) return Promise.reject(new Error('no shell tab named ' + n + ' in the drawer'));
    return new Promise(function (ok, no) {
      var start = Date.now();
      (function wait() {
        var bp = !!(t.term.modes && t.term.modes.bracketedPasteMode), now = Date.now();
        if (t.id && t.lastOut && (!quiet || now - t.lastOut > (bp ? 80 : 250) || now - start > 3000)) { ok(t); return; }
        if (now - start > 20000) { no(new Error('the shell of tab ' + n + ' did not start')); return; }
        setTimeout(wait, 50);
      })();
    });
  }
  /* before keys go in: the tab fitted to its pane and its shell told that
     size (the resize answered), so the shell wraps where xterm does */
  function sized(t) { return fitTab(t).then(function () { return t; }); }
  function typeOut(t, text, ms) {
    if (!ms) { sendIn(t, text); return Promise.resolve(); }
    var cs = Array.from(text);
    return new Promise(function (ok) {
      (function one(i) { if (i >= cs.length) { ok(); return; } sendIn(t, cs[i]); setTimeout(function () { one(i + 1); }, ms); })(0);
    });
  }
  var api = {
    open: function (n, dir) {
      if (!n) return Promise.reject(new Error('a shell tab needs a name'));
      return restoredP.then(function () {
        root.classList.add('is-open');
        var t = byName(n), shown = tabs[active];
        if (!t) {
          newTab({ label: n }); t = tabs[tabs.length - 1];
          if (dir && shown) { select(tabs.indexOf(shown), true); splitOpen(dir, t); }
        } else if (dir && paneOf(t) < 0 && shown && shown !== t) splitOpen(dir, t);
        else select(tabs.indexOf(t));
        return shellNow(n, true);
      }).then(function () { return n; });
    },
    input: function (n, text, ms) { return shellReady(n).then(sized).then(function (t) { return typeOut(t, String(text), ms); }); },
    run: function (n, text, ms) {
      return shellReady(n, true).then(sized).then(function (t) {
        text = String(text).replace(/\n+$/, '');
        var bp = !!(t.term.modes && t.term.modes.bracketedPasteMode);
        if (!ms) { sendIn(t, (bp ? '\x1b[200~' + text + '\x1b[201~' : text) + '\r'); return; }
        return typeOut(t, text, ms).then(function () { return new Promise(function (ok) { setTimeout(ok, 250); }); }).then(function () { sendIn(t, '\r'); });
      });
    },
    text: function (n) {
      var t = byName(n); if (!t) return '';
      var b = t.term.buffer.active, out = [];
      for (var i = 0; i < b.length; i++) {
        var l = b.getLine(i); if (!l) continue;
        var s = l.translateToString(true);
        if (l.isWrapped && out.length) out[out.length - 1] += s; else out.push(s); /* a long line, whole */
      }
      return out.join('\n').replace(/\s+$/, '');
    },
    names: function () { return tabs.filter(function (t) { return !t.viewer && !t.ended; }).map(labelOf); },
    /* the tab's xterm size (what its shell is told), or null */
    size: function (n) { var t = byName(n); return t ? { cols: t.term.cols, rows: t.term.rows } : null; },
    /* the drawer's opacity in % (40-100); no n: the current one */
    opacity: function (n) { return n == null ? opacity : setOpacity(n); },
    state: function (s) {
      if (s === 'max' || s === 'restore') { root.classList.add('is-open'); setMax(s === 'max'); }
      else if (s === 'min') hide();
      else if (s === 'close') { if (root.classList.contains('is-max')) setMax(false); hide(); }
      else throw new Error('drawer state ' + s + ': min, max, restore or close');
      return s;
    }
  };

  window.siTerm = { api: api, toggle: toggle, show: show, hide: hide, runbook: toggleRunbook, demos: toggleDemos, viewer: function () { show(true); newViewer(); },
    quickOpen: quickOpen, search: function () { openSearch(); },
    /* a file into the first Viewer tab (a new one when there is none): a lab's <!-- open: --> and lab-tabs: */
    openFile: function (p, line, fresh, background) {
      var was = tabs[active];
      openAt(tabs.filter(function (t) { return t.viewer; })[0] || null, p, line || 0, '', fresh);
      if (background && was && tabs.indexOf(was) >= 0) select(tabs.indexOf(was)); /* opened, not shown: the learner's tab stays in front */
    }, split: function (dir) { if (dir) splitOpen(dir === 'add' ? null : dir); else splitClose(); } };
})();
