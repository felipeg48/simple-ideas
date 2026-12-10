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
Repeat with more noise levels, simultaneous speakers, and a consented real
meeting when one is available. Do not infer a speaker from the voice model;
use `si meeting speaker` only after verifying the voice.
