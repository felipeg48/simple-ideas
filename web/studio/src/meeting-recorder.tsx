import { useEffect, useRef, useState } from "preact/hooks";

type Take = { mime: string; chunks: Blob[] };
const dbName = "si-meeting-recorder";

function db(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(dbName, 1);
    request.onupgradeneeded = () => request.result.createObjectStore("take");
    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}
async function stored(): Promise<Take | null> {
  const database = await db();
  return new Promise((resolve, reject) => {
    const tx = database.transaction("take", "readonly");
    const request = tx.objectStore("take").get("current");
    request.onsuccess = () => resolve(request.result ?? null);
    request.onerror = () => reject(request.error);
    tx.oncomplete = () => database.close();
  });
}
async function keep(take: Take | null): Promise<void> {
  const database = await db();
  return new Promise((resolve, reject) => {
    const tx = database.transaction("take", "readwrite");
    if (take) tx.objectStore("take").put(take, "current");
    else tx.objectStore("take").delete("current");
    tx.oncomplete = () => { database.close(); resolve(); };
    tx.onerror = () => { database.close(); reject(tx.error); };
  });
}

export function MeetingRecorder(p: { onClose(): void }) {
  const [consent, setConsent] = useState(false);
  const [state, setState] = useState<"loading" | "idle" | "recording" | "paused" | "ready" | "saving">("loading");
  const [take, setTake] = useState<Take | null>(null);
  const [message, setMessage] = useState("");
  const [saved, setSaved] = useState("");
  const recorder = useRef<MediaRecorder | null>(null);
  const stream = useRef<MediaStream | null>(null);
  const pending = useRef<Promise<void>>(Promise.resolve());
  const current = useRef<Take | null>(null);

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
      const fresh: Take = { mime: mime.split(";")[0], chunks: [] };
      await keep(fresh);
      current.current = fresh;
      r.ondataavailable = (event) => {
        if (!event.data.size || !current.current) return;
        current.current.chunks.push(event.data);
        const snapshot = { ...current.current, chunks: [...current.current.chunks] };
        pending.current = pending.current.then(() => keep(snapshot));
        pending.current.catch(() => setMessage("Could not preserve the latest recording chunk. Stop and save the recording now."));
      };
      r.start(1000);
      recorder.current = r;
      setTake(null); setSaved(""); setMessage("Recording microphone audio locally."); setState("recording");
    } catch (e) {
      micStop();
      setMessage((e as Error).message);
    }
  };
  const micStop = () => { stream.current?.getTracks().forEach((track) => track.stop()); stream.current = null; };
  const stop = async () => {
    const r = recorder.current;
    if (!r) return;
    await new Promise<void>((resolve) => { r.onstop = () => resolve(); r.stop(); });
    micStop(); recorder.current = null;
    try {
      await pending.current;
      const t = current.current;
      if (!t?.chunks.length) throw new Error("No audio was recorded.");
      setTake(t); setState("ready"); setMessage("Review or save this recording. It stays in this browser until saved.");
    } catch (e) { setMessage((e as Error).message); setState("ready"); }
  };
  const save = async () => {
    if (!take || !consent) return;
    setState("saving");
    try {
      const response = await fetch("/_si/studio/api/meeting/recording", {
        method: "POST", headers: { "Content-Type": take.mime, "X-Si-Recording-Consent": "yes" },
        body: new Blob(take.chunks, { type: take.mime }),
      });
      const result = await response.json();
      if (!response.ok) throw new Error(result.error || `Save failed: HTTP ${response.status}`);
      await keep(null);
      current.current = null; setTake(null); setSaved(result.path); setState("idle");
      setMessage(`Saved privately in ${result.path}. Run si meeting transcribe on that file to make a transcript.`);
    } catch (e) { setMessage((e as Error).message); setState("ready"); }
  };
  const discard = async () => {
    await keep(null); current.current = null; setTake(null); setState("idle"); setMessage("Recording discarded from this browser.");
  };
  const preview = take ? URL.createObjectURL(new Blob(take.chunks, { type: take.mime })) : "";
  useEffect(() => () => { if (preview) URL.revokeObjectURL(preview); }, [preview]);

  return <div class="scrim"><div class="dialog meeting-recorder" role="dialog" aria-modal="true" aria-label="Record a meeting">
    <h2>Record a meeting</h2>
    <p>Microphone only. Ask everyone for consent before recording. Audio stays in this browser until you save it in this workspace. No AI or transcription runs automatically.</p>
    <label class="meeting-consent"><input type="checkbox" checked={consent} onChange={(e) => setConsent(e.currentTarget.checked)} /> Everyone has agreed to this recording.</label>
    <div class="meeting-controls">
      {state === "loading" && <span role="status">Checking for an earlier recording…</span>}
      {state === "idle" && <button class="btn btn-pri" disabled={!consent} onClick={() => void start()}>Start recording</button>}
      {(state === "recording" || state === "paused") && <>
        <strong role="status">{state === "paused" ? "Paused" : "● Recording"}</strong>
        <button class="btn" onClick={() => { if (recorder.current?.state === "recording") { recorder.current.pause(); setState("paused"); } else { recorder.current?.resume(); setState("recording"); } }}>{state === "paused" ? "Resume" : "Pause"}</button>
        <button class="btn btn-pri" onClick={() => void stop()}>Stop</button>
      </>}
      {state === "ready" && <><button class="btn btn-pri" disabled={!consent || !take} onClick={() => void save()}>Save to workspace</button><button class="btn" onClick={() => void discard()}>Discard</button></>}
      {state === "saving" && <span role="status">Saving…</span>}
    </div>
    {preview && <audio controls src={preview} aria-label="Review meeting recording" />}
    {message && <p role="status">{message}</p>}
    {saved && <code>{saved}</code>}
    <div class="dialog-actions"><button class="btn" onClick={p.onClose}>Close</button></div>
  </div></div>;
}
