# Project memory

- For UI and visual testing, the founder prefers headless Playwright with
  screenshots and assertions, with video capture disabled. Video filming or
  screen recording during tests has exhausted the Mac. Keep browser runs
  small and close them afterward. The current pause on Chrome-based Go tests
  remains until the founder changes it.
- When a reference presentation exposes a general capability gap, the founder
  wants reusable native si rules and a working content example, not only a
  one-off visual imitation. Keep the result professional and fluid across
  desktop, portrait and phone layouts.
- The founder wants concise CLI help by default, focused topics, a searchable
  terminal viewer, and machine-readable help exports. Keep the complete
  reference accessible for compatibility.
- The founder wants audiobooks narrated from a book's written content rather
  than `Notes:`. Whole-book, selected-chapter and per-chapter exports share
  the chapter selection flags with PDF. M4B with embedded chapter markers is
  the default format; `--voice` chooses the narrator.
- The founder wants agents to work autonomously, choose sensible defaults, and
  report their choices. Do not ask for confirmation on routine project work.
- The founder obtained a Developer ID Application identity for Apple team
  A9W7T2WUBT and wants si Studio signed for Mac distribution. Prefer Developer
  ID signing and notarization when credentials are available; keep the private
  key and notary credentials out of the repository.
- The founder's next product priority is meeting recording with AI-assisted
  notes that can become a reviewed next-session draft, mind map, and task list.
  This takes priority over the previously discussed TikTok/Instagram publishing,
  Windows polish, and diagram expansion until the founder changes direction.
  The accepted rollout starts with imported transcripts and reviewed outputs,
  then adds audio transcription and live recording. The default next-session
  output is an agenda; a presentation deck is optional. Meeting data stays
  local by default, AI runs only through an explicit command, and proposed
  tasks require human review. v6.0.0 is for the first complete, validated
  meeting workflow, not the initial prototype.
- The founder accepted publishing the focused existing YouTube demos before
  v6.0.0, with a refreshed general introduction later. The founder then asked
  to start screenplay and stage-play document types now; keep their release
  separate from the v6.0.0 meeting gates. After the 5.15.6 native-preview
  release, recommend v5.16.0 for these new types. Their font and print layout
  should follow script conventions; bundle Courier Prime in their HTML and PDF.
- Use si's own Kokoro voices and narrated presentation pipeline to create
  synthetic, reproducible meeting audio and test transcription before asking
  the founder for a private recording. Existing `af_heart` and `am_michael`
  voices suffice. A clean synthetic result must not be treated as validation
  of speaker attribution, noisy meetings, or summary accuracy.
- Validate Windows behavior on the founder's Windows PC (SSH alias `lab`,
  currently `192.168.72.129`), not only on a GitHub Actions Windows runner.
- Update `HANDOFF.md` at the end of every task so a new chat can continue from
  the latest state. Put the newest entry near the top and record what was done,
  what remains, and important decisions.
- Commit completed changes to `main` after the required checks pass. Do not
  create or push a release tag for an ordinary commit.
- `CLAUDE.md` contains the project rules; `FEATURES.md` lists the product's
  capabilities; `HANDOFF.md` contains the current work and history.
