# Synthetic meeting transcription validation

On 2026-12-10, two Kokoro voices spoke short, known lines:

- Ada: “We approved a Tuesday pilot. Maya will prepare the checklist.”
- Lee: “The cost estimate remains open. Lee will check the vendor price.”

The two takes were mixed with 2.1 seconds of delay between their starts,
causing about 1.4 seconds of overlapping speech. Pink noise at amplitude
0.03 was added. The audio was transcribed offline with the cached
`mlx-community/whisper-tiny` model.

The VTT recovered “We approved a Tuesday pilot” and “Lee will check the
vendor price.” It changed Maya’s checklist action to “My office here is the
checklist” and the open cost estimate to “It means open.” Those changes
would be consequential in meeting notes. This test shows why the transcript
and each proposed commitment need human review. It does not validate speaker
diarization, a real microphone, or ordinary room noise.

The synthetic WAV and VTT are local in
`/private/tmp/si-meeting-validation-20261210/`; no private meeting was used.

On the same WAV, the cached `mlx-community/whisper-large-v3-turbo` model
recovered all four scripted statements, including Maya's checklist action and
the open cost estimate. We added a second pink-noise track (amplitude 0.08)
to that WAV and ran both models again with `--language en`. The larger model
again recovered all four statements. Tiny again changed the checklist action
and lost the cost-estimate detail. These are two short synthetic samples, not
an accuracy benchmark or validation of ordinary meetings.

Using the larger-model transcript, we ran `si meeting speaker`, a deterministic
local draft command, `review`, `approve`, and `si check` on the generated tasks
and mind map. The review showed the cited source text and kept unstated due
dates unknown. This exercised the full local document path; the draft command
did not test an AI model's summary quality. The headless Studio recorder test
passed at 1440×900, 400×800, 820×1180, and 3840×2160, including consent,
pause/resume, reload recovery, and saving the recovered take. A real microphone
was not used.

On 2026-12-11, the same recorder test passed on the founder's Windows PC at
all four sizes, using headless Chrome and a fake microphone. In a clean Windows
checkout, the meeting parser/CLI tests, vet, import-to-approval workflow, and
`si check` for generated tasks and mind map passed. FFmpeg 9.0.2 and the
official whisper.cpp x64 CPU binary transcribed the noisy synthetic WAV with
the locally verified `ggml-tiny.en.bin` model. It preserved the source and
produced a normalized timestamped transcript, but changed “The cost estimate
remains open” to “It means open” and “vendor price” to “vendor prize.” The
Windows path works; tiny-model accuracy still needs source review. This test
did not use a real microphone or meeting.

Repeat with other noise and overlap patterns and a consented real meeting when
one is available. Do not infer a speaker from the voice model; use
`si meeting speaker` only after verifying the voice.
