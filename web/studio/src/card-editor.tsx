// The Card view: a greeting card (type: greeting, RULES §44) designed with a
// form. Every change is written into the editor's text as one undoable edit
// (the front matter's keys and the ## Front / ## Left / ## Inside / ## Back
// parts), so the preview beside it redraws the card as you go. Exports build
// the card into exports/ beside it (POST card/export).
import { useEffect, useState } from "preact/hooks";
import { api } from "./api";

/** isGreetingCard reports whether the text is a greeting card page. */
export const isGreetingCard = (text: string) => /^---\s*\n[\s\S]*?^type:\s*["']?greeting\b/m.test(text.slice(0, 2048));

/** occasions: each look with its colours for the swatch (greeting.css). */
export const occasions: { id: string; label: string; bg: string; accent: string }[] = [
  { id: "christmas", label: "Christmas", bg: "#14382b", accent: "#c8363a" },
  { id: "halloween", label: "Halloween", bg: "#1b1226", accent: "#f07a1a" },
  { id: "birthday", label: "Birthday", bg: "#d8efff", accent: "#ff5c6c" },
  { id: "new-year", label: "New Year", bg: "#0e1633", accent: "#e3b64a" },
  { id: "thanks", label: "Thanks", bg: "#7a3b1e", accent: "#e7a43c" },
  { id: "wedding", label: "Wedding", bg: "#f7e6e3", accent: "#a9707a" },
  { id: "baby", label: "Baby", bg: "#e3f1ec", accent: "#8a74c8" },
  { id: "graduation", label: "Graduation", bg: "#13284a", accent: "#d7b24a" },
  { id: "valentine", label: "Valentine", bg: "#8e1b3a", accent: "#ff8fa8" },
  { id: "get-well", label: "Get well", bg: "#fff4d6", accent: "#f2a33a" },
  { id: "farewell", label: "Farewell", bg: "#1f4e5f", accent: "#f2b84b" },
  { id: "none", label: "Theme", bg: "var(--bg-2, #eee)", accent: "var(--accent, #555)" },
];

const PARTS = ["Front", "Left", "Inside", "Back"] as const;
type Part = (typeof PARTS)[number];

/** frontMatter splits the text into its front matter lines and the body. */
function split(text: string): { fm: string[]; body: string } {
  const m = /^---[ \t]*\n([\s\S]*?)\n---[ \t]*(\n|$)/.exec(text);
  if (!m) return { fm: [], body: text };
  return { fm: m[1].split("\n"), body: text.slice(m[0].length) };
}

/** getKey reads one front matter key ("" when it is not set). */
export function getKey(text: string, key: string): string {
  for (const l of split(text).fm) {
    const m = /^([\w-]+):\s*(.*)$/.exec(l);
    if (m && m[1] === key) return m[2].replace(/\s+#.*$/, "").replace(/^["'](.*)["']$/, "$1").trim();
  }
  return "";
}

/** setKey sets (or, empty, removes) one front matter key, keeping every other line. */
export function setKey(text: string, key: string, value: string): string {
  const { fm, body } = split(text);
  const v = value.trim();
  const line = v && /[:#]/.test(v) && !/^https?:\/\//.test(v) ? `${key}: "${v.replace(/"/g, "'")}"` : `${key}: ${v}`;
  const i = fm.findIndex((l) => new RegExp(`^${key}:`).test(l));
  if (i >= 0) { if (v) fm[i] = line; else fm.splice(i, 1); }
  else if (v) fm.push(line);
  return "---\n" + fm.join("\n") + "\n---\n" + body;
}

/** parts reads the card's parts: the lines under each ## heading (outside code
 * fences); lines before the first part belong to the front. */
export function getParts(text: string): Record<Part, string> {
  const out: Record<Part, string> = { Front: "", Left: "", Inside: "", Back: "" };
  const { body } = split(text);
  let cur: Part | "lead" = "lead", lead: string[] = [], fence = "";
  const acc: Record<string, string[]> = { Front: [], Left: [], Inside: [], Back: [] };
  for (const l of body.split("\n")) {
    const t = l.trim();
    if (fence) { if (t.startsWith(fence)) fence = ""; }
    else if (t.startsWith("```") || t.startsWith("~~~")) fence = t.slice(0, 3);
    else {
      const m = /^##\s+(front|left|inside|back)\s*$/i.exec(t);
      if (m) { cur = (m[1][0].toUpperCase() + m[1].slice(1).toLowerCase()) as Part; continue; }
    }
    (cur === "lead" ? lead : acc[cur]).push(l);
  }
  for (const k of PARTS) out[k] = acc[k].join("\n").trim();
  if (!out.Front) out.Front = lead.join("\n").trim();
  return out;
}

/** setParts writes the parts back as ## sections, in order; an empty part
 * (other than the front) is left out. */
export function setParts(text: string, parts: Record<Part, string>): string {
  const { fm } = split(text);
  let body = "";
  for (const k of PARTS) {
    const v = parts[k].trim();
    if (v || k === "Front") body += `\n## ${k}\n\n${v}\n`;
  }
  return "---\n" + fm.join("\n") + "\n---\n" + body;
}

/** relTo is the path of file (workspace-relative) as seen from the folder of from. */
export function relTo(from: string, file: string): string {
  const a = from.split("/").slice(0, -1), b = file.split("/");
  let i = 0;
  while (i < a.length && i < b.length - 1 && a[i] === b[i]) i++;
  return [...a.slice(i).map(() => ".."), ...b.slice(i)].join("/");
}

const HINTS: Record<Part, string> = {
  Front: "The big words on the front: # Happy Holidays",
  Left: "The inside's left page (empty: the occasion's drawing and word)",
  Inside: "The message inside, on the right page",
  Back: "Printed only: who made it, the date",
};

export function CardEditor(p: { path: string; text: string; images: string[]; setText(next: string): void; undo(redo: boolean): void }) {
  const [busy, setBusy] = useState("");
  const [msg, setMsg] = useState("");
  const occ = getKey(p.text, "occasion") || "none";
  const parts = getParts(p.text);
  const photo = getKey(p.text, "photo");
  const key = (k: string) => (v: string) => p.setText(setKey(p.text, k, v));
  const part = (k: Part) => (v: string) => p.setText(setParts(p.text, { ...parts, [k]: v }));
  const exportAs = async (format: string) => {
    setBusy(format); setMsg("");
    try {
      const r = await api.cardExport(p.path, format);
      setMsg(r.code === 0 ? `Written to ${r.dir}/` : r.output || "The export failed.");
    } catch (x) { setMsg((x as Error).message); }
    setBusy("");
  };
  const field = (label: string, k: string, ph: string) => (
    <label class="card-field"><span>{label}</span>
      <input class="field" value={getKey(p.text, k)} placeholder={ph} onInput={(e) => key(k)(e.currentTarget.value)} />
    </label>
  );
  // ⌘Z / ⌘⇧Z undo and redo through the editor, in the fields too: every
  // change here is an edit of the text, so the text's history is the one
  useEffect(() => {
    const on = (e: KeyboardEvent) => {
      const t = e.target as Element | null;
      const here = !t || t === document.body || !!t.closest?.(".card-ed");
      if (here && (e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "z") { e.preventDefault(); p.undo(e.shiftKey); }
    };
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, [p.undo]);
  return (
    <div class="card-ed">
      <section>
        <h3>Look</h3>
        <div class="card-looks" role="radiogroup" aria-label="Occasion">
          {occasions.map((o) => (
            <button type="button" role="radio" aria-checked={occ === o.id} class={"card-look" + (occ === o.id ? " on" : "")} onClick={() => key("occasion")(o.id)}>
              <span class="card-sw" style={{ background: o.bg }}><i style={{ background: o.accent }} /></span>{o.label}
            </button>
          ))}
        </div>
      </section>
      <section class="card-grid">
        {field("To", "to", "Ada")}
        {field("From", "from", "The Northwind team")}
        {field("Video message", "message", "https://… (a QR code inside)")}
        <label class="card-field"><span>Photo</span>
          <select class="field" value={photo} onChange={(e) => key("photo")(e.currentTarget.value)}>
            <option value="">None: the occasion's drawing</option>
            {photo && !p.images.some((i) => relTo(p.path, i) === photo) && <option value={photo}>{photo}</option>}
            {p.images.map((i) => <option value={relTo(p.path, i)}>{i}</option>)}
          </select>
        </label>
        <label class="card-field"><span>Printed</span>
          <select class="field" value={getKey(p.text, "print") || "flat"} onChange={(e) => key("print")(e.currentTarget.value === "flat" ? "" : e.currentTarget.value)}>
            <option value="flat">A5 sheets</option>
            <option value="fold">One A4 sheet, folded</option>
          </select>
        </label>
      </section>
      <section>
        <h3>Words</h3>
        {PARTS.map((k) => (
          <label class="card-field card-part"><span>{k === "Left" ? "Inside, left" : k === "Inside" ? "Inside, right" : k}</span>
            <textarea class="field" rows={k === "Inside" ? 4 : 2} value={parts[k]} placeholder={HINTS[k]} onInput={(e) => part(k)(e.currentTarget.value)} />
          </label>
        ))}
      </section>
      <section>
        <h3>Export</h3>
        <div class="card-exports">
          <button class="btn" disabled={!!busy} onClick={() => void exportAs("png")}>{busy === "png" ? "Making…" : "Pictures (PNG)"}</button>
          <button class="btn" disabled={!!busy} onClick={() => void exportAs("mp4")}>{busy === "mp4" ? "Filming…" : "Film (MP4)"}</button>
          <button class="btn" disabled={!!busy} onClick={() => void exportAs("gif")}>{busy === "gif" ? "Filming…" : "GIF"}</button>
          <button class="btn" disabled={!!busy} onClick={() => void exportAs(getKey(p.text, "print") === "fold" ? "fold" : "pdf")}>{busy === "pdf" || busy === "fold" ? "Printing…" : "PDF to print"}</button>
        </div>
        {msg && <p class="card-msg" role="status">{msg}</p>}
      </section>
    </div>
  );
}
