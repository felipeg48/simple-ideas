import { useEffect, useRef, useState } from "preact/hooks";

// folder: the meeting this take is the next part of ("" for a new meeting).
type Take = { mime: string; chunks: Blob[]; folder?: string };
type Recording = { folder: string; path: string; recorded_at?: string; parts: { file: string; bytes: number }[]; bytes: number; transcripts: string[] };
const api = "/_si/studio/api/meeting/";
const mb = (n: number) => `${(n / 1048576).toFixed(1)} MB`;
const dbName = "si-meeting-recorder";

// Version 2 keeps each chunk as its own row ("chunks", appended once) and the
// take's type in "meta": a chunk costs one small write however long the
// meeting runs. Version 1 rewrote the whole take every second, so a long
// meeting queued ever larger writes and Stop waited on all of them.
function db(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(dbName, 2);
    request.onupgradeneeded = (event) => {
      const database = request.result;
      const tx = request.transaction!;
      database.createObjectStore("meta");
      const chunks = database.createObjectStore("chunks", { autoIncrement: true });
      if (event.oldVersion < 1) return;
      const old = tx.objectStore("take").get("current");
      old.onsuccess = () => {
        const t = old.result as Take | undefined;
        if (t?.chunks.length) {
          tx.objectStore("meta").put({ mime: t.mime }, "current");
          t.chunks.forEach((c) => chunks.add(c));
        }
        database.deleteObjectStore("take");
      };
    };
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}
function run<T>(stores: string[], mode: IDBTransactionMode, work: (tx: IDBTransaction) => IDBRequest<T> | void): Promise<T | undefined> {
  return db().then((database) => new Promise((resolve, reject) => {
    const tx = database.transaction(stores, mode);
    const request = work(tx);
    tx.oncomplete = () => { database.close(); resolve(request ? request.result : undefined); };
    tx.onerror = tx.onabort = () => { database.close(); reject(tx.error); };
  }));
}
async function stored(): Promise<Take | null> {
  let mime = "", folder = "";
  const chunks = await run<Blob[]>(["meta", "chunks"], "readonly", (tx) => {
    const m = tx.objectStore("meta").get("current");
    m.onsuccess = () => { mime = m.result?.mime ?? ""; folder = m.result?.folder ?? ""; };
    return tx.objectStore("chunks").getAll();
  });
  return mime && chunks?.length ? { mime, chunks, folder } : null;
}
const begin = (mime: string, folder: string) => run(["meta", "chunks"], "readwrite", (tx) => { tx.objectStore("chunks").clear(); tx.objectStore("meta").put({ mime, folder }, "current"); });
const append = (chunk: Blob) => run(["chunks"], "readwrite", (tx) => { tx.objectStore("chunks").add(chunk); });
const forget = () => run(["meta", "chunks"], "readwrite", (tx) => { tx.objectStore("chunks").clear(); tx.objectStore("meta").delete("current"); });
const clock = (s: number) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;

export function MeetingRecorder(p: { onClose(): void }) {
  const [consent, setConsent] = useState(false);
  const [state, setState] = useState<"loading" | "idle" | "recording" | "paused" | "ready" | "saving">("loading");
  const [take, setTake] = useState<Take | null>(null);
  const [message, setMessage] = useState("");
  const [saved, setSaved] = useState("");
  const [list, setList] = useState<{ root: string; recordings: Recording[] } | null>(null);
  const [target, setTarget] = useState(""); // folder the next take is added to
  const [confirm, setConfirm] = useState(""); // folder awaiting delete confirmation
  const refresh = () => fetch(api + "recordings").then((r) => r.json()).then(setList).catch(() => setList(null));
  useEffect(() => { void refresh(); }, []);
  const recorder = useRef<MediaRecorder | null>(null);
  const stream = useRef<MediaStream | null>(null);
  const pending = useRef<Promise<void>>(Promise.resolve());
  const current = useRef<Take | null>(null);
  const stopped = useRef<(() => void) | null>(null);
  const began = useRef(0);
  const pausedAt = useRef(0);
  const pausedFor = useRef(0);
  const [elapsed, setElapsed] = useState(0);
  // The live transcript: chunks also go to meeting/live (in order), lines come back by polling.
  const [liveOn, setLiveOn] = useState(false);
  const [lines, setLines] = useState<{ at: number; text: string }[]>([]);
  const [liveErr, setLiveErr] = useState("");
  const liveId = useRef("");
  const liveSent = useRef<Promise<unknown>>(Promise.resolve());
  const liveDone = useRef(true);
  const linesBox = useRef<HTMLOListElement | null>(null);
  useEffect(() => { fetch(api + "live").then((r) => r.json()).then((j) => setLiveOn(!!j.enabled)).catch(() => {}); }, []);
  const recorded = () => (Date.now() - began.current - pausedFor.current - (recorder.current?.state === "paused" ? Date.now() - pausedAt.current : 0)) / 1000;
  const liveSend = (body: Blob | null, mime: string, final = false) => {
    const id = liveId.current;
    if (!id) return;
    const q = `?session=${id}&t=${recorded().toFixed(1)}${final ? "&final=1" : ""}&lang=${encodeURIComponent(navigator.language.split("-")[0])}`;
    liveSent.current = liveSent.current.then(() => fetch(api + "live" + q, { method: "POST", headers: { "Content-Type": mime, "X-Si-Recording-Consent": "yes" }, body: body ?? new Blob([]) })).catch(() => {});
  };
  const liveForget = () => { const id = liveId.current; liveId.current = ""; if (id) void fetch(api + "live?session=" + id, { method: "DELETE" }); };
  useEffect(() => {
    if (!liveOn || !liveId.current || (state !== "recording" && state !== "paused" && state !== "ready" && state !== "saving")) return;
    const id = setInterval(() => {
      const sid = liveId.current;
      if (!sid || liveDone.current) return;
      fetch(api + "live?session=" + sid + "&after=0").then((r) => r.json()).then((j) => {
        if (sid !== liveId.current) return;
        setLines(j.lines ?? []); setLiveErr(j.error ?? "");
        if (j.done && recorder.current === null) liveDone.current = true;
      }).catch(() => {});
    }, 2000);
    return () => clearInterval(id);
  }, [liveOn, state]);
  useEffect(() => { const b = linesBox.current; if (b) b.scrollTop = b.scrollHeight; }, [lines]);

  useEffect(() => {
    if (state !== "recording") return;
    const id = setInterval(() => setElapsed(Math.floor((Date.now() - began.current - pausedFor.current) / 1000)), 500);
    return () => clearInterval(id);
  }, [state]);

  useEffect(() => {
    stored().then((t) => {
      if (t?.chunks.length) { current.current = t; setTake(t); setState("ready"); setMessage("A recording from an earlier session is ready to recover."); }
      else setState("idle");
    }).catch(() => { setState("idle"); setMessage("Browser storage is unavailable; recording cannot start safely."); });
    return () => { stream.current?.getTracks().forEach((track) => track.stop()); };
  }, []);

  const start = async () => {
    if (!consent) return;
    try {
      if (!navigator.mediaDevices?.getUserMedia || typeof MediaRecorder === "undefined") throw new Error("This browser cannot record a microphone here. Open Studio on localhost in a supported browser.");
      const mic = await navigator.mediaDevices.getUserMedia({ audio: true });
      stream.current = mic;
      const mime = ["audio/webm;codecs=opus", "audio/mp4", "audio/ogg;codecs=opus"].find((m) => MediaRecorder.isTypeSupported(m));
      if (!mime) throw new Error("No supported audio recording format is available.");
      const r = new MediaRecorder(mic, { mimeType: mime });
      const fresh: Take = { mime: mime.split(";")[0], chunks: [], folder: target };
      await begin(fresh.mime, target);
      current.current = fresh;
      liveForget(); setLines([]); setLiveErr("");
      if (liveOn) { liveId.current = [...crypto.getRandomValues(new Uint8Array(8))].map((b) => b.toString(16).padStart(2, "0")).join(""); liveDone.current = false; }
      r.ondataavailable = (event) => {
        if (!event.data.size || !current.current) return;
        current.current.chunks.push(event.data);
        const chunk = event.data;
        liveSend(chunk, fresh.mime);
        pending.current = pending.current.then(() => append(chunk)).then(() => {}, () => setMessage("Could not preserve the latest recording chunk. Stop and save the recording now."));
      };
      // The microphone can end on its own (unplugged, taken by another app):
      // the recorder is then already inactive and Stop must still finish.
      r.onstop = () => { stopped.current?.(); };
      mic.getAudioTracks().forEach((track) => { track.onended = () => { if (recorder.current === r) void stop("The microphone stopped (unplugged or taken by another app). "); }; });
      r.start(1000);
      began.current = Date.now(); pausedFor.current = 0; setElapsed(0);
      recorder.current = r;
      setTake(null); setSaved(""); setMessage("Recording microphone audio locally."); setState("recording");
    } catch (e) {
      micStop();
      setMessage((e as Error).message);
    }
  };
  const micStop = () => { stream.current?.getTracks().forEach((track) => track.stop()); stream.current = null; };
  const stop = async (why = "") => {
    const r = recorder.current;
    if (!r) return;
    recorder.current = null;
    if (r.state !== "inactive") {
      // onstop follows the last ondataavailable; never wait on it forever.
      await new Promise<void>((resolve) => { stopped.current = resolve; setTimeout(resolve, 3000); r.stop(); });
    }
    stopped.current = null;
    micStop();
    if (current.current) liveSend(null, current.current.mime, true);
    try {
      await pending.current;
      const t = current.current;
      if (!t?.chunks.length) throw new Error("No audio was recorded.");
      setTake(t); setState("ready"); setMessage(why + "Review or save this recording. It stays in this browser until saved.");
    } catch (e) { setMessage((e as Error).message); setState("ready"); }
  };
  const save = async () => {
    if (!take || !consent) return;
    setState("saving");
    try {
      await liveSent.current;
      const params = new URLSearchParams();
      if (take.folder) params.set("folder", take.folder);
      if (liveId.current) params.set("live", liveId.current);
      const response = await fetch(api + "recording" + (params.toString() ? "?" + params : ""), {
        method: "POST", headers: { "Content-Type": take.mime, "X-Si-Recording-Consent": "yes" },
        body: new Blob(take.chunks, { type: take.mime }),
      });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error || `Save failed: HTTP ${response.status}`);
      await forget();
      liveId.current = "";
      current.current = null; setTake(null); setSaved(result.path); setState("idle"); setTarget("");
      setMessage(`Saved privately in ${result.path}. Run si meeting transcribe ${result.folder} to make a transcript of all its parts.`);
      void refresh();
    } catch (e) { setMessage((e as Error).message); setState("ready"); }
  };
  const discard = async () => {
    await forget(); liveForget(); setLines([]); current.current = null; setTarget(""); setTake(null); setState("idle"); setMessage("Recording discarded from this browser.");
  };
  const preview = take ? URL.createObjectURL(new Blob(take.chunks, { type: take.mime })) : "";
  useEffect(() => () => { if (preview) URL.revokeObjectURL(preview); }, [preview]);

  return <div class="scrim"><div class="dialog meeting-recorder" role="dialog" aria-modal="true" aria-label="Record a meeting">
    <h2>Record a meeting</h2>
    <p>Microphone only. Ask everyone for consent before recording. Audio stays on this computer: in this browser until you save it in this workspace{liveOn ? ", and in a temporary file for the live transcript, made by the local transcriber" : ""}. No AI runs automatically.</p>
    <label class="meeting-consent"><input type="checkbox" checked={consent} onChange={(e) => setConsent(e.currentTarget.checked)} /> Everyone has agreed to this recording.</label>
    <div class="meeting-controls">
      {state === "loading" && <span role="status">Checking for an earlier recording…</span>}
      {state === "idle" && <button class="btn btn-pri" disabled={!consent} onClick={() => void start()}>{target ? "Start next part" : "Start recording"}</button>}
      {(state === "recording" || state === "paused") && <>
        <strong role="status">{state === "paused" ? "Paused" : "● Recording"} <span class="meeting-time">{clock(elapsed)}</span></strong>
        <button class="btn" onClick={() => { const r = recorder.current; if (r?.state === "recording") { r.pause(); pausedAt.current = Date.now(); setState("paused"); } else if (r?.state === "paused") { r.resume(); pausedFor.current += Date.now() - pausedAt.current; setState("recording"); } }}>{state === "paused" ? "Resume" : "Pause"}</button>
        <button class="btn btn-pri" onClick={() => void stop()}>Stop</button>
      </>}
      {state === "ready" && <><button class="btn btn-pri" disabled={!consent || !take} onClick={() => void save()}>Save to workspace</button><button class="btn" onClick={() => void discard()}>Discard</button></>}
      {state === "saving" && <span role="status">Saving…</span>}
    </div>
    {liveOn && (lines.length > 0 || state === "recording" || state === "paused") && <section class="meeting-live" aria-label="Live transcript" aria-live="polite">
      <h3>Live transcript <small>transcribed on this computer, a few seconds behind</small></h3>
      <ol ref={linesBox}>
        {lines.map((l, i) => <li key={i}><span class="meeting-live-at">{clock(Math.floor(l.at))}</span> {l.text}</li>)}
        {lines.length === 0 && <li class="meeting-live-wait">Words appear here about 20 seconds after they are said.</li>}
      </ol>
      {liveErr && <p class="meeting-live-err">Transcriber: {liveErr}</p>}
    </section>}
    {preview && <audio controls src={preview} aria-label="Review meeting recording" />}
    {message && <p role="status">{message}</p>}
    {saved && <code>{saved}</code>}
    {list && <section class="meeting-list" aria-label="Recordings">
      <h3>Recordings <small>{list.root}</small></h3>
      {list.recordings.length === 0 && <p>No recordings yet.</p>}
      {list.recordings.map((m) => <div class="meeting-item" key={m.folder}>
        <div class="meeting-item-head">
          <strong>{m.recorded_at ? new Date(m.recorded_at).toLocaleString() : m.folder}</strong>
          <span>{m.parts.length} part{m.parts.length === 1 ? "" : "s"} · {mb(m.bytes)} · {m.transcripts.length ? "transcribed" : "not transcribed"}</span>
        </div>
        {m.parts.map((part) => <audio key={part.file} controls preload="none" src={`${api}audio?folder=${encodeURIComponent(m.folder)}&file=${encodeURIComponent(part.file)}`} aria-label={`${m.folder} ${part.file}`} />)}
        <div class="meeting-controls">
          {confirm === m.folder ? <>
            <span role="alert">Delete this recording, its parts and transcripts?</span>
            <button class="btn btn-danger" onClick={() => void fetch(api + "recording?folder=" + encodeURIComponent(m.folder), { method: "DELETE" }).then((r) => { setConfirm(""); if (target === m.folder) setTarget(""); setMessage(r.ok ? "Recording deleted." : "Could not delete the recording."); void refresh(); })}>Delete permanently</button>
            <button class="btn" onClick={() => setConfirm("")}>Cancel</button>
          </> : <>
            <button class="btn" disabled={state !== "idle"} aria-pressed={target === m.folder} onClick={() => setTarget(target === m.folder ? "" : m.folder)}>{target === m.folder ? "Adding the next part here" : "Add a part"}</button>
            <button class="btn" disabled={state === "recording" || state === "paused"} onClick={() => setConfirm(m.folder)}>Delete</button>
          </>}
        </div>
      </div>)}
    </section>}
    <div class="dialog-actions"><button class="btn" onClick={() => { if (state !== "ready" && state !== "saving") liveForget(); p.onClose(); }}>Close</button></div>
  </div></div>;
}
