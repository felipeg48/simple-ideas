# Meetings: transcript to follow-up

The first meeting workflow starts from a local TXT, SRT, or VTT transcript.
Recording and audio transcription are later phases. Imported files stay in a
folder you choose; `si` makes no network call during import, review, or
approval. An explicit `--ai` command receives the transcript prompt on stdin,
so use a command whose handling of meeting data you trust.

```sh
si meeting import meeting.vtt -o meeting-work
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

The import folder is created with private directory permissions and files with
private file permissions on systems that support them. Keep it out of shared
or synced locations if the meeting is confidential. Delete the folder when you
no longer need the source and drafts; `si` does not make a separate cache.

The synthetic example in `examples/meeting/sample.vtt` is safe to try. The
feature design and later phases are in
`docs/superpowers/specs/2026-12-09-meetings.md`.
