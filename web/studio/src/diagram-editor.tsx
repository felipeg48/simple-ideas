// The Diagram view: one diagram fence (```flowchart, ```class, ```sequence,
// ```state, ```usecase, ```er, …) drawn by the real runtime in an iframe
// (diagram-edit.js). Click a box to select it, drag from one box to another
// to connect them, drag a flowchart box to an empty place to move it there
// (`· at col,row`; Tidy takes every at away), Delete removes, F2 or a
// double-click renames. Export writes PNG, SVG, GIF or MP4 beside the file,
// or copies the fence as Mermaid or PlantUML (POST diagram/copy). The palette
// adds what the kind has; the panel edits the selection's name, shape and
// its lines. Go rewrites the fence (POST diagram) and the new text goes into
// the editor as one undoable change, like the Map view.
import { useEffect, useMemo, useRef, useState } from "preact/hooks";
import { api } from "./api";
import { resolvedTheme } from "./theme";
import { Field } from "./map-editor";
import { keyHint } from "./keys";

/** The fence names si draws as diagrams (deck.DiagramKinds). */
export const DIAGRAM_KINDS = ["kanban", "gantt", "sequence", "cfd", "burndown", "cycle-time", "throughput", "state", "flowchart", "activity", "class", "usecase", "er", "wbs", "storymap"];

/** diagramFenceAt is the opening line (1-based) of the diagram fence holding line, or 0. */
export function diagramFenceAt(text: string, line: number): number {
  const ls = text.split("\n");
  for (let i = 0; i < ls.length; i++) {
    const m = /^\s*(```+|~~~+)\s*([\w-]*)/.exec(ls[i]);
    if (!m) continue;
    let end = ls.length;
    for (let j = i + 1; j < ls.length; j++) if (ls[j].trim() === m[1]) { end = j; break; }
    if (DIAGRAM_KINDS.includes(m[2].toLowerCase()) && line - 1 >= i && line - 1 <= end) return i + 1;
    i = end;
  }
  return 0;
}

/** The kinds diagram.Export writes as Mermaid or PlantUML. */
const UML_KINDS = ["flowchart", "activity", "class", "sequence", "state", "usecase", "er"];

export interface DiagramOp { kind: string; name?: string; to?: string; shape?: string; text?: string; line?: number; field?: string; value?: string; x?: number; y?: number }
interface Resp {
  text: string; html: string; kind: string; info: string; fenceLine: number; select: string;
  lines: { n: number; text: string }[]; all: { n: number; text: string }[]; problems: string[]; options: Record<string, string>;
}

/** What the palette adds, per kind: [label, shape]. */
const PALETTE: Record<string, [string, string][]> = {
  flowchart: [["Box", "box"], ["Decision", "decision"], ["Terminal", "terminal"], ["Input / output", "io"], ["Database", "db"], ["Document", "doc"], ["Subprocess", "sub"], ["Preparation", "prep"], ["Note", "note"], ["Manual", "manual"], ["Delay", "delay"]],
  activity: [["Action", "box"], ["Decision", "decision"]],
  class: [["Class", "class"], ["Interface", "interface"], ["Abstract", "abstract"], ["Enum", "enum"]],
  sequence: [["Participant", "participant"], ["Actor", "actor"], ["Database", "database"], ["Queue", "queue"]],
  state: [["State", "state"], ["Choice", "choice"]],
  usecase: [["Actor", "actor"], ["Use case", "case"]],
  er: [["Entity", "entity"]],
};
/** The shapes the panel offers for the selection, per kind. */
const SHAPES: Record<string, string[]> = {
  flowchart: ["box", "io", "db", "doc", "sub", "prep", "note", "manual", "delay"],
  class: ["class", "interface", "abstract", "enum"],
  sequence: ["participant", "actor", "database", "queue", "boundary", "control", "entity"],
};
/** The fence options the panel edits, per kind: [option, label, values ("" free text)]. */
const OPTIONS: Record<string, [string, string, string[]][]> = {
  flowchart: [["direction", "Direction", ["right", "down"]]],
  sequence: [["numbers", "Numbers", ["on"]]],
};

export function DiagramEditor(p: { path: string; text: string; line: number; getText(): string; setText(next: string): void; undo(redo: boolean): void }) {
  const frame = useRef<HTMLIFrameElement>(null);
  const [resp, setResp] = useState<Resp | null>(null);
  const [err, setErr] = useState("");
  const ready = useRef(false);
  const last = useRef<{ text: string; resp: Resp | null; select: string }>({ text: "", resp: null, select: "" });
  const line = useRef(p.line);
  line.current = resp?.fenceLine ?? p.line;
  const props = useRef(p);
  props.current = p;
  const nameBox = useRef<HTMLInputElement | null>(null);
  const src = useMemo(() => `/_si/studio/api/dgcanvas?path=${encodeURIComponent(p.path)}`, [p.path]);
  const loaded = useRef(src);
  if (loaded.current !== src) { loaded.current = src; ready.current = false; } // a new canvas: wait for its load

  const send = (r: Resp) => {
    const w = frame.current?.contentWindow;
    if (w && ready.current) w.postMessage({ type: "si-dg-data", html: r.html, select: r.select }, "*");
  };
  // One request at a time, in the order asked: each reads the text and the
  // selection the one before it left. Side by side, a redraw sent while a
  // click's selection was on its way answered last and took the selection
  // (and the name being typed) away.
  const queue = useRef<Promise<unknown>>(Promise.resolve());
  const run = (op: DiagramOp | null, select?: string): Promise<Resp | null> => {
    const next = queue.current.then(() => runNow(op, select ?? last.current.select));
    queue.current = next;
    return next;
  };
  const runNow = async (op: DiagramOp | null, select: string): Promise<Resp | null> => {
    const cur = props.current;
    try {
      const r = await api.diagram(cur.path, cur.getText(), line.current, select, op) as Resp; // the editor's text now (an Undo may be newer than p.text)
      if (op) cur.setText(r.text);
      last.current = { text: r.text, resp: r, select: r.select };
      setResp(r); setErr("");
      send(r);
      return r;
    } catch (e) { setErr(e instanceof Error ? e.message : String(e)); return null; }
  };

  // the editor's text changed (typing, Undo): redraw from it
  useEffect(() => {
    if (p.text === last.current.text) return;
    last.current.text = p.text;
    const t = setTimeout(() => void run(null), 150);
    return () => clearTimeout(t);
  }, [p.text]);

  useEffect(() => {
    last.current = { text: p.text, resp: null, select: "" };
    void run(null);
    const onMsg = (e: MessageEvent) => {
      if (e.source !== frame.current?.contentWindow) return;
      const m = e.data || {};
      if (m.type === "si-dg-ready") { ready.current = true; if (last.current.resp) send(last.current.resp); }
      else if (m.type === "si-dg-op") void run(m.op);
      else if (m.type === "si-dg-select") void run(null, m.name);
      else if (m.type === "si-dg-rename") { void run(null, m.name).then(() => requestAnimationFrame(() => { nameBox.current?.focus(); nameBox.current?.select(); })); }
      else if (m.type === "si-dg-undo") props.current.undo(!!m.redo);
    };
    addEventListener("message", onMsg);
    return () => removeEventListener("message", onMsg);
  }, [src, p.line]);

  const syncMode = () => { try { frame.current?.contentDocument?.documentElement.setAttribute("data-si-mode", resolvedTheme()); } catch { /* not loaded */ } };
  useEffect(() => { addEventListener("si-theme", syncMode); return () => removeEventListener("si-theme", syncMode); }, []);

  const [out, setOut] = useState("");
  const exportAs = async (format: string) => {
    setOut("Exporting " + format.toUpperCase() + "…");
    try {
      const r = await api.diagramExport(props.current.path, props.current.getText(), line.current, format);
      setOut(r.output.trim() || (r.code ? "Export failed" : "Wrote " + r.file));
    } catch (e) { setOut(e instanceof Error ? e.message : String(e)); }
  };
  const [copied, setCopied] = useState<{ msg: string; warnings: string[]; text: string } | null>(null);
  const copyAs = async (format: "mermaid" | "plantuml") => {
    const name = format === "mermaid" ? "Mermaid" : "PlantUML";
    try {
      const r = await api.diagramCopy(props.current.path, props.current.getText(), line.current, format);
      try { await navigator.clipboard.writeText(r.text); setCopied({ msg: "Copied as " + name, warnings: r.warnings, text: "" }); }
      catch { setCopied({ msg: "The clipboard was refused; select the " + name + " below and copy it", warnings: r.warnings, text: r.text }); }
    } catch (e) { setCopied({ msg: e instanceof Error ? e.message : String(e), warnings: [], text: "" }); }
  };
  const kind = resp?.kind ?? "";
  const placeable = kind === "flowchart" || kind === "activity";
  const sel = resp?.select ?? "";
  const shapeOf = (): string => {
    const l = resp?.lines.find((x) => x.text.includes(sel))?.text ?? "";
    if (kind === "flowchart") return (new RegExp(sel.replace(/[.*+?^${}()|[\]\\]/g, "\\$&") + "\\s*·\\s*(?!at\\s)(\\w+)").exec(l)?.[1]) ?? "box";
    if (kind === "class") return /^(interface|abstract|enum)\s/.exec(l)?.[1] ?? "class";
    if (kind === "sequence") return /^(actor|database|queue|boundary|control|entity)\s/.exec(l)?.[1] ?? "participant";
    return "";
  };
  return (
    <div class="mapx dgx">
      <div class="mapx-canvas">
        <iframe ref={frame} src={src} title="Diagram editor" onLoad={() => { ready.current = true; syncMode(); if (last.current.resp) send(last.current.resp); }} />
        {err && <div class="banner banner-err mapx-err" role="alert"><span>{err}</span></div>}
      </div>
      <aside class="mapx-side" aria-label="Diagram editor panels">
        <section class="insp">
          <div class="insp-head"><b>Add</b><span class="mute">{kind}</span></div>
          <div class="mapx-actions dgx-palette">
            {(PALETTE[kind] ?? [["Box", ""]]).map(([label, shape]) => (
              <button class="btn" onClick={() => void run({ kind: "add", shape })}>{label}</button>
            ))}
          </div>
          <p class="mapx-hint">Drag from one box to another to connect them{placeable ? ", or to an empty place to move it there" : ""}. Click to select; <kbd>Delete</kbd> removes, <kbd>F2</kbd> or a double-click renames, <kbd>{keyHint("Mod+Z")}</kbd> undoes.</p>
          {placeable && <div class="mapx-actions"><button class="btn" title="Lay every box out again: takes every · at away" onClick={() => void run({ kind: "tidy" })}>Tidy</button></div>}
        </section>
        {sel && (
          <section class="insp">
            <div class="insp-head"><b>Selected</b><span class="mute">{sel}</span></div>
            <div class="insp-grid">
              <label for="dg-name">Name</label>
              <NameInput id="dg-name" value={sel} inputRef={nameBox} onSet={(v) => void run({ kind: "rename", name: sel, to: v })} />
              {SHAPES[kind] && (
                <>
                  <label for="dg-shape">{kind === "flowchart" ? "Shape" : "Kind"}</label>
                  <select id="dg-shape" value={shapeOf()} onChange={(e) => void run({ kind: "shape", name: sel, shape: e.currentTarget.value })}>
                    {SHAPES[kind].map((s) => <option value={s}>{s}</option>)}
                  </select>
                </>
              )}
            </div>
            <div class="dgx-lines" role="group" aria-label={"Lines that name " + sel}>
              {resp!.lines.map((l) => (
                <input key={l.n + ":" + l.text} class="field dgx-line" value={l.text} spellcheck={false} aria-label={"Line " + (l.n + 1)}
                  onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); (e.currentTarget as HTMLInputElement).blur(); } }}
                  onBlur={(e) => { const v = e.currentTarget.value; if (v !== l.text) void run({ kind: "line", line: l.n, text: v, name: sel }); }} />
              ))}
            </div>
            <div class="mapx-actions">
              <button class="btn btn-danger" onClick={() => void run({ kind: "delete", name: sel })}>Delete</button>
            </div>
          </section>
        )}
        <section class="insp">
          <div class="insp-head"><b>This diagram</b><span class="mute">```{kind}</span></div>
          <div class="insp-grid">
            <Field id="dg-title" label="Title" value={resp?.options.title ?? ""} placeholder="a caption over it" onSet={(v) => void run({ kind: "option", field: "title", value: v })} />
            {(OPTIONS[kind] ?? []).map(([field, label, vals]) => (
              <>
                <label for={"dg-" + field}>{label}</label>
                <select id={"dg-" + field} value={field in (resp?.options ?? {}) ? (resp!.options[field] || "on") : ""} onChange={(e) => void run({ kind: "option", field, value: e.currentTarget.value })}>
                  <option value="">default</option>
                  {vals.map((v) => <option value={v}>{v}</option>)}
                </select>
              </>
            ))}
            <label for="dg-steps">Steps</label>
            <select id="dg-steps" value={resp?.options.steps ?? ""} onChange={(e) => void run({ kind: "option", field: "steps", value: e.currentTarget.value })}>
              <option value="">one per click</option><option value="off">the last only</option>
            </select>
          </div>
          {resp && resp.problems.length > 0 && <ul class="mapx-problems">{resp.problems.map((x) => <li>{x}</li>)}</ul>}
        </section>
        <section class="insp">
          <div class="insp-head"><b>Export</b><span class="mute">next to the file</span></div>
          <div class="mapx-actions">
            {["png", "svg", "gif", "mp4"].map((f) => <button class="btn" onClick={() => void exportAs(f)}>{f.toUpperCase()}</button>)}
          </div>
          {out && <pre class="cwx-out">{out}</pre>}
          <div class="mapx-actions dgx-copy">
            {([["mermaid", "Mermaid"], ["plantuml", "PlantUML"]] as const).map(([f, label]) => (
              <button class="btn" disabled={!UML_KINDS.includes(kind)} onClick={() => void copyAs(f)}
                title={UML_KINDS.includes(kind) ? "Copy this diagram as " + label : label + " copies are for flowchart, activity, class, sequence, state, usecase and er diagrams, not ```" + kind}>Copy as {label}</button>
            ))}
          </div>
          {copied && (
            <div class="dgx-copied" role="status">
              <p class="cwx-out">{copied.msg}</p>
              {copied.warnings.length > 0 && <ul class="mapx-problems">{copied.warnings.map((x) => <li>{x}</li>)}</ul>}
              {copied.text && <textarea class="field dgx-copytext" readOnly rows={8} value={copied.text} aria-label="The copy" onFocus={(e) => e.currentTarget.select()} />}
            </div>
          )}
        </section>
      </aside>
    </div>
  );
}

function NameInput(p: { id: string; value: string; inputRef: { current: HTMLInputElement | null }; onSet(v: string): void }) {
  const [v, setV] = useState(p.value);
  // a new value from outside replaces what is typed, in the render itself: an
  // effect runs after the paint, late enough to undo text typed meanwhile
  const [from, setFrom] = useState(p.value);
  if (from !== p.value) { setFrom(p.value); setV(p.value); }
  // the box's own value: Enter can come before the render that sets v
  const commit = (el: HTMLInputElement) => { const t = el.value.trim(); if (t && t !== p.value) p.onSet(t); };
  return (
    <input id={p.id} ref={(el) => { p.inputRef.current = el; }} class="field" value={v} spellcheck={false}
      onInput={(e) => setV(e.currentTarget.value)} onBlur={(e) => commit(e.currentTarget)}
      onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); commit(e.currentTarget); } if (e.key === "Escape") setV(p.value); }} />
  );
}
