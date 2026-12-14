# Meetings: transcript to follow-up

The meeting workflow starts from a local TXT, SRT, or VTT transcript, an
audio/video file transcribed on this computer, or a Studio microphone recording.
Imported files stay in a folder you choose; `si` makes no
network call during import, transcription, review, or approval. An explicit
`--ai` command receives the transcript prompt on stdin, so use a command
whose handling of meeting data you trust.

On macOS with `mlx_whisper` and a **cached** model:

```sh
si meeting transcribe meeting.m4a -o meeting-work
```

The default model is `mlx-community/whisper-large-v3-turbo` when it is in the
Hugging Face cache, else `mlx-community/whisper-tiny` with a warning (tiny is
much less accurate: on a 51-minute real meeting it matched 59% of a reference
transcript's words; large-v3-turbo matched 86%, about 15% word error, in 78
seconds). si runs MLX with `--condition-on-previous-text False` and
`--hallucination-silence-threshold 2` (whisper.cpp with `-mc 0`), which stop
Whisper's repetition loop on long recordings. Set `--model` for another
cached MLX model and `--language en` (or another code) when useful. Compare
consequential statements with the audio before approving them. The command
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

Correct a speaker only when you recognize the voice or have other evidence:

```sh
si meeting speaker meeting-work S001 Maya
si meeting speaker meeting-work S002 unknown
```

This updates both normalized transcript files without changing segment IDs.
It does not infer speakers automatically.

In Studio, **Record meeting** captures the microphone only. Confirm that
everyone has consented, then Start, Pause/Resume, and Stop. The browser saves
one-second chunks locally while recording; after a reload it offers the
available chunks for recovery. Review the audio and choose **Save to
workspace** to put it under `meetings/` with private file permissions.
Closing Studio or losing power can lose up to the latest unsaved chunk. A
recording stays in browser storage until saved or explicitly discarded.
Recording does not transcribe or contact an AI service automatically. Stop
always finishes, even if the microphone ended on its own (unplugged or taken
by the meeting app); the recording then stops by itself and says so.

`si --web <dir> --recordings <folder>` saves recordings in another folder
(default `<dir>/meetings`), for example one folder for every session of a
course. The dialog lists every recording there, newest first, with a player
for each part, its size and whether it has a transcript. **Add a part**
records the next part into the same meeting (`recording-2.webm`, ...), for a
meeting that resumes after a break. **Delete** asks for confirmation, then
removes the meeting folder with its parts and transcripts. The same list in
the terminal:

```sh
si meeting list                # ./meetings
si meeting list ~/course/meetings
```

Transcribe a whole meeting, its parts joined in order (needs ffmpeg for more
than one part), into `<meeting folder>/transcript`:

```sh
si meeting transcribe meetings/2026-12-14-184402-11fe3635
```

To start from a transcript instead:

```sh
si meeting import meeting.vtt -o meeting-work
```

Then draft, review, and approve:

```sh
si meeting draft meeting-work --ai 'your-agent-command'
si meeting review meeting-work
```

Or deliberately send the transcript to OpenAI with the built-in provider:

```sh
si voice login openai
si meeting draft meeting-work --ai openai:MODEL
```

Use a model available to your OpenAI API account. The provider call sends the
full transcript to OpenAI and sets `store: false`; it does not make import,
transcription, review, or approval networked. The key stays in the user's
si configuration (or `OPENAI_API_KEY`), never in the meeting folder. The
response must still pass local citation validation and human review.

The agent command must print only a JSON object to stdout (one Markdown
code fence around it is accepted; `claude -p` works as the command). si
repairs two small slips before checking citations: a segment cited with other
zero padding (`S81` for `S081`), and a due that is not a `YYYY-MM-DD` date
(`Friday 10 AM`), which moves into the action's text. See the expected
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
