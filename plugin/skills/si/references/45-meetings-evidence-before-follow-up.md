# 45. Meetings: evidence before follow-up

`si meeting` keeps the original source, transcript and draft in a local
meeting folder. Import TXT, SRT or VTT, or transcribe audio/video with a
cached local model. Studio's **Record meeting** captures a consented
microphone take; it saves into `meetings/` only when you choose Save. With a
local transcriber installed, the dialog shows a live transcript while you
record (saved as `live.txt` with the recording).

```bash
si meeting import examples/meeting/sample.vtt -o meeting-work
si meeting speaker meeting-work S001 Maya       # only when verified
si meeting draft meeting-work --ai openai:MODEL # explicit network call
si meeting review meeting-work                  # inspect source excerpts
si meeting approve meeting-work                 # new files under approved/
```

The `--ai 'command'` form instead sends the prompt on stdin to a named local
command. `--ai openai:MODEL` uses the key from `si voice login openai` (or
`OPENAI_API_KEY`) and sends the full transcript to OpenAI with `store: false`.
Without `--ai`, `draft` prints the prompt for manual use. Every proposal
cites transcript segment IDs, but a valid citation does not prove the claim;
review and correct decisions, owners, dates and tasks before approval.
Unknown speakers remain unknown until a person corrects them. The complete
workflow and privacy defaults are in `docs/meetings.md`.

### Recording in the terminal

`si record` (or `si meeting record`) records the microphone from the
terminal. Nothing records until you press enter on the consent card; while a
part runs, the header says ● REC. The screen shows the time, the level and
its recent history, a live transcript (each 20-second piece transcribed
locally a few seconds after it is said, when mlx-whisper or whisper.cpp is
installed), and the current folder's files beside a preview.

```bash
si record --title "Weekly sync"             # recordings/2026-12-20-101500-weekly-sync/
si record --notes --ai openai:MODEL --lang en
si record --devices                          # then --device 2 or --device "USB"
```

| Key | Does |
|---|---|
| r · enter | start recording (r also resumes after a pause, and records more after a stop: a new part) |
| space | pause, resume (a pause ends a part; resume starts the next) |
| s | stop (the key bar stays: r records more, p plays, q quits) |
| m · n | mark this moment · type a note at it |
| p | play the selected audio file, or the last part (p again stops) |
| tab · enter · ← | switch pane · open a folder · go up |
| q | quit (asks first while recording; Esc never quits) |

The folder holds `recording.ogg`, `recording-2.ogg`, … (a crash keeps every
finished part), `session.json` (title, length, marks, notes), `live.txt` and,
when you typed notes, `notes.md`. `si meeting list|transcribe` read it like a
Studio recording. `--notes` transcribes the whole recording after you quit
and writes `transcript.md`; `--ai` fills its summary, decisions and actions.

### Transcript pages

`type: transcript` is an article for a recording. A paragraph or list item
may start or end with a time, `[1:23]` or `[1:02:03]`: the time is a button
that plays `audio:` from there, and the line being heard is marked. Items of
a `## Dates` list that start with a date get a **+ Calendar** button (an
`.ics` file). `audio:` is copied beside the page, never inlined.

```markdown
---
title: Transcript pilot
type: transcript
audio: pilot.ogg
---

## Actions

- [ ] Write the consent copy · Ben · due 2026-12-19 [0:16]

## Dates

- 2026-12-19 Consent copy ready

## Transcript

[0:16] **Ben:** I will write the consent copy by Friday.
```

### Sticky notes

`type: notes` (also `sticky`) draws every list as a board of sticky notes;
a `## heading` starts a group. `· pink` (yellow, blue, green, orange, purple,
grey) at the end picks a colour; a short `· tag` before it is the note's
caption.

```markdown
---
title: Pilot board
type: notes
---

## Before the pilot

- Consent screen first · pink
- Consent copy by Friday · Ben · orange
```

Both are in `examples/meeting/`.
