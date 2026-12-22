// The start gallery: what si can make, each with a live thumbnail of its
// starter (rendered by the server, never written into the workspace). Shown
// on a folder with nothing to edit yet, and from ⌘K → "Start gallery".
import { useEffect, useRef, useState } from "preact/hooks";
import { Icon, type IconName } from "./navigator";
import { slug } from "./new-dialog";

export const galleryKinds: { kind: string; icon: IconName; label: string; what: string; folder?: boolean; name: string }[] = [
  { kind: "deck", icon: "deck", label: "A talk", what: "Slides with a teleprompter script", name: "My talk" },
  { kind: "template:talk", icon: "deck", label: "A talk, shaped", what: "A story, a number, before and after, a call to action", name: "My talk" },
  { kind: "template:lesson", icon: "deck", label: "A lesson", what: "Objectives, the idea, an exercise, a recap", name: "Lesson 1" },
  { kind: "template:demo", icon: "deck", label: "A live demo", what: "What you will see, then the terminal runs it", name: "Live demo" },
  { kind: "template:workshop", icon: "deck", label: "A workshop", what: "Agenda, setup, two labs, a break, show and tell", name: "Workshop" },
  { kind: "template:pitch", icon: "deck", label: "A pitch", what: "Problem, traction, market, team, the ask", name: "Pitch" },
  { kind: "lab", icon: "lab", label: "A course lab", what: "Hands-on steps with commands", name: "First lab" },
  { kind: "guide", icon: "guide", label: "A tutorial", what: "Pages in order, with a sidebar", folder: true, name: "Tutorial" },
  { kind: "course", icon: "guide", label: "A course", what: "Modules: readings, slides, video, labs, quizzes", folder: true, name: "Course" },
  { kind: "article", icon: "article", label: "An article", what: "One long read with contents", name: "My article" },
  { kind: "screenplay", icon: "article", label: "A screenplay", what: "Film or television scenes and dialogue", name: "The last bus" },
  { kind: "playscript", icon: "article", label: "A stage play", what: "Acts, scenes and stage directions", name: "The last bus" },
  { kind: "site", icon: "site", label: "A site", what: "Pages with a menu and a home", folder: true, name: "Site" },
  { kind: "resume", icon: "site", label: "A résumé site", what: "One page that prints, projects, about", folder: true, name: "Resume" },
  { kind: "portfolio", icon: "site", label: "A portfolio", what: "Project cards and a case study each", folder: true, name: "Portfolio" },
  { kind: "landing", icon: "site", label: "A landing page", what: "A hero, features, questions, a QR code", folder: true, name: "Landing" },
  { kind: "mindmap", icon: "mindmap", label: "A mind map", what: "Topics that branch, in 2D", name: "Ideas" },
  { kind: "mindmap3d", icon: "mindmap", label: "A 3D mind map", what: "The same map as blocks you fly over", name: "Ideas in 3D" },
  { kind: "codeshow", icon: "article", label: "A code show", what: "Code in a window, step by step", name: "Code walkthrough" },
  { kind: "timeline", icon: "timeline", label: "A timeline", what: "Eras and dated milestones on one frame", name: "Our story" },
  { kind: "infographic", icon: "infographic", label: "An infographic", what: "Numbers, charts and steps in a grid", name: "In numbers" },
  { kind: "architecture", icon: "article", label: "An architecture page", what: "Numbered sections, cards, a flow, phases", name: "Architecture" },
  { kind: "design", icon: "article", label: "A design spec", what: "Status, chips, code beside drawings, layers, steps", name: "Design" },
  { kind: "flashcard", icon: "article", label: "Flash cards", what: "Cards that turn: question and answer, cloze gaps, a study mode", name: "Retry basics" },
  { kind: "greeting", icon: "article", label: "A greeting card", what: "A card that opens: front, inside, back, eleven occasions", name: "Happy Holidays" },
  { kind: "status", icon: "infographic", label: "A status board", what: "Done, Missing, Improve per area, with bars", name: "Status board" },
];

export function Gallery(p: { dir: string; ok(kind: string, path: string, title: string): Promise<void>; onClose(): void }) {
  const [pick, setPick] = useState<string | null>(null);
  const [name, setName] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const input = useRef<HTMLInputElement>(null);
  const first = useRef<HTMLButtonElement>(null);
  useEffect(() => { (pick ? input.current : first.current)?.focus(); }, [pick]);
  const info = galleryKinds.find((k) => k.kind === pick);
  const s = slug(name);
  const path = info && s ? (p.dir ? p.dir + "/" : "") + s + (info.folder ? "" : ".md") : "";
  const choose = (k: (typeof galleryKinds)[number]) => { setPick(k.kind); setName(k.name); setErr(""); };
  const submit = async (e: Event) => {
    e.preventDefault();
    if (!info || !s) { setErr("Give it a name."); return; }
    setBusy(true);
    try { await p.ok(info.kind, path, name.trim()); p.onClose(); } catch (x) { setErr((x as Error).message); setBusy(false); }
  };
  return (
    <div class="scrim scrim-top" onMouseDown={(e) => e.target === e.currentTarget && p.onClose()}>
      <div class="dialog gallery" role="dialog" aria-modal="true" aria-labelledby="gallery-title"
        onKeyDown={(e) => e.key === "Escape" && (pick ? setPick(null) : p.onClose())}>
        <h2 id="gallery-title">What do you want to make?</h2>
        <p class="dialog-body">Pick one to start from. Each is a small, working file you can change; everything is Markdown.</p>
        <div class="gallery-grid">
          {galleryKinds.map((k, i) => (
            <button type="button" ref={i === 0 ? first : undefined} class={"gal" + (pick === k.kind ? " on" : "")}
              aria-pressed={pick === k.kind} onClick={() => choose(k)}>
              <span class="gal-thumb" aria-hidden="true">
                <iframe src={`/_si/studio/api/gallery/${k.kind}?si-view=thumb`} loading="lazy" tabIndex={-1} title="" />
              </span>
              <span class="gal-text"><Icon name={k.icon} class={"k-" + k.icon} /><b>{k.label}</b><span>{k.what}</span></span>
            </button>
          ))}
        </div>
        {info && (
          <form class="gal-form" onSubmit={submit}>
            <label class="starter-name">
              <span>Name of the {info.label.replace(/^an? /, "")}</span>
              <input ref={input} class="field" value={name} spellcheck={false} onInput={(e) => { setName(e.currentTarget.value); setErr(""); }} />
            </label>
            <p class="dialog-body mute">{path ? <>Creates <code>{path}{info.folder ? "/" : ""}</code></> : " "}</p>
            {err && <p class="dialog-err" role="alert">{err}</p>}
            <div class="dialog-actions">
              <button type="button" class="btn" onClick={p.onClose}>Not now</button>
              <button type="submit" class="btn btn-pri" disabled={busy}>Create</button>
            </div>
          </form>
        )}
        {!info && <div class="dialog-actions"><button type="button" class="btn" onClick={p.onClose}>Not now</button></div>}
      </div>
    </div>
  );
}
