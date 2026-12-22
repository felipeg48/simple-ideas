// The centre editor: one CodeMirror view, one EditorState per open file (undo
// history survives tab switches), autosave with etags, crash-safe buffers and
// conflict resolution.
import { useEffect, useRef, useState } from "preact/hooks";
import { Annotation, EditorState, type Extension } from "@codemirror/state";
import {
  EditorView, crosshairCursor, drawSelection, dropCursor, highlightActiveLine, highlightActiveLineGutter,
  highlightSpecialChars, keymap, lineNumbers, rectangularSelection,
} from "@codemirror/view";
import { defaultKeymap, history, historyKeymap, indentWithTab, redo, undo } from "@codemirror/commands";
import { HighlightStyle, bracketMatching, indentOnInput, syntaxHighlighting } from "@codemirror/language";
import { autocompletion, closeBrackets, closeBracketsKeymap, completionKeymap } from "@codemirror/autocomplete";
import { type Diagnostic, lintGutter, lintKeymap, linter, setDiagnostics } from "@codemirror/lint";
import { json, jsonParseLinter } from "@codemirror/lang-json";
import { highlightSelectionMatches, searchKeymap } from "@codemirror/search";
import { tags as t } from "@lezer/highlight";
import { ApiError, api, isMarkdownKind, type Kind, type Problem, type Rules } from "./api";
import { createAutosave } from "./autosave";
import { clear, restore, scoped, stash } from "./buffers";
import { eolOf, toLF, withEol } from "./eol";
import { Icon } from "./navigator";
import { MapEditor, isMindmapPage, mindmapFenceAt } from "./map-editor";
import { WindowEditor, codeFenceAt } from "./window-editor";
import { DiagramEditor, diagramFenceAt } from "./diagram-editor";
import { ThemeEditor } from "./theme-editor";
import { MotionEditor, isMotionFile } from "./motion-editor";
import { VideoEditor, isVideoEdit } from "./video-editor";
import { CardEditor, isGreetingCard } from "./card-editor";
import { isThemeFile } from "./theme-tokens";
import { RunbookEditor } from "./runbook-editor";
import { EMPTY_RB, isRunbookText, parseRunbook, serializeRunbook, type Runbook } from "./runbook";
import { siMarkdown } from "./si-lang";
import { under } from "./tabs";

export interface DocStatus { dirty: boolean; saving: boolean; conflict: boolean; deleted: boolean; error?: string }

/** unsaved: the doc holds text that is not on disk (or may not be). */
export const unsaved = (s?: DocStatus) => !!s && (s.dirty || s.conflict || s.deleted || !!s.error);

/** EditorCtl lets the app save or forget documents (a dropped doc keeps any stashed buffer). */
export interface EditorCtl {
  flush(): Promise<void>;
  drop(path: string): void;
  /** unsaved lists open docs at or under path whose text is not safely on disk. */
  unsaved(path: string): string[];
  /** edit rewrites the open file's text through fn as one undoable change; false if path is not open. */
  edit(path: string, fn: (text: string) => string): boolean;
}

interface Doc {
  path: string;
  state: EditorState;
  etag: string;
  saved: string; // text known to be on disk, with LF line endings like the editor
  eol: string; // the file's own line ending, re-applied on save
  banner?: string;
  conflict?: { etag: string; content: string };
  error?: string;
  deleted?: boolean; // the file vanished from disk while it held unsaved text
  saving: boolean;
  runbook?: boolean; // a runbook JSON file: offers the Visual view
  chain: Promise<void>;
  auto: ReturnType<typeof createAutosave>;
}

const remote = Annotation.define<boolean>();

// the Visual / JSON choice is remembered per runbook file
const viewKey = (path: string) => scoped("si-studio-rbview:" + path);
const rbView = (path: string): "visual" | "json" => {
  try { return localStorage.getItem(viewKey(path)) === "json" ? "json" : "visual"; } catch { return "visual"; }
};
export const setRbView = (path: string, v: "visual" | "json") => { try { localStorage.setItem(viewKey(path), v); } catch { /* best effort */ } };
// the Map / Text choice for a mind map page, remembered per file (Map by default)
const mapKey = (path: string) => scoped("si-studio-mapview:" + path);
const mapView = (path: string): "map" | "text" => {
  try { return localStorage.getItem(mapKey(path)) === "text" ? "text" : "map"; } catch { return "map"; }
};
const setMapView = (path: string, v: "map" | "text") => { try { localStorage.setItem(mapKey(path), v); } catch { /* best effort */ } };
// the Theme / Text choice for a .css theme file, remembered per file (Theme by default)
const themeKey = (path: string) => scoped("si-studio-themeview:" + path);
const themeView = (path: string): "theme" | "text" => {
  try { return localStorage.getItem(themeKey(path)) === "text" ? "text" : "theme"; } catch { return "theme"; }
};
const setThemeView = (path: string, v: "theme" | "text") => { try { localStorage.setItem(themeKey(path), v); } catch { /* best effort */ } };
// the Motion / Text choice for an .svg file, remembered per file (Motion when it is an animation or empty)
const motionKey = (path: string) => scoped("si-studio-motionview:" + path);
const motionView = (path: string, text: string): "motion" | "text" => {
  try { const v = localStorage.getItem(motionKey(path)); if (v === "motion" || v === "text") return v; } catch { /* best effort */ }
  return !text.trim() || text.includes("/* si motion:") ? "motion" : "text";
};
const setMotionView = (path: string, v: "motion" | "text") => { try { localStorage.setItem(motionKey(path), v); } catch { /* best effort */ } };
// the Video / Text choice for a video edit (type: video), remembered per file (Video by default)
const videoKey = (path: string) => scoped("si-studio-videoview:" + path);
const videoView = (path: string): "video" | "text" => {
  try { return localStorage.getItem(videoKey(path)) === "text" ? "text" : "video"; } catch { return "video"; }
};
const setVideoView = (path: string, v: "video" | "text") => { try { localStorage.setItem(videoKey(path), v); } catch { /* best effort */ } };
// the Card / Text choice for a greeting card (type: greeting), remembered per file (Card by default)
const cardKey = (path: string) => scoped("si-studio-cardview:" + path);
const cardView = (path: string): "card" | "text" => {
  try { return localStorage.getItem(cardKey(path)) === "text" ? "text" : "card"; } catch { return "card"; }
};
const setCardView = (path: string, v: "card" | "text") => { try { localStorage.setItem(cardKey(path), v); } catch { /* best effort */ } };
// a file that becomes a runbook while you type (or starts empty) keeps the JSON view until you pick Visual
const keepJson = (path: string) => { try { if (localStorage.getItem(viewKey(path)) === null) setRbView(path, "json"); } catch { /* best effort */ } };
// the Visual toggle is offered for runbook-shaped JSON and for an empty file
const rbEligible = (text: string) => !text.trim() || isRunbookText(text);

const highlight = HighlightStyle.define([
  { tag: t.heading, color: "var(--syn-heading)", fontWeight: "700" },
  { tag: [t.strong], color: "var(--syn-strong)", fontWeight: "700" },
  { tag: [t.emphasis], color: "var(--syn-strong)", fontStyle: "italic" },
  { tag: [t.link, t.url], color: "var(--syn-link)" },
  { tag: [t.monospace, t.string], color: "var(--syn-string)" },
  { tag: t.comment, color: "var(--syn-comment)" },
  { tag: [t.quote], color: "var(--syn-quote)", fontStyle: "italic" },
  { tag: [t.processingInstruction, t.contentSeparator, t.meta], color: "var(--syn-punct)" },
  { tag: [t.number, t.atom, t.bool, t.null], color: "var(--syn-number)" },
  { tag: [t.keyword, t.tagName], color: "var(--syn-keyword)" },
  { tag: [t.attributeName, t.propertyName], color: "var(--syn-attr)" },
]);

const theme = EditorView.theme({
  "&": { height: "100%", color: "var(--ink)", backgroundColor: "var(--ed-bg)", fontSize: "13px" },
  ".cm-scroller": { fontFamily: "var(--mono)", lineHeight: "1.7" },
  ".cm-content": { padding: "14px 0 40vh", caretColor: "var(--accent)" },
  ".cm-line": { padding: "0 20px 0 6px" },
  "&.cm-focused": { outline: "none" },
  ".cm-cursor, .cm-dropCursor": { borderLeftColor: "var(--accent)", borderLeftWidth: "2px" },
  "&.cm-focused > .cm-scroller > .cm-selectionLayer .cm-selectionBackground, .cm-selectionBackground, ::selection":
    { backgroundColor: "var(--sel) !important" },
  ".cm-gutters": { backgroundColor: "var(--ed-bg)", color: "var(--gutter)", border: "none" },
  ".cm-lineNumbers .cm-gutterElement": { padding: "0 10px 0 14px", minWidth: "40px" },
  ".cm-activeLine": { backgroundColor: "var(--active-line)" },
  ".cm-activeLineGutter": { backgroundColor: "transparent", color: "var(--ink-2)" },
  ".cm-selectionMatch": { backgroundColor: "var(--match)" },
  ".cm-matchingBracket": { backgroundColor: "var(--match)", outline: "none" },
  ".cm-tooltip": { backgroundColor: "var(--pop)", border: "1px solid var(--line-2)", borderRadius: "10px",
    boxShadow: "var(--shadow-pop)", overflow: "hidden", color: "var(--ink)" },
  ".cm-tooltip-autocomplete > ul": { fontFamily: "var(--mono)", fontSize: "12px", padding: "4px" },
  ".cm-tooltip-autocomplete > ul > li": { padding: "3px 10px !important", borderRadius: "6px" },
  ".cm-tooltip-autocomplete > ul > li[aria-selected]": { backgroundColor: "var(--accent-soft)", color: "var(--ink)" },
  ".cm-completionDetail": { color: "var(--mute)", fontStyle: "normal", marginLeft: "1em" },
  ".cm-completionMatchedText": { textDecoration: "none", color: "var(--accent-ink)", fontWeight: "700" },
  ".cm-panels": { backgroundColor: "var(--panel)", color: "var(--ink)", borderColor: "var(--line)" },
  ".cm-panels.cm-panels-top": { borderBottom: "1px solid var(--line)" },
  ".cm-search input, .cm-search button": { fontFamily: "inherit" },
  ".cm-textfield": { backgroundColor: "var(--field)", border: "1px solid var(--line-2)", borderRadius: "6px", color: "var(--ink)" },
  ".cm-button": { backgroundImage: "none", backgroundColor: "var(--field)", border: "1px solid var(--line-2)", borderRadius: "6px", color: "var(--ink)" },
  ".cm-diagnostic": { padding: "6px 10px", borderLeftWidth: "3px" },
  ".cm-diagnostic-error": { borderLeftColor: "var(--red)" },
  ".cm-lintRange-error": { backgroundImage: "none", textDecoration: "underline wavy var(--red)", textUnderlineOffset: "3px" },
  ".cm-gutter-lint": { width: "14px" },
  ".cm-si-hl": { backgroundImage: "linear-gradient(var(--accent-soft), var(--accent-soft))", backgroundSize: "100% .5em", backgroundPosition: "0 88%", backgroundRepeat: "no-repeat" },
  ".cm-si-chip": { backgroundColor: "var(--chip-bg)", boxShadow: "inset 0 0 0 1px var(--chip-line)",
    borderRadius: "6px", padding: "1px 0", color: "var(--chip-punct)" },
  ".cm-si-chip-slide": { backgroundColor: "var(--chip2-bg)", boxShadow: "inset 0 0 0 1px var(--chip2-line)" },
  ".cm-si-chip-name": { color: "var(--chip-name)", fontWeight: "700" },
  ".cm-si-chip-value": { color: "var(--chip-value)" },
  // front matter parses as a setext heading in Markdown: undo the heading look
  ".cm-si-fm": { backgroundColor: "var(--fm-bg)" },
  ".cm-si-fm, .cm-si-fm *": { color: "var(--ink-2) !important", fontWeight: "400 !important" },
  ".cm-si-fm .cm-si-fm-key": { color: "var(--syn-attr) !important" },
});

function extensions(kind: Kind, rules: Rules | null, onUpdate: Extension): Extension {
  const md = isMarkdownKind(kind);
  return [
    lineNumbers(), highlightActiveLineGutter(), highlightSpecialChars(), history(), drawSelection(), dropCursor(),
    EditorState.allowMultipleSelections.of(true), indentOnInput(), bracketMatching(), closeBrackets(),
    rectangularSelection(), crosshairCursor(), highlightActiveLine(), highlightSelectionMatches(),
    autocompletion({ icons: false }), lintGutter(), syntaxHighlighting(highlight), theme,
    md || kind === "json" ? EditorView.lineWrapping : [],
    md && rules ? siMarkdown(rules) : [],
    kind === "json" ? [json(), linter(jsonParseLinter())] : [],
    keymap.of([...closeBracketsKeymap, ...defaultKeymap, ...searchKeymap, ...historyKeymap,
      ...completionKeymap, ...lintKeymap, indentWithTab]),
    onUpdate,
  ];
}

const message = (e: unknown) =>
  e instanceof ApiError
    ? e.status === 415 ? "This is a binary file; Studio cannot edit it as text."
      : e.status === 413 ? "This file is too large to edit in Studio."
      : e.status === 404 ? "This file no longer exists."
      : e.message
    : "Cannot reach si: " + String((e as Error)?.message || e);

interface Props {
  path: string | null;
  kind: Kind;
  rules: Rules | null;
  problems: Problem[];
  reload: number;
  reveal: { path: string; line: number; n: number } | null;
  missing: Set<string>;
  onDiscard(path: string): void;
  ctl: { current: EditorCtl | null };
  onCursor(line: number, col: number): void;
  onStatus(path: string, s: DocStatus): void;
  /** workspace files for the map editor's pickers */
  files?: { images: string[]; maps: string[]; decks: string[] };
}

export function Editor(p: Props) {
  const host = useRef<HTMLDivElement>(null);
  const view = useRef<EditorView | null>(null);
  const docs = useRef(new Map<string, Doc>());
  const failed = useRef(new Map<string, string>());
  const cur = useRef<string | null>(null);
  const props = useRef(p);
  props.current = p;
  const [, bump] = useState(0);
  const rerender = () => bump((n) => n + 1);
  const fenceLine = useRef(0); // the ```mindmap fence under the cursor (its opening line), 0: none
  const [fenceEdit, setFenceEdit] = useState<{ path: string; line: number } | null>(null);
  const codeLine = useRef(0); // the code block under the cursor (its opening line), 0: none
  const videoDoc = useRef(false); // the open file is a video edit (the Video view follows the cursor line)
  const cursorLine = useRef(1);
  const [winEdit, setWinEdit] = useState<{ path: string; line: number } | null>(null);
  const dgLine = useRef(0); // the diagram fence under the cursor (its opening line), 0: none
  const [dgEdit, setDgEdit] = useState<{ path: string; line: number } | null>(null);

  const text = (d: Doc) => (cur.current === d.path && view.current ? view.current.state.doc.toString() : d.state.doc.toString());
  const status = (d: Doc) =>
    props.current.onStatus(d.path, { dirty: text(d) !== d.saved, saving: d.saving, conflict: !!d.conflict, deleted: !!d.deleted, error: d.error });

  async function save(d: Doc) {
    if (d.conflict || d.deleted || !docs.current.has(d.path)) return;
    const body = text(d);
    if (body === d.saved) { clear(d.path); return status(d); }
    d.saving = true;
    status(d);
    try {
      const r = await api.write(d.path, withEol(body, d.eol), d.etag);
      d.etag = r.etag;
      d.saved = body;
      d.error = undefined;
      if (text(d) === body) clear(d.path);
    } catch (e) {
      if (e instanceof ApiError && e.status === 409 && e.body?.etag !== undefined)
        d.conflict = { etag: e.body.etag, content: e.body.content ?? "" };
      else if (e instanceof ApiError && e.status === 404) d.deleted = true; // never recreate silently
      else d.error = message(e);
    }
    d.saving = false;
    status(d);
    rerender();
  }

  /** replace puts disk content into a doc without marking it dirty. */
  function replace(d: Doc, disk: string, etag: string) {
    const content = toLF(disk);
    d.etag = etag;
    d.eol = eolOf(disk);
    d.saved = content;
    const st = cur.current === d.path && view.current ? view.current.state : d.state;
    if (st.doc.toString() !== content) {
      const head = Math.min(st.selection.main.head, content.length);
      const tr = st.update({ changes: { from: 0, to: st.doc.length, insert: content }, selection: { anchor: head },
        annotations: remote.of(true) });
      if (cur.current === d.path && view.current) view.current.dispatch(tr);
      else d.state = tr.state;
    }
    clear(d.path);
    status(d);
  }

  function makeDoc(path: string, kind: Kind, content: string, etag: string): Doc {
    const d = { path, etag, saved: content, eol: "\n", saving: false, chain: Promise.resolve(), runbook: kind === "json" && rbEligible(content) } as Doc;
    if (d.runbook && !content.trim()) keepJson(path);
    d.auto = createAutosave(() => (d.chain = d.chain.then(() => save(d))), 700);
    const onUpdate = EditorView.updateListener.of((u) => {
      if (u.docChanged && !u.transactions.some((tr) => tr.annotation(remote))) {
        const body = u.state.doc.toString();
        if (body !== d.saved) stash(path, body, d.etag);
        else clear(path);
        d.auto.touch();
        status(d);
      }
      if (u.docChanged && kind === "json" && !d.runbook && rbEligible(u.state.doc.toString())) { keepJson(path); d.runbook = true; } // availability follows the text
      if (u.docChanged && d.runbook && cur.current === path) rerender(); // the Visual view follows the text
      if (u.docChanged && cur.current === path && kind !== "json") rerender(); // the map editor and its bar follow the text
      if (u.selectionSet && cur.current === path && isMarkdownKind(kind)) {
        const f = mindmapFenceAt(u.state.doc.toString(), u.state.doc.lineAt(u.state.selection.main.head).number);
        if (f !== fenceLine.current) { fenceLine.current = f; rerender(); }
        const c = codeFenceAt(u.state.doc.toString(), u.state.doc.lineAt(u.state.selection.main.head).number);
        if (c !== codeLine.current) { codeLine.current = c; rerender(); }
        const g = diagramFenceAt(u.state.doc.toString(), u.state.doc.lineAt(u.state.selection.main.head).number);
        if (g !== dgLine.current) { dgLine.current = g; rerender(); }
      }
      if (u.selectionSet && cur.current === path && videoDoc.current) {
        const n = u.state.doc.lineAt(u.state.selection.main.head).number;
        if (n !== cursorLine.current) { cursorLine.current = n; rerender(); } // the Video view marks the line
      }
      if (u.selectionSet || u.docChanged) {
        const h = u.state.selection.main.head, l = u.state.doc.lineAt(h);
        props.current.onCursor(l.number, h - l.from + 1);
      }
    });
    d.state = EditorState.create({ doc: content, extensions: [extensions(kind, props.current.rules, onUpdate), EditorView.contentAttributes.of({ "aria-label": "Text of " + path })] });
    return d;
  }

  async function refresh(d: Doc) {
    if (d.conflict || text(d) !== d.saved) return;
    const etag = d.etag; // a save landing during the read makes this read stale
    try {
      const f = await api.read(d.path);
      if (d.etag === etag && f.etag !== d.etag && text(d) === d.saved) replace(d, f.content, f.etag);
    } catch { /* a deleted file is reported by the tree; keep the buffer */ }
  }

  function show(d: Doc) {
    const v = view.current!;
    v.setState(d.state);
    applyDiagnostics();
    const h = d.state.selection.main.head, l = d.state.doc.lineAt(h);
    props.current.onCursor(l.number, h - l.from + 1);
  }

  async function open(path: string, kind: Kind) {
    let d = docs.current.get(path);
    if (d) { show(d); void refresh(d); return; }
    try {
      const f = await api.read(path);
      failed.current.delete(path);
      const st = restore(path);
      let banner: string | undefined;
      const disk = toLF(f.content);
      let content = disk;
      if (st && st.text !== disk) { content = st.text; banner = "Unsaved changes restored"; }
      else if (st) clear(path);
      d = makeDoc(path, kind, content, f.etag);
      d.saved = disk;
      d.eol = eolOf(f.content);
      if (banner) { d.etag = st!.etag; d.banner = banner; d.auto.touch(); }
      docs.current.set(path, d);
    } catch (e) {
      failed.current.set(path, message(e));
    }
    if (cur.current === path) {
      if (d) show(d);
      if (d) status(d);
      rerender();
    }
  }

  function applyDiagnostics() {
    const v = view.current, path = cur.current;
    if (!v || !path || !docs.current.has(path)) return;
    const doc = v.state.doc;
    const diags: Diagnostic[] = props.current.problems.filter((q) => q.file === path).map((q) => {
      const l = doc.line(Math.min(Math.max(q.line, 1), doc.lines));
      return { from: l.from, to: l.to, severity: "error", message: q.msg, source: "si check" };
    });
    v.dispatch(setDiagnostics(v.state, diags));
  }

  // one view for the component's life
  useEffect(() => {
    const v = new EditorView({ parent: host.current!, state: EditorState.create({ extensions: theme }) });
    view.current = v;
    const flushCurrent = () => { const d = cur.current && docs.current.get(cur.current); if (d) void d.auto.flush(); };
    v.contentDOM.addEventListener("blur", flushCurrent);
    const onHide = () => document.visibilityState === "hidden" && flushCurrent();
    document.addEventListener("visibilitychange", onHide);
    p.ctl.current = {
      async flush() { await Promise.all([...docs.current.values()].map((d) => d.auto.flush().then(() => d.chain))); },
      drop(path) {
        for (const k of [...docs.current.keys()]) if (under(k, path)) docs.current.delete(k);
      },
      unsaved(path) {
        return [...docs.current.values()]
          .filter((d) => under(d.path, path) && (text(d) !== d.saved || d.conflict || d.deleted || d.error))
          .map((d) => d.path);
      },
      edit(path, fn) {
        const v = view.current;
        if (!v || cur.current !== path) return false;
        const was = v.state.doc.toString(), next = fn(was);
        if (next === was) return true;
        // the smallest change: keeps the cursor and makes one undo step
        let a = 0;
        while (a < was.length && a < next.length && was[a] === next[a]) a++;
        let b = 0;
        while (b < was.length - a && b < next.length - a && was[was.length - 1 - b] === next[next.length - 1 - b]) b++;
        v.dispatch({ changes: { from: a, to: was.length - b, insert: next.slice(a, next.length - b) }, userEvent: "input.inspector" });
        return true;
      },
    };
    return () => { document.removeEventListener("visibilitychange", onHide); v.destroy(); };
  }, []);

  // switch documents: save the one we leave, show (or load) the next
  useEffect(() => {
    const prev = cur.current && docs.current.get(cur.current);
    if (prev && view.current) { prev.state = view.current.state; void prev.auto.flush(); }
    cur.current = p.path;
    if (p.path) void open(p.path, p.kind);
    rerender();
  }, [p.path]);

  useEffect(applyDiagnostics, [p.problems, p.path]);

  // files gone from disk while holding unsaved text: say so instead of saving
  useEffect(() => {
    for (const d of docs.current.values()) {
      const gone = p.missing.has(d.path);
      if (gone !== !!d.deleted) { d.deleted = gone; status(d); }
    }
    rerender();
  }, [p.missing]);

  useEffect(() => {
    const d = p.path && docs.current.get(p.path);
    if (d && p.reload) void refresh(d);
  }, [p.reload]);

  useEffect(() => {
    const r = p.reveal, v = view.current;
    if (!r || !v || r.path !== cur.current || !docs.current.has(r.path)) return;
    const l = v.state.doc.line(Math.min(Math.max(r.line, 1), v.state.doc.lines));
    v.dispatch({ selection: { anchor: l.from }, effects: EditorView.scrollIntoView(l.from, { y: "center" }) });
    v.focus();
  }, [p.reveal, docs.current.has(p.reveal?.path ?? "")]);

  /** editRunbook applies a visual edit to the current text as one transaction (the only write path). */
  function editRunbook(f: (rb: Runbook) => Runbook, typing = false) {
    const v = view.current;
    if (!v) return;
    const old = v.state.doc.toString();
    const r = parseRunbook(old.trim() ? old : EMPTY_RB);
    if (!r.ok) return; // never rewrite text the model cannot read
    const next = serializeRunbook(f(r.rb));
    if (next === old) return;
    // send only the changed span: same result as replacing the doc, but undo groups typing and keeps the cursor
    let a = 0, b = 0;
    while (a < old.length && a < next.length && old[a] === next[a]) a++;
    while (b < old.length - a && b < next.length - a && old[old.length - 1 - b] === next[next.length - 1 - b]) b++;
    v.dispatch({ changes: { from: a, to: old.length - b, insert: next.slice(a, next.length - b) }, userEvent: typing ? "input.type.visual" : "input.visual" });
    // input.type.* joins adjacent keystrokes into one undo step; structural edits stay separate steps
  }

  function showJson(path: string, line?: number, col = 1) {
    setRbView(path, "json");
    rerender();
    requestAnimationFrame(() => {
      const v = view.current;
      if (!v || cur.current !== path) return;
      v.requestMeasure();
      if (line !== undefined) {
        const l = v.state.doc.line(Math.min(Math.max(line, 1), v.state.doc.lines));
        const pos = Math.min(l.from + Math.max(col - 1, 0), l.to);
        v.dispatch({ selection: { anchor: pos }, effects: EditorView.scrollIntoView(pos, { y: "center" }) });
      }
      v.focus();
    });
  }

  const d = p.path ? docs.current.get(p.path) : undefined;
  const isRb = !!d?.runbook && p.kind === "json";
  const visual = isRb && rbView(d!.path) === "visual";
  const body = d && isMarkdownKind(p.kind) ? text(d) : "";
  const mmPage = !!d && isMindmapPage(body);
  const fenceOn = !!d && !mmPage && fenceEdit?.path === d.path && mindmapFenceAt(body, fenceEdit.line) === fenceEdit.line;
  const mapOn = (mmPage && mapView(d!.path) === "map") || fenceOn;
  const dgPage = !!d && isMarkdownKind(p.kind) && /^---\s*\n[\s\S]*?^type:\s*["']?diagram\b/m.test(body.slice(0, 2048));
  const dgFirst = dgPage ? body.split("\n").findIndex((l, i, ls) => diagramFenceAt(ls.join("\n"), i + 1) === i + 1) + 1 : 0;
  const dgOn = !!d && !mapOn && dgEdit?.path === d.path && diagramFenceAt(body, dgEdit.line) === dgEdit.line;
  const winOn = !!d && !mapOn && !dgOn && winEdit?.path === d.path && codeFenceAt(body, winEdit.line) > 0;
  const cssBody = d && p.kind === "css" ? text(d) : "";
  const themeFile = !!d && isThemeFile(cssBody);
  const themeOn = themeFile && themeView(d!.path) === "theme";
  const svgFile = !!d && isMotionFile(d.path);
  const svgBody = svgFile ? text(d!) : "";
  const motionOn = svgFile && motionView(d!.path, svgBody) === "motion";
  const vidFile = !!d && isMarkdownKind(p.kind) && isVideoEdit(body);
  videoDoc.current = vidFile;
  const vidOn = vidFile && videoView(d!.path) === "video";
  const cardFile = !!d && isMarkdownKind(p.kind) && isGreetingCard(body);
  const cardOn = cardFile && cardView(d!.path) === "card";
  /** selectLine puts the cursor on line n of the open file (a marker clicked in the Video view). */
  function selectLine(n: number) {
    const v = view.current;
    if (!v) return;
    const l = v.state.doc.line(Math.min(Math.max(n, 1), v.state.doc.lines));
    cursorLine.current = l.number;
    v.dispatch({ selection: { anchor: l.from, head: l.to }, effects: EditorView.scrollIntoView(l.from, { y: "center" }) });
  }
  /** editMap puts the map editor's new text into the editor as one undoable change. */
  function editMap(next: string) {
    const v = view.current;
    if (!v) return;
    const old = v.state.doc.toString();
    if (next === old) return;
    let a = 0, b = 0;
    while (a < old.length && a < next.length && old[a] === next[a]) a++;
    while (b < old.length - a && b < next.length - a && old[old.length - 1 - b] === next[next.length - 1 - b]) b++;
    v.dispatch({ changes: { from: a, to: old.length - b, insert: next.slice(a, next.length - b) }, userEvent: "input.map" });
  }
  const err = p.path ? failed.current.get(p.path) : undefined;
  const loading = p.path && !d && !err;
  return (
    <div class="ed-host">
      {d?.conflict && (
        <div class="banner banner-warn" role="alert">
          <span><b>Changed on disk.</b> Someone else edited this file while you were typing.</span>
          <button class="btn btn-pri" onClick={() => { d.etag = d.conflict!.etag; d.conflict = undefined; void (d.chain = d.chain.then(() => save(d))); rerender(); }}>Keep mine</button>
          <button class="btn" onClick={() => { const c = d.conflict!; d.conflict = undefined; replace(d, c.content, c.etag); rerender(); }}>Use disk version</button>
        </div>
      )}
      {d?.deleted && (
        <div class="banner banner-err" role="alert">
          <span><b>Deleted on disk.</b> Your text is only in Studio now.</span>
          <button class="btn btn-pri" onClick={() => { d.deleted = false; d.etag = ""; void (d.chain = d.chain.then(() => save(d))); rerender(); }}>Save it again</button>
          <button class="btn" onClick={() => p.onDiscard(d.path)}>Discard</button>
        </div>
      )}
      {d?.banner && !d.conflict && (
        <div class="banner banner-info" role="status">
          <span>{d.banner}</span>
          <button class="btn" onClick={() => { d.banner = undefined; rerender(); }}>Dismiss</button>
        </div>
      )}
      {d?.error && !d.conflict && !d.deleted && (
        <div class="banner banner-err" role="alert">
          <span>Not saved: {d.error}</span>
          <button class="btn" onClick={() => { d.error = undefined; void (d.chain = d.chain.then(() => save(d))); }}>Retry</button>
        </div>
      )}
      {err && <div class="ed-msg"><div class="ed-msg-card"><b>Cannot open {p.path}</b><p>{err}</p></div></div>}
      {loading && <div class="ed-msg"><div class="spinner" aria-label="Loading" /></div>}
      {isRb && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="terminal" />Runbook</span>
          <div class="seg rb-mode" role="group" aria-label="Runbook view">
            <button class={visual ? "on" : ""} aria-pressed={visual} onClick={() => { setRbView(d!.path, "visual"); rerender(); }}>Visual</button>
            <button class={visual ? "" : "on"} aria-pressed={!visual} onClick={() => showJson(d!.path)}>JSON</button>
          </div>
        </div>
      )}
      {mmPage && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="mindmap" />Mind map</span>
          <div class="seg rb-mode" role="group" aria-label="Mind map view">
            <button class={mapOn ? "on" : ""} aria-pressed={mapOn} onClick={() => { setMapView(d!.path, "map"); rerender(); }}>Map</button>
            <button class={mapOn ? "" : "on"} aria-pressed={!mapOn} onClick={() => { setMapView(d!.path, "text"); rerender(); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {!mmPage && d && (fenceOn || fenceLine.current > 0) && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="mindmap" />Mind map fence</span>
          <div class="seg rb-mode" role="group" aria-label="Mind map fence view">
            <button class={fenceOn ? "on" : ""} aria-pressed={fenceOn} onClick={() => setFenceEdit({ path: d.path, line: fenceLine.current || fenceEdit!.line })}>Map</button>
            <button class={fenceOn ? "" : "on"} aria-pressed={!fenceOn} onClick={() => { setFenceEdit(null); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {!mmPage && !fenceOn && d && isMarkdownKind(p.kind) && (dgOn || dgLine.current > 0 || dgFirst > 0) && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="diagram" />Diagram</span>
          <div class="seg rb-mode" role="group" aria-label="Diagram view">
            <button class={dgOn ? "on" : ""} aria-pressed={dgOn} onClick={() => setDgEdit({ path: d.path, line: dgLine.current || dgEdit?.line || dgFirst })}>Diagram</button>
            <button class={dgOn ? "" : "on"} aria-pressed={!dgOn} onClick={() => { setDgEdit(null); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {!mmPage && !fenceOn && !dgOn && d && isMarkdownKind(p.kind) && (winOn || codeLine.current > 0) && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="terminal" />Code block</span>
          <div class="seg rb-mode" role="group" aria-label="Code block view">
            <button class={winOn ? "on" : ""} aria-pressed={winOn} onClick={() => setWinEdit({ path: d.path, line: codeLine.current || winEdit!.line })}>Window</button>
            <button class={winOn ? "" : "on"} aria-pressed={!winOn} onClick={() => { setWinEdit(null); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {themeFile && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="css" />Theme</span>
          <div class="seg rb-mode" role="group" aria-label="Theme view">
            <button class={themeOn ? "on" : ""} aria-pressed={themeOn} onClick={() => { setThemeView(d!.path, "theme"); rerender(); }}>Theme</button>
            <button class={themeOn ? "" : "on"} aria-pressed={!themeOn} onClick={() => { setThemeView(d!.path, "text"); rerender(); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {svgFile && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="svg" />Animation</span>
          <div class="seg rb-mode" role="group" aria-label="SVG view">
            <button class={motionOn ? "on" : ""} aria-pressed={motionOn} onClick={() => { setMotionView(d!.path, "motion"); rerender(); }}>Motion</button>
            <button class={motionOn ? "" : "on"} aria-pressed={!motionOn} onClick={() => { setMotionView(d!.path, "text"); rerender(); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {vidFile && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="play" />Video edit</span>
          <div class="seg rb-mode" role="group" aria-label="Video edit view">
            <button class={vidOn ? "on" : ""} aria-pressed={vidOn} onClick={() => { setVideoView(d!.path, "video"); rerender(); }}>Video</button>
            <button class={vidOn ? "" : "on"} aria-pressed={!vidOn} onClick={() => { setVideoView(d!.path, "text"); rerender(); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {cardFile && (
        <div class="rb-bar">
          <span class="rb-kind"><Icon name="article" />Greeting card</span>
          <div class="seg rb-mode" role="group" aria-label="Greeting card view">
            <button class={cardOn ? "on" : ""} aria-pressed={cardOn} onClick={() => { setCardView(d!.path, "card"); rerender(); }}>Card</button>
            <button class={cardOn ? "" : "on"} aria-pressed={!cardOn} onClick={() => { setCardView(d!.path, "text"); rerender(); requestAnimationFrame(() => view.current?.requestMeasure()); }}>Text</button>
          </div>
        </div>
      )}
      {cardOn && (
        <CardEditor path={d!.path} text={body} images={p.files?.images ?? []} setText={editMap}
          undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      {vidOn && (
        <VideoEditor path={d!.path} text={body} line={cursorLine.current} setText={editMap} select={selectLine}
          flush={async () => { await d!.auto.flush(); await d!.chain; }}
          undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      {motionOn && (
        <MotionEditor path={d!.path} text={svgBody} setText={editMap} undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      {themeOn && (
        <ThemeEditor path={d!.path} text={cssBody} setText={editMap} undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      {dgOn && (
        <DiagramEditor path={d!.path} text={body} line={dgEdit!.line} setText={editMap} getText={() => view.current?.state.doc.toString() ?? body}
          undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      {winOn && (
        <WindowEditor path={d!.path} text={body} line={winEdit!.line} setText={editMap}
          undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      {mapOn && (
        <MapEditor path={d!.path} text={body} line={fenceOn ? fenceEdit!.line : 0}
          images={p.files?.images ?? []} mapFiles={p.files?.maps ?? []} decks={p.files?.decks ?? []}
          setText={editMap} undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      {visual && (
        <RunbookEditor text={text(d!)} edit={editRunbook} toJson={(l, c) => showJson(d!.path, l, c)}
          undo={(r) => view.current && (r ? redo : undo)(view.current)} />
      )}
      <div class={"ed-cm" + (vidOn ? " ed-cm-under" : "")} ref={host} hidden={!d || visual || mapOn || winOn || dgOn || themeOn || motionOn || cardOn} />
    </div>
  );
}
