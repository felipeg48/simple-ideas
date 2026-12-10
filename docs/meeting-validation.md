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

Repeat with other noise and overlap patterns and a consented real meeting when
one is available. Do not infer a speaker from the voice model; use
`si meeting speaker` only after verifying the voice. The founder's Windows PC
was still unreachable by SSH on 2026-12-10 (port 22 timeout).
