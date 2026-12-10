# 45. Meetings: evidence before follow-up

`si meeting` keeps the original source, transcript and draft in a local
meeting folder. Import TXT, SRT or VTT, or transcribe audio/video with a
cached local model. Studio's **Record meeting** captures a consented
microphone take; it saves into `meetings/` only when you choose Save.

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
