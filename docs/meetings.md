# Meetings: transcript to follow-up

The meeting workflow starts from a local TXT, SRT, or VTT transcript, or from
an audio/video file transcribed on this computer. Live meeting recording is a
later phase. Imported files stay in a folder you choose; `si` makes no
network call during import, transcription, review, or approval. An explicit
`--ai` command receives the transcript prompt on stdin, so use a command
whose handling of meeting data you trust.

On macOS with `mlx_whisper` and a **cached** model:

```sh
si meeting transcribe meeting.m4a -o meeting-work
```

The default model is `mlx-community/whisper-tiny`. Set `--model` to another
cached MLX model and `--language en` (or another code) when useful. The command
sets offline mode for MLX; it does not download a model. For Windows, Linux,
or macOS with `whisper-cli` from whisper.cpp and a local model file:

```sh
si meeting transcribe meeting.mp4 -o meeting-work --engine whisper-cpp --model /path/to/ggml-model.bin
```

whisper.cpp also needs ffmpeg to make a 16 kHz WAV for transcription. The
original media, `transcript.vtt`, normalized transcript, and engine metadata
stay inside the private meeting folder. Segment timestamps are retained.
Speaker names remain **unknown** unless the source transcript provides them;
neither local engine currently assigns speakers. Review the transcript before
drafting notes. If a transcriber fails, the output meeting folder is not
created.

To start from a transcript instead:

```sh
si meeting import meeting.vtt -o meeting-work
```

Then draft, review, and approve:

```sh
si meeting draft meeting-work --ai 'your-agent-command'
si meeting review meeting-work
```

The agent command must print only a JSON object to stdout. See the expected
schema by running `si meeting draft meeting-work` without `--ai`; this prints
the full prompt so you can paste it into another AI tool and save its answer
as `meeting-work/draft.json`. Edit that file to correct proposed decisions,
owners, dates, and questions. Then run:

```sh
si meeting approve meeting-work
si check meeting-work/approved/tasks.md
si check meeting-work/approved/mindmap.md
```

Approval writes new `notes.md`, `tasks.md`, `mindmap.md`, and
`next-agenda.md` under `meeting-work/approved/`. It never edits an existing
project task list. All outputs cite transcript segment IDs, with timestamps
where present. A citation check proves the segment exists; it does not prove
the proposal is faithful. Read the source excerpts shown by `review` before
approval. Unknown owners and dates stay unknown.

The meeting folder is created with private directory permissions and files with
private file permissions on systems that support them. Keep it out of shared
or synced locations if the meeting is confidential. Delete the folder when you
no longer need the source and drafts; `si` does not make a separate cache.

The synthetic example in `examples/meeting/sample.vtt` is safe to try. The
feature design and later phases are in
`docs/superpowers/specs/2026-12-09-meetings.md`.
