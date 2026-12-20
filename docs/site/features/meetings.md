---
title: Meetings
description: Record a meeting in the Studio, transcribe it on your own computer, and draft notes, decisions, actions and open questions that cite the transcript lines they came from.
---

# Meetings

Record the meeting, get a transcript on your own computer, and turn it into
notes you can trust: every decision, action and open question points at the
lines of the transcript it came from, and nothing is final until you approve
it.

## Record

In the Studio (`si --web`), **Record meeting** captures the microphone. Tick
that everyone has agreed, then Start, Pause and Stop; a timer shows how long
you have been recording. Every second of audio is kept in the browser while
you record, so a crashed tab or a closed laptop loses at most the last
second: open the dialog again and it offers the recording back. **Save to
workspace** puts it in its own private folder.

With mlx-whisper or whisper.cpp installed, a **live transcript** fills in
under the controls while you record, about 20 seconds behind you,
transcribed on your computer. Save keeps it as `live.txt` beside the
recording; Discard throws it away.

### In the terminal

`si record` (or `si meeting record`) records from the terminal: ● REC the
whole time, the elapsed time in big digits, the microphone's level and its
recent history, a **live transcript** that fills in a few seconds behind
you (transcribed on your computer), and the current folder's files beside a
preview. Space pauses and resumes, `m` marks a moment, `n` types a note at
it, `p` plays, `s` stops.

```bash
si record --title "Weekly sync" --notes
```

`--notes` writes a transcript page after you quit (`type: transcript`): a
time on any line plays the recording from there, and a `## Dates` list
offers calendar files. Your typed notes become a board of sticky notes
(`type: notes`). Both are in `examples/meeting/`.

```sh
si --web ~/work                                   # saves in ~/work/meetings
si --web ~/course --recordings ~/course/sessions  # one folder for every session
```

The dialog lists every recording, newest first, with a player for each part,
its size and whether it has a transcript. **Add a part** records into the
same meeting after a break; **Delete** asks before it removes a meeting and
its transcripts.

## Transcribe

Transcription runs on your computer; the audio never leaves it.

```sh
si meeting list                                       # the recordings, newest first
si meeting transcribe meetings/2026-12-14-184402-11fe3635
```

A recording folder is transcribed with its parts joined in order, into
`transcript/` beside them: `transcript.md` to read, `transcript.vtt` for
subtitles, `transcript.json` with a numbered, timestamped line per segment.
On a Mac it uses Whisper large-v3-turbo through MLX, tuned so a long meeting
does not fall into Whisper's repetition loop: a real 51-minute meeting came
out at about 15% word error against the meeting app's own transcript, in 78
seconds. On Windows and Linux, `--engine whisper-cpp --model FILE`. A TXT,
SRT or VTT transcript from your meeting app works too: `si meeting import`.

## Notes, decisions and actions

```sh
si meeting speaker meetings/…/transcript S014 Maya   # name a voice you know
si meeting draft meetings/…/transcript --ai 'claude -p'
si meeting review meetings/…/transcript
si meeting approve meetings/…/transcript
```

The AI command you name (or `--ai openai:MODEL`) drafts a title, a summary,
decisions, actions with owners and due dates, open questions, topics and the
next agenda. Each item must cite transcript segments, and si refuses a draft
that cites lines that do not exist. Edit `draft.json`, review it, and approve:
approval writes the notes, a task list, a mind map and the next session's
agenda.

| Command | What it does |
|---|---|
| `si --web DIR --recordings FOLDER` | where Record meeting saves and lists recordings |
| `si meeting list [FOLDER]` | recordings with parts, size and transcripts |
| `si meeting transcribe FILE\|FOLDER [-o OUT] [--model M] [--language en]` | a local transcript |
| `si meeting import FILE.vtt\|srt\|txt` | start from your meeting app's transcript |
| `si meeting speaker OUT S001 NAME` | name a speaker you recognise |
| `si meeting draft OUT --ai 'command'` | AI notes that cite the transcript |
| `si meeting review\|approve OUT` | read, then accept the draft |

Ask everyone before you record, and check the consequential lines against
the audio before you approve.
