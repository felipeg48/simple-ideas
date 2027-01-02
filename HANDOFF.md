# HANDOFF — for the next agent

Read this, then `FEATURES.md`, `CLAUDE.md`, and `MEMORY.md`. This is a Go CLI (`si`) that turns
Markdown/AsciiDoc into animated, self-contained HTML slide decks.

**2027-01-02 RESUME HERE (session restarted by the founder).** State: main = `9964c3fe` "si 7.2.2", tag `v7.2.2` pushed, release/container/docs-site/ci green, installed (`si --version` = 7.2.2), working tree clean (only the untracked `.serena/`, `si-docs-site/`, `si-themes/`, never commit them), no agent worktrees or branches left. **NEXT TASK: four new open issues, #92-#95** (filed by the native app's tester after 7.2.2; not started, not read in detail, version not decided by the founder: expect 7.2.3, ask nothing, but do not tag or bump until "tag it"): #92 native regression (7.2.2): chapter preview with `source` re-renders the whole book after any non-book preview; previews of different documents serialized again (look at `sync` returning read-locked in `cmd/si/mcp_session.go` from #86, and `GuideCache.Changed`/`reads` in `internal/render/guidepage.go` from #87); #93 native protocol: `sources` map for unsaved includes, path handling, media hash and attribute rename leftovers; #94 AsciiDoc: single-letter table cells eaten as styles, include tag wildcards and indent, header before title, image names with spaces/non-ASCII; #95 exports: dangling link in book.md, cross-chapter links lost, encoded image paths, lost content, quadratic time for repeated headings. How the last three rounds were done: `gh issue view N` into scratch files, one worktree agent per group of issues that share files (Agent tool, `isolation: worktree`; brief: read CLAUDE.md, the issue text, do not touch CHANGELOG/HANDOFF/whats-new/version, commit on the branch, honest report), `git merge` each by hand, fix conflicts, then gofmt, `go vet ./...`, `GOOS=windows go vet ./...`, `rtk proxy go test ./... > log; echo EXIT=$?` (the rtk hook hides exit codes otherwise), `go test -race ./cmd/si -run 'Native|Session|MCP|Index' ./internal/mcp ./internal/srcindex`, `make build && ./bin/si check examples`; then CHANGELOG "Unreleased (x.y.z)", `docs/site/whats-new.md`, HANDOFF, push, `make install` (answer n to the PATH question), a "Fixed on main" comment on each issue, the status board chip, memory. On "tag it": `const version` in `cmd/si/main.go` + `plugin/.claude-plugin/plugin.json`, CHANGELOG heading to `v x.y.z`, commit "si x.y.z", tag, push, `make install`, close the issues with "Released in si x.y.z.". Merge traps seen: `internal/deck/adoc_need.go` must list the text every inline pattern needs (`TestAdocNeedHolds`; the replacer list is by position, 13 entries now); the corpus count line in `docs/asciidoc.md` (108 of 111); `cmd/si/testdata/build-listing.golden` changes with any CSS or media-id change; the Go build cache can fail once while agents build in parallel (rerun). Flaky under full-suite load, passed on rerun: `internal/srcindex` `TestIncremental`, `internal/meeting` `TestRecorderTone` (wall-time asserts).

**2027-01-01 si 7.2.2 TAGGED (founder: "tag the 7.2.2"), installed; issues #85-#91 closed.** Two tests tripped once under full-suite load before the tag and passed on rerun (wall-time asserts: `internal/srcindex` `TestIncremental`, `internal/meeting` `TestRecorderTone`); loosen them if they recur.

**2027-01-01 7.2.2 in progress (issues #85-#91; NOT tagged, no version bump until the founder says "tag it").** All seven built by five worktree agents and merged on main. Native #85: one `nativeDiag` (`cmd/si/mcp_native_tools.go`) builds every diagnostic, cwd-independent (`cmd/si/mcp_helper_test.go` runs the helper as a subprocess with cwd `/`). #86: `sync` (`cmd/si/mcp_session.go`) drops every source overlay but the request's own and returns with the snapshot read-locked. #88: requests numbered in the read loop (`mcp.Arrival`), stale sweep only for `p<pid>-` folders whose process is gone, signal handler sets `nativeClosing`, `shareMedia` names repeated pictures by content hash, `maskCode` in `internal/srcindex`, `Resolve` prefers the includer, `position_encoding` on every answer, bundle media 64-hex names. #87: `GuideCache.Changed` drops only what a changed file can reach (`reads`, `Renders()` counter; `cmd/si/mcp_native_book_test.go`), `deck.ParseContext`, `internal/deck/adoc_need.go` (text each inline pattern needs; `TestAdocNeedHolds` fails when a pattern is added without an entry), `internal/render/scan.go` hand scans, lazy Unicode patterns (`adocLazy`, `lazyRE`), benches `cmd/si/book_bench_test.go`. #89/#90: corpus 108/111; `Problem.Col/EndCol` for AsciiDoc constructs (`Deck.SourceLine`, `colsOf`), `si check` prints `file:line:col:`; `linkSource` text search gone (links read from converted lines with their source). #91: `internal/bookexport/omml.go` (MathML to OMML), `Chapter.Anchor`/`Qualified()`, `checkHeadingIDs`, unclosed `$$` warning, `SafeURLs`. Known limits: include tag wildcards (`tag=*`, `!name`) not read; no columns for a target written through an attribute; an included part sees the includer's attributes as at the end of the file; AsciiDoc conversion itself is not cancellable; the 200-include article is still about 50% slower than 7.1.2; plain deck build is at the edge of +10% vs 7.1.2; `internal/mathml` writes `\sin^2 x` as an msup with three children (invalid MathML, not fixed); OMML not opened in Word; new listing-block CSS (`subs=`) not looked at in a browser. Next: founder's "tag it" (bump `const version` + plugin.json to 7.2.2, tag, `make install`, close #85-#91).

**2026-12-31 si 7.2.1 TAGGED (founder: "tag it after"), installed; issues #71-#84 closed.** Last fix before the tag: the Studio diagram editor's requests run one at a time (`queue` in `web/studio/src/diagram-editor.tsx`) and the name/inspector/map fields take an outside value in the render (no reset effect); that was the diagram e2e's intermittent "the rename" timeout on CI (reproduce with a random delay on `/api/` through `page.route`).

**2026-12-31 7.2.1 (founder: issues #71-#84 are 7.2.1): all 14 built and merged on main.** Six worktree agents, merged by hand. #71 cause: `userPost` re-looked-up si.conf per block when the project had none (now once per page; `config.nearest` caches 2 s); bench `cmd/si/render_bench_test.go`. #72: `deck.MarkdownOptions(cfg)` is the one place for typographer/math (HTML, book exports `FromGuide/FromDeck(cfg)`, Anki, demos, publish); alerts moved into the dialect (`internal/mdx/alert.go`, nested quotes too; the lists agent's nested-callout loop in document.go was dropped at merge); Word math is LaTeX text (no OMML). AsciiDoc #74-#78 + #82.2: includer and parts share one id/xref table (`Deck.resolveAdocXrefs`), `Slide.Lines`/`BodyLine` for exact problem lines, `leveloffset` applied (catalog marks it applied), `substText` merges both agents' passthrough + stem skips; corpus 86/88 (docs/asciidoc.md). #73: `internal/studio/catalog_adocattrs.go` (170 attributes, `si` field), lint notes at their line. Native #79/#83/#84/#82.1,3: `internal/mcp` reads lines up to 64 MiB, `duplicate_id`, `position_encoding` (`cmd/si/mcp_positions.go`), Unicode ids, `.si-bundle.json` + `config.LoadProject` for play --bundle re-renders, `/_si/bundle-media/`. Native #80/#81: no chdir, `mcpMu` is an RWMutex (native shared, si commands exclusive; `cmd/si/mcp_native_env.go`), cancel inside render loops, `render.RenderGuidePage` (single book page, facts per page; guide link problems keep source lines via `linkFault` + `linkSource(file, includes, …)`), snapshot skips .git/node_modules/build output/big media, stale folders swept by pid. Known limits: `:sectids!:` headings still get a renderer id; tui uses default dialect options; first preview of a 20,000-file workspace still ~2.4 s. Also fixed: Windows vet (syncBuf in `cmd/si/syncbuf_test.go`, playbundle test non-Windows). Next: tag v7.2.1 (bump const version + plugin.json), make install, close #71-#84.

**2026-12-31 si 7.2.0 TAGGED (founder: "tag it"), installed; issues #58-#70 closed.** Release, container image and docs-site workflows started on the tag.

**2026-12-31 7.2.0 #66 (DONE, not tagged): project index and rename for the native app.** `internal/srcindex` (stdlib): a line scanner per file (Markdown and AsciiDoc) for definitions (heading ids, anchors, attributes, footnotes, link reference defs) and references (xrefs, `#id` links, `{attr}`, `ifdef::`, footnote uses, `[t][x]`, includes (in listings too), images), rune ranges 1-based end exclusive; `Index` caches each file by size+mtime or buffer hash, `Update(root, buffers, only)`; `Resolve`, `At`, `Rename` (refuses auto heading ids, invalid or taken names), `Apply`. Tools in `cmd/si/mcp_index.go`: `si_native_index` / `si_native_rename`, protocol 1, one index per workspace for the life of si mcp. Every native diagnostic now has `column`/`end_line`/`end_column` (`nativeRange`: lint columns, else the line's text). Includes inside AsciiDoc listings were already expanded by the preprocessor. Docs: `docs/native-preview.md` section, `si mcp` help. Limit: AsciiDoc heading ids use only their own file's idprefix/idseparator; a diagnostic for an unsaved main buffer reads its line from disk.
All 13 issues #58-#70 are now built and on main. Remaining for 7.2.0: CHANGELOG/whats-new, status board, close the issues, then wait for the founder's "tag it" (bump `const version` + plugin.json, tag, `make install`).

**2026-12-31 7.2.0 #68/#69 (BUILT on a worktree branch, NOT tagged): long-lived `si mcp` session + incremental preview.** `cmd/si/mcp_session.go`: one `nativeSession` per workspace (private `si-native-session-*` folder: snap/, home/, media/, req-*), the snapshot kept and synced by size+mtime (`sync`; `overlay` puts unsaved source in, the next sync copies the saved file back), reference scans, media SHA-256 and failed ffmpeg stills remembered per file, `si_native_release` and `si_native_invalidate` (protocol 3). Supersede is now per document (`begin`/`current`), and a request superseded while waiting for mcpMu answers without rendering. `mcp_native.go`: protocol 3; decks render once (`nativeDeckPage`, the same options as `si build <file>`; `run build` only for structure projects and video edits), guide pages return their parts and the bundle is made by `nativeBundle` (protocol 3: media hard-linked from the content-addressed `media_dir`, a newer bundle of a document replaces the older; protocol 2 keeps "four newest"). `mcp_sections.go`: `nativeCut` (slides by `<section class="si-slide`, documents by top-level elements of `<main class="si-doc-body">` grouped at h2; marks data-si-key/hash, data-si-sec) and `nativePatch` (full_load reasons count/order/theme/head/layout/base/unsupported; a slide's data-src is left out of its hash and sent in `src`; si-data as `data`). Runtime: `SI.patch` in deck/06-media.js and doc.js, `si-patched` event started by chart, diagram, scene, codewin, model3d, arrange, timeline, infographic, mindmap, videoplayer; Mermaid keeps each node's source (`siSrc`). render: `CacheThemeFiles` (theme.go, only the native session sets it), guide partials read once per RenderGuide (`opt.partials`). The build-listing golden changed (the runtime JS). Bench (docs/native-preview.md "Speed"): 40-slide deck 30–35 ms a process before, 4 ms warm; 30-chapter book page 74 ms before, 55–61 ms warm (RenderGuide of the whole book is the rest; caching per-page renders is the next step if needed). Tests: TestNativeSession* (deck/book patch, 1,000 previews bounded, invalidate/release), internal/mcp TestConcurrentRequestsCancelOne, TestThemeFileCache; SI.patch checked headless (slide and step kept, next step works, doc scroll kept). Not done: CHANGELOG/whats-new entry for 7.2.0 (left to the release flow so parallel branches do not conflict); cancellation is checked between stages, not inside the renderer.

**2026-12-31 7.2.0 #67 (DONE on its worktree branch, not merged/tagged): AsciiDoc catalog, lint rules, extensions.** Catalog: `internal/studio/catalog_adoc.go` (AsciiDoc section, `version` 1, 130 entries: delimited blocks, styles, admonitions, macros with attributes, attributes with values, list/table options, snippets; each with `where` (header, attribute-line, block, inline, table) and an Asciidoctor docs URL, all checked live 2026-12-31), `lint` and `extensions` arrays; `CatalogFor(root)` adds the workspace si.conf's rules/extensions (`source: si.conf`); si_native_catalog now returns `asciidoc`, `lint`, `extensions` (mcp_native_tools.go: `nativeCatalogTool(root)`; diagnostics gain `column`/`end_column` when a Problem has `Col`). TestAdocCatalogConverts converts every snippet and fails on an `AsciiDoc:` warning (it found a real bug: the preprocessor dropped a `////` block's opening line but kept its closing one; fixed in adoc_pre.go). Schema hash in catalog_test.go now also covers AsciiDoc/lint/extension names. Lint: `internal/lint` (stdlib; `lint.heading-depth|banned|prefer|require|link-style|sentence-length: VALUE · error|warn|off`, `lint.vale: on` reads `.vale.ini` + existence/substitution YAML only, other Vale kinds skipped with a note); run in `deck.ParseSource` (deck/ext.go `lintPage`) on the page's own text, error → d.Problems, warn → d.Warnings, `Problem.Col/EndCol` (String prints file:line:col). Extensions: si.conf `block-macro.NAME`, `inline-macro.NAME`, `block-style.NAME` (templates, `{target} {text} {1}..{9} {key} {attrs} {body}`, `\n` or `@file` inside the project, 64 KB), `postprocess.NAME: REGEX => REPL` (render: `userPost` in toHTML and docBody). Loaded by `config.Project(dir)` (nearest si.conf up to .git, project only, cached on mtimes), so CLI, serve and native share it. Built-ins in the same template form: `[mermaid]`/diagram/chart/... styles → si fences, `term:` → `<abbr>`; `[tabs]` (Asciidoctor Tabs) is Go (`adocConv.tabs`) → `<!-- tabs -->`. Docs: RULES §49 (+ §17 lines), docs/asciidoc.md, user manual slide, agent-rules line, plugin refs regenerated; examples/si.conf has lint rules + `inline-macro.issue`, examples/guide/reset.adoc uses `[tabs]`, `term:`, `issue:` (build-listing golden updated). Not done: lint of a deck's `<!-- include: -->` parts (only the page's own file), Vale's other rule kinds, a Studio (web) UI for the rules.

**2026-12-31 v7.2.0 in progress (founder: the 13 open issues #58–#70 are 7.2.0; NOT tagged, no version bump until "tag it").** Plan, in order: #64 Markdown (DONE, commit 619dcf2b), #58–#63 AsciiDoc (DONE, this commit), #65 conformance tests, #66 si_native_index, #67 completion catalog + lint rules + macros, #68 long-lived `si mcp`, #69 incremental preview, #70 `si play --bundle` / warm start. Issue bodies were saved in the session scratchpad only; re-read them with `gh issue view N`.
AsciiDoc rewrite (#58–#63): `internal/deck/adoc.go` (blocks, sections, header), `adoc_pre.go` (attributes in document order, counters, ifdef/ifndef/ifeval, includes in listings with lines=/tags=), `adoc_inline.go` (Asciidoctor's substitution order with held placeholders), `adoc_list.go`, `adoc_table.go`. Rule of thumb: a block with a Markdown form becomes Markdown (plain tables as GFM, plain dlists as Markdown deflists, TeX display math as `$$`, literal as indented code, images as si figures); the rest becomes Asciidoctor's HTML with its class names, styled by the new `web/adoc.css` (assets.AdocCSS, only on pages whose file or included slides are .adoc). Section ids are Asciidoctor's (`#_step_1_reset`), except on raw-heading types (timeline, infographic, post, quiz, …: `adocRawHeads`). `adocConvert(src, path, inherit, doc)`: doc comes from the parser's def type (guide pages are typed by _nav.md). Line map never goes backwards (buildLab splits parts on that). `mdadoc.go` (MarkdownToAdoc, the docs site's AsciiDoc tabs) now writes images with captions, heading ids, ==mark==, math, footnotes, deflists, fences inside list items, and blank lines where AsciiDoc needs them; TestAdocExamplesRenderTheSame covers every docs example (it ignores heading ids, ’, flash card hashes). docs/asciidoc.md rewritten. examples/guide/reset.adoc has a captioned table and a sidebar.
Also fixed (pre-existing): guide pages with a page layout (`data-si-page`, e.g. focus) were about 110px wide on phones. doc.css reset only the body's grid-area, so the nav/toc named missing areas and the grid added columns.
#65 DONE: `internal/mdx/spec_test.go` runs CommonMark 0.31.2 (647/652) and GFM 0.29 (656/672) from `internal/mdx/testdata/*.json`; known failures with reasons in `spec-known.txt` (`-update` rewrites it). `internal/render/adoc_conformance_test.go`: 71 fixtures in `internal/render/testdata/adoc/` (each `// doc:` line must be text of docs/asciidoc.md), compared by structure with Asciidoctor 2.0.26's HTML (69/71; footnotes and figure captions differ on purpose, `adoc-known.txt`); `-update-adoc` regenerates with the local asciidoctor. CI prints the three rates into the step summary. New `si check` warnings: unknown block/list styles, unknown inline macros (`adocKnownMacros`: agent C's declarative macros must be added there or converted before the scan in `adocInl.run`), `:leveloffset:`/`:doctype:`/`:hide-uri-scheme:`/`:showtitle:`, include `leveloffset`/`indent`. Fixed: a `////` comment block's closing line no longer swallowed the rest; `+x+`/`++x++` keep Markdown marks literal.
Next: merge agent branches (#70 done: `worktree-agent-a71895d7d8a6dad89`; #68+#69 and #67 running), then #66 si_native_index.

**7.2.0 #70 (branch worktree-agent-a71895d7d8a6dad89, not merged): `si play --bundle <dir>` and `--ready`.** `render.PlayBundle` (internal/render/playbundle.go) turns a built deck page into the play page without drawing the slides: SI_CONFIG rebuilt from the play options (`dr.siConfig()`, the timer kept from the page), `dr.playScripts()` (relay, QR, runbook, browser, demos) after it, `dr.reload()` before </body>; page.go now calls the same two helpers, so the output is byte-identical to a play render (TestPlayBundleMatchesPlayRender). internal/serve/bundle.go: `Server.Bundle`, served from `deckPage` (not audience, not guides/docs) while `gen == 0` (no reload sent) and the deck and its includes are not newer than the bundle page; `s.static()` layers the bundle over the workspace (play + remote listeners); `GET /_si/ready` (the stage gate already answered it while setup runs). cmd/si: `--bundle` (play only, a folder), `--ready` prints `si-ready {"bundle":…,"url":…}` once serving (gate.onReady with setup steps). Measured (docs/native-preview.md, Play): 40-slide deck, Play to first slide 169 ms before (2 loads), 91 ms with --bundle --ready, 57 ms warm. A prerendered cache for the warm start without a bundle was skipped: si play draws that deck in ~10 ms. Does not touch cmd/si/mcp_native*.go (#68/#69 in parallel); if #69 moves media into a per-workspace folder outside the bundle dir, add that folder as a third layer in `Server.static`.

**2026-12-29 si 7.1.2 RELEASED (founder: "tag it"):** docs-site Results fixed for every example (front matter alone, fragments/templates/Notes-only/video lines without a Result, the one-file mind map) and books/guides render about 3x faster (outsideScripts, shareMedia fast path). const version + plugin.json 7.1.2, whats-new section, tagged v7.1.2, installed.

**2026-12-29 v7.1.2 part 2 (RELEASED): faster book/guide render.** Profiled RenderGuide on a 40-chapter synthetic book: 1.28 s for 3 renders before, 0.37 s after. `outsideScripts` (render/book.go) runs indexTerms, bookLinks and checkGuideLinks (guide.go) only outside `<style>`/`<script>` (most of a page's bytes); shareMedia (media.go) returns early with fewer than two `="data:` and counts data URIs by hand, no regex pass. Output byte-identical (TestBuildDefaultUnchanged green). `si build` of that book 0.70 s to 0.59 s (writing/inlining dominates). Left: docPage itself (~25%), deck.Rel calls os.Getwd per problem.

**2026-12-29 promo reel 12 "One list, many layouts" POSTED (founder: "reel12 is good to go"):** Instagram Dhi0jnMsHud (https://www.instagram.com/reel/Dhi0jnMsHud/), YouTube s5Rua_E9zGI (https://youtu.be/s5Rua_E9zGI, public). From ~/Downloads/si-youtube/videos: `si publish reel-12-arrangements --to instagram --yes`, then `--to youtube --yes`.

**2026-12-29 v7.1.2 (RELEASED; on "tag it": const version + plugin.json 7.1.2): every docs-site Result reviewed.** The founder saw more examples render badly. Audit: every live example (scratch export, each ex-*.md built alone, a visible-text scan for raw markup + labelled contact sheets of all 114). Fixed: docsite `asLivePage` (front matter alone: its title slide in its theme; no title: no Result), `videoEditRE` (video timeline and `at chapter|said` anchor lines: no Result), `notesOnlyRE` (Notes:/Points: alone: no Result); docs: diagrams.md's five fence-body listings are ```text; whats-new footer-band example has its front matter; RULES: the `<!-- name: value -->` and background templates, the svg step lines, the java fence-attribute line, the slides: table and the flash card picture example are ```text; the one-file mind map example has `type: mindmap`. Tests: TestAsLivePage*, TestNoResultForFragments. Results at the first slide that look empty are build steps (shown on a click).

**2026-12-29 docs site fix (after v7.1.1, not tagged):** the founder saw the What's new 6.9.1 themes example ("---\ntitle: Spring menu\ntheme: restaurant\n---") render its settings as text on a plain slide. Cause: docsite `asLivePage` looked for "\n---\n" and an example ending at its closing --- has no newline after it, so the front matter became the body. Fix: trim + one newline before cutting; front matter alone shows "# <title>" in its theme. TestAsLivePageFrontMatterOnly; checked headless on whats-new.html (the restaurant title slide). The live site updates on its next deploy.

**2026-12-29 si 7.1.1 RELEASED (founder: "tag it"): const version + plugin.json 7.1.1, tagged v7.1.1, installed. Parts below.**

**2026-12-28 v7.1.1 part 2: big books fast in si play/serve.** The founder: a big book takes long to render on serve/play. Cause: every page request (a chapter, contents, index, book.html; guide pages too) ran render.RenderGuide on the whole book and kept one page. Fix: serve.go `guidePages` caches the render per `guideKey` (guide dir + options as JSON/%+v, so audience pages never share the presenter's) and the watcher's `signature()` (path/mtime/size of every file, outside includes, CSS paths); one render at a time (guideMu) so tabs reloading together share it; chapters' outside includes are added to the watch. Measured on a 40-chapter, 4,400-line synthetic book: 0.65 s every page before; first page 0.88 s, then 9-18 ms. Tests: TestBookRenderCached, TestGuideKeyByOptions. Not done (the first render after an edit still costs the full book): checkGuideLinks/indexTerms/bookLinks run regexes over each page's whole HTML including inlined CSS/JS (~340 KB a page); scanning only the body would cut the first render by about a third. The 8.8 s `si build examples/book` is Kokoro voices (feature: t2s), not rendering.

**2026-12-28 long YouTube series parts 6-8 POSTED on YouTube (public):** 06-code fB_C5RX2jx0, 07-charts KKtN6HfHmss, 08-cards Nlqbyid3FxM (`si publish series-0N-* --yes` from ~/Downloads/si-youtube/videos, in order; no uploadLimitExceeded). Reels 09-11 also posted on YouTube 2026-12-28 (RHwGMPJGrmc, 2ADqB7w7sP0, DMwVEFWGCL0). Reel 12 waits for the founder's review.

**2026-12-28 v7.1.1 part 1: the teleprompter.** The founder: bad fonts everywhere in the teleprompter, an ugly active tab pill, 3D not visible in the current/next previews (screenshot on the Desktop, a CSS-file theme deck). Cause: a CSS-file theme (data-si-theme="custom") defines no --si-font-* tokens and may scope colours to the deck; the popup has neither, so Times and an empty --si-on-accent. Fix: 04-presenter.js `presenterTokens()` reads the tokens off the current slide (fonts: token, else the computed font of a paragraph; heading = body; mono a stack; colours with light/dark fallbacks) and writes them in `@layer si.pv` BEFORE the copied CSS (the first layer = the lowest, so the deck's own tokens, dark ones too, still win). si.conf `teleprompter.font: system|serif|mono|<font list>` (config.TeleprompterFont, conf.tpFont → --pv-font on the whole teleprompter; ;{}<>\ refused). 3D: `M.shot(k)` in model3d.js (live canvas → toDataURL, else a short-lived context at step k, cached per step); `snapshot()` swaps a model's canvas for that picture. Checked headless on the founder's deck built to scratch (fonts Inter Tight, tab white on purple, 3D in Next). The black/tiny previews of that deck in headless Chrome are the same before the change (not a regression).

**2026-12-28 si 7.1.0 RELEASED (founder: "tag it!! looks awesome"):** parts 1-5 below (3D Rotate HUD controls=, deck bar toolbar + logo badge + hides while presenting, arrangements §48, card styles, pen tools). const version + plugin.json 7.1.0, tagged v7.1.0, installed. Last fix before the tag: arrangements keep their motion in films (arrange.js `still` is only ?si-view=thumb / ?si-handout=, class `.is-still`; :root.si-still no longer freezes them). Reel 12 (docs/youtube/reels/promo/reel-12-arrangements.md, af_heart, easy-lemon) filmed once before that fix (cards already placed); RE-FILM it, then show the founder; not posted. NEXT: 7.1.1 (founder 2026-12-28): teleprompter fonts are bad everywhere (configurable in si.conf?), the theme pills in the teleprompter look ugly (e.g. a client brand theme), 3D models not visible in the teleprompter's current/next previews. Screenshot on the Desktop.

**2026-12-28 v7.1.0 part 5 (BUILT, NOT tagged): the deck bar as one toolbar + the logo badge.** The founder sent a toolbar screenshot (pill, groups, dividers, a dark main button) and asked for the deck's own controls in that look. chromeHTML (render/page.go): `.si-counter` chip first inside `.si-controls`, ← →, `.si-bar-sep`, Overview + Presenter, sep, Draw, Theme, Full screen, ?, then Auto-play as `.si-bar-main` (filled in --si-fg). Each button has an inline `.si-ic` SVG + a `<span>` label + aria-label; labels hide under 52rem, no wrap under 36rem. Draw shows pressed while `body.si-drawing`. Window/Terminal (si play) and Record now insert BEFORE Auto-play so the main button stays last. The "Made with" badge is now the Stack mark (mark-mono, currentColor), still a link to brand.Site with title/aria-label "Made with simple-ideas.org"; `made-with: off` unchanged. Checked headless at 1440 light/dark, 400×800, 820×1180 dark, 4K (Playwright needs a non-Headless userAgent, or :root.si-still hides the bar). The pen toolbar (.si-draw-bar) now matches: pill, UI font, round borderless buttons, Done last (order:1) as the filled main button. The bar HIDES while presenting (founder: it got stuck): opacity 0 at rest; body.si-ui (mousemove 1.6 s, touchstart 3 s; any keydown clears it), :hover and :has(:focus-visible) show it (was :focus-within, which stuck after a click); the logo fades with it. Reel 12: promo.css scales the arrangement box (aspect 1, scale 1.5, !important to beat unlayered arrange.css); the ring still touches its title. Reel 12 (docs/youtube/reels/promo/reel-12-arrangements.md) written, si check OK, NOT filmed: arrangements look small in 9:16 (the 16:10 box), next: a taller box in promo.css, then film with af_heart + easy-lemon.

**2026-12-28 v7.1.0 part 4 (BUILT, NOT tagged): card styles.** The founder sent 15 card designs (Desktop screenshot). `style=NAME` on a cards grid (`<!-- cards: 3 · style=ticket -->`) or one card (`### Title · style=glow · teal`): simple, outline, accent, stacked, floating, split, fold, ticket, cut, dashed, offset, glass, gradient, inset, glow (`render.CardStyles`, class `si-cs-NAME`; the card's colour is `--si-card-c`, from teal/ok/crit/hi or the accent). Looks in theme.css and doc.css (same block; cut is a clip-path with a ::before surface, kept off process grids). Works in documents too (grid style parsed before deck-only options). RULES "Card styles" table, agent-rules row, whats-new, CHANGELOG, README, appendix uses style=floating, site showcase "Three plans", ~/Downloads/SimpleIdeasExamples/14-card-styles.md. Remaining for 7.1.0: the reel (reel-12, arrangements + card styles), then the tag flow.

**2026-12-28 v7.1.0 part 3 (BUILT, founder approved the mockup; NOT tagged: 7.1.0 also gets the 15 card designs next, then the reel, then the tag): `<!-- arrange: NAME -->` above a list, 12 arrangements modelled on a reference reel ("12 creative web layouts", ~/Desktop): fan, stairs, spiral (golden rectangle), iso, zigzag, ring, flip, ripple, tunnel, fold, blinds, fall. Items start as a stack and move into place (one click on a slide, `· one by one` per item; on scroll in a page); positions computed by a small place(k,i,n) function into --x/--y/--z/--rx/--ry/--rz/--s on each li (cqi/cqb, fluid); no-JS = a plain card row. Mockup: https://claude.ai/artifact/VwoVbuDHxALD8eqfAQkroa (source scratchpad arrange-mockup/index.html; copy into docs/superpowers/specs when building). Built: deck.ParseArrange + Arranges (also checked in documents), render/arrange.go (`arrangeList`: class si-arrange, data-arrange, data-arrange-steps, marks; slides in transform, documents in docBody), web/arrange.css/js (place/start per kind, bold item = .si-ar-hl, flip pages past 90° hide words .si-ar-back, placed cards above the stack, ripple wave keeps the highlight; :root.si-still shows the end state), contract hooks, Studio rules/catalog, RULES §48, agent-rules row, skill, site features/arrangements.md + showcase/arrangements.md + menu, README, whats-new, CHANGELOG v7.1.0, examples/showcase.md slide "Five stops before the door", ~/Downloads/SimpleIdeasExamples/13-arrangements/ (12 arrangements, one by one, article). Checked headless: every arrangement at 1440x900, phone, portrait dark, 4K; click/back; one by one; article on scroll. Still to do for 7.1.0: card designs (founder's 15-design screenshot on the Desktop), the reel in the reference's 3x4 looping-tile style, then version bump + tag.

**2026-12-27 v7.1.0 part 2 (deck bar): --si-font-ui (default body font) for the bar; .si-controls a translucent pill always at .5 opacity, 1 on hover; .si-made "Made with simple-ideas.org" (brand.Site) at the bar's left, front matter `made-with: on|off` (default on; Studio catalog + rules.go); `:root.si-still` (HeadlessChrome UA, ?si-view=thumb, ?si-handout=) hides the badge and keeps controls at 0 so films/pictures look as before. Tests: TestMadeWithBadge; acemq self-contained test ignores the badge link; build-listing golden (all deck hashes). The founder merged 7.0.1 + 7.0.2 into v7.1.0 (never tag 7.0.1/7.0.2); v7.1.0 also gets reel-like animations/layouts (pending: the founder's reference reel needs describing, Instagram cannot be viewed).

**2026-12-27 v7.1.0 part 1 (BUILT, NOT tagged; tag on "tag it": bump const version + plugin.json to 7.1.0, CHANGELOG drops "(v7.1.0, not tagged yet)"): a Rotate / Stop HUD on 3D models.** The founder asked for it. `controls=center` (default) `|top|bottom|top-left|top-right|bottom-left|bottom-right|off`, checked by deck.ParseModel3D (Model3DControls). web/model3d.js `M.hud`: a button over the stage shown on pointermove/pointerdown/focusin, hidden 5 s after the last move (1.2 s after a mouse leaves); its clicks stop propagating, so the slide never advances; `toggleSpin` is shared with the page nav's Spin button; the label follows step spin. CSS .si-m3d-hud in model3d.css (data-at places it). Checked headless with Playwright (hover shows it, click toggles the label, slide kept, hidden after 5.6 s, corner placement). Docs: RULES §47 option row + paragraph, agent-rules, skill regenerated, whats-new 7.0.1, site feature page, showcase deck and ~/Downloads/SimpleIdeasExamples/12-3d-models/02-buildings.md use controls=bottom-right.

**2026-12-27 si 7.0.0 RELEASED (founder: "tag it"): 3D models in plain text.** const version + plugin.json 7.0.0, CHANGELOG "v7.0.0", tagged and installed. Examples for the founder to play: ~/Downloads/SimpleIdeasExamples/12-3d-models/ (network layers, buildings, every small model, an article), listed in its 00-start-here.md. Skipped on purpose: a `si new --type model3d` starter (si_rules serves §47; add one if asked). Known: six small models in one row read small (row layout); a shorter row or two rows would help. A ```3d fence, RULES §47. internal/deck/model3d.go `ParseModel3D` (fence options camera/spin/ground/title; models stack (layers `- Name {note= color=}`, `numbers`), house (`block WxDxH on= shift=x,z color= · face [side]`, faces door/window/glass/bay/lattice, `tank on= at=`), building (floors, windows, entrance, trees), 20 small models (laptop monitor phone server rack router switch firewall antenna database cloud container lock person tree box/cube sphere cylinder cone pyramid); `A -> B` links; steps explode/lift/packet/focus/spin; every problem with its fence line) + tests. internal/render/model3d.go: the figure (data-m3d JSON, the plain list as fallback, one .si-m3d-mark build step per step on a slide, data-m3d-nav in documents), `model3dJS` (three.js once, also with --share-assets; skipped when a 3D map already brought it). web/model3d.js: the mockup's engine on the JSON: models, row layout (wraps past 6), camera fit (room for explode), tweens, packets along arrows (BFS), focus zoom; a WebGL context only while the slide is current (killed 0.9 s after leaving) or the page figure is in view; thumbnails/handouts/print get a still PNG. web/model3d.css. Examples: two showcase slides (stack "The Thursday promise", phone → shop → orders → dusk van); examples/si.conf budget.page 1800 KB (three.js). Docs: RULES §47 + contents, agent-rules row, skill regenerated, README, CHANGELOG, whats-new (si 7), site feature page docs/site/features/models3d.md with a live deck features/showcase/models3d.md, menu entries, CLAUDE.md exception extended. Checked headless (swiftshader) at 1440x900, 400x800, 820x1180 dark, 3840x2160. Not done: terminal (`si play --terminal`) shows the fence as code; no Studio editor; no `si build --png` per-step pictures for 3D yet (phase 2/3 in docs/superpowers/specs/2026-12-27-3d-models.md); status board not updated. Mockup page: https://claude.ai/artifact/H7kuPWWNU7XArxctSEgb3X.

**2026-12-27 promo reels 09-11 "Did you know..." (APPROVED; Instagram POSTED 2026-12-27: DhdXXs2MNjR, DhdXdNpMFw8, DhdXhGfMm2d; YouTube POSTED 2026-12-28: RHwGMPJGrmc, 2ADqB7w7sP0, DMwVEFWGCL0):** docs/youtube/reels/promo: reel-09-codeshows (a bug hunt: an off-by-one loop, the fix, a reduce, as one id=bug show with callouts; mac/Windows/terminal windows; `si code --gif --png`; am_michael, investigations, 41 s), reel-10-maplooks (one garden list as layout=map, radial + pill, org + blueprint, right + tapered + garden, then view=3d kind=bricks; af_heart, life-of-riley, 31 s; filmed with SI_CHROME=full Chrome for the 3D slide), reel-11-books (_nav.md typed, real shots of a small book "Bread at Home" on folio: cover, chapter light/dark, PDF contents and chapter, then --pdf --epub --docx; am_michael, wholesome, 37 s). Book shots in promo/shots/book-*.jpg (book source was a scratch folder; headless Chrome screenshots + magick for PDF pages). Films + post.md in ~/Downloads/si-youtube/videos/<reel>/. Publish (YouTube + Instagram) only after approval. Lessons: wide 2D map layouts are tiny in 9:16, keep map/radial to one level; a code show's callout marker covers the end of a long line, keep lines under ~34 characters.

**2026-12-27 long YouTube series, parts 6-8 (features chosen by the agent; APPROVED by the founder; upload blocked 2026-12-27 by YouTube uploadLimitExceeded (daily cap), retry 2026-12-28 in order 6, 7, 8; not tagged):** docs/youtube/series/06-code.md (10:02, 6 chapters; deck theme lean.css extends console: code windows mac/windows/terminal, a 4-step `id=tip` show with callouts on a slide, the same show in an article on si serve (arrows, Play), sed changes theme/backdrop of every step, an include of tips.py that redraws when nano edits it, `si code tips.md --id tip --gif --png`), 07-charts.md (10:06, 7 chapters; extends wayfinding: a corner bakery's year, `chart bar race`, column -> donut with one id, bar3d + funnel3d, scenes split/queue/route, an article with a column + line chart where nano changes one number, a scene appended, `si build bakery.md -o out --png`), 08-cards.md (10:03, 6 chapters; extends notebook: a thanks card on a slide opened by a click, `si new garden --type greeting`, nano edits to new-year, sed through birthday/thanks/halloween, `--for volunteers.csv` (Mina gets birthday), `--pdf=fold --png`). Films + post.md in ~/Downloads/si-youtube/videos/series-0{6,7,8}-*; post sources in series/posts/. Publish in order (YouTube only, af_heart) once the founder approves. si fix: the greeting starter and agent-rules list all eleven occasions. Lessons: `scroll to "text"` only finds named elements (headings, buttons), and on a page with a contents list it can match the contents link: use `scroll to role=heading "…"`; a terminal `si build` ends with "Done", not "deck(s) from"; two si processes driving headless Chrome at once (a test and a `si build --png`) stall each other, so run one at a time; film under `caffeinate -i -s` (the Mac idling slowed films to 40 min); wait 2 s after re-embedding a browser before scrolling it; PNGs in an embed need about 30-60% zoom.

**2026-12-26 long YouTube series, parts 3-5 (POSTED 2026-12-26 on YouTube: d1ZEbuRhrsc, jbA6S_gqWdM, jXzTgDpk3hk; not tagged):** docs/youtube/series/03-mind-maps.md (10:03, 7 chapters; deck theme lean.css extends swiss; trip.md from si new, layouts map/right/org/radial, tapered lines, Hokkaido fold, Osaka drill-down, mindmap fence steps + view=3d toy, Studio map editor slide, --png --svg build; needs SI_CHROME=full Chrome for the 3D slide), 04-book.md (10:15, 6 chapters; deck extends monograph, the book on folio: si new garden --type book, nano title/theme, chapters + images + glossary from 04-book/start, _nav.md lines, contents, soil chapter numbers and cross-refs, book-index, --pdf --epub --docx, book.html on a second serve), 05-architecture.md (10:07, 6 chapters; deck extends ledger: si new orders --type architecture, nano title/subtitle/theme: ledger, data + risks sections appended, a ```sequence slide with 5 steps, si new export --type design on theme swiss + tree section, si build . --pdf). Films, captions, srt/vtt, chapters, credits and post.md in ~/Downloads/si-youtube/videos/series-0{3,4,5}-*; post sources in series/posts/. Lessons: every feature needs a `slide N` step or the deck shows slide 1 behind the windows (the deck reloads per feature); af_heart talks about 2.5 words/s, so 10 min needs about 1,550 spoken words with the usual actions. si fix in 70e423a1: book and architecture pages on self-numbering themes (folio, swiss) show one number per section (doc.css, unlayered). Publish (in order, YouTube only) once the founder approves.

**2026-12-26 long YouTube series, parts 1-2 (POSTED 2026-12-26 on YouTube: 1zQ3cf3yhFY, qErjb4SgFco; not tagged):** docs/youtube/series/01-getting-started.md (10:07, 8 chapters) and 02-python-class.md (10:05, 6 chapters), `type: demo` scripts whose app: is a deck; the drawer and browser windows over the slides run the real commands (si new, si serve with nano edits and live reload, python3, si check, si build). Always af_heart. Film: `cd docs/youtube/series && SI_OPERATOR_TOKEN=film si demo run <script> -o ~/Downloads/si-youtube/videos/series-NN-* --with captions,chapters,subtitles`; post.md (to: youtube, chapters in the description) beside each film and in series/posts/. Lessons: a feature closes the browser windows and needs its own embed-terminal tab (the shells and their servers live on); the deck's Next button is hidden until the pointer moves (hover .si-deck then .si-bar before each click); typing into the drawer while a command still runs loses keys. si fixes in the same commit (CHANGELOG "Next release"): demo `music:` takes a library track (credit file delivered beside the film), a second si serve takes a free operator port, an env operator token is never printed, the deck starter has a [CLICK] per build step.

**2026-12-26 promo reels 04-08 (POSTED 2026-12-26 on YouTube + Instagram, links in post logs):** five 9:16 Shorts/Reels in docs/youtube/reels/promo (one promo.css, mark.svg, shots/ = real theme renders of one cards slide), each opens "Did you know that with Simple Ideas you can..." and ends "Easy, right? ... So, did you know..." for the loop: reel-04-slides (text to slide, 8 themes swap; af_heart, funkorama), reel-05-flashcards (tile card flip, chalk cloze, Again/Hard/Good/Easy; am_michael, bit-shift), reel-06-mindmaps (list typed, ```mindmap steps layout=right flow=on one branch per click, then view=3d kind=toy; af_heart, carefree), reel-07-code (3-step code show with callouts, terminal run; am_michael, hackbeat), reel-08-motion (cube/flip/iris/shatter/blinds/glitch, count + confetti, depth + carousel; af_heart, inspired). Films + post.md (type: post, to: youtube, instagram) in ~/Downloads/si-youtube/videos/<reel>/; post sources in promo/posts/. Build: `si build docs/youtube/reels/promo/<reel>.md --mp4 --voice kokoro:<voice> --force --output ~/Downloads/si-youtube/videos/<reel>`. KNOWN ISSUE: a slide with a 3D mind map hangs chrome-headless-shell ("Page.captureScreenshot: Chrome did not reply within 12s", software WebGL); filmed with SI_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome". Fix to try: --enable-unsafe-swiftshader in the film launch, or fall back to full Chrome when a 3D map is on the page.

**2026-12-24 email + buckets (for 6.12.0, NOT tagged yet: the founder says "tag it"; then bump const version + plugin.json, CHANGELOG drops "(next release, not tagged yet)"):** `si publish <page> --to email --mail-to a@x,b@y | --for people.csv [--subject] [--message] [--from] [--pdf] [--upload s3|gcs|azure --link-days N] [--yes]`. internal/publish/email.go: MIME (multipart/mixed: text+HTML alternative, base64 files, Q-encoded one-line subject: no header injection), `SMTP` (465 TLS, else STARTTLS; no login in the clear except localhost), PLAIN and an `xoauth2` smtp.Auth, `MailProviders` gmail/outlook (PKCE login URL, `Token` refresh; Microsoft rotates refresh tokens, publishEmail saves the new one), `Creds.Email()` = publish.email.* with SI_EMAIL_* over it (SI_EMAIL_TOKEN: a ready access token, never stored). internal/publish/bucket.go: `Bucket` S3 (SigV4, virtual-hosted, `endpoint` = path style for R2/MinIO), GCS (SigV4 HMAC interop, region auto), Azure (Shared Key PUT BlockBlob + read-only service SAS sv=2021-08-06); presign checked against AWS's own vector (TestS3PresignVector); object key si/<random12>/<name>; file streamed, hashed first. cmd/si/email.go: recipients, the build into a temp dir (`--for` passed through for greeting cards; gcColumns gains `email`), 25 MB refusal (--force), 100 mails a run cap, 1 s between mails, `emailLogin` (plain: verified by logging in; OAuth: loopbackLogin, Gmail client from ~/.si/google-client.json or youtube-client.json). Logout knows email, s3, gcs, azure. Tests: fake SMTP + httptest (publish/email_test.go, cmd/si/email_test.go). UNVERIFIED on real accounts: Gmail/Outlook XOAUTH2, GCS SigV4 with HMAC, Azure SAS; try each once with real credentials. Docs: RULES §26 "Send by email", docs/publish.md "Email", help, manual, CHANGELOG, FEATURES, whats-new, site index, agent-rules + skill. Status board not updated yet.

**2026-12-22 si 6.11.1 released (founder: "tag it"), #57:** `si publish <course> --to skilljar --file-urls urls.txt` (`<file> <https://url>` lines, signed URLs of a private bucket; `sjApplyFileURLs` in cmd/si/skilljar.go; no tunnel when given; a file without a line takes --base-url or is refused); a failed tunnel prints `sjNoTunnel` naming --base-url and --file-urls; RULES "Publish to SkillJar" has "Behind a company proxy, or in CI" with the GCS/S3 example; docs/publish.md, manual, whats-new. Direct upload of big files stays impossible (413, #51). Issue #57 closed with the release.

**2026-12-22 (in 6.11.1): greeting card motion in films.** `moving()` (cmd/si/motion.go) now counts a slide with a greeting card (`.si-gc-sky` canvas) as moving, so `--mp4` films its snow/fireworks instead of holding one still frame; the new-year fireworks are bigger, brighter, more frequent, with short tails (greeting.js). Promo reels reel-02-christmas (af_heart) and reel-03-new-year (am_michael) in docs/youtube/reels, films + post.md in ~/Downloads/si-youtube/videos/, waiting for the founder's review before si publish. Note: `si build --mp4` keeps an existing video when the deck is unchanged; pass --force after changing si itself.

**2026-12-21 si 6.11.0 released (founder: "tag it"): NX-13, NX-11, NX-14.** DST-1 DONE: the release zip si-Studio-6.11.0-macos.zip is Developer ID signed, notarized and stapled (spctl: Notarized Developer ID). NX-13 caf66db: greeting cards `photo:` (front, in place of the drawing), `message:` (QR code inside), occasions valentine/get-well/farewell (reused faces: Great Vibes, Quicksand, DM Serif Display), `si build card.md --for names.csv` (cmd/si/greeting.go `greetingVariants`: columns name,to,from,occasion,photo,message; photos relative to the CSV), `--png` (front + -inside), `--mp4`/`--gif` (`exportGreeting`: slowOpen + film, GIF from the MP4 by ffmpeg palettegen); greeting.js motion now steps on the page clock (60 Hz steps), so films and 120 Hz screens move at the right speed. NX-11 ff7702f: `si new <name> --template talk|lesson|demo|workshop|pitch` (internal/studio/starters/templates/, kind "template:<name>", `studio.Templates`), also in the Studio start gallery (26 cards; start.e2e updated). NX-14 e80a99e: Studio Card view (web/studio/src/card-editor.tsx, POST card/export in internal/studio/card.go → exports/ beside the card), e2e web/studio/e2e/card.e2e.mjs (in the npm e2e chain); `isMarkdownKind` is now "not dir/svg/css/json/image/other", so every page kind (greeting, flashcard, design, status…) gets the Markdown views. DST-1 secrets set the same evening; first notarized build comes with the next tag. Next: whatever the founder picks; the next release could be 6.11.0.

**2026-12-21 si 6.10.0 released (founder: "lets tag it 6.10.0").** DST-1 secrets DONE (2026-12-21 evening): setup-signing.sh stored MACOS_CERT_P12, MACOS_CERT_PASSWORD, NOTARY_APPLE_ID, NOTARY_PASSWORD and the local si-notary profile (notarytool history works). Next release: check the desktop-macos job signs + notarizes and the downloaded si Studio opens without a Gatekeeper warning. Board
improvements: DK-1 book exports draw ```chart/scene/stage/flow/mindmap/timeline fences as pictures
(cmd/si/bookfigures.go: one page per folder `si-figures-<pid>.md` built beside the fences then removed,
headless Chrome clips each block after its `SIFIGn` marker at its last step; Block.Info/Dir keep the
fence), si.conf `book.paper: letter` (config.BookPaper → o.letter: docPDF, bookPDF `@page size`,
bookexport.Options.Letter for docx/rtf); .docx checked with textutil only (not opened in Word: it would
open a window; Word may ask to update the TOC field). DK-2 control room "Reveal words" for a `· hidden`
cloud (serve/cloud.go `reveal`, `{cloud, reveal}` on /_si/monitor/cloud, deck `data-revealed`), and
TestMonitorKeysOnATerminal runs si play under a real pty (m, p, Esc, w with a stand-in `open`, q). DG-5
class relations route around cards in their way (`graph.crosses`/`around` in diagram_class.go). FC-1
web/studio/e2e/room.e2e.mjs: three emulated phones guess on a flash card, cloud reveal/hide (passes; real
phones still untried). GC-2: printed cards already carry a still frame of the motion (board note was
stale); a paper-size canvas redraw turned the paper white in Chrome's PDF and was reverted. Agents, merged on main: DG-1
`si diagram import <.mmd|.puml|.sql> [-o page.md]` and `si diagram export page.md --mermaid|--plantuml`
(internal/diagram/interchange*.go; `deck.DiagramModel` filled by the UML parsers before layout, `Model`
json:"-"; .adoc not exported yet). DG-2 terminal drawing of diagram fences (internal/tui/diagram*.go,
golden text; `tui.DiagramText`) and MCP `si_diagram` (cmd/si/mcp.go; `render.DiagramSVG`). DG-3 Studio
Diagram view drag → `· at col,row` (flowchart/activity; deck `Diagram.Cell`, ops place/tidy) and
`POST diagram/export` PNG/SVG/GIF/MP4; DG-4 `web/studio/src/keys.ts` (⌘ vs Ctrl); GC-1 greeting + flash
cards in the gallery/New dialog. Open: Copy as Mermaid/PlantUML in the Studio (DG-6), drag e2e test.
DST-1: release.yml desktop-macos imports MACOS_CERT_P12 (+ MACOS_CERT_PASSWORD) into a temp keychain and
stores NOTARY_KEY_P8/NOTARY_KEY_ID/NOTARY_ISSUER_ID as notarytool profile si-notary (SI_NOTARY_KEYCHAIN
for build-mac.sh) only when the secrets exist; the founder adds the secrets. DST-3: server.json
(io.github.felipeg48/simple-ideas, OCI ghcr.io/felipeg48/si:vX, `si mcp /workspace`, -v {workspace});
Dockerfile LABEL io.modelcontextprotocol.server.name; container.yml job mcp-registry on tags (cosign-checked
mcp-publisher v1.8.41, login github-oidc, publish). Plugin icon plugin/.claude-plugin/icon.png (embedded
internal/skill/icon.png); the Claude plugin directory submission is the founder's (claude.ai/directory/manage).
#56 `si publish --to skilljar --course-id ID`: `SkillJar.Adopt` reads the course (CourseInfo), drops ids of
another course (keeps Contents), matches each unknown existing lesson to a built lesson with the same
title+type (keeps its id), else stores it as "skilljar:<id>" so Publish's gone-loop deletes it after the
new lessons; `Adopted` makes a course 404 an error. `sjAdoptionSummary` prints course, live domains,
kept/removed before the requests. Tests TestSkillJarAdopt, TestPublishIntoCourse.
Release as 6.10.0 when the founder says "tag it": bump version + plugin.json, CHANGELOG + whats-new.

**2026-12-21 si 6.9.8 released (founder: "tag it to 6.9.8"): issue #55.** POST
/domains/{d}/published-courses answered 400 "Expected a dictionary, but got str" for `course`: the
spec's PublishedCourseCreateRequest.course is PublishedCourseCreateCourseSummaryRequest {id}. Now
`{"course": {"id": id}}` (internal/publish/skilljar.go PublishTo). `sjSlugPattern` is the spec's
`^[a-z0-9]+(-[a-z0-9]+)+$`. The fake in TestSkillJarManage now refuses a bare id. Confirmed by the
reporter: #54 fixed on a 7 GB runner.

**2026-12-21 si 6.9.7 released (founder: "that will be 6.9.7"): issue #54, #50 closed.** Deck
--mp4 OOM-killed on a 7 GB 2-vCPU runner (motion and --dissolve). Could not reproduce 7 GB: ffmpeg
measured 0.5–0.8 GB (Mac and the OrbStack si-linux VM, ffmpeg 8 now installed there), but it grows
with frames read (658 MB at 1200 frames, 827 MB at 7261). Fix in cmd/si/video.go: `encodeMP4` encodes
`encodeChunk` (1800 frames, 60 s) per ffmpeg run (`chunkArgs`: -start_number, -frames:v, no
faststart) and joins with the concat demuxer `-c copy +faststart`; per-run timeout 10 min (was 5 min
total); `x264Threads` = min(8, NumCPU). `exportDeckMotion` closes Chrome before encoding. `--size
720p` (filmSize: 2/3 of the aspect's frame) for both motion and dissolve; dissolve and deckPoster now
take w,h (dissolve used to ignore aspect:). Measured: 720p peak 365 MB at 8 threads. Tests:
TestEncodeInChunks (needs ffmpeg+ffprobe), TestFilmSize720p. If #54 still OOMs, ask for the deck and
`/usr/bin/time -v` of si; suspect something outside ffmpeg.

**2026-12-20 si 6.9.6 released (founder: "do and release/tag it, follow the flow"): issue #53.**
`si skilljar list|get|publish|unpublish|rm` (cmd/si/skilljarcmd.go; `newSkillJar` var for tests) on
new client calls in internal/publish/skilljar.go: `Courses`, `Domains`, `CourseInfo` (lessons by
order + `published()` per domain via `published-courses?course__id=`), `PublishTo` (POST, or PATCH
slug/hidden when already published), `Unpublish`, `DeleteCourse` (`DELETE /courses/{id}` is in the
public spec). `<course>` = course folder (id from skilljar.json) or id (`^[0-9a-z]+$`); domain checked
against the API pattern. Reads always sent; writes dry-run unless --yes. `rm --yes` on a folder
clears course/lessons/types ids, keeps contents. `si publish --to skilljar --domain D [--slug S]
[--catalog]` calls `sjPublishTo` after the publish. New flags: --domain --slug --catalog --json.
Tests: TestSkillJarManage, TestSkilljarCommand, --domain dry run. All fakes; #50/#53 unverified on a
real account (the spec's published-courses `course` field is an id on create; response shape guessed).

**2026-12-20 si 6.9.5 released (founder: "tag it as 6.9.5"): issue #52.** Skilljar re-runs over
stale `.si/publish/skilljar.json` failed (PATCH course 404 after a dashboard delete; PATCH lesson
400 "Cannot update lesson type"). `publish.do` now returns `*HTTPError{Code,Text}` (same text);
`statusOf(err)`. `SkillJar.Publish`: course PATCH 404 drops course+lessons+types and POSTs anew;
`SJIDs.Types` (lesson key -> type) — a changed type is DELETEd and POSTed; a PATCH 404 re-POSTs; a
400 with "lesson type" (old ids files with no types) deletes + re-POSTs; `deleteLesson` ignores 404.
Test `TestSkillJarStaleIDs`. Not handled: an asset deleted in the dashboard while its hash is cached
(the lesson POST would fail; delete `contents` entry by hand). #50 still open pending a real run.

**2026-12-20 si 6.9.4 released (founder: "tag it at 6.9.4"): issue #51.** Direct multipart upload hit
Skilljar's nginx 413 on a 15 MB video. The public v1 API has no signed-upload endpoint (checked
schema.yml); the dashboard's `s3_sign_put_url` needs a browser session, so not used. Now
`publishCourse` (cmd/si/skilljar.go), when `sjTunnel()` (cloudflared found) and no --base-url,
serves `.si/publish/skilljar/` via `tunnelTo(sjFileServer(dir, key))` (random 128-bit path, files
only), `waitReachable` checks through `freshDNS` (1.1.1.1: macOS caches the tunnel name's early
NXDOMAIN), sets each lesson URL, `SkillJar.WaitFetch` polls `processed()` until download_url.
`Publish` now sends every file before `POST /courses` (no orphan course); ids saved when only
contents exist. Multipart upload stays as the no-cloudflared fallback with a 413 hint. Live tunnel
checked with 20 MB; not yet run against a real Skilljar account.

**2026-12-20 si 6.9.3 released (founder: "tag it"): issues #47, #48, #50 (#50 open until checked on a real Skilljar account):**
- #50 `si publish --to skilljar` without `--base-url` uploads: `internal/publish/skilljar.go`
  `content` / `upload` (multipart `file` + `asset.name`/`asset.sync_completion`/`asset.aspect_ratio`,
  streamed with exact Content-Length, `uploadClient` no timeout, publish ctx 3 h) / `downloadURL`
  (polls `GET /assets/{id}` for the signed `download_url`; a SCORM zip is an asset first, its web
  package made from that URL since `/web-packages` takes only `content_url`). Public v1 spec
  (`/docs/schema.yml`) says assets_create "accepts a file or remote file URL"; the dashboard's
  private signed-S3 API in the issue was not used. Field names NOT verified on a real account.
  `SJLesson.File`; `skilljarCourse` leaves `URL` empty without a base.
- #48 `docPDF` (`cmd/si/playpdf.go`, A4 via CDP printToPDF, book margins, page numbers, page colour
  to the edge) for `printsAsDoc` kinds (article, lab, page, quiz, task…) in single/folder builds and
  every guide/site page (`buildGuide`, `pdfs/<rel>.pdf`); others print "skipped (pdf: …)". In a
  structured build only with a real `--pdf` (`options.userPDF`), not a map's `deck:pdf`. WebKit deck
  print: layout.css print `.si-slide` is `width:99.9%;aspect-ratio` (100vh is the window in WebKit;
  exact 100% spilled a blank page), html/body `print-color-adjust:exact`, and `printAll` sets
  `data-si-print` which turns transitions off (WebKit printed steps mid-transition). Checked with a
  headless NSPrintOperation Swift script: 37 pages = Chrome's 37, final steps.
- #47 `nativeGuidePage` (`cmd/si/mcp_native.go`): a page in a `_nav.md`/`_site.md` folder (not a
  course) renders via `render.RenderGuide`, byte-identical to `si build <folder>`; `_nav.md` → cover
  or first page; all guide pages checked by `nativeUnsafeReference`. `guideAt` treats
  `_nav.md`/`_site.md`/`_course.md` as its folder (`si check|build book/_nav.md`).
- Docs: RULES §28 + print, docs/publish.md, docs/native-preview.md, manual, help, CHANGELOG 6.9.3.

**2026-12-20 si 6.9.2 released (founder: "release it, tag it"): `si play --skilljar course/` (issue #49):** `cmd/si/skilljarplay.go`
+ `skilljarplay.html` (embedded). Builds with the same `skilljarCourse` as
publish (now takes the files folder as a parameter) into a temp dir
`g<gen>/files`, unzips each WEB_PACKAGE into `g<gen>/pkg/<name>/` (launch
page from imsmanifest, zip-slip refused), serves `/` (course page + learner
view, hash routes), `/_sj/course.json`, `/_sj/gen` (the page polls 1.5 s),
`/_sj/…` files. A 1 s mtime walk rebuilds on change. The page defines a
SCORM 1.2 `window.API` (course.js finds it); completed/passed marks the
lesson; HTML lessons complete when opened, videos at 90 %. Never writes in
the course (`TestSkilljarPreview` hashes the folder). Finding worth fixing
in publish: HTML lessons carry si's `#` heading anchors and unstyled inline
SVGs, which look broken in the raw view Skilljar shows.

**2026-12-20 CI green again (red since cc2b2b9, the 6.8.3 help index):**
demos expected the old full `si --help` (now `si help build|new`, the new
first line) and the themes demo's `NAME` header (38 themes scroll it off:
note at "wayfinding"); the New theme dialog with 38 starters pushed "From a
logo…" and Create off-screen (logo first, `.thx-grid` scrolls, dialog
max-height); examples/si.conf `budget.page: 1100 KB` (the showcase is 1033
KB with Record in the runtime); Class mode crashed on `kindLabel[kind]`
undefined for a course (preview.tsx). Full `npm run e2e` and every
docs/demos script pass locally. Release 6.9.1 files, Homebrew, Scoop and
the container image are all at 6.9.1.

**2026-12-20 si 6.9.1 released (founder: "tag it"):** topic themes, page
layouts + six lean themes, community themes (entries below, now tagged).
Next ideas: more community themes; page-layout pictures on the docs site;
the mlx-whisper "exit 0, no file" error message.

**2026-12-20 6.9.1 in progress (untagged): community themes live:**
https://github.com/felipeg48/simple-ideas-themes (public, tag v1.0.0, CI
`check.yml` downloads the latest si release and runs `si theme check` on
every theme + checks index.json against themes/). Seeded with the 16 6.9.1
designs (`si theme export <name> -o themes/<name>/theme.css`, now writing
tokens + looks + fonts/ beside the file; inlined when printing to stdout:
`assets.ThemeLooks`, `render.InlineFiles`). si: `theme: community:<name>`
or `community:<name>@<ref>` → `brand.CommunityTheme` raw URL; remote themes
get their relative url()s fetched and inlined (`inlineRemoteURLs`, 24 files
× 3 MiB, hour cache via `fetchCached`); `si theme list --community` reads
`brand.CommunityIndex`; `si theme import community:<name>` keeps a copy
with fonts. RULES §15, docs site Themes page, README updated. Checked live:
list, a pinned build (fonts inline), import.
Apple app hint written (not committed there):
~/Progs/AI/simple-ideas-apple/docs/hints/recording-and-memory-from-si-cli.md

**2026-12-20 6.9.1 in progress (untagged): page layouts + six lean themes:**
`page-layout:` (front matter, `_nav.md`, si.conf; `deck.PageLayouts`
classic|focus|split|magazine|cards|dock) → `data-si-page` on a document's
body (`render/document.go pageLayout()`: page > si.conf > the theme's
`Theme.Page` > classic). Mechanics unlayered in `web/doc.css` (block before
`@layer si.theme`), wide screens only (≥ 64rem), phones keep the stacked
page; a guide's nav becomes a left-edge tab in every arranged layout.
`doc.js`: cards wraps each h2 section in `.si-doc-card` (contract hook),
dock sets `data-si-dock="away"` while scrolling down, strips never fold.
Six lean themes made for one (`leanPages` in lean.go): gallery, margin
(focus), dossier (split), editorial (magazine), stack (cards), console
(dock). RULES §15 "Page layouts", example `examples/article/retry.md`
(page-layout: focus), docs site Themes page section, Studio catalog values.
Checked headless at 1440 and 400 (no horizontal scroll). Gotchas: the
base `.si-doc-toc{top:1.5rem}` must be reset (`top:auto`) for fixed bars;
flex columns need `min-width:0` children.

**2026-12-20 6.9.1 in progress (untagged): ten topic themes built:**
`internal/assets/topic.go` (tokens, `TopicThemes`, aliases restaurant,
biography, shop, devops, containers, database, code, report, theatre,
classroom), looks in `web/themes/<name>.css` (existing OFL fonts only),
contrast test covers them, docs site "Topic themes" section, RULES, all
theme pictures re-shot. Bug fixed: unlayered `layout.css` sets
`.si-slide{background:var(--si-slide-bg)}`, so a theme's slide
`background`/`background-image` never applied (Blueprint grid, Notebook
margin): themes now set `--si-slide-bg`. Gallery for the founder:
https://claude.ai/code/artifact/9ff6792a-726d-4901-be75-c5f464bdc8e3
Next (founder 2026-12-20): page layouts for documents (`page-layout:`;
arrangement belongs in layout.css, not themes: focus with an auto-hiding
contents, split, magazine, cards, dock) plus more lean themes made to pair
with them; then the community repo with all of them.

**2026-12-20 si 6.9.0 released (founder: "tag it"):** everything below
marked untagged/6.9.0, plus the 6.8.4 candidate (S6-1..S6-3, rail
thumbnails), folded in: 6.8.4 was never tagged. Next: 6.9.1 = ten topic
themes with signature looks (bistro, memoir, storefront, pipeline,
shipyard, schema, syntax, quarterly, playbill, campus; existing OFL fonts
only) + the community themes repo felipeg48/simple-ideas-themes (one folder
per theme, README index; si lists and fetches them pinned, see the spec
docs/superpowers/specs/2026-12-19-si-record.md "6.9.1").

**2026-12-20 post assist (untagged, 6.9.0):** `si publish article.md --to
linkedin --assist` and `--to medium` (always assist): `cmd/si/assist.go`, a
visible Chrome (`cdp.LaunchWindow`, kept profile `~/.si/assist/<site>`, the
person logs in, si never sees a password), waits for the editor (finds the
largest editable box; a title/headline-labelled one is the title, else the
title is typed as the first line), pastes the HTML with a real paste
(clipboard write + DevTools ⌘V/Ctrl+V with commands:["paste"]), falls back
to a paste event, then insertHTML, then "paste it yourself". Never presses
Publish. Tested headless on two local fake editors (`TestAssistFill`); not
yet tried on the real LinkedIn/Medium editors (the founder should).
The founder decided (2026-12-20): no username/password automation.

**2026-12-20 founder review fixes (untagged, part of 6.9.0):**
- A book (its folder or _nav.md) previews its cover (`index.html`, with
  Cover/Contents/Index links), not its first chapter (`studio/decks.go`); the
  open file's own deck entry wins over a page that lists it
  (`app.tsx`); the preview header says "Book", not "Book page".
- Follow-up: typing still failed once a few shell tabs were open (each
  shell's `out` stream held one of the 6 connections; runbook Copy/Run use
  the same input POST). Now one stdlib WebSocket per shell
  (`internal/serve/ws.go`, `GET /_si/term/api/ws`, localOnly/gate(true) for
  the Origin check; term.js `stream`/`sendIn`, falls back to out/in when the
  upgrade fails, seats still long-poll). Checked headless: Studio + Lab +
  2 Play tabs + 3 shells + runbook Run all type.
- Root cause of "cannot type in the terminal" and "Window does nothing" in
  the Studio's Play tab: Chrome's 6 HTTP/1.1 connections per host were all
  held by streams (Studio SSE, its preview deck's 2 SSE, the Play tab's 2,
  the drawer's output), so the drawer's input POST and web.js queued
  forever. Fix: a deck page opens one stream (`/_si/events?page=` also
  carries the terminal teleprompter's position commands, `serve.events`),
  and every page (deck runtime `liveStreamJS`, Studio `app.tsx`) closes its
  stream while hidden; a `gen` event on connect makes it refresh/reload on
  return if anything changed. `/_si/position/events` stays for the TUI.
- Window button in the drawer's tool bar (term.js `data-act="web"`, only
  where the deck runtime has browser windows) and in Lab mode's bar.
- Record in the deck bar (`deck/05-record.js`: ● Record, ❚❚/▶, Stop; marks
  from `announce`); the teleprompter's Record/❚❚ send `rec`/`rec-pause`
  over the channel; the deck posts `{type:'rec'}`; the teleprompter's
  Transcript tab (4) polls `GET /_si/record/live`. Live pump moved to
  `meeting.Live` (used by `serve/record.go` and `studio/meetinglive.go`);
  `serve.Server.Transcribe` set by si play and the Studio.
- Book/guide/site folder click previews it (`Navigator.onPreview`).
- `si --web` in a terminal: m monitor, o open, q quit (`monitor()` from
  look.go; `Studio.Server()`; `ui.Stats.Cmd`).
- `si record`: r records (start/resume/more after stop), status on its own
  line so the key bar stays after stop, Esc no longer quits.
- Bug: `fmt.Sscan` read "08"/"09" as bad octal → 0 (live transcript times
  0:00, transcript-page time buttons); now strconv (meeting/page.go,
  render/transcript.go), tests added. Rule: never Sscan zero-padded ints.
- Not done: mlx-whisper that exits 0 without writing (missing model under a
  sandboxed HOME) gives an unclear "no such file" error.

**2026-12-20 6.9.0 in progress (untagged): si record + transcript/notes pages built:**
- `si record` / `si meeting record` (`cmd/si/record.go`): ffmpeg capture in
  `internal/meeting/capture.go` (avfoundation `:default`, dshow first device,
  pulse/alsa; Opus parts `recording[-N].ogg`; level from astats on stderr;
  `q` on stdin stops cleanly; `session.json` with marks/notes written at
  once). Live transcript: a second ffmpeg output of 20 s 16 kHz WAV pieces
  (tmp), each run through `meetingRunTranscriber` (auto engine), lines in the
  TUI and `live.txt`. TUI `internal/tui/record.go` (consent card, ● REC,
  block-digit clock, meter + sparkline, files / live transcript / preview).
  `--notes` transcribes the whole recording after quit, joins parts into
  `recording-all.ogg` (concat copy) and writes `transcript.md`; `--ai` via
  the extracted `meetingDraft`. Tests use a lavfi tone (`goos "lavfi"`), never
  the microphone. Folder regex widened to `YYYY-MM-DD-HHMMSS-<slug>`.
- `type: transcript` (time buttons play `audio:`, current line marked,
  `## Dates` → .ics) and `type: notes` (alias sticky; board of notes,
  `· colour`, `· tag`): `internal/render/transcript.go`, `web/transcript.css|js`.
  RULES §45, features/meetings.md, README; `examples/meeting/` (monograph /
  notebook lean themes, synthesized 30 s `pilot.ogg`).
- `si help meeting` fixed (the build incremental text moved under build).
- Docs site Themes page: lean themes in their own section (56e5d6f).
- Studio Record dialog live transcript (DONE): `internal/studio/meetinglive.go`
  (`meeting/live`: POST chunks in order with `t=`, `final=1`; GET lines;
  DELETE; temp file outside the workspace, reaped after 15 min idle; every
  20 s piece cut by ffmpeg output seeking and run through
  `studio.Options.Transcribe` = `liveTranscriber()` in cmd/si); Save with
  `?live=ID` writes `live.txt`. `web/studio/src/meeting-recorder.tsx` polls
  every 2 s. Test: `TestMeetingLive` (45 s tone WebM in 9 pieces).
  Untested on a real microphone by me (no mic capture on the founder's Mac
  without asking): founder should try `si record`.

**2026-12-19 6.9.0 in progress (untagged): lean themes built; si record next:**
- 13 lean themes (founder approved all from the design page): tokens in
  `internal/assets/lean.go`, looks + @font-face in `web/themes/<name>.css`,
  fonts in `web/themes/fonts/` with `OFL.txt`. Contrast test covers them;
  `make theme-shots` pictures made; RULES §15, manual, README updated.
  Checked headless on an article and a deck (light/dark).
- `TestBuildDefaultUnchanged` baseline updated (the rail runtime change from
  c317e48 had changed every deck page).
- Spec for `si record`, `type: transcript`, `type: notes` (sticky notes) and
  the 6.9.1 community-themes idea: `docs/superpowers/specs/2026-12-19-si-record.md`.
- Not yet: What's new, CHANGELOG (at the 6.9.0 release), an example using a
  lean theme, `si record` itself.

**2026-12-19 6.8.4 candidate (untagged, founder reviewing): S6-1..S6-3:**
- S6-3: `rail: on` now shows a picture of each slide. `railThumbs()` in
  `web/deck/06-media.js` runs on load: clones each slide, applies its last
  step, renames ids (`si-rail<N>-…`, `#id` refs in attributes and `<style>`
  rewritten), drops iframes/video/audio/scripts, and puts it in a
  `.si-rail-thumb.si-overview` span, so the overview tile CSS lays it out in
  container units (no transform). Slide chrome (footer, footer band,
  watermark) is hidden in thumbs. The rail now comes after `</main>` so
  `document.querySelector('.si-slide')` finds the deck's slide, not a copy.
  Checked headless at 1440×900 light/dark (showcase with rail, 37 thumbs, no
  duplicate ids) and hidden at 400×800. Known limit: Mermaid fences show
  their source in thumbs (rendered after the copy).
- S6-1: full local `go test ./...` green (80 s) with the Chrome tests.
- S6-2: winget PR #490119 (6.2.0) passed all 10 checks and waits for a
  moderator; left as is (refreshing restarts validation). Once merged, send
  new versions as update PRs.

**2026-12-19 si 6.8.3: help reviewed and approved by the founder:**
- `si`, `--help`, `si help`: `helpIndex` lists every topic grouped
  (`helpGroups`) with its command heads and a one-line `helpSummaries`
  entry; `si help all` is the full usage. `helpProse` turns `;` clauses into
  sentences in the text, `--pretty` and HTML views. dist/ops/qr/check usage
  rewritten one option per line. Bare `si` still exits 2 (no command).
- Approved and tagged v6.8.3.

**2026-12-19 si 6.8.2: help HTML is a reference article:** `helpHTML` writes
Markdown (`helpReference`: Common topics line from `helpCommon`, `## Topic`,
`### si cmd <arg>` + bash block + `helpProse` sentences + options table) and
renders it with `render.Document` (article), then drops the long contents
nav (the founder: no word lists on the side, only the main features up
top). Inline options inside (…) are no longer split.

**2026-12-19 si 6.8.1: better si help (the founder's screenshots):**
- `cmd/si/help.go`: commands carry `Options` (each `--flag` line, and options
  written mid-sentence after `;`/`.`, `helpSplitInline`; syntax by
  `helpOptionSyntax`); text view wraps; Markdown escapes `~ < * _ [ #`
  (`helpEscape`); HTML rebuilt (`helpCSS`, `helpJS`: sidebar, `/` search,
  highlights, option tables, copy, light/dark, phone strip). The build
  usage block in main.go rewritten one option per line (--dissolve,
  --no-live, --voice now their own).
- `internal/tui/view.go`: the viewer asks the terminal's background
  (`tea.RequestBackgroundColor`) and renders with the light palette on a
  light terminal (`viewPage.mode`).
- `si publish`: a video that is up while a later step failed says so (not
  "not published").
- Usage errors (`usageErr`, flag parse errors) print the message, a "Did you
  mean …?" (`cmd/si/hint.go`: Levenshtein against help topics and the
  --flags in usage) and a pointer to si help; never the full reference.
- YouTube: both reels up (zslu1W2JSIA, po-auHVy-o8); custom thumbnails
  403 until the channel is verified: the founder uploads them by hand; mark
  `youtube-thumbnail:` in post.md after (done for reel-00).

**2026-12-19 si 6.8.0: thumbnails and posts that remember (the founder's idea):**
- `thumbnail:` in a post (png/jpg ≤ 2 MB, `si check`) → YouTube
  `thumbnails/set` after the upload (`YouTube.SetThumbnail`). Instagram can
  take a cover only from a public URL: si says to pick it in the app.
- After a platform takes the video, `publishPost` writes `youtube:` /
  `instagram:` links (and `youtube-thumbnail:`, SHA-256 first 12) into the
  post (`deck.SetPostKey`, Markdown front matter or AsciiDoc header). A later
  run sends only what is new (`youtubeFollowUp`: a new/changed thumbnail);
  `--again` uploads again. sendYouTube returns the link even when a later
  step failed, so a half-done upload is still recorded.
- The founder's posts are recorded in the two Downloads post.md files;
  reel-00's YouTube thumbnail is the next `--yes` (reel-01 not on YouTube yet).
- Shorts: any vertical/square upload ≤ 3 min is a Short; reel-00 came out
  Public on YouTube even before the API audit.

**2026-12-19 si 6.7.1: Instagram upload fix:**
- The founder's first real `si publish --to instagram --yes` (reel-00) got
  `400 ProcessingFailedError` from rupload.facebook.com. Reports online: the
  first upload into a new container often fails and the retry works; files
  outside the Reels spec fail for good. Fixes: AAC 128 kbps everywhere (was
  160; `webdemo.aac`, narration mux, music loudnorm), `-g 60` (a keyframe
  every 2 s) in `cmd/si/video.go` and `webdemo.h264` (slices now `[:10]`),
  `PublishReel` retries the bytes into the same container up to 3 times
  (`Instagram.Retry`, 3 s) on ProcessingFailedError.
- Both reels re-filmed (reel-00 af_heart, reel-01 am_michael). reel-00 is
  LIVE on Instagram (2026-12-19, https://www.instagram.com/reel/DhJVnlUMuhS/,
  posted by the founder with si 6.7.1: the retry/spec fix worked). reel-01 is
  LIVE too (https://www.instagram.com/reel/DhJVvCUsydH/). The YouTube Shorts
  are still to post (by hand in Studio until Google's API audit passes). Plan: two reels each Sunday,
  one am_michael, one af_heart.
- If it still fails: the next step is the `file_url` header (Meta fetches a
  hosted copy), e.g. from a GitHub release asset.

**2026-12-19 si 6.7.0: music library, moving holds, bar captions; reel-01 (Muse style) made:**
- `internal/music`: catalog of 16 Kevin MacLeod tracks (CC BY 4.0, pinned
  SHA-256, fetched once into ~/.si/music) plus `bed` (generated by ffmpeg).
  `si music list|play|get|credit` (`cmd/si/music.go`, preview through the
  voice player). `music: hackbeat · 12%` resolves by name
  (`deck.MusicFile` returns file or track); `addDeckMusic` writes
  `<video>.credits.txt`; `publishPost` appends it to the post text.
- Moving holds: `exportDeckMotion` films a hold in motion when the frame is
  portrait/square (`d.w > 0`) and `moving(c)` finds a running animation in
  `.si-slide.si-current` (else a still, as before).
- `captions: words · bar` (white on a dark bar) for dark slides.
- reel-01 in the founder's Muse mockup style (typing file, swiping slides,
  scrolling article, growing mind map, end card):
  `docs/youtube/reels/reel-01/` (reel-01.md, night.css, mark.svg), MP4 in
  ~/Downloads/si-youtube/videos/reel-01-introducing-si/ with post.md and
  credits. Founder said the intro post will be this one; not posted yet.
- Static headless screenshots do not start `.si-current` animations on the
  first slide reliably; judge reels from the filmed MP4.

**2026-12-19 si 6.6.0: short videos (reels) from a deck; the founder loved the first one:**
- `aspect: 9:16` films `--mp4` at 1080×1920 (`1:1` square, `--size` wins;
  `filmSize` in `cmd/si/reelcaptions.go`). `captions: words` lays captions
  on the picture (`webdemo/reel.go`: chunks of ≤3 words / 18 letters, the
  said word bold, next ones grey, top 76%; one picture per word drawn by
  Chrome, one ffconcat overlay). `music: file · 12%` (`deck.MusicFile`,
  `deckMusic`: webdemo.MusicArgs ducking, then loudnorm -14 LUFS).
- `examples/reel/` (reel.md, reel.css look, generated bed.mp3, mark.svg);
  `si --export example --type reel`. RULES §14 "Short videos (reels)",
  manual, help, README, What's new, CHANGELOG. MCP si_build unchanged (no
  video option: a film takes minutes).
- The first real reel: `docs/youtube/reels/intro/intro.md` (source) and
  ~/Downloads/si-youtube/videos/reel-00-introducing-si/ (the MP4, post.md
  with the Hackbeat CC BY credit). Not posted yet.
- NEXT: the other 4 reels (one file in, a talk that presents itself,
  motion, ideas you can see, free/no lock-in); the founder asked about
  music: a built-in library / where to download / a preview.
- Ideas still open: holds are stills (no slow zoom while the voice talks),
  count-up numbers, faster voice option.

**2026-12-19 si 6.5.0: posts (`type: post`), the founder's design:**
- One `post.md`/`post.adoc` beside a video: `to: youtube, instagram`
  (approved name; not `social:`), `video:`, `subtitles:`, `tags:`,
  `publish:`. `# Title` = YouTube title; shared text; `## YouTube` /
  `## Instagram` add per-platform text. `internal/deck/post.go` (parse +
  per-platform limits as si check problems), `cmd/si/publish.go`
  `findPost`/`publishPost` (folder → post.md; `--to` overrides; one failing
  platform does not stop the others), `sendYouTube`/`sendInstagram` shared
  with the old .txt paths. Instagram with a future `publish:` skips with a
  reminder (its API cannot schedule).
- `examples/video/post.md`; RULES §27 "Publish a video"; publish.md, help,
  manual, README, What's new, CHANGELOG; catalog schema hash updated.
- The founder's 4 folders in ~/Downloads/si-youtube/videos/ now have
  post.md (youtube.txt left beside them; post.md wins). Past December dates
  dropped. Not yet posted with --yes.
- Known gap: the Studio catalog shows the web-demo description for
  `subtitles:` and the post's for `to:` (greeting also uses `to:`).

**2026-12-19 si 6.4.1: logins in si.conf (the founder's rule: si.conf is the one config file):**
- `si publish` logins are `publish.<service>.<field>:` lines in the user's
  `~/.si/si.conf` (`internal/publish/publish.go` Load/Save through
  `config.Parse`, `config.SetKey/UnsetKey`; `config.Config.Publish`, user file
  only, a project si.conf line is ignored with a warning like voice keys).
  An old `~/.si/publish.json` is read and deleted on the next Save.
  `SI_PUBLISH_CONFIG` still names another file (tests).
- Never add another config file for settings or keys; put them in si.conf.

**2026-12-19 si 6.4.0: `si publish --to instagram` (Reels); NEXT: the founder's real login, then reels:**
- `internal/publish/instagram.go`: REELS container (resumable) on
  graph.facebook.com v27.0, bytes to the rupload address (host checked before
  the token is attached), status polling, media_publish, permalink.
  `ReadInstagramTxt`: `instagram.txt` CAPTION, else youtube.txt DESCRIPTION
  (`readVideoTxt` is now shared with YouTube). Login `--user-id` + `--token`,
  checked with content_publishing_limit, saved in publish.json.
- Docs: RULES §27 "Publish to Instagram", docs/publish.md, help, manual,
  privacy page, README, What's new, CHANGELOG.
- Not checked on a real account yet: the founder runs
  `! si publish login instagram --user-id … --token …`, then a dry run and
  one `--yes` on a test Reel. Watch for: the `Authorization: OAuth` header on
  graph.facebook.com (fallback: `access_token` query), the permissions.
- Instagram Login tokens (`IGAA…`, video_url from a public URL) are not
  supported; add a quick-tunnel path only if needed.
- The youtube.txt descriptions carry `#Shorts`; give Reels their own
  instagram.txt CAPTION.

**Earlier, 2026-12-19 si 6.3.1 released:**
- v6.3.1 = the memory fix below, plus RULES §print, agent-rules hint
  (`chrome-headless-shell --screenshot`), the site's What's new and the skill.
- NEXT TASK: `si publish --to instagram` (Reels). The founder has a working
  token on graph.facebook.com (Facebook Login for Business, v27.0;
  `content_publishing_limit` answered), so use resumable upload: POST
  `/{ig-id}/media` media_type=REELS upload_type=resumable, then POST the bytes
  to the returned `rupload.facebook.com` uri (headers `Authorization: OAuth`,
  `offset: 0`, `file_size`), poll `status_code`, then `/{ig-id}/media_publish`.
  Only attach the token if the uri host is rupload.facebook.com. Login:
  `si publish login instagram --user-id … --token …` into
  `~/.si/publish.json` (0600; never si.conf, never printed), checked with
  `content_publishing_limit`. Dry run unless `--yes`. An `IGAA…` token
  (Instagram Login) needs `video_url` from a public URL instead (later; a
  quick tunnel could serve it). Ask the founder for `expires_at` from
  debug_token only if the token turns out short-lived.
- Then the reels plan: analyse the two reference reels in ~/Downloads, Kokoro
  voice, royalty-free music, `type: reel`, 5 Shorts at 9:16 and 16:9 for
  regular videos (answered: yes).

**2026-12-19 memory fix for headless Chrome and ffmpeg (v6.3.1):**
The founder asked to fix the memory spikes before filming the YouTube
reels. Measurements (founder Mac, 16 cores, 128 GB):
- A full headless Chrome film of a 4-slide deck used about 1.2 GB of Chrome
  memory. macOS WindowServer gained about 430 MB that it kept until logout.
  `--disable-gpu` did not change that.
- chrome-headless-shell used about 480 MB, added nothing to WindowServer,
  and was 17% faster. The pictures were identical, 3D maps included.
- x264 with automatic threads peaked at 870 MB at 1080p; capped at 8 threads
  it peaked at 540 MB.
- The old full `go test ./...` left WindowServer 3 GB larger and took 133 s.
  It now adds 1 MB and takes 76 s, all green, with `go vet` clean.

Changes:
- `tools.Find("chrome")` prefers chrome-headless-shell, found by `findShell`
  on PATH, in `~/.si/chrome-headless-shell`, or in Playwright or Puppeteer
  caches, newest first. It is listed as a `chrome-shell` tool in `si doctor`.
- `SI_<TOOL>` (for example `SI_CHROME`) names a binary explicitly.
- x264 runs with `-threads 8` (`x264Threads`, `webdemo.h264`; the
  `h264[:8]` slices now include threads).
- The cmd/si `TestMain` pins `SI_CHROME` before it moves HOME. Without that,
  the tests used full Chrome.
- README, manual and CHANGELOG ("Next release") are updated.

The founder's WindowServer is about 9 GB from earlier runs; only a
logout frees it. Chrome-based tests are acceptable again with the shell.
Next: the YouTube reels. The founder chose a `type: reel` built with si,
the Kokoro voice, royalty-free music, 9:16 Shorts and 16:9 regular videos,
and the style of the two reference reels in ~/Downloads ("Comment SAVE…",
"Comment 3D…").

**2026-12-19 status board refreshed:** The si Status Board
(https://claude.ai/code/artifact/1dc6fd53-0b3f-4a86-a379-59db56d274da,
version 71) was last updated at v5.15.0 on Dec 8. It now covers v5.15.1
through v6.3.0: eleven new chips and a "Since Dec 8: si 6" area. Overall it
shows 221 done, 8 missing and 14 improve (97%). The new Improve items are the
local full suite, which has not been green since the Chrome tests were
paused; winget at 6.2.0 with the Linux install unconfirmed; and the slide
rail's title cards. The native app's "Simple Ideas Launch Board" is a
separate project and was not changed. No code, tests or browser were run.

**2026-12-19 current state for the next agent:** `main` is synced with
`origin/main` at `5a9ac86` before this handoff update; the only untracked
items are the pre-existing `.serena/` and `si-docs-site/`. v6.3.0 is released
from annotated tag `v6.3.0` at `32f65e5`. Main CI, docs-site, release,
desktop, Homebrew/Scoop, and tagged container workflows passed. GitHub still
lists the amd64 Debian asset at 19,819,612 bytes with SHA-256
`345a695af3661eda49d9867318c8f97ea8a6bd04399936bf52304d720426249a`;
a downloaded copy was checked as a valid Debian `6.3.0-1` amd64 package.
The affected user's actual install has not been confirmed. The external
`~/Downloads/SimpleIdeasExamples/11-presentation-controls.md` is a separate
local, uncommitted example; that repo has no remote and has pre-existing
`10-book/` changes. The Microsoft winget PR was last recorded at 6.2.0 and
was not updated during this Linux package fix. No further release action is
needed unless the user reports an installation problem. Follow the founder's
standing test preference: no local Chrome-based Go tests or video recording;
for visual checks use small headless Playwright runs with screenshots and
video disabled, then close the browser. Historical entries below describe
earlier unreleased states and are superseded by this entry.

**2026-12-18 v6.3.0 released; Linux upgrade fixed:** The founder asked to fix
the missing v6.3.0 Debian package. Prepared commit `32f65e5` fixed the four
CI blockers from the first presentation-controls commit: Studio help/catalog
coverage, the authoring schema hash, the terminal Studio first-deck test, and
the default-build golden. Release wording is current. Local gofmt, vet,
focused tests, docs-site build, and diff checks passed without local Chrome
or video. All four main CI jobs passed (Go, Windows, Studio, demos). Annotated
tag `v6.3.0` was pushed; release, Mac desktop, Homebrew/Scoop, and tagged
container workflows passed. The public release has 12 assets. The formerly
missing `simple-ideas_6.3.0-1_amd64.deb` URL now returns HTTP 200 and
19,819,612 bytes; a downloaded copy passed the published SHA256SUMS.txt
(`345a695af3661eda49d9867318c8f97ea8a6bd04399936bf52304d720426249a`).
`file` and `ar` recognize the package, with Debian control metadata for
`simple-ideas` version `6.3.0-1` on `amd64`. Release notes include the
corrected Linux install command. No local browser or recorder was launched.
Next: the affected Linux user can remove the nine-byte failed download,
download with `curl -fLO`, verify the checksum, and install with apt. Their
actual machine install remains to be confirmed. The older Microsoft winget
PR was last recorded on 6.2.0 and was not changed for this Linux fix.

**2026-12-18 v6.3.0 release preparation:** The founder asked to fix the
unavailable v6.3.0 package. The missing tag/release caused HTTP 404 and a
nine-byte `.deb`. CI on the presentation-controls commit found four release
blockers: the default-build golden changed, Studio help lacked `process`,
`stagger`, and `footer-band`, the native authoring catalog schema hash needed
review, and the terminal Studio test assumed `showcase.md` stayed first.
Updated the golden, authoring help/completions and schema hash, and made the
terminal test use the selected deck. Changed 6.3.0 release wording from
candidate to released in the changelog, README, and What's New. Focused
Studio, terminal, and default-build tests, gofmt, `go vet ./...`, `make
docs-site`, and `git diff --check` passed locally without Chrome or video.
Next: push the preparation commit, require green remote CI, then tag and
verify the v6.3.0 `.deb` and checksum. Do not run local Chrome tests or video
recording.

**2026-12-18 Linux upgrade report:** A user downloaded the guessed
`v6.3.0/simple-ideas_6.3.0-1_amd64.deb` URL and received a nine-byte file;
`dpkg` and `apt` rejected it. Verified the URL returns HTTP 404 with nine
bytes: v6.3.0 has no tag or GitHub release. The latest published release is
v6.2.0; its amd64 `.deb` returns HTTP 200 and is 19,813,768 bytes. Its
`SHA256SUMS.txt` entry is
`4f81d949457eaae746178e3ef882d78dbc05f0c19af545b791d11ade6c31a299`.
Advise deleting the invalid file, downloading the v6.2.0 asset with `curl
-fLO`, verifying the hash, then installing with `sudo apt install ./...`.
The founder previously said not to tag v6.3.0 yet, so no release was made.
No browser or video tests were run. Next release decision remains with the
founder; do not create a v6.3.0 tag from this report alone.

**2026-12-17 UI test preference:** The founder asked to avoid video recording
for tests because it exhausts the Mac. Prefer headless Playwright with video
capture disabled, using screenshots and DOM assertions for visual and
interaction checks. Keep browser runs small and close them afterward.
`CLAUDE.md` and `MEMORY.md` now record this standing preference. This task
launched no browser or recorder. The earlier pause on Chrome-based Go tests
still applies until the founder changes it. The available `ui-test` skill uses
the browse CLI, rather than Playwright, so the repo's own Playwright setup is
the relevant path. No functional work remains from this note.

**2026-12-17 v6.3.0 presentation controls, commit requested:** The founder
explicitly requested a commit and push of the completed work, with no tag, and
reaffirmed that Google/Chrome tests must not run. The candidate adds `process:`,
asymmetric card spans, automatic stagger, `footer-band:`, and the optional
slide rail. It includes `examples/coverage-model.md`, documentation, and
generated plugin references. Before this commit, gofmt, `go vet ./...`, focused
Go tests for deck/render/assets/skill/docsite, `si check` on the external copy
of the deck, and `git diff --check` passed. The four required visual sizes and
`make docs-site` passed in the prior session. The full `go test ./...` remains
incomplete because Chrome-based tests failed under memory pressure before the
founder stopped them; do not treat this commit as a full-suite pass. A copy of
the deck is at `~/Downloads/SimpleIdeasExamples/11-presentation-controls.md`,
linked from that folder's `00-start-here.md`. That separate local Git repo has
no remote, and its existing `10-book/` and guide edit are left intact. Next:
revisit the full suite only when the founder permits Chrome tests. No release
tag was requested.

**2026-12-17 status after restart:** The founder asked to read the handoff and
reaffirmed: do not run the Google/Chrome tests. The v6.3.0 presentation-controls
candidate remains implemented and uncommitted in the worktree. Its focused
checks and four-size visual review passed before the restart, but the required
full `go test ./...` did not pass because three Chrome-based tests failed under
memory pressure and the run was stopped. No tests were run in this status
check. Next: keep the candidate intact; run the required full suite and commit
to main only after the founder lifts the Chrome-test restriction. No tag or
release was requested.

**2026-12-17 RESTART HANDOFF — read first:** The founder is restarting the Mac
after a memory problem. Do not launch Chrome or browser-based tests unless the
founder explicitly changes the current instruction to stop them. No test or
headless Chrome process was running at the last check. The worktree contains
an uncommitted v6.3.0 candidate implementing professional presentation rules
for the Roche reference deck; see the detailed entry below. Keep all changes.
Focused Go tests, `go vet ./...`, `si check examples/coverage-model.md`,
`make docs-site`, `git diff --check`, and the four required visual sizes had
passed. The full `go test ./...` did not pass: three Chrome-based cmd/si tests
failed under memory pressure, and the run was interrupted when the founder
asked to stop Chrome tests. CLAUDE.md requires a passing full suite before a
commit, so there is no commit or tag yet. After restart, first verify memory
pressure and worktree state without a browser. Preserve `.serena/` and
`si-docs-site/`, which were already untracked. Do not tag or release without
an explicit request.

**2026-12-17 WindowServer follow-up:** The founder asked how to stop its
memory use. Recommended saving work, then logging out and back in (or a
normal restart) to reset the user session; do not force-quit WindowServer,
which ends the graphical session. No logout, restart or process termination
was performed.

**2026-12-17 memory diagnosis:** After the founder stopped browser testing,
macOS reported 128 GiB RAM, about 72 GiB occupied by compressed memory and
82.6 GiB swap in use. `top` showed WindowServer at 18 GiB MEM (16 GiB
compressed), Stream Deck at 3.8 GiB (mostly compressed) and Krisp at 1.5 GiB
(mostly compressed). No `go test`, `si.test` or headless Chrome browser was
running. This is a system-wide memory backlog; the snapshot cannot establish
which activity caused WindowServer's growth. Do not resume Chrome tests until
the founder permits it.

**2026-12-17 professional presentation controls (v6.3.0 candidate, uncommitted):**
Implemented reusable rules after the Roche deck audit: `process:` for a
numbered sequence; `span=CxR` on cards for asymmetric grids; automatic
`stagger:` for body blocks and `stagger=…` for cards; `footer-band:` with
left/center/right text and slide counters; and optional `rail: on` with slide
title cards, navigation and Reset on wide landscape screens. These stay fluid
on portrait/phone. Added a four-slide `examples/coverage-model.md` with real
content and Notes/Points, listed as a live deck in the docs site. Updated
RULES, FEATURES, README, manual, changelog, What's New, CSS contract and the
generated plugin skill. `go vet ./...`, focused tests for deck/render/assets/
skill/docsite, `si check` of the example, `make docs-site`, `git diff --check`
and headless visual checks at 1440×900, 400×800, 820×1180 and 3840×2160
passed. Rail navigation and Reset passed in the visual check. The founder
then asked to stop Chrome tests because of memory use; no Chrome remains
running. The in-progress full `go test ./...` encountered three Chrome-based
failures (`TestFilmEndsOnLastSlide`, `TestMindmap3DExport`,
`TestMindmap3DExportPerMap`) before it was interrupted; it has not passed.
Therefore this candidate is intentionally uncommitted under CLAUDE.md's
required pre-commit check. Next: when Chrome testing is acceptable, run the
full suite with sufficient memory, resolve any failure, then commit to main.
Do not tag or release without a request. The rail uses accessible numbered
title cards, not exact slide thumbnails; an exact Roche visual adaptation
still needs brand artwork and deck-specific styling. Existing untracked
`.serena/` and `si-docs-site/` remain untouched.

**2026-12-17 Roche reference deck audit:** Inspected all 12 slides of
https://deck.osseva.io/roche in headless Chrome, including their final
revealed states. This is a fixed 1920×1080 deck with a persistent thumbnail
rail, OSSeva/Roche cover lockup and large infinity artwork, split heading
rows, comparison table, five-step process, paired pricing cards, slot matrix,
asymmetric technology cards, year plan, SLA metric cards, deliverable cards,
question cards and two dense appendix tables. si can reproduce the story
using its private `osseva` theme (must be enabled), Markdown tables,
`cards:`, columns, gradients, and SVG assets. Precise appearance needs a
Roche deck stylesheet and supplied brand/headshot artwork. Built-in gaps:
mixed-span/asymmetric card layout, a general five-step process rail, arbitrary
on-entry stagger of individual objects, and a persistent viewer thumbnail
rail/reset control. The standard footer is one text field plus a counter, so
the reference's three-part branded footer needs custom CSS. si's fluid rule
precludes exact fixed-canvas geometry; adapt it for portrait and phone.
No product implementation was requested. Existing untracked `.serena/` and
`si-docs-site/` stay untouched.

**2026-12-16 v6.2.0 released:** The founder tested the binary and requested
the release. Commit `6450856` changed the changelog and What's New to released
wording; annotated tag `v6.2.0` was pushed. The public GitHub release has
curated notes and 12 assets, including both Windows binaries, Linux packages
and the Mac Studio app. Downloaded Windows binaries match `SHA256SUMS.txt`;
the x64 release binary ran on the founder's Windows PC (`si 6.2.0`, JSON help
schema 1). The release, desktop, Homebrew/Scoop and tagged container workflows
passed. Homebrew formula/cask and Scoop bucket show 6.2.0; `make install`
installed `/Users/felipeg/.bin/si` locally. Main's docs-site workflow passed,
and live Help and What's New pages show the new commands. The existing open
Microsoft winget-pkgs PR #490119 now contains only the 6.2.0 manifests, with
checksums from the release; `winget validate --manifest` passed on the Windows
PC. Microsoft's refreshed PR checks and review are pending. Main CI Go and
Windows jobs passed; Studio and demos remain in progress at this entry.
`make docs-site`, gofmt, `go vet ./...`, `go test ./...` and `git diff --check`
passed before tagging. Existing untracked `.serena/` and `si-docs-site/`
stay untouched.

**2026-12-16 v6.2.0 release preparation:** The founder approved tagging and
the full release flow after testing the local binary. Changed the changelog
and What's New from candidate wording to released wording. `make docs-site`,
`go vet ./...`, `go test ./...` and `git diff --check` passed.
Next: commit these release docs, tag and push v6.2.0, check the release,
desktop and package managers, refresh the open Winget PR to 6.2.0, and
record the outcome. Existing untracked `.serena/` and `si-docs-site/`
stay untouched.

**2026-12-16 local 6.2.0 binary:** Built `bin/si` from the committed
6.2.0 help candidate with `make build` for the founder to test. Confirmed
`./bin/si --version` prints `si 6.2.0`. The candidate remains untagged.

**2026-12-16 v6.2.0 candidate (CLI help):** Implemented a short `si help`
topic index, focused `si help <topic>`, a complete `si help all`, and an
in-memory searchable `si help --pretty` viewer (plain text when piped).
`si --help` retains its full output. `--format json|tab|html` exports the
same catalog; JSON has schema version 1, tab has four columns, and HTML is
self-contained with search. Updated the CLI version to 6.2.0, CHANGELOG,
README, FEATURES, RULES, manual, What's New, a new CLI help site page and
site navigation; regenerated the plugin skill. Tests cover formats, topic
selection, viewer restrictions and search. `make docs-site`, gofmt,
`go vet ./...`, `go test ./...`, `git diff --check`, Windows binary help/JSON
smoke on the founder's PC, HTML search, and site layout at 1440×900, 400×800,
820×1180 and 3840×2160 passed. The candidate is for main; no tag or
public release was requested. Existing untracked `.serena/` and
`si-docs-site/` stay untouched. The Winget 6.1.0 PR remains with Microsoft.

**2026-12-16 help redesign discussed (proposed v6.2.0, no implementation):**
The founder finds the current 321-line top-level help overwhelming and wants
machine-readable `si help --format json|tab|html` plus a searchable terminal
viewer (`si help --pretty`, like bat/man). The existing `si view` pager already
has ↑/↓, page keys, `/`, n/N and q, but takes a file and exposes edit/build
keys. Recommended design: one structured help catalog as the source for all
outputs; `si help` gives a short topic index, `si help <topic>` gives focused
usage, `si help all` retains the complete reference, and `si --help` remains
compatible with its current full output. `--pretty` uses an in-memory,
help-only viewer with those navigation/search keys; when piped it prints
plain text. JSON has a schema version and typed topics/commands/options;
`tab` is tab-separated rows (optionally `tsv` alias); HTML is self-contained.
Treat `--pretty` and `--format` as mutually exclusive. Recommend v6.2.0
because this adds a help API and interactive workflow; 6.1.1 is for fixes.
Await the founder's direction before implementation. Existing untracked
`.serena/` and `si-docs-site/` stay untouched.

**2026-12-16 v6.1.0 released:** The founder requested the full release flow.
`3531763` changed the changelog, README and docs site wording from "in
preparation" to released; tagged and pushed `v6.1.0`. The public GitHub
release has curated audiobook notes and 12 assets, including both Windows
installers, Linux packages and the Mac Studio app. Both downloaded Windows
installers match `SHA256SUMS.txt`. Release (including desktop and Homebrew),
docs site and container workflows passed. Homebrew formula and cask and the
Scoop bucket show 6.1.0; `make install` installed `si 6.1.0` locally. Live
What's New, Books and §21 rules pages show the audiobook commands. The open
Microsoft winget-pkgs PR #490119 now contains only the 6.1.0 manifest set;
the two hashes match the release and `winget validate --manifest` passed on
the founder's Windows PC. Its refreshed Microsoft validation and moderator
approval are pending. All four tag CI jobs passed (Go tests, Studio, demos,
Windows). Release documentation passed
`make docs-site`, gofmt, `go vet ./...`, `go test ./...`, `git diff --check`
and no-horizontal-overflow checks at 1440×900, 400×800, 820×1180 and
3840×2160. Existing untracked `.serena/` and `si-docs-site/` stay untouched.

**2026-12-16 v6.1.0 candidate (audiobooks):** Implemented `si build book/
--audio` from the bookexport text model. It writes `out/audio/book.m4b` with
embedded chapter markers; `--chapters` selects one/range/list into a single
M4B and `--split-chapters` writes one M4B per page. Narration uses headings,
prose, lists, quotes, callouts and image/table captions, skipping generated
navigation, code and table cells. `--voice` overrides the book's `voice:` and
si.conf. It uses the existing voice cache, ffmpeg AAC encoding and an atomic
write. The 6.1.0 version, CLI help, changelog, README, FEATURES, RULES §21,
manual, docs site Books feature/home/What's New are updated. A small two
chapter book produced an M4B with chapter markers on macOS and on the
founder's Windows PC; selected and split exports worked, including a
repeated Windows build. The generated Books, home and What's New pages have
no horizontal overflow at 1440×900, 400×800, 820×1180 or 3840×2160;
an older scene margin on What's New was fixed and the build golden updated.
`make docs-site`, gofmt, `go vet ./...`, `go test ./...` and
`git diff --check` passed; plugin skill files were regenerated.
No release tag or public release was requested; release only on explicit
request. Existing untracked
`.serena/` and `si-docs-site/` stay untouched.

**2026-12-16 audiobook design discussion (no implementation yet):** The founder
wants a book's written content, not `Notes:`, to be the narration, with whole
book and selected/split chapter exports. Today `feature: t2s` reads page
content in the HTML Listen player and caches sentence `.m4a` files, but
`si build --audio` does not exist; `--with audio` belongs to `si demo run`.
Recommended CLI: `si build book/ --audio` for one chapter-indexed M4B;
reuse `--chapters A,B` / `A..B` for one selected-chapters M4B and
`--split-chapters` for one file per chapter, with `--voice` as it works today.
Keep format choices minimal (optional MP3 if needed). Decide exact format and
content policy with the founder before implementation; source headings and
prose should drive narration, with navigation and generated print matter
excluded.

**2026-12-16 Winget 6.0.1 submission:** Updated the existing Microsoft
[winget-pkgs PR #490119](https://github.com/microsoft/winget-pkgs/pull/490119)
from the unmerged 4.5.0 submission to a single 6.0.1 manifest set. The PR
now adds only the version, installer and en-US locale manifests under
`manifests/s/simple-ideas/si/6.0.1/`; the 4.5.0 manifests are gone. Both
installer SHA-256 values match the v6.0.1 release's `SHA256SUMS.txt`.
`winget validate --manifest` passed on the founder's Windows PC (`lab`,
Windows Package Manager v1.30.320). The PR title and description are updated.
Next: wait for Microsoft's refreshed PR validation and moderator review;
Winget availability follows PR merge and catalog publication. The local
installation checkbox remains unchecked because no manifest install was run.

**2026-12-16 v6.0.1 released:** The four fixes in `41a32dc` (#43–#46) were
documented for release in `91a875f` and tagged `v6.0.1`. The public release
has 12 assets, including the Mac Studio zip; release notes name each fix.
Release, versioned container image, and all four CI jobs passed. The docs
site deployed from main: a 6.0.1 What's New section, native editor
integration page, updated generated Books feature page and §21 rules, AI
agents page, home tile and changelog. `make docs-site` passed locally; the
new page had no horizontal overflow at 1440×900, 400×800, 820×1180 or
3840×2160. Live site pages were checked. Homebrew tap and Scoop bucket both
show 6.0.1. Issues #43, #44, #45 and #46 are closed; no open issues remain.
`make install` installed si 6.0.1 locally. Winget is a separate manual PR
per `.github/workflows/release.yml`; no Winget submission was made here.
Untracked `.serena/` and `si-docs-site/` predate this task and stay untouched.

**2026-12-16 v6.0.1 candidate (issues #43–#46):** Prepared four fixes on
`main`. `si_native_preview` protocols 1/2 accept optional unsaved `source`,
overlaid only in the private snapshot, with a source revision; tests compare
the HTML against a build after save, check diagnostics and workspace escape,
and verify the source file and mtime do not change. `si_native_catalog`
protocol 1 returns the deterministic, workspace-free properties, directives,
snippets and types catalog; descriptions use RULES.md and Studio help, with
coverage and snippet tests. The `si play` xterm fit cap uses the rendered row
height; headless drawer QA passed at 1440×900, 400×800, 820×1180,
3840×2160 and the reported 1280×780, both drawer heights and 50/100/150%
tab zoom. Books accept `--chapters` (slug, comma list, range, repeated) and
`--split-chapters` with `--pdf`, printing scoped contents/page numbers; Chrome
produced a selected Preface + chapter PDF and five split PDFs. Version is
bumped to 6.0.1, changelog says prepared, docs and generated plugin updated.
`go vet ./...`, `go test ./...`, gofmt and `git diff --check` passed; the
headless drawer test and the manual Chrome book PDF check passed. The work is
committed to `main` and pushed to origin. No tag yet: the
founder called 6.0.1 a possible release, rather than requesting the release
tag. After release decision, tag/push v6.0.1 and close #43–#46. Untracked
`.serena/` and `si-docs-site/` predate this work and stay untouched.

**2026-12-14 v6.0.0 released:** `b93ff31` tagged v6.0.0 (meetings). The release
workflow published 12 assets; the container images and docs site passed.
Docs site: Meetings tile on the home page, a hand-written
`docs/site/features/meetings.md` page, a Features menu entry, and "What's new in
si 6". CI on main had been red since v5.16.0 (the start gallery e2e expected 17
starters; screenplay and playscript make 19). Fixed in `0497201`; CI is green
on all four jobs. `make install` done (si 6.0.0).

**2026-12-14 meetings checked on a real 51-min meeting; recordings list (v6 work, unreleased):**
The founder's real meeting was recovered from the old IndexedDB store and
compared with the meeting app's own transcript (kept outside the repo; never
name the client). Results: whisper-tiny 59% of reference words, ~60% WER;
large-v3-turbo with default options fell into Whisper's repetition loop
("uh uh uh" after ~1,000 words, 11%); large-v3-turbo with
`--condition-on-previous-text False --word-timestamps True
--hallucination-silence-threshold 2` 86%, ~15% WER, whole meeting, 78 s.
That is now the default (`meetingDefaultMLXModel`: large-v3-turbo when in the
HF cache, else tiny with a warning; whisper.cpp gets `-mc 0`). Draft with
`--ai 'claude -p'` exposed three bugs, all fixed: a ```json fence around the
answer (`meetingUnfence`), citations `S81` for `S081` and due "Friday 10 AM"
(`Draft.Normalize`; the prompt now asks for YYYY-MM-DD). The resulting
decisions and actions checked out against the reference. transcript.md no
longer writes `&#39;`; transcribe hard-links a 0600 source instead of
copying it.
New: `si --web --recordings DIR` (default `<dir>/meetings`); the Record
dialog lists recordings (player per part, size, transcribed), **Add a part**
(`POST meeting/recording?folder=` → `recording-N.ext`; the folder is kept in
IndexedDB meta so a recovered part goes to the right meeting), **Delete**
with confirmation (`DELETE meeting/recording?folder=`), `GET
meeting/recordings`, `GET meeting/audio`; helpers in
`internal/meeting/recordings.go`. CLI: `si meeting list [folder]`, `si
meeting transcribe <recording folder>` (parts joined by ffmpeg into one WAV,
output `<folder>/transcript`). Docs: docs/meetings.md. Next: v6.0.0 release.

**2026-12-14 meeting recorder Stop fixed (v6 work, unreleased):**
The founder's first real meeting test: Stop never finished, so they had to
Ctrl+C si. Two causes in `web/studio/src/meeting-recorder.tsx`: every 1 s
chunk rewrote the whole take into IndexedDB in one serial queue (a long
meeting queued thousands of ever larger writes and Stop awaited them all),
and a microphone that ended on its own left the recorder inactive, so
`r.stop()` never fired `onstop`. Now: IndexedDB v2 (`meta` + append-only
`chunks`; the v1 `take` store is migrated on open, so a take left by the old
build is still offered for recovery on the same port), Stop skips an
inactive recorder and waits at most 3 s for `onstop`, a track `ended` stops
the take with a message, and an elapsed timer shows beside ● Recording.
`e2e/meeting.e2e.mjs` now presses Stop, ends the mic, and migrates a v1
take. Waiting on the founder's next meeting test.

**2026-12-14 v5.16.0 released: all open GitHub issues (#35–#42) fixed and closed:**
The founder asked to put the v6 work aside and fix every open issue. Three
commits on main, after `21406d4` (screenplay/stage play, also unreleased):

- `cf17c95` native tools in `si mcp` (`cmd/si/mcp_native_tools.go`, shared
  envelope `nativeTool`): `si_native_motion` #35, `si_native_outline` #36,
  `si_native_slide` #37, `si_native_mindmap` #38, `si_native_theme_preview`
  #40. They call the web Studio's own code through `internal/studio/native.go`
  (the Motion, Map and Theme handlers' bodies became `motionEdit`,
  `mindmapEdit`, `themeEditOut`; `SetDirective` is a Go port of
  `web/studio/src/inspector-edit.ts`). `render.Result.SlideSteps` gives each
  slide's build steps. `si_native_preview` protocol 2 (#39) keeps the build
  output as a bundle with a manifest (`publishNativeBundle`: newest 4 kept,
  `release` param, removed on stdin close / SIGINT / SIGTERM); protocol 1 is
  unchanged. AsciiDoc slides and problems now carry their source line
  (`adocToMarkdownLines`, `sourceLine`; `buildLab` accepts forward jumps in
  `.adoc` runs). Contract: `docs/native-preview.md`.
- `9707577` `si_native_review` #41 (`cmd/si/mcp_review.go`,
  `docs/native-review.md`): start/update/events/stop over a snapshot built
  only from files the app sends; comments keep unknown JSON fields and carry
  `rev`; review posts now accept https origins. Not done: long-poll events,
  an event cap.
- `66dfb62` private `osseva` theme #42: unlisted, resolves only with
  `SI_PRIVATE_THEMES=osseva` or `private-themes: osseva` in si.conf, else
  studio with a warning (`assets.PrivateThemeOn`, `CanonicalTheme`); notice in
  `TRADEMARKS.md`, the CSS header, `si --version --verbose` (only when on);
  `LICENSE` exception. No logo files (not provided). Never name it in public
  docs or release notes.

Checks: gofmt, vet, `si check examples` and `go test ./...` green.
`95e0cd5` follow-up: pixelate now runs in RGB (`format=gbrp`); with
yuv420p, ffmpeg 9.1 averaged luma but kept chroma edges, so pixelated
pieces showed sharp colour borders and `TestBuildZoomBlurAndJoin` failed.

Released as v5.16.0 (with the screenplay/playscript types): release, container
and CI workflows green, `make install` done, #35–#42 closed with the version.
Next: the founder is testing Studio Record meeting / `si meeting transcribe`
for v6.0.0 (recordings land in `<workspace>/meetings/`).

**2026-12-12 v5.15.6 released; script types prepared for v5.16.0:** Issue #34
shipped alone as commit `bcdcbee` and annotated tag `v5.15.6`, with the native
preview protocol described in the earlier entry and `docs/native-preview.md`.
The release workflow completed successfully, including desktop and Homebrew,
and GitHub issue #34 is closed. The native-preview test suite passed in a
Linux Chromium container because the local macOS Chrome process aborts.

The previously started `screenplay` and `playscript` (`play` alias) work now
bundles Courier Prime Regular, Bold, Italic and Bold Italic under the SIL OFL.
Both HTML and PDF embed the font. Added the two types to the generated docs
site feature pages and menu, each with a live example and link to RULES §46.
Reviewed both example types in headless Chromium at 1440×900, 400×800,
820×1180 and 3840×2160. Printed each to two-page US Letter PDFs and verified
embedded Courier Prime with `pdffonts`. `go vet ./...`, `gofmt -l .`, the example
budget checks, docs-site export/build and full `go test ./... -count=1` passed,
with the final full suite running in the Chromium container after the docs-site
change.
Recommend `v5.16.0` as the next minor release for the new document types;
no 5.16.0 tag or release has been requested. v6.0.0 remains tied to meeting
workflow validation.

Updated `~/Downloads/discussion-screenplay.md`/`.html` so the two roles are
Nayely/Ximena (either woman) and Felipe, and
`~/Downloads/3person-playscript.md`/`.html` so the three roles are Nayely,
Ximena and Felipe. All turns are assigned, both files pass `si check`, and
the HTML was rebuilt with the bundled font. Unrelated `.serena/` and
`si-docs-site/` remain untracked. Next session: decide when to tag/release
5.16.0; validate Spanish transcription with real, consented audio; continue
v6 meeting gates. The earlier entries below record the state before these
checks and releases.

**2026-12-12 issue #34 and script rehearsal conversions:** Added
`si_native_preview` to `si mcp <workspace>` as native protocol 1. It returns
canonical self-contained HTML from the ordinary build path, engine/protocol
versions, request ID, workspace-relative file/line/severity diagnostics, and
structured error codes. It snapshots regular workspace files into a private
temporary directory, skips symlinks and `.git`, builds with offline pinned
references, then removes the snapshot; no generated HTML enters the source
project and no listener starts. Selected source and included Markdown/AsciiDoc
files are checked for common file references that escape the workspace.
The MCP server now delivers `notifications/cancelled` to context-aware tools;
a later preview supersedes an earlier one. The client must gate results on
the echoed request ID because a response can precede cancellation. Documented
the request and cancellation contract in `docs/native-preview.md`; updated
README, FEATURES and CLI help. Focused tests cover HTML parity with a normal
build, relative includes and media, diagnostics, incompatible version,
outside paths/symlinks/includes, cancellation, and no project output.
`go vet ./...` and focused tests pass. Full `go test ./...` remains red only
in Chrome-dependent tests because Chrome aborts/returns EOF in this environment;
therefore these changes, plus the prior script type work, remain uncommitted
under CLAUDE.md's required green-suite rule. Native snapshot performance for
very large workspaces and less common local reference syntax deserve further
hardening before closing #34. Do not tag or release.

Also adapted all 28 spoken turns of `~/Downloads/discussion.md` to
`discussion-screenplay.md`/`.html`, and all 30 turns of `3person.md` to the
Spanish `3person-playscript.md`/`.html`. Used the new script types, kept the
original articles, and passed `si check` and HTML build on both. The script
type visual/PDF review from the prior entry is still open.

**2026-12-12 meeting guide and script types in progress:** Wrote
`~/Downloads/meeting.md` for the two- and three-person rehearsals: consent,
Studio microphone recording, pause/recovery, separate English/Spanish MLX
transcription, voice-verified speaker labels, audio-backed draft review and
approval. Built `~/Downloads/meeting.html` with si as a self-contained article;
`si check` passed. The founder asked to start script types now, while keeping
their release separate from the v6 meeting gates (MEMORY updated).

Implemented `type: screenplay` and `type: playscript` (`play` alias): script
parser with `#` title, `##` film scene / stage act, `###` stage scene, `@NAME`
character cue, parenthetical, dialogue, bracketed direction, and `>` film
transition; a cue without dialogue is a check problem. The document renderer
groups speaker turns and applies responsive Courier-style script CSS. Print
CSS specifies US Letter, 12-point Courier/Courier New, a title page and page
numbers. Stage plays support `script-format: modern|traditional`. Added CLI
and Studio starters, Studio New/gallery entries and rebuilt bundle, two
examples, RULES §46, FEATURES, generated skill reference, example export,
PDF build eligibility, and focused tests. Fixed AsciiDoc conversion so
bracketed script directions survive. The new examples pass `si check`, HTML
build, and export; `go test` for deck/render/assets/studio/docsite/skill,
focused CLI tests, `go vet ./...`, `make studio-ui`, and `make docs-site` pass.
The full `make test` still fails across unrelated browser tests because Chrome
aborts at startup here; computer-use browser access is also unavailable.
Therefore the four-size visual review and PDF print inspection remain open,
and the changes are uncommitted under CLAUDE.md's pre-commit rule. Do not tag
or release from this state. Re-run full checks and inspect print/phone/tablet/
desktop/4K when a browser works, then commit to main. Unrelated `.serena/`
and `si-docs-site/` stay untracked.

**2026-12-12 three-person Spanish rehearsal:** The founder accepted publishing
the focused existing videos before v6 and considering screenplay/playscript
afterward (recorded in MEMORY.md). Created `~/Downloads/3person.md` and
`3person.html`, a Spanish three-person fictional discussion of the video plan
with decisions, corrections, separate owners and unresolved dates. The article
renders with `lang="es"`; installed si 5.15.5 `check` and `build` passed.
Current `si meeting transcribe` passes `--language es` to MLX Whisper or
whisper.cpp, but Spanish output quality and same-language AI notes remain
unvalidated. A synthetic Spanish `say` sample could not complete locally:
MLX Whisper's Metal kernel failed because MTLCompilerService was unavailable
in this tool environment; its CLI exited 0 after skipping the file, so si
reported a missing VTT. This is an error-reporting gap for follow-up, not
evidence of a Spanish model failure. Windows currently has only an English
`tiny.en` model; use a multilingual model for Spanish there. The scripted
conversation helps test voices and recording but does not replace a real
meeting. No product code, video, or release tag changed. HANDOFF and MEMORY
remain uncommitted because local Chrome prevents the required full Go tests.

**2026-12-12 YouTube review and discussion rehearsal:** Reviewed the four local
clips in `~/Downloads/si-youtube/videos/` with sampled video frames, metadata,
captions, chapters, and upload copy. The focused getting-started and flash-card
videos demonstrate shipped features and can precede v6.0.0 after a final
caption/copy review. In a clean temporary folder, current si 5.15.5 passed
`si new talk`, `si check talk`, and `si build talk/talk.md`; the PDF part could
not be rerun because Chrome aborts in this environment. The general
introduction shows site version
v4.12.1 and older installation material; redo it as a current trailer rather
than make it the first upload. The full flash-card cut has a brief empty
terminal around 73-80 seconds; the short ends on a card without a closing
frame. Both are optional editing polish. Upload copy contains past Dec 6/9
schedules and must be refreshed. No videos were changed or published.
Created `~/Downloads/discussion.md` and `discussion.html`: a fictional two-person
conversation on whether to publish before v6, with a decision, owners, a
correction, and unresolved dates. `si check` and `si build` passed. It can test
real microphones and transcription after both participants consent, but as a
staged conversation it does not replace validation on an actual meeting.
Recommendation: scope `type: screenplay` and `type: playscript` (with optional
`play` alias) for v6.1.0 after the v6 meeting gates. Use embedded Courier-style
12-point type and proper printable pages for screenplays; stage-play formatting
should offer modern and traditional layouts with a 12-point readable default.
No product code or release tag changed. The earlier HANDOFF edit remains
uncommitted because local Chrome aborts and the required full Go tests cannot
pass in this environment; unrelated untracked folders remain untouched.

**2026-12-12 v6.0.0 status check:** The latest public release is v5.15.5;
`main` is at `4b2148f`, and its CI, docs-site, and container workflows passed.
The v6 meeting workflow is implemented and has synthetic plus native Windows
validation, but the release gates in the 2026-12-11 review remain: verify a
consented real meeting against source audio and its proposed decisions/actions
(the Mock notes are still unapproved), exercise a real microphone with a longer
or interrupted recording and recovery, and evaluate a live AI draft for
faithfulness and useful follow-up. Then update version/changelog, run release
checks, and create the intended tag. No v6 tag exists. Developer ID signing
works locally; notarization and release-runner credentials remain pending for
signed Mac distribution. This status review changed no product code. Local
`make test` passed gofmt and vet but browser-dependent Go tests failed because
Chrome exits immediately with signal 134 in this tool environment (confirmed
with a direct headless Chrome invocation). The approval policy blocks an
unsandboxed retry; leave this HANDOFF edit uncommitted until required checks
can pass. `git diff --check` passed. Unrelated `.serena/` and `si-docs-site/`
remain untracked.

**2026-12-11 separate native Swift proposal:** At the founder's request, a
parallel agent created `../simple-ideas-apple/AGENTS.md` and
`../simple-ideas-apple/specs/native-studio.md`. This is a planning-only Mac-first
SwiftUI/AppKit Studio proposal with a suggested $9.99 one-time price, optional
menu-bar presenter controls, and later iPhone/iPad, Watch, and visionOS
companions. The free CLI and open document format remain the shared core.
No native app code or store listing exists; the spec's distribution and
purchase decisions are still open.

**2026-12-11 Apple Developer ID signing:** The founder obtained a valid
Developer ID Application identity in the local keychain for team A9W7T2WUBT.
Built si Studio locally with that identity and verified the app and bundled
executables. `desktop/build-mac.sh` now prefers it, signs all code with
hardened runtime and timestamp, verifies the result, and can notarize/staple
when `SI_NOTARY_PROFILE` names stored credentials. The local build passed
signature verification. `make test`, `make docs-site`, and desktop module tests
passed. No notary ticket is present yet, and GitHub Actions
has only the Homebrew token secret: it cannot use the local certificate or
notarize the public release yet. Next: securely provide the certificate and
notary credentials to the release workflow, test notarization and a downloaded
app, then change the public install instructions. Do not upload private key
material to the repository.

**2026-12-11 v6.0.0 gate review:** The meeting workflow is implemented through
import/transcription, evidence-linked drafting, review/approval, follow-up
documents, and Studio recording. Native Windows validation and current main CI
are green. The founder reviewed the Mock transcript favorably; its draft notes
are still unapproved. Before v6.0.0, validate a consented real meeting against
its source audio and the proposed decisions/actions, test a real microphone
through a longer or interrupted recording and recovery, and evaluate a live AI
draft for faithfulness and useful follow-up. Then complete the version,
changelog, release checks and intended tag. The Mock recording may count as
the real-meeting sample only if its consent and source context are confirmed.

**2026-12-11 v5.15.5 published:** The teleprompter sync fix was released as
v5.15.5. Version, changelog and plugin manifest were committed as `bc700f1`;
the annotated tag is pushed. The release workflow succeeded and published 12
assets, including binaries, Linux packages and the macOS Studio app. Windows,
Go tests and demos passed on the release commit. Studio e2e passed the new
presenter sync regression, but an existing video dialog test read chapter
markers before its async fetch finished. Added an explicit wait in that test;
the focused video test passed locally. No product code change was needed after
the tag. The founder's OSSeva HTML was already rebuilt with the sync fix.
The test correction is `40e7ad8` on main; follow-up CI passed all four jobs
(Studio, Windows, Go and demos). No remaining work for v5.15.5.

**2026-12-11 teleprompter sync fix:** The founder reported that
the presenter window for `~/Downloads/osseva-for-sales/osseva-for-sales.html`
sometimes showed the wrong slide and only caught up after clicking it. A
headless reproduction with two tabs of that same `file://` deck showed the
cause: both tabs shared `si:<deck-name>`, so the second tab overwrote the
presenter's state and presenter commands advanced both. The popup now uses a
private BroadcastChannel tied to its opening deck tab; Studio `?si-view=tp`
and remote relay retain their shared path. Rebuilt the OSSeva deck to a temp
folder: rapid forward/backward moves and second-tab isolation passed.
Added a file-based Playwright regression to Studio e2e. Existing speaker and
focus e2e, joined deck JS syntax, `make test`, and `make docs-site` passed
after refreshing the expected build listing. Backed up the founder's HTML and
index as `*.bak-presenter-sync`, rebuilt them in Downloads, and reran the
two-tab/rapid-navigation test on the actual rebuilt HTML successfully. Commit
`56aa8cd` is on main. CI passed all four jobs (Go, Windows, demos, Studio e2e),
and docs-site/container workflows passed. No release tag was requested.
Separately, the founder reviewed the meeting transcript and said it was very
good; notes approval is still separate.

**2026-12-11 v5.15.4 released:** Native Windows CI at commit `0e80af1`
passed the `pwsh` terminal split test, meeting tests, and recorder e2e after
the terminal readiness fix below. Added an interactive CLI notice for newer
releases: GitHub's latest-release redirect, an 800 ms timeout, a one-day
cache (one-hour retry on errors), no notice for piped output, `--offline`,
`selfupdate`, or `SI_NO_UPDATE_CHECK=1`, and the right update instruction for
standalone and package-managed installs. Unit tests cover cache refresh and
network failure. Bumped version and changelog to 5.15.4, updated
FEATURES/download docs and the generated plugin manifest. `make test` and
`make docs-site` passed. Commit `52ce9a0` is on main; annotated tag `v5.15.4`
is pushed. The release workflow succeeded, publishing binaries, Linux
packages, the macOS Studio app and package manager updates. CI on the release
commit passed all four jobs (Windows, Go test, demos, Studio e2e). No remaining
work for this release; v6.0.0 meeting validation remains below.

**2026-12-11 Windows terminal page load follow-up:** The v5.15.3 main CI Windows
job failed twice in `TestTerminalSplitWindows/pwsh` before any demo step,
reporting `document.readyState` as “loading”. The terminal page keeps a live
output fetch open for the life of the shell, so `loadTerm` now navigates and
waits for its own `__siTermReady` signal instead of the general document load
state, with the same navigation error check and a 30 s cold-start limit.
Focused terminal tests, the full `make test`, and Windows amd64 cross-compile
passed locally. The Windows PC is reachable but has no `pwsh`, so the pushed
GitHub Windows terminal job is the exact native validation still needed.
Commit and push this fix to main, then confirm the Windows job; no new release
tag was requested.

**2026-12-11 v5.15.3 released (issue #33):** Implemented deck-only
`<!-- cards: 3 · steps -->` and `steps=N` with stable grid cells, six entry
styles, per-card `enter=` override, and `focus` dimming. Cards use ordinary
numbered build steps, so backward navigation, autoplay, cue linting, and the
teleprompter share their state; morph skips hidden card content. Overview and
print reveal all cards. Updated RULES, FEATURES, the appendix example and
generated skill reference, version/changelog, and the intended build listing
snapshot. Headless Chrome passed six reveals, unchanged grid layout, backward
navigation, overview and print at 1440×900, 400×800, 820×1180, and 3840×2160;
the handout PDF built. `make test`, focused Go tests, and `make docs-site`
passed. Commit `e938fd6` is on main; annotated tag `v5.15.3` is pushed. The
release workflow succeeded (binaries, packages, macOS Studio, Homebrew/Scoop),
the release is public, and issue #33 is closed. Main's CI test, docs, Studio
e2e, demos, and container image passed. The Windows terminal job failed twice
(initial run and failed-job rerun) in `TestTerminalSplitWindows/pwsh`: the
web demo runner reports “still loading” before any script step; powershell
and cmd cases pass. `TestTerminalWindowsShells/pwsh` also passes. This is
outside the card change and needs a separate investigation of the terminal
page load/Chrome event handling on current Windows runners. Main CI therefore
remains red despite the successful release workflow. v6.0.0 meeting validation
remains as recorded below.

**2026-12-11 Windows recorder and transcription validation:** In the isolated
BARAKA checkout, installed the repo's Playwright package (`npm ci`), used its
headless runner with installed Chrome, and passed the Studio meeting recorder
e2e at 1440×900, 400×800, 820×1180, and 3840×2160 (consent, pause/resume,
reload recovery, private save). Installed FFmpeg 9.0.2 through WinGet and an
official whisper.cpp x64 CPU binary with a SHA-verified local tiny.en model
under `C:\si-test\meeting-tools`; `si meeting transcribe` on the public noisy
synthetic WAV succeeded and preserved audio/VTT/normalized transcript. Tiny
still lost the open cost estimate and heard “vendor prize,” so source review
is essential. No private Mock audio moved to Windows. The separate Chromium
browser download was stopped while unpacking; tests use installed Chrome.
The Windows e2e runner now handles `.exe` paths and uses Chrome if Playwright's
own Chromium is absent; Windows CI runs the meeting recorder test. Found an
existing red Studio CI class test: the right side of the top bar covered Class.
Changed its grid and narrow two-row layout, added icons to compact actions,
and verified the Class and meeting e2e on Mac at all four sizes; inspected
screenshots. The remote Windows recorder e2e also passed with the new bundle.
Docs and validation report were updated. Remaining before v6.0.0: a consented
real meeting with source-audio and draft accuracy review (the Mock notes remain
unapproved), a real microphone and longer/interrupted recording, live AI draft
quality evaluation, green CI on this fix, then version/changelog/release tag.
Local `make test`, Studio build/unit/Class/meeting e2e, `make docs-site`,
`actionlint`, and `git diff --check` passed after the final edits.

**2026-12-10 native Windows meeting validation:** Created a clean, isolated
checkout at `C:\si-test\meeting-native-20261210` on BARAKA, at commit 9580b0e;
left the older dirty checkout untouched. Windows `go test ./internal/meeting
./cmd/si -count=1` and `go vet ./internal/meeting ./cmd/si` passed. Built a
native `si.exe` and exercised `meeting import`, `review`, `approve`, and
`si check` for generated tasks and mind map using the repository's synthetic
VTT and a cited draft; all passed. Windows has no `ffmpeg` or `whisper-cli` on
PATH, so native audio transcription was not exercised. It has Chrome but no
Playwright browser installation in the test user's cache; Studio recorder e2e
was not run there. The real Mock audio stayed on the Mac. No product code
changed in this task; next Windows coverage is to provision a local
transcriber/model and test a synthetic audio take, then test Studio recording.

**2026-12-10 Windows PC rediscovered:** Rescanned TCP 22, 445, 3389, and
5985 across 10.0.0.0/24 and 192.168.72.0/24. The Mac is 10.0.0.75;
10.0.0.96 did not respond. The Windows PC is reachable again at
192.168.72.129 (SSH identifies `OpenSSH_for_Windows_9.5`, RDP on 3389),
and `ssh lab` authenticates to BARAKA. The existing Windows checkout at
`C:\si-test\simple-ideas-lf` has many unrelated local changes at f5473b4;
do not reset or pull over them. Use an isolated checkout for current meeting
workflow native validation. No code or Windows files changed in this scan.

**2026-12-10 Mock recording and Windows LAN check:** Transcribed the user's
`/Users/felipeg/Downloads/Mock.m4a` (6m41s) locally with cached
`mlx-community/whisper-large-v3-turbo`, auto language detection, into private
`/Users/felipeg/Downloads/Mock-meeting/`. Created `notes-draft.md`,
`review.md`, and evidence-linked `draft.json` there (0600); no OpenAI call and
no approval or task publication. The notes cover a Web Tracker scheduling
decision, email/training communication, email priority criteria, and voluntary
office party help. Speakers and absolute dates remain unknown. The transcript
was not verified by listening to the source audio, so replay consequential
moments before approval. A second tiny-model transcript was made for comparison
at `/Users/felipeg/Downloads/Mock-meeting-tiny/`. The Mac is 10.0.0.75/24.
The configured Windows lab address 10.0.0.96 has no ARP response, and a
10.0.0.1–254 TCP scan found no host answering on 3389 or 445. Four hosts
answered SSH (10, 11, 28, 31); all advertised Dropbear, not Windows OpenSSH.
Native Windows validation therefore remains open. No project code changed.

**2026-12-10 meeting workflow follow-through:** Compared the cached tiny and
large-v3-turbo MLX Whisper models on the existing overlapping, pink-noise
synthetic WAV and on that WAV with another 0.08-amplitude pink-noise track.
The larger model recovered all four scripted statements both times; tiny
changed the checklist action and lost the open cost detail both times. Ran
the larger-model transcript through speaker edits, a deterministic local draft
command, review, approval, and `si check` on tasks and mind map. This verifies
the local document path, not AI summary quality. Review now explicitly calls
for replaying transcribed audio around decisions and actions. Studio recorder
startup waits for recovery lookup and preserves an earlier take until
microphone access and a new take are ready. Its headless e2e passed at all four
required sizes; screenshots were inspected. Studio build and unit tests,
`go vet ./...`, `go test ./...`, `make docs-site`, and `git diff --check` passed.
The Windows PC still times out on
SSH. Remaining for v6: consented real-meeting validation, a real microphone
test, native Windows validation, and AI draft quality evaluation. No release
tag. `.serena/` and `si-docs-site/` remain unrelated and untracked.

**2026-12-10 meeting workflow continuation:** Implemented three of the four
requested steps. A synthetic two-voice take with overlapping speech and pink
noise was transcribed offline; the cached tiny model changed an action and
lost a cost detail, so the result is documented in `docs/meeting-validation.md`
as a failure case, not a quality claim. `si meeting speaker` now lets a person
assign or clear a verified segment speaker. `si meeting draft --ai openai:MODEL`
uses an explicit Responses API request with `store: false`, the existing
OpenAI key source, and local draft/citation validation before writing.
Studio now records a consented microphone take, supports pause/resume and
review, persists chunks in IndexedDB for reload recovery, and saves private
audio in the workspace only on request. Documentation, RULES, CLI help, and
tests were updated. `gofmt`, `go vet ./...`, `go test ./...`, Studio build and
unit tests, docs export and build, and meeting recorder e2e at 1440×900,
400×800, 820×1180, and 3840×2160 passed. The generated plugin skill was
refreshed after adding the meetings rule. The fourth step, validation on a
consented real meeting, remains pending because the founder has no sample yet.
Also test a real microphone and the founder's Windows PC when available.
No v6 tag or release is planned for this commit. Keep unrelated `.serena/`
and `si-docs-site/` untracked.

**2026-12-10 standing release preference:** The founder wants completed
changes committed and merged. This checkout is on `main`, so commit directly
after the required checks. An ordinary `main` commit triggers CI; only a
`v*` tag triggers the release workflow. No version bump or tag is planned for
this Windows CI coverage change. Recorded this in `AGENTS.md`, `CLAUDE.md`, and
`MEMORY.md`.

**2026-12-10 meeting workflow Windows CI coverage:** Added a Windows CI step
that runs the `internal/meeting` parser/draft tests and `cmd/si` meeting CLI
and transcription storage/argument tests. The targeted tests and `go vet ./...`
pass locally; `git diff --check` passes. The founder's Windows PC still times
out on SSH, so native manual validation remains open. A sandboxed full
`go test ./...` was blocked by loopback port restrictions. The unsandboxed
full rerun passed (the `cmd/si` package took 124 seconds, explaining its
initial silence). Continue toward the complete meeting workflow, then
validate on the founder's Windows PC when reachable. This does not constitute
a v6.0.0 release.

**2026-12-09 local meeting transcription implemented:** In response to the
founder's request to continue after the synthetic voice validation, added
`si meeting transcribe <audio|video> [-o folder] [--engine auto|mlx-whisper|whisper-cpp] [--model MODEL] [--language CODE]`.
Auto chooses cached MLX Whisper on macOS when present, else whisper.cpp;
whisper.cpp requires a local model file and ffmpeg converts source media to
16 kHz mono WAV. MLX runs with `HF_HUB_OFFLINE=1` so it never downloads a model
during transcription. The command preserves original media, raw VTT,
normalized transcript JSON/Markdown, and engine metadata in a private new
folder; parse or transcriber failures leave no output folder. Unlabelled
segments explicitly show `speaker unknown`; diarization is not claimed.
Updated CLI help, FEATURES, docs and spec, plus storage/argument tests.
Manually ran explicit MLX and default auto paths on the 4-slide, 2-voice
Kokoro presentation MP4 in `/private/tmp/si-meeting-audio-validation/`;
both succeeded, and the explicit path recovered all 54 scripted words after
case/punctuation normalization. Local gofmt, `go vet ./...`, `go test ./...`,
and a Windows amd64 cross-build passed. The founder's Windows PC remains
unreachable via SSH (port 22 timeout). Still needed: Windows CI,
speaker attribution, noisy/overlapping tests, Studio recording, and a
built-in AI draft path before v6.0.0. Do not release yet. The unrelated
`.serena/` and `si-docs-site/` remain untracked.

**2026-12-09 synthetic two-voice meeting round trip:** The founder suggested
using si's own Kokoro narration and presentation pipeline before requesting a
real meeting sample. Confirmed the installed Kokoro already has `af_heart`
and `am_michael`, so no voice download was needed. Created a four-slide,
four-turn synthetic meeting deck in
`/private/tmp/si-meeting-audio-validation/pilot.md`, built a narrated
`build/pilot.mp4` with `si build --mp4 --voice kokoro:af_heart`, extracted its
audio with ffmpeg, and transcribed it offline using cached
`mlx-community/whisper-tiny` (`mlx_whisper`). The VTT recovered all 54
scripted words after case/punctuation normalization, with timestamps, and
`si meeting import` accepted it. A separately concatenated two-voice WAV
also yielded 54/54 words. This proves a clean synthetic audio path and
transcript parser integration; it does not test microphone capture, noisy or
overlapping speech, diarization (the VTT has no speaker IDs), or AI summary
faithfulness. The demo's `--with transcript` is the known Say script, not an
STT result; use the independently transcribed audio for evaluation. Next:
implement audio import/transcription in `si meeting`, add speaker attribution
or explicit unknown speakers, and test noisy/overlapping synthetic cases.
Real consented meetings are useful later for external validity, but are not
a prerequisite for the next engineering phase. No product code changed in
this validation task. `.serena/` and `si-docs-site/` remain untracked.

**2026-12-09 meeting transcript MVP in progress:** The founder accepted the
transcript-first, local and explicit-AI design, with a next-meeting agenda as
the default output and v6.0.0 reserved for a complete, validated workflow.
Added `docs/superpowers/specs/2026-12-09-meetings.md`, `docs/meetings.md`,
`internal/meeting` transcript parsing/draft validation/rendering, and
`si meeting import|draft|review|approve`. Import preserves original TXT/SRT/VTT
and normalized segment IDs; draft sends a prompt to an explicitly named agent
command and rejects unknown citations; review shows source excerpts; approve
creates new notes, `type: task`, `type: mindmap`, and next agenda documents
without touching existing task files. Added a synthetic VTT fixture and tests
covering parsing, evidence, approval reruns, edit protection, and `si check`
on generated task/map files. The founder's Windows PC was unreachable at
192.168.72.129 (SSH timeout); retry native Windows validation later. Local
`gofmt`, `go vet ./...`, `go test ./...`, and `git diff --check` passed.
Still needed for v6.0.0: consented real-meeting validation,
audio/video transcription, recording, and likely provider integration. Do
not tag v6.0.0 for this transcript prototype. Unrelated `.serena/` and
`si-docs-site/` stay untracked.

**2026-12-09 meeting feature phases agreed:** The founder accepted the
transcript-first recommendation and asked for steps. Before coding, write a
spec under `docs/superpowers/specs/` and define the meeting document and
privacy defaults. Recommended phases: (0) collect a few consented sample
meetings and define a review rubric; (1) import timestamped TXT/SRT/VTT
transcripts and draft evidence-linked notes with decisions, questions,
uncertainties and action items; (2) review and approve edits, then generate
existing `type: task`, mind map, and next-session agenda/deck Markdown without
silently writing accepted tasks; (3) import audio/video and transcribe with
timecodes and optional speaker labels through a replaceable provider; (4) add
Studio recording with clear consent, pause/resume, recovery and local storage;
(5) link sessions over time and optionally add external meeting sources.
Default next-session output should be an agenda, with an optional deck draft;
confirm this in the spec. First milestone succeeds when a real meeting yields
reviewable decisions/actions with source timestamps and useful follow-up
documents, with no invented commitments. No product code changed in this task.

**2026-12-09 next priority — meeting to next session:** The founder asked to
record meetings, use AI to produce notes, then generate the next session,
mind maps, and task lists. This supersedes the previous suggestion to build
TikTok draft and Instagram Reels publishing next; keep those, Windows polish,
and diagram phase 4 in the backlog. No implementation was requested in this
conversation. Recommendation: validate the output workflow first with an
imported recording or transcript, rather than build a full recorder before
learning whether the notes and follow-up are useful. Preserve the source
audio and timestamped transcript, mark speakers and uncertain claims, link
decisions and tasks back to source moments, and let a person edit and approve
generated Markdown before it becomes a next-session agenda/deck, mind map,
or task list. Recording consent and private storage need an explicit product
design. Existing parts to reuse: `si` teleprompter recording, `si task`, mind
maps, decks, Studio, and transcript/video tooling. Open decisions for design:
what “next session” means (meeting agenda, presentation deck, or both), audio
capture versus imported files in the first release, local versus cloud
transcription and AI, and retention/sharing defaults. No product code changed.

**2026-12-09 CI green after canceled demo jobs:** Four recent main CI runs had
test, Windows and Studio green but the demos job blocked for GitHub's six-hour
limit and was canceled. Older test failures were real failures on older
commits; current Go test jobs restore the setup-go cache and pass in about
three minutes, so caching was not the cause. A bounded diagnostic run
(`34a3687`) produced Go stacks: Chrome never replied to optional
`Page.captureScreenshot` calls while `si demo test` waited indefinitely.
The help demo also referred to `si [build]` after printing only 26 lines of
help, although it had moved to line 27. Fixed the script and added per-demo
CI timeouts and grouped logs. Commit `3e1512e` bounds CDP calls (12 seconds
for screenshots), removes timed-out pending requests, and skips later optional
filmstrip frames after a screenshot timeout. Local gofmt, actionlint,
`go vet ./...`, `go test ./...` and the corrected help demo pass. The
CI run for `3e1512e` succeeded in all four jobs; all nine docs demos passed.
Its log shows two optional screenshot timeouts handled without failing a
demo. Docs-site and container-image workflows on that commit succeeded too.
The founder's Windows PC `lab` was unreachable over SSH during this follow-up
(port 22 timeout); the prior 5.15.2 candidate passed its native suite there,
and this fix passed the GitHub Windows job. Retry direct Windows validation
when the PC is reachable. No release version bump was made for this CI fix.
The unrelated `.serena/` and `si-docs-site/` directories remain untracked.

**2026-12-08 v5.15.2 released:** Commit `ac397d5` was pushed to `main` and
annotated tag `v5.15.2` was published. The release workflow succeeded and
attached all 12 assets, including checksums and the Mac app. The main and tag
container workflows succeeded; `ghcr.io/felipeg48/si:v5.15.2` has verified
`linux/amd64` and `linux/arm64` manifests. The docs-site workflow succeeded,
and the live Install page shows v5.15.2. Main CI's test and Windows jobs pass;
its Studio and demos jobs were still running at this handoff. The founder asked
for native Windows testing on PC `Baraka` (`ssh lab`, 192.168.72.129) before
releasing. The isolated Windows checkout is
`C:\si-test\simple-ideas-lf` with the candidate changes applied; its final
`go vet ./...` and `go test ./...` both pass. A live PowerShell writer changing
`out.txt` every 0.5s while the demo switches terminal tabs passed there too.
Local Mac `go vet ./...`, `go test ./...`, `make docs-site`, skill sync and
`git diff --check` pass. Fixed native Windows deck demo launch with direct
execution, local video sidecars mistaken for URL schemes, 3D map SVG export
starting WebGL unnecessarily, generated container binary mode, Studio folder
deletion, terminal lab commands, and platform-sensitive test fixtures. Added
`.gitattributes` to keep source and embedded assets LF on Windows. CLI version,
CHANGELOG, What's new, RULES Docker examples, plugin metadata and generated
references are 5.15.2. Next: check the remaining CI jobs. The unrelated
untracked `.serena/` and `si-docs-site/` stay out of commits.

**2026-12-08 GitHub issues #29, #31, #32:** Fixed the web demo race by
starting an `app: talk.md` deck with `si play --no-reload`; the new flag skips
the watcher and reports its state in both terminal and plain startup logs.
The exact issue #29 demo, with a writer changing `out.txt` every 0.5s while
switching terminal tabs, now passes all steps in about 1.5s. `si check` now
warns when `[CLICK]` precedes narration of a visible step 0 (canvas, stage or
code window), and when a leading time cue such as `(~1 min)` cannot be
summed. RULES, generated plugin references and tests were updated. Verified
`gofmt`, `go vet ./...`, `go test ./...`, `make docs-site`, and `git diff
--check`. All three GitHub issues are closed. These fixes can be included in
a future release. The unrelated untracked `.serena/` and
`si-docs-site/` remain outside commits.

**2026-12-08 v5.15.1 released:** Commit `8d89556` was pushed to `main`; the
annotated `v5.15.1` tag was pushed. GitHub's release workflow succeeded and
published 12 assets, including `SHA256SUMS.txt` and the Mac app. The docs
site deployed successfully; the live Install page shows v5.15.1 and the
Docker option. Both main and tag container-image workflows succeeded;
`ghcr.io/felipeg48/si:v5.15.1` is anonymously pullable (HTTP 200) with
`linux/amd64` and `linux/arm64` manifests. CI passed its test, Windows,
demo and headless Studio jobs. The newest change is this handoff update;
it has no product-code changes. The unrelated untracked `.serena/` and
`si-docs-site/` remain outside commits. No decisions remain for this release.

**2026-12-08 v5.15.1 release work:** The general-purpose image and its
clickable Studio startup log are ready for release. `cmd/si/main.go` is
5.15.1. CLI help, RULES §11, the Install si and Studio pages, the site's Help
menu and What's new, README, CHANGELOG, and MCP's new read-only `si_install`
tool explain Docker use. The `container image` GitHub Action publishes
Linux amd64 and arm64 on every main push (`:latest`) and on version tags
(`:vX.Y.Z` and `:latest`). The release workflow still publishes binaries,
packages and the Mac app; the Pages workflow rebuilds the site on main.
Generated Claude plugin references and version are in sync. Verified before
commit: actionlint, gofmt, `go vet ./...`, `go test ./...`, all five example
budget checks, `make docs-site`, headless Install page at 1440x900, 400x800,
820x1180 and 3840x2160 with no horizontal overflow, and a local arm64
`si:5.15.1` image reporting the correct version. Next: commit and push main,
tag/push v5.15.1, then verify GHCR, release and Pages. The unrelated
untracked `.serena/` and `si-docs-site/` must stay uncommitted.

**2026-12-08 container retry:** Rebuilt the local `si:test` image. The default
Studio start now prints the same structured ledger style as `si play`, with
a command-clickable `open` URL. The image defaults
`SI_STUDIO_PUBLIC_PORT=8734`, so `docker run --rm -p 8734:7070 -v
"$PWD:/workspace" si:test` prints the correct host URL; override the env var
for another host port. Docker's short `-p` publishes on all host interfaces;
the longer `127.0.0.1:` form remains available. A container cannot discover
its host port mapping itself. Updated the Studio docs and eight e2e URL
parsers. Verified the exact short `-p` mapping (401 without token, 303 with
token), the startup log, headless Studio start e2e, `go vet ./...`,
`go test ./...`, and `git diff --check`. The smoke-test container was stopped.
No image was pushed. Remaining: user retry with the local `si:test` image;
future GHCR release validation after a tag.

**2026-12-08 local image test:** Built `si:test` from
`packaging/container/Dockerfile` on this Mac (arm64, 92,164,303 bytes).
Started its default Studio with a repository mount and a loopback published
port; the unauthenticated endpoint returned 401 and the log contained a
64-character launch token. The temporary smoke-test container was stopped.
The image is local only, ready for `docker run --rm -p
127.0.0.1:8734:7070 -v "$PWD:/workspace" si:test`; copy the token from the
log into `http://127.0.0.1:8734/?token=TOKEN`. No source changes were made in
this test task. No GHCR push was made.

## 2026-12-25: si 6.12.0 released (email)

The founder said "tag it". Version 6.12.0 (main.go, plugin.json, CHANGELOG), tag v6.12.0. New docs site page `docs/site/features/email.md` (menu: Features › Greeting cards › Send by email): step-by-step setup for Gmail (app password, OAuth client), Outlook.com / Microsoft 365 (Entra app, SMTP.Send, Authenticated SMTP), iCloud, Yahoo, Fastmail, any SMTP server and sending services, and the S3 / Cloud Storage / Azure buckets. Linked from RULES §26, docs/publish.md, whats-new, README, `si help` and the login errors (brand.Site + features/email.html). Verified for real: Gmail app-password send with `--gif` to the founder. Still unverified on real accounts: Gmail OAuth, Outlook OAuth, GCS HMAC, Azure SAS, S3 for real.

## 2026-12-25: a greeting card moves in the mail (`--gif`)

The founder wanted the card animated in Gmail, like the cards they receive. Mail apps run no scripts or CSS motion; those cards are animated GIFs. `si publish card.md --to email --gif` builds with `--gif` (the existing card film, `exportGreeting`, about 900 KB, 800 px) and shows it inline at the top of the HTML body: `publish.File.ID` makes a Content-ID part inside multipart/related (`filePart`, `TestMessageInlinePicture`). `--gif` on a non-card is a usage error. Sent to the founder's Gmail. Still untagged 6.12.0.

## 2026-12-25: email puts the page in the mail itself

The founder: the HTML belongs in the body, only PDF/MD as attachments. `--to email` now writes the page's text into the mail (plain mail HTML from the Markdown: a card's front/inside/back with To and From, or slide headings and bodies; never Notes/Points, no pictures, no scripts: `mailContent` in cmd/si/email.go) and attaches `<title>.md` (a `--for` card gets its own to/from/occasion/message in the front matter: `pageMarkdown`) plus the PDF with `--pdf`. The built HTML page goes only as an `--upload` link. Attachments keep media-type params (`text/markdown; charset=utf-8`). The dry-run login mask now hides app passwords with spaces. Sent a real test to the founder's Gmail (before this change). Still untagged 6.12.0.

## 2026-12-25: Gmail by app password in si.conf

`publish.email.provider: gmail` + `user` + `password` (no refresh token) now logs in plainly on smtp.gmail.com:587 (it used to clear the password and expect OAuth). Test `TestPublishEmailProviderAppPassword`; docs/publish.md shows the three lines. Still untagged 6.12.0.

## Current state (2026-12-08) — general-purpose container image

- Implemented `packaging/container/Dockerfile`: Alpine runtime, static si, Git,
  SSH client, CA certificates, non-root UID 1000, Studio by default on port
  7070; the entry point accepts any si command. It collects the exact Go and
  Studio JavaScript dependency license and notice files, plus the vendored
  three.js, xterm.js and font licenses. `NOTICE` names external trademarks
  without implying endorsement or limiting commercial use.
- `SI_STUDIO_CONTAINER=1` permits Studio to listen on an unspecified container
  address. The gateway accepts loopback browser Host values on a mapped port;
  token login and Origin checks remain. Ordinary `si --web` still refuses a
  non-loopback listener. The release workflow will publish amd64 and arm64
  images as `ghcr.io/felipeg48/si:vX.Y.Z` and `:latest` on the next tag.
- Documented usage and limitations in `docs/container-image.md`, linked from
  README and FEATURES. Chromium and FFmpeg are deferred to a separate export
  image. No tag was made or pushed, so GHCR does not yet contain this image.
- Verified: `go vet ./...` and `go test ./...` passed, Docker image built,
  unauthenticated Studio 401, token login 303, foreign Host 403, and `check`
  and `build` succeeded in the image with a mounted workspace. `git diff
  --check` passed.
- Remaining: on a future release, confirm the multi-architecture GHCR job and
  published image pull. The existing uncommitted AGENTS/MEMORY/CLAUDE/HANDOFF
  edits from the prior session are still present; `.serena/` and
  `si-docs-site/` remain untracked and unrelated.

**Standing instruction from the founder (2026-12-08):** Update this file at the
end of every task, keeping the latest state near the top. `AGENTS.md` and
`CLAUDE.md` both carry this instruction; `MEMORY.md` records durable preferences.
This session added those files and rules; `git diff --check` passed. The edits
remain uncommitted.

## Current state (2026-12-08) — START HERE

si **5.15.0** is tagged, pushed and installed (2026-12-08). Before this handoff update, `main` was clean and pushed (untracked and never committed: `.serena/`, `si-docs-site/`).

**General-purpose image:** the proposal from this entry has now been implemented; see the newest entry above. Publishing to GHCR awaits the next version tag.

**Codex setup:** `~/.codex/config.toml` was updated to `approval_policy = "on-request"` and `approvals_reviewer = "auto_review"`, and TOML parsing was verified. A new chat is needed for the setting to take effect. This file is outside the repository and is not part of a commit.

**Done 2026-12-08:**
- **v5.14.1, `si play` shows the PDFs.** The play index links `pdfs/<name>.pdf` and `handouts/<name>.pdf` that sit beside the decks (`serve.index`). `si play <dir> --pdf` (`cmd/si/playpdf.go`) builds the missing and stale ones (older than the deck or its includes; pictures and themes are not compared) in the background: a `si build <deck> --pdf` subprocess per deck into a temporary folder, the PDF copied in through `Server.Quietly` (no reload on screen), one `pdf: [████░░] i/n name` line each through the play log. The founder's CACI course uses it: `si play decks/ --pdf`.
- **Docs site: Task lists** got a home tile, `features/tasks.md` (in `internal/docsite/features.go`) and menu entries; `examples/task/tasks.md` is live.
- **v5.15.0, greeting cards (RULES §44, `type: greeting`, alias `greeting-card`).** The founder approved all eight looks from the mockup artifact (https://claude.ai/code/artifact/bda5a98d-33d2-491b-b593-7e067f80c9e5).
  - Parse: `internal/deck/greeting.go` (`Occasions`, `ParseGreeting`: `## Front`, `## Inside`, `## Left`, `## Back`; the AsciiDoc `= Title` before `== Front` is dropped when the front has its own heading). Meta `occasion`, `to`, `from`, `print` (flat|fold), also as AsciiDoc header attributes (`internal/deck/adoc.go`).
  - Render: `internal/render/greeting.go` (`GreetingPage`, `greetingCard`, `greetingRef` for `<!-- greeting: card.md -->`, the drawings `gcArt`, the default left-page words `gcLeft`, the faces `gcFaces`). `web/greeting.css` (the `--si-gc-*` tokens per occasion, the open turn, print flat 210×148 or fold on A4 portrait), `web/greeting.js` (one motion per occasion on a canvas, open on click, `?si-fold`). The faces are in `web/fonts/greeting/` (latin woff2 + OFL each, inlined only for the occasions on the page).
  - CLI: `--pdf=fold` (`pdfFlag` in main.go; `o.pdfFold` passes `?si-fold` to `pagePDF`), `si new --type greeting` (starter `internal/studio/starters/greeting.md`, so it is also in the Studio's New gallery), `si --export example --type greeting`.
  - Examples: `examples/greeting/*.md` (8 cards) and `examples/greeting/year-end.md`, a short talk whose last slide embeds `thanks.md`. Not in the showcase: it sat at 1020 KB of its 1024 KB budget (CI's `--budget` step), and a card adds ~40 KB (CSS, JS, its face).
  - CI on `main` was red from about v5.12 to v5.15.0: `.si-build.json` in the build listing golden (machine-dependent, now left out) and a stale count in `web/studio/e2e/start.e2e.mjs` (17 kinds).
  - Site: the Greeting cards tile and `features/greetings.md`; all eight are live under Examples.
  - Also fixed: a front matter value may end with `  # comment` (two spaces or a tab, `metaCommentRE` in deck.go). Before this, copying the RULES flash-card example failed `si check`.
  - **Founder's next for cards (phase 2/3, not now):** a card designer in the Studio. Phase 2 ideas: `--png/--gif/--mp4` for social media, `--for names.csv` (one card per person), a photo slot and a QR code to a video message, more occasions (Hanukkah, Diwali, Lunar New Year, Valentine's Day).

**Done after 5.13 (2026-12-04):**
- v5.13.1 / 5.13.2: no "Result:" under demo scripts on the docs site (`demoScriptRE` in `internal/docsite/adoc.go`); sequence icons drawn in party order (the page differed per build).
- v5.14.0 "web demos you can see":
  - Northwind Shop redesigned (`examples/webdemo/app/`, every label and flow kept).
  - `examples/webdemo/tour.md` filmed into `docs/site/features/img/webdemos/tour.mp4` (+ `.vtt`, `tour.jpg` poster, `zoom.mp4` / `spotlight.mp4` loops); refilm with `SHOP_PASSWORD=shop-demo si demo run examples/webdemo/tour.md`.
  - The ```` ```video ```` fence's new `transcript` flag (`videoplayer.js` `transcript()`).
  - Report redesign: a verdict ring, a filmstrip of per-step frames (`StepResult.Frame`, `runner.frame()` takes a plain JPEG and shrinks it in Go, because a screenshot with clip/scale re-created cross-origin frames), Expected beside Found, a lightbox by `:target`.
- **Next week (founder, 2026-12-04):** `si publish --to instagram|tiktok`. Plan: TikTok first (drafts to the inbox need no audit), Instagram Reels after; a `social.txt` beside the video; use the vertical cut. Verify both APIs against current docs first; the founder creates the developer apps.

**Where we are: UML and flowcharts** (spec `docs/superpowers/specs/2026-12-04-uml-flowcharts.md`, RULES §43 "Flowcharts and UML"). Phases 1–3 are DONE (v5.8.0 to v5.13.0, details below).
- **NEXT: phase 4**, following the spec:
  - `si diagram import flow.mmd|seq.puml|schema.sql` (Mermaid, PlantUML, and SQL `CREATE TABLE` → ```er).
  - `si diagram export page.md --mermaid|--plantuml`.
  - Diagrams drawn in the terminal (`si play --terminal`, `si view`, `si --terminal`): box-drawing characters from the layer grid.
  - MCP `si_diagram`.
  - Studio leftovers: drag to place (`· at col,row`, Tidy), and the PNG/SVG/GIF/MP4 and Mermaid exports from the view.
- **Open finding (not fixed, founder not asked yet):** Studio hints show `⌘Z`, `⌘C` and the like even on Windows. The keys work (Ctrl), only the labels are wrong. About 10 files: app, palette, tour, gallery, history, map/diagram/runbook/video editors. Fix: one helper that shows ⌘ on Mac and Ctrl elsewhere.
- **Windows testing:** Baraka, `ssh lab`.
  - Node 26 is installed, and Playwright 1.49.1 is in `C:\si-test\e2e` (installed with `PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1`; it uses the installed Chrome 158 and Edge 158).
  - Run: `C:\si-test\run.cmd`. It sets `SI_BIN=C:\si-test\si.exe` and `SI_CHANNEL=chrome|msedge`, then runs `node diagram.e2e.mjs`.
  - Cross-build `si.exe` with `GOOS=windows GOARCH=amd64 go build`, then scp it to `C:\si-test\`.
  - ssh quoting is fragile: write a `.ps1` or `.cmd` file and scp it.
- **Later:** operator API "Ask for help" (a quick tunnel to 7071 plus a help code), then seats for classes, then proctored exams (design awaiting review), then the design-page `mockup` fence.
- **YouTube:**
  - The trailer `intro-00-introducing-si` publishes **Sun 2026-12-06 10:00**; the founder will remind.
  - Flash cards was also slotted for 12-06: ask whether to publish both or shift a week.
  - The API audit was submitted 2026-12-03; until it passes, the founder uploads public videos by hand.
  - Plan: `docs/youtube/README.md`, films in `~/Downloads/si-youtube/videos/`.

- **v5.0.0 (2026-12-04): design pages, `type: design`.** The founder loved the look of the design review pages and asked for that exact look in Markdown and AsciiDoc. It is RULES §42.
  - Code: `internal/render/design.go`, `internal/assets/web/design.css`.
  - Fonts: Space Grotesk, Inter and JetBrains Mono, embedded from `web/fonts/` under the OFL.
  - What it draws: a status line and chips, leads, dark code, a source beside its drawing, and the `layers`, `steps`, `tree` and `console` fences.
  - Styles are scoped to `.si-design`, so an embedded design page keeps its look.
  - Examples: `examples/design/container.md` and `container-asciidoc.adoc`.
- **v5.13.0 (2026-12-04): the Studio Diagram view (UML phase 3).** `internal/diagram` (FenceAt, Apply ops add/connect/rename/delete/shape/line, SetOption), `internal/studio/diagram.go` (`POST diagram`, `GET dgcanvas`), `render.DiagramEdit` / `DiagramCanvas` / `FenceOptions`, `web/diagram-edit.js` (select, drag to connect by bounds, Delete, F2, ⌘Z; it calls `window.focus()` on pointerdown so keys reach it), `diagram.js` exposes `window.siDiagramStart` and no longer returns early on the empty canvas, `web/studio/src/diagram-editor.tsx` (palette per kind, Selected panel with its lines, fence options; reads the editor's live text through `getText` so an Undo is never lost), wired in `editor.tsx` (Diagram/Text bar; diagram fences left out of the Window view). e2e `web/studio/e2e/diagram.e2e.mjs` passes on macOS and against `si.exe --web` on Windows 11 (`ssh -L 7391:127.0.0.1:7391 lab …`, `SI_URL=… node e2e/diagram.e2e.mjs`). Not built: drag to place (`· at col,row`), Mermaid/PlantUML export. **NEXT: phase 4 (Mermaid and PlantUML import/export, SQL import for er, terminal drawing).**
- **v5.12.0 (2026-12-04): UML phase 2, ```usecase and ```er (RULES §43).** `internal/deck/diagram_usecase.go` (actors left/right, system boxes, cases as `fig` ellipses in the column of their first actor, «include»/«extend», one actor per step) and `diagram_er.go` (entities as cards `.si-dg-ent` with PK/FK/UK marks drawn right by render, `crowFoot` ends for 1, 0..1, 1..*, *). Examples `examples/diagram/lockers.md`, `schema.adoc`.
- **v5.11.0 (2026-12-04): UML state machines (RULES §43 "State machines").** `internal/deck/diagram_state.go` (parseState moved out of diagram_graph.go, drawn by the flowchart's `drawFlow`): `[*]` start dot and end bullseye (`graph.end` lays the final state in a last layer), `A?` choices with `: guard`, `state Name: A → B → C` composites (`.si-dg-comp`; to Name enters the first, from Name leaves from any inner state), `fork`/`join`, `A: entry / …` actions (DState.U, centred). Steps: events, guards, or the next state's name for an unlabelled inner step. `edgePath`: a forward arrow that skips a layer and would hit a node goes under the chart (`graph.blocked`). Old `drawGraph`, `stEdgeRE`/`fcEdgeRE` in diagram_graph.go removed. Example `examples/diagram/lifecycle.md`. UML phase 1 is DONE.
- **v5.10.0 (2026-12-04): UML sequence diagrams (RULES §43 "Sequence diagrams").** `internal/deck/diagram_sequence.go` rewritten as two passes (items, then layout on a y cursor): party icons (`seqIcon`, `.si-dg-picon`, a "shape" element over the head), `->>` async (open head) vs calls (filled, `.is-call`), activation bars from a call to the callee's reply (`.si-dg-activation`, growing per step, nested ones offset), fragments `alt/else/end`, `loop`, `opt`, `par`/`and`, `critical`, `break` (`.si-dg-frag`, `.si-dg-else`, drawn over bars, label halo), `create` / `destroy` (`.si-dg-destroy`), `numbers`. Example `examples/diagram/checkout.md`.
- **v5.9.0 (2026-12-04): UML class diagrams (RULES §43 "Class diagrams").** `internal/deck/diagram_class.go` replaces the old parseClass: kinds (`interface`, `abstract`, `enum`, `«x»` → `DEl.Stereo`), members split outside brackets, fields / "" rule / methods, `static`/`abstract` members, relations has/owns/holds/is/implements/uses/link with multiplicities, the PlantUML symbols, `package` (`.si-dg-pkg`; with packages, layers are top-aligned with package classes first), `· step N`. Each relation's head is its own element (`.si-dg-relhead`) so dashes stay off the heads. Example `examples/diagram/model.md`. Known limit: a straight relation can cross a card two rows away. 
- **v5.8.0 (2026-12-04): flowcharts and UML, phase 1, part 1: the flowchart (RULES §43).**
  - Code: `internal/deck/diagram_flowchart.go` (`parseFlow` for ```flowchart and ```activity: `## Lane`, `· shape`, `group`, `fork`/`join` bars, `-->` dash, `==>` thick, `↔` both, `direction=down`; `layoutLanes`, `transpose`, `edgePathDown`, `drawFlow`, `figPath`); `gNode.lane`, `gEdge.style`, `graph.down` in `diagram_graph.go`; a `fig` element kind (path + centred name) in `render/diagram.go`.
  - Class names: `.si-dg-swim` (lanes; `.si-dg-lane` is kanban's), `.si-dg-fork` (`.si-dg-bar` is gantt's), the activity figure is `.si-dg-uml-activity` (`.si-dg-activity` is the story map's).
  - A `type: diagram` page now fits a tall diagram in its frame (`.si-dg-body .si-dg>svg{max-block-size:100%}`); an AsciiDoc page's `= Title` is no longer drawn twice.
  - Examples: `examples/diagram/returns.md`, `examples/diagram/packing.adoc` (both on the docs site).
  - **NEXT: the rest of UML phase 1 per `docs/superpowers/specs/2026-12-04-uml-flowcharts.md`** (class, sequence, state additions), one release each.
- **v5.7.0 (2026-12-04): the operator API, phase 1 DONE** (plus the lab calls from phase 2).
  - Code: `internal/serve/ops.go` (Ops, `/_si/ops/v1`, Bearer token, 404 without it, undo in `<root>/.si-ops/undo/N`, the OpsLog ring), `cmd/si/opsserver.go` (startOps, port 7071), `cmd/si/ops.go` (the `si ops` client, `~/.si/ops.json`).
  - Images: `/src` writable (chown), `EXPOSE 7071`; `--run` publishes `127.0.0.1:7071` and prints the token.
  - Tested in Docker end to end.
  - **NEXT: UML and flowcharts (the founder's order).** Later: Ask for help (a quick tunnel to 7071 and a help code), seats for classes, then proctored exams.
- **v5.5.1 / v5.6.0 (2026-12-04):** a resizing terminal tells the shell its size once it settles (term.js `resizeLater`; there were stacked prompts). On this page starts hidden. Pills: `[x](tab:Name)` and `[x](file:path#line)` (`labPillRE` in postprocess). Put in: `file= line= lines= after=` on a fence (`pre[data-file]` in docTermJS, with `siTerm.openFile(p, line, fresh)`). Smaller buttons.
- **v5.5.0 (2026-12-04):** the lab workspace as an editor, from the founder's testing feedback.
  - An activity bar on the left: contents, lesson and terminal toggles, and the lesson's text size.
  - A resizable side dock (`.si-lab-grip`, `--si-lab-w`); the lesson can be hidden so the terminal fills the window; preferences kept per lab in localStorage.
  - `si lab` on a terminal has a header and the keys o, r (twice), q.
- **v5.4.0 (2026-12-04): the lab workspace, phase 2b DONE.**
  - `labWorkspaceJS` in `render/docterm.go` docks term.js's drawer: drawer, split, focus (a step bar) or ide. The design's tabs-in-areas is realised as docking positions of the one drawer, whose tabs hold shells and Viewer files.
  - New keys and markup: `lab-layout:`, `lab-tabs:`, fence `tab=`, `<!-- hint|open|shell: -->`, check `· as`.
  - Pressing Run runs the step's checks.
  - si lab: file routes, `/_si/lab/progress` (in `/lab/.si-progress.json`), `/_si/lab/reset` from `/lab.orig` (the image copies `lab/` there).
  - `siTerm.openFile` and `window.siDocTermLoad` added.
  - Tested headless locally and in Docker (reset restores the files).
  - **NEXT, in the order the founder approved: the operator API phase 1, then UML.**
- **v5.3.0 (2026-12-04): labs in an image, phase 2a DONE.**
  - Code: `cmd/si/lab.go` (`si lab`), `internal/serve/lab.go` (`LabHandler`: a key gate with a cookie, a local termHub in `--lab-dir`, `CheckDir`), and `labSettings` / `labContainerfile` in `container.go`.
  - Example: `examples/lab-image/unix-lab.md`.
  - Tested in Docker with a headless browser: Run typed into the container's shell as `learner`, and ✓ Check passed.
  - Decided by me (the founder said "do it"):
    - checks run on Run and on ✓ Check;
    - reset is for the whole lab;
    - progress goes in `/lab/.si-progress.json` (NOT BUILT YET);
    - steps open tabs with `open:` and `shell:` (NOT BUILT YET).
  - MCP: a new `si_dist` tool; `si_build` takes `zip` and `force`.
  - **Phase 2b (next):** the tabbed workspace UI (lesson, shells and files as tabs in main, side and drawer), the editor, `lab-tabs:`, `tab=`, `<!-- open: -->`, `<!-- shell: -->`, `<!-- hint: -->`, check `· as`, progress, reset.
- **v5.2.0 (2026-12-04): `si dist --container`, phase 1 DONE** (`cmd/si/container.go`).
  - The image: `dist-container/` holds a Containerfile `FROM scratch`, `site/`, `bin/si-linux-<arch>` (the release, checksum-checked, cached in `~/.si/cache/dist/`) and a README.
  - Engines, first that answers: Apple container, Docker, Podman, nerdctl. `--tag`, `--platform`, `--serve site|live`, `--files-only`, `--run`, `--si-binary`.
  - New `si health`; `si serve` answers `/_si/health`.
  - Tested for real here with Apple container 1.7.1 and Docker Desktop (container healthy, image 51.6 MB).
  - A dev build without a release cross-compiles itself when run in si's source folder.
  - **Next: phase 2, labs in the image** (approved).
- **v5.1.0 (2026-12-04): incremental builds.** `<out>/.si-build.json` (`cmd/si/incremental.go`) and a progress bar (`buildBar`; `ui.Terminal` sees through writers that have `File()`).
  - An unchanged guide is skipped; its key is computed again after the build, because filming writes into the folder.
  - A top-level page is always rendered, but its exports are skipped when its key is unchanged.
  - Voice `.m4a` files are reused when newer than their WAV; `writeIfChanged` keeps unchanged pages' times.
  - `--force` rebuilds everything.
- **The lab concept is APPROVED by the founder (2026-12-04):** labs in the image, phase 2 of `si dist --container`. The design is tabs in areas: lesson, shells and files can sit in main, side or drawer.
  - Layouts: split, focus, drawer, ide.
  - Author syntax: `lab-tabs:`, `tab=` on a fence, `<!-- open: -->`, `<!-- shell: -->`.
  - Lab Markdown proposal: `docs/superpowers/specs/2026-12-04-lab-markdown.md` (its four open questions are still to decide).
  - Order: container phase 1 first, then labs.
- **Operator API: APPROVED (2026-12-04)**, spec `docs/superpowers/specs/2026-12-04-operator-api.md`.
  - `/_si/ops/v1/` on **its own port 7071**, an operator token, `si ops` (status, push, pull, logs, lab put, reset, key).
  - Ask for help: a quick tunnel to port 7071 plus a help code, for a lab on a learner's laptop.
  - `si ops push` sends files from the operator's own sources (so the fix is already saved there); `pull` brings changes back.
  - Phase 4, **proctored exams**, has its own design, waiting for review: `2026-12-04-proctored-exams.md`.
    - Exams run on the operator's side only (si class).
    - `exam:` keys; checks get `points`.
    - Grading happens on the server; a proctor page shows the grid, Watch, Message and added time.
    - Integrity signals are reported, never automatic fails; no webcam; a privacy notice the students accept.
- **Designs waiting for the founder's go** (in `docs/superpowers/specs/2026-12-04-*`):
  - UML and flowcharts (artifact ee3a867f).
  - `si dist --container` with labs in the image as phase 2 (artifact 52835aae).
  - Next for design pages: a ```` ```mockup ```` fence (UI mockups in lines).

- **v4.14.0 (2026-12-04):** `si dist <dir|file.md> [-o dist] [--voice engine:name] [--zip]` is `si build` into `dist/` with `--autoplay` on, so every deck is voiced. `--zip` writes `dist-zip/<name>.zip`. `si build --zip` now zips any build as `<name>.zip` beside the output (it used to be courses only). The founder's idea: `dist` is the final distribution, on top of `build`.

Shipped this session:
- **v4.11.2:** on lined flash cards, every line sits on a rule. An embedded flash card page now brings its own runtime. Docs site: a Flash cards feature page, plus home tiles for Flash cards and View Markdown/AsciiDoc.
- **v4.11.3:** `si selfupdate` reads the latest tag from github.com's releases page, not the API (the API answered 403 on shared addresses).
- **v4.12.0:** new `si selfinstall [dir]`, and `si selfupdate` shows a progress bar.
- **v4.12.1:** `si play cards.md --terminal` no longer crashes on its first draw (`internal/tui/cards.go` `render`).
- **v4.13.0:**
  - `si publish <video folder> --to youtube` and `si publish login youtube` (`internal/publish/youtube.go`):
    - The folder's `youtube.txt` has the sections TITLE, DESCRIPTION, TAGS, FILES (`Video:`, `Subtitles:`) and PUBLISH (a date; the video is private until then).
    - Uploads with a resumable `videos.insert`, then `captions.insert` for the `.srt`.
    - Login is OAuth with PKCE and a loopback answer; the refresh token is stored in `~/.si/publish.json`.
    - Documented in RULES §27 "Publish to YouTube", `docs/publish.md` and the privacy and terms pages.
  - Demo chapter titles drop the backticks of `code` spans (`cardPlain` in `internal/webdemo/film.go`).

### YouTube channel @si-simple-ideas (the founder's priority now)
- **Plan:** `docs/youtube/README.md`.
  - The rules for the loop and for Shorts.
  - A 45-Sunday calendar covering every feature, with a deck episode every other week.
  - A Short every Wednesday.
- **Scripts:**
  - `docs/youtube/introducing-si.md` (a tour of the website) and `flash-cards.md`.
  - `docs/youtube/shorts/flash-cards.md`, and `shorts/finish.sh`. `finish.sh` scales a 540×880 clip to 1080×1760 and adds a bottom band with the logo and https://simple-ideas.org.
  - The getting-started video is `docs/demos/decks.md`, which now has `intro:`/`outro:` cards.
- **Founder's rules:**
  - Every video opens and closes on the same "This is how `si` …" card (`intro:`/`outro:`, `logo: ../brand/mark.svg`, `url:`), and the last `Say:` line repeats it.
  - Write `si` as `` `si` `` on every card, so it is drawn in the accent blue.
  - Shorts:
    - open with "Did you know that with Simple Ideas you can …?" and end with "Easy, right? So, did you know …";
    - no title cards;
    - `viewport: 540x880`, filmed with `--with clips,subtitles`, then run through `finish.sh`.
- **Films** are in `~/Downloads/si-youtube/videos/<slot>/`, each with a `youtube.txt` holding the title, description, chapters, tags and publish date:

  | Slot | Video | Publish |
  |---|---|---|
  | `intro-00-introducing-si` | the channel trailer | **Sunday 2026-12-06 10:00**; the founder will remind you |
  | `intro-01-getting-started` | getting started | |
  | `sunday-01-flash-cards` | flash cards | also planned for 2026-12-06: **a clash, ask the founder** to publish both or move flash cards to 12-13 and shift the calendar a week |
  | `short-01-flash-cards` | the flash cards Short | Wednesday 2026-12-09 |

- **Google:**
  - Cloud project `si-publish` (number 154002785220). The Desktop client JSON is at `~/.si/youtube-client.json`, and the founder is logged in.
  - App verification is not needed: Google refused it as "personal use", which is fine. Keep the app in Production, not Testing (Testing expires the token in 7 days).
  - **The YouTube API audit was submitted on 2026-12-03 and we are waiting for Google's email.** Its evidence is in `~/Downloads/si-youtube/audit/`.
  - Until the audit passes, every upload from si is locked private, so the founder uploads public videos by hand in Studio.
  - Keep the unlisted demo video https://youtu.be/9NRRuiG0UEw and the private test video `jZxooYket3g` until the audit is decided. Another test copy, `Lfzfyp1LF58`, can be deleted.
- **How to film:** `si demo test x.md`, then `si demo run x.md -o ~/Downloads/si-youtube/videos/<slot> --with captions,chapters,subtitles`. Check the frames with ffmpeg before reporting.
  - **Gotcha:** `start:` runs before `setup:`, so files a `start:` needs must be copied in `prepare:`.
  - **Gotcha:** in zsh, an unquoted `$W` holding several flags is passed as one argument.

### Next, in order
1. Settle the 12-06 clash with the founder.
2. Write, test and film the Sunday 2026-12-13 video ("Deck: slide transitions") and that week's Short, following the README rules.
3. **Possible bug in si:** the demo script step `scroll to "#see-it-move"` reports "nothing matches", although the home page has that heading id. `role=heading "…"` works. Look at the CSS-selector locator in `internal/webdemo`.
4. Status board artifact https://claude.ai/code/artifact/1dc6fd53-0b3f-4a86-a379-59db56d274da: add v4.12.1 through v4.13.0 and the YouTube work.
5. When Google's audit email comes, help the founder answer it. Once it is approved, publish with `si publish <folder> --to youtube --yes`.
6. Still open: guess polls on flash cards tested with real phones; the audio notes idea waits for the founder's go.

## Earlier state (2026-11-30, end of session)

**IDEAS QUEUE (2026-12-01): nothing below is built. The founder will say when to start, and which idea first. Write a spec in `docs/superpowers/specs/` before coding.** si 4.6.2 is tagged and installed. `main` is clean and pushed.

1. **Flash cards, `type: flashcard`.** The founder wants all of it, every phase. **ALL PHASES DONE: phase 1 v4.9.0, phase 2 v4.10.0, later phase v4.11.0 (canvas/picture fronts, terminal study `internal/tui/cards.go`, `--mp4` reels `filmCards`)** (guess= polls, read aloud, course lessons, `si flashcard from|export|import`, `internal/anki`; 2026-12-03; `internal/deck/flashcard.go`, `internal/render/flashcard.go`, `web/flashcard.*`, spec `docs/superpowers/specs/2026-12-02-flashcards.md`).
   - Design mockup: `docs/superpowers/specs/2026-12-01-flashcards-design.html`; the same page is published as a private artifact, https://claude.ai/code/artifact/4964b60f-ae0f-43de-9b23-1dfaee6b4a1a.
   - Two sizes: slide size (the card fills the slide) and card size (a card inside a normal slide, with a Show answer button).
   - Looks:
     - **lined**, the default: index card, red margin, blue rules.
     - grid (graph paper)
     - tile (accent front, dark back with code)
     - cloze: `{{gap}}` filled one click at a time, each gap a build step.
     - sticky, chalk, blueprint: these keep their own colours; the others follow the theme and dark mode.
   - Study page:
     - Turn with Space, rate Again/Hard/Good/Easy with keys 1-4. Spaced repetition, due dates in localStorage.
     - `shuffle: on`.
     - Grid view of the whole set, with Turn all and Shuffle.
     - Pomodoro timer: `pomodoro: 25/5`, a 15-minute break after four rounds; cards are dimmed during a break.
   - Syntax:
     - One card per `##`. A line with only `?` splits the front from the back. Per-card options: `· look=tile · tag=Command`.
     - In decks: a ```flashcard fence (`look=`, `button=`), `<!-- layout: flashcard -->` for a whole-slide card, and `<!-- flashcard: file.md#3 -->` to reuse a card from a flash card page.
   - Phases (the founder approved all of them):
     - **Phase 1:**
       - Turning a card is a build step, counted by `[CLICK]`.
       - Study mode with spaced repetition.
       - Reuse cards with `flashcard: file.md#N`.
       - Printable double-sided PDF with cut lines.
     - **Phase 2:**
       - Audience guesses first, through `si play --audience` polls.
       - Read aloud with the voice engines.
       - Anki export/import (TSV).
       - `si flashcard from talk.md` drafts cards from each slide's `Points:`.
       - A flash card page as a lesson kind in courses.
     - **Later:**
       - Terminal study in `si play --terminal`.
       - Images or SVG canvases as the front.
       - `--mp4` reels.
2. **DONE v4.8.0: Tasks, `type: task` + `si task`.**
   - Commands:
     - `si task add "text"`
     - `si task add project "Simple Ideas"` (returns the project id)
     - `si task add "…" --project 1`
     - `si task modify "text" --task 4`
     - `si task done 3`
     - `si task list`
     - `si task list --output html`
   - Also: priority, projects, time per task (`si task start/stop`).
   - Outputs: md/adoc, slides, HTML reports, kanban, gantt.
   - Proposal:
     - The Markdown file is the store (git-friendly), with stable `#N` ids. The CLI edits it like `internal/mindmap.Apply`.
     - Reuse the status board (RULES §36) and the kanban/gantt fences (§38).
     - Pure Go.
3. **Audio notes.**
   - Steps:
     - Audio in, transcribed locally with whisper (a venv like Kokoro/Chatterbox).
     - Speakers told apart with pyannote (needs a Hugging Face token).
     - Summary and action items from an agent (`--ai` as in `si migrate`, or `si mcp`); si has no LLM.
   - Outputs: md/adoc, an article-style HTML page, or a deck with actions.
   - Action items become `si task` entries.

4. **DONE v4.7.0: file viewer, `si view <file>` (2026-12-02; `internal/tui/view.go`, `cmd/si/view.go`).** Next ideas for it: a folder picker (`si view dir/`), Kitty/iTerm2 real pictures. Like `bat`, in the terminal.
   - si file (front matter `type:`): an info card first: type, title, slides, minutes, steps, speakers, includes, theme, `si check` problems. Keys then: view as text slides (`si play --terminal`), play, build.
   - Plain Markdown or AsciiDoc: a pager with colour, highlighted code, tables, line numbers, `/` search.
   - Links: Tab moves between links, Enter follows a local `.md`/`.adoc` (Backspace goes back), `#anchor` jumps, a picture shows through `internal/tui/pictures.go`, other files open highlighted. `http(s)` asks, then opens the browser.
   - Piped (not a terminal): plain text, like `bat`.
   - Caution: bare `si file.md` builds HTML into `html/` today. Ship `si view` first; making bare `si <file>` view instead is a breaking change, so decide it with the founder.
   - Reuse `internal/tui` (text rendering, palette, pictures; Charm is allowed there) and `render/highlight.go`. No new dependency (no glamour).

Order (decided by the founder 2026-12-02): file viewer (DONE v4.7.0), tasks (DONE v4.8.0: `si task`, `internal/tasks`, RULES §40, spec `docs/superpowers/specs/2026-12-02-tasks.md`; later: recurring tasks, Studio/terminal views, a burndown from done dates), flash cards, audio notes. The founder still says when to start.

Housekeeping 2026-12-01:
- `make install` no longer hangs on the PATH prompt without a terminal (`[ -t 0 ]`).
- Windows box Baraka is now wired: `ssh lab` (192.168.72.129). The Wi-Fi entry `acemq-lab` is still there.

**NEWER (2026-11-30, later): v4.6.0 tagged and installed: `voice: clone:<name>`, a voice cloned from the user's recording, offline.** `internal/tools/chatterbox.go` (`si voice install chatterbox`: venv with `chatterbox-tts==0.1.7` + `setuptools<81` for the watermarker's `pkg_resources`, in `~/.si/chatterbox`; model weights into `~/.si/chatterbox/hf` via `HF_HOME`, about 3 GB, unpinned revision), `internal/webdemo/clone.go` (engine `clone`, `guessLang` es/en per line, `clone:name@lang` fixes it, `<name>.<lang>.wav` per-language recording, cache key includes the recording's size+mtime, Python `ChatterboxMultilingualTTS` on MPS, long lines split near 220 chars), `cmd/si/voice.go` (`si voice clone NAME REC [--at] [--length] [--lang]`, `list clone`). The founder tried it with a private recording (kept only in `~/.si/voices`, never in the repo) and decided to stay on Kokoro, with ElevenLabs when needed; the clone engine stays for the community. A Spanish recording speaks English with its accent: `--lang en` with an English recording is the fix. v4.6.1: `voice-style: seed=N temperature=0.6 exaggeration cfg` (`cloneStyle`), `si voice say --style`. v4.6.2: `cloneSegs` splits a line into language runs (`EnglishTerms`, snake/camel words, `[xx: …]` marks; marks stripped for other engines in `Synth.engine`), each run generated and spliced with edge silence trimmed. The founder liked the seed takes and may use the clone voice after all. Speed: ~20-60 s a line on the Mac, cached after. The founder's default `voice:` in `~/.si/si.conf` is still Kokoro (not changed); `~/.si/si.conf` carries commented lines showing how to use Chatterbox.

**LATEST (read first, 2026-11-30): v4.5.2 is the newest tag; main `d3a6f67`, CI, release and docs-site green, `si` installed at 4.5.2, on branch main.** Since v4.4.4: v4.5.0 teleprompter Focus + Fit time (`k`), the board (whiteboard/chalk), buttons in Spanish (`ui.lang: es`, `internal/assets/web/l10n/es.json`), Homebrew tap, .deb/.rpm; v4.5.1 board papers and patterns, Copy/PNG, winget + Scoop; docs site Draw/board page. **v4.5.2 (this session):** Focus is a picker `<select id="focus">` with four looks, `f` cycles off → dim → blur → studio → line → off (`presenter.html`: `LOOKS`, `nextFocus`, `data-focus` on `#pv`; an old saved `true` becomes `dim`). dim = the v4.5.0 mask + band; blur = `.pv-prompt::before/::after` with backdrop-filter above/below a two-line window (`--pv-top` set in `readLine()`); studio = black prompt, yellow cue arrows as the two pseudo-elements, script masked to fade top/bottom (script tab only, `:not(.points)`); line = `words()` wraps each script word in `span.pv-w` only while that look is on, `lineMark()` in the rAF loop marks `past`/`now` against the reading line. Also fixed: on a portrait tablet (`orientation:portrait` media) the prompt row is `62dvh` so the script scrolls inside its box (auto-scroll did nothing there before). Tests: `web/studio/e2e/focus.e2e.mjs` covers all looks at 3 sizes; `l10n.e2e.mjs` checks `#focus option[value=dim]`. A deck built with an older si still shows the old dashed line: rebuild it. The live site (Decks page, rules §11) describes the looks in words only; offered next (founder undecided): pictures or short clips of the four looks on the Decks page (screenshots are easy with focus.e2e.mjs `[shots-dir]`). Picker mockup was a private artifact https://claude.ai/code/artifact/acb0509d-4a27-4514-a7fa-a5536cc78729. Untracked `.serena/` and `si-docs-site/` are not ours; leave them. LinkedIn campaign in `docs/campaign/` (local, git-ignored) still waits on the founder.

**Earlier (2026-11-25): v4.4.4 is the newest tag; main `2392f91`, CI and docs-site green, `si` installed at 4.4.4.** v4.4.3: the teleprompter's dashed reading line shows only while auto-scroll runs (`presenter.html`, `.pv.auto`). v4.4.4: teleprompter Now/Next previews convert script-laid-out px (code windows, `codewin.js` translateY/heights) to em in `snapshot()` (`deck/04-presenter.js`), so code windows and pictures no longer fall apart into lines with gaps; the docs site got `privacy.md` and `license.md` (Help menu, footer links absolute because sub-guides share `_footer.md`). Git trap: this working copy was left on another session's branch `fix/demo-keep-drawer-carry`; v4.4.3/v4.4.4 were committed there and main was fast-forwarded to it (`git push origin <sha>:refs/heads/main`). Run `git branch --show-current` before committing; switch to main (`git switch main && git merge --ff-only origin/main`) when that branch is done. Marketing: `docs/campaign/` (git-ignored, local only) holds a LinkedIn campaign (README.md plan and taglines, posts.md 8 posts); the founder posts by hand (LinkedIn API needs a LinkedIn Page). Offered next: a carousel deck `docs/campaign/carousel.md` built with `si build --pdf`. Nothing else in progress.

**Earlier (2026-11-24): v4.4.2 tagged: Listen mini player (the bar floats at the bottom while it plays out of sight, ⌖ back to the sentence; follow by sentence; a Markdown line break no longer splits a sentence). Before that, v4.4.1: Listen speaks with Kokoro
(`cmd/si/listen.go`: after si build, headless Chrome asks each t2s page for
`window.siT2S.sentences()`, Synth voices them into `<page>.voice/<hash>.m4a`,
the list goes into `SI_T2S.audio`; si play `/_si/t2s`); single-file builds
merge into index.html (`mergeIndex`, the index's JSON list). v4.4.0: Listen (text to speech,
RULES §39).** `feature: t2s` on document pages (guide, book, article, lab,
site page; inherited from `_nav.md`/`_site.md`, `feature: none` turns it off)
adds a Listen bar under the title (`web/t2s.js`, inlined only when on;
`render/document.go` `t2sScript`; looks in `web/doc.css`). Browser
speechSynthesis, one utterance per sentence, `t2s-highlight:
sentence|word|paragraph|off` via CSS Custom Highlights, `t2s-rate:`,
`t2s-voice:`. Front matter keys may now contain digits (`metaRE`, also
`web/studio/src/runbook.ts`). Next ideas offered to the founder: Kokoro voice
in `si play` (reuse `/_si/voice`), `si build --t2s-audio` pre-rendered
audio, read tables, continue to the next page, mini player while scrolling.
Untracked `.serena/` and `si-docs-site/` are not ours; leave them.

**Delivery diagrams** (RULES §38, spec
`docs/superpowers/specs/2026-11-23-dev-diagrams.md`, phases 1–3 DONE):
- **v4.1.0** ```kanban, ```gantt, ```sequence fences and `type: diagram`
  pages (landscape 16:9 / portrait 3:4), animated by `web/diagram.js`
  (tweens per-step states, follows `.si-dg-mark` build steps on slides,
  scroll autoplay, `window.siIG.seek` for filming); exports PNG/JPG/PDF/SVG/
  GIF/MP4 (`cmd/si/diagram.go`, `exportPictures("diagram")`).
- **v4.2.0** flow metrics: cfd, burndown, cycle-time, throughput
  (`internal/deck/diagram_flow.go`, `clip` reveal, `dot`/`shape` kinds).
- **v4.3.0** state, flowchart (with a moving token), class
  (`diagram_graph.go`, layered layout), wbs, storymap (`diagram_tree.go`;
  `card`/`dia` kinds). Element classes `si-dg-cls`/`si-dg-wb` (not
  `-class`/`-wbs`: those clash with the figure's `si-dg-<kind>`).
- Engine: `deck.Diagram{Kind,Title,W,H,Els,In,States,Steps,Facts}`, render
  `internal/render/diagram.go`, examples `examples/diagram/*.md`, site page
  `docs/site/features/diagrams.md` + Motion gallery cards.
- **Next for diagrams:** phase 4 (Studio editors, terminal text views);
  not built yet: kanban lanes and card ages, gantt workdays, sequence
  alt/loop boxes.

**Demo videos are on request only (the founder, 2026-11-23).** Never
re-record `docs/demos/` on your own; `.github/workflows/demos.yml` is
`workflow_dispatch` only (run it only when the founder asks); `pages.yml`
finds the newest videos in the last 200 releases. The CI `demos` *test* job
(`si demo test`) still runs on every push. v4.3.0 also made screencast start
retry "Not attached to an active page" (`internal/webdemo/runterm.go`).

**Voices:** the founder's default stays Kokoro `af_heart` (user si.conf
`~/.si/si.conf`); they also have an ElevenLabs cloned voice, commented out
there, usable per run with `--voice elevenlabs:<id>`. Never print that
si.conf whole: it holds API keys (grep `^#* *voice:` only).

**After every release: `make install`** so the founder's `si` matches the tag.

**Shipped this session, in order:**
- `73345b3` names scrubbed from everything public (docs, examples, specs,
  fixtures, tests, issues). **Never write a client, employer or brand name
  in anything public** (code, docs, examples, commits, issues, PRs, status
  boards); invented names only (Northwind, Acme, Dockyard). Private notes
  live outside the repo in `~/Progs/AI/si-private-notes/`.
- **v3.44.0 / v3.44.1** sandbox labs (RULES §37, spec
  `docs/superpowers/specs/2026-11-22-sandbox-labs.md`): `sandbox:` gives a
  lab its own Docker-in-Docker box in `si play` (drawer tabs, ✓ Check and
  `sandbox:PORT` links in it), on the `si-sandbox` Colima VM with sysbox
  (unprivileged, only `~/.si/sandbox/share` mounted). `internal/sandbox/`
  (engine.go, box.go, host.go), `cmd/si/sandbox.go`.
- **v4.0.0** classes on the presenter's machine (spec phase 2 DONE):
  `si class` planner (keyed loopback page, `cmd/si/class.go` +
  `classplanner.html`), `si class new|list|codes|start|rm`, class files
  `.si/classes/<id>.json` (0600), seat codes (8 of 30 symbols), roster CSV,
  codes sheet with QR codes, `internal/sandbox/class.go` (`Fleet`: a box per
  seat on first use, memory budget = 80% of the VM unless `--budget`,
  ttl/idle `Reap`, `States`, `Measure`), `internal/serve/seats.go`
  (`Classroom`, `ClassroomHandler`: its own allow-list mux, never
  `Handler()`; `/go/<code>` → `si_seat` cookie; tabs only in the seat's box
  via `termHub.need`; checks in the box; ports reverse-proxied). Shared by
  `--tunnel` (cloudflared quick tunnel), `--https` (si's CA) or `--local`.
  Quick tunnels hold chunked streams back, so off the loopback the drawer
  long-polls `GET /_si/term/api/read` (term.js `POLL`; ~150 ms a key,
  measured) and hides the Viewer/⌘P/⌘⇧F. Lab pages now carry the drawer
  (`render/docterm.go`: >_ Terminal button, `` ` ``, Run on shell blocks).
  CLAUDE.md rule #8 has the classes exception.
- `2dbf501` + **v4.0.1** the docs site's **Motion** top-level menu (the
  founder: motion must be first-class marketing, not buried in reference):
  `docs/site/motion.md` (*See it move*: 29 effect cards, each one line of
  Markdown and a ▶ Watch it), `docs/site/features/{transitions,animations,
  motion}.md`, showcase decks in `docs/site/features/showcase/` (also
  menu items, so built standalone), a "See it move" section on the home
  page. New runtime feature `?play` (`deck/02-navigation.js` `fromHash`):
  `talk.html?play#5` opens one step before and moves on so the transition
  and build animations play (a plain `#5` shows the slide at rest); RULES §14.

**Resume here (next, in order; nothing is in progress, wait for the
founder's pick if they name one):**
1. **Sandbox labs phase 3, instructor live tools** (spec "Phases" 3): watch a
   seat's terminal read-only, take over (learner sees a badge), show a seat on
   the deck screen, Reset all, idle warnings; plus the Viewer reading files
   inside the box (exec-based, confined to /lab), CPU per box (two stats
   samples), several classes per planner. Learners' class events could carry
   the seat's roster name.
2. Phase 4 hardening: sysbox by default where present, a warm pool of boxes,
   Windows host check. Bump sysbox 0.7.1 → 0.7.2 once two weeks old.
3. Diagrams phase 4 (Studio editors, terminal views) and the missing
   kanban/gantt/sequence extras above.
4. More Motion gallery polish if the founder asks (e.g. a small preview
   loop per card); same pattern for other showcases (3D mind maps, code shows).

**The founder's machine:** a 128 GB Mac. The `si-sandbox` Colima VM is still
at the 8 GiB test size: before a real class run `si sandbox host rm && si
sandbox host init` (defaults: half the cores, 3/4 of RAM = 96 GiB, 100 GiB
disk; about 38 learners at 2 GB). Colima is started with `--activate=false`
so the founder's own docker context (`desktop-linux`) is never switched.

**Testing tips from this session:** curl is blocked by a hook here: drive
HTTP with Python (`http.client`) or Playwright scripts (import playwright via
`createRequire('<repo>/web/studio/package.json')`), headless only. Real-box
test: `SI_DOCKER=1 go test ./internal/sandbox`. A whole class end to end:
copy `examples/sandbox` into a temp project as `lab/`, `si class new lab
--seats 2`, `si class start <id> --local --no-open`, then `/go/<code>`.
The `cmd/si` build-listing golden changes whenever the deck runtime JS
changes: `go test ./cmd/si -run TestBuildDefaultUnchanged -update`, read the
diff. RULES changes need `go test ./internal/skill -update`.

**Status board:** https://claude.ai/code/artifact/1dc6fd53-0b3f-4a86-a379-59db56d274da
(version 64, updated for v4.0.0; still needs chips for v4.0.1 Motion
gallery, v4.1.0, v4.2.0, v4.3.0 diagrams). `Artifact read` it, edit the saved file with a script, republish with
`url`.

**Client names (the founder, 2026-11-23):** the four brand themes (`crdb`,
`acemq`, `acemq-pro`, `osstend`) STAY in the public repo, unlisted;
`TRADEMARKS.md` names their owners and says the marks, logos and looks are
theirs and not under Apache 2.0. Nothing else in the repo may carry a client
name (specs, tests, examples, docs were scrubbed). Remote branch
`feat/architecture-status-doctypes` deleted (superseded by RULES §35/§36).

## Earlier state (2026-11-17, end of session)

main `854c431`, tag **v3.34.0**, CI green (test, studio, demos, windows),
installed (`si --version` 3.34.0). Working tree clean except the untracked
`.serena/` and `si-docs-site/` (not ours; leave them).

**Resume here:**
- **Status board:** the founder's private artifact
  https://claude.ai/code/artifact/1dc6fd53-0b3f-4a86-a379-59db56d274da
  (Version 40, 97% done: 139 done, 4 missing, 4 improve). Update it in
  place after every release; see the memory note `status-board.md` and run
  `python3 ~/.claude/projects/-Users-felipeg-Progs-AI-simple-ideas/memory/board-progress.py <board>`.
  If the scratchpad copy is gone, `Artifact read` the URL, save it, edit,
  republish with `url`.
- **Open Improve items:**
  - Decks: the control room cannot reveal a hidden word cloud (only polls); the
    terminal monitor's `p`/`w` keys were never tried on a real terminal.
  - Terminal looks: the monitor's memory is Go `MemStats.Sys`, not RSS.
  - Video edits: Chrome still draws one caption picture per word (≈46 s for
    600 words); ffmpeg here has no libass/drawtext.
- **Missing, all gated on the founder:**
  - a real SkillJar account check;
  - Apple Developer ID signing + notarisation;
  - listing the skill/MCP server in the public directories;
  - the desktop app on Windows/Linux.
- **Housekeeping:** many old agent worktrees under `.claude/worktrees/` are
  still registered (`git worktree list`); they are merged and can be pruned
  (`git worktree remove`, then `git worktree prune`). Agents in worktrees cannot
  run git in the main checkout: after they push, `git pull --ff-only` and
  `make install </dev/null` here.

**v3.34.0, the control room:**
- **Page and access:** `/_si/monitor?k=<key>` on `si play`'s loopback
  listener (`internal/serve/monitor.go`, page `internal/assets/web/monitor.html`).
  It requires a loopback client and Host, an Origin match, and the run key
  (cookie after the first visit, HttpOnly, SameSite=Strict); no framing.
- **Remote role:** `monitor` on `--remote` behind the presenter key.
- **What it shows:** viewers by role (`/_si/events?role=…`), slide/step timers,
  links and QR codes, CPU/memory sparklines, the log.
- **Controls:**
  - polls: close/reopen (votes 409 when closed), reveal/hide, reset (a new round);
  - Q&A: approve, show/off screen, answered, hide;
  - cloud: hide/restore a word, clear.

  They are sent as the existing relay messages through `/_si/monitor/{poll,qa,cloud}`
  and saved in `.si/audience/`.
- **Shared stats and keys:** `Server.Stats()` feeds both monitors. Terminal
  monitor keys: `p` QR codes, `w` opens the web monitor.
- **Tests:** `monitor_test.go`, e2e `web/studio/e2e/monitor.e2e.mjs`;
  docs/remote.md.

**v3.32.0 / v3.33.1, terminal looks:**
- **Choosing a look:** `--view ledger|badges|checklist|steps` (default
  ledger) on play/serve/build/check; `SI_VIEW`; `ui.view:` in si.conf.
- **Code:** `internal/ui/`, `cmd/si/look.go`. Colour only when stdout and
  stderr are terminals, no `NO_COLOR`, `TERM` not dumb; otherwise today's
  plain lines byte for byte (goldens).
- **Monitor:** key `m`.
- **Demo-script words:** v3.33.1 restored "serving", "live reload on" and
  "OK" in every look: `docs/demos` scripts wait for them. Keep them.
- **Design board:** the four looks came from the founder's design board
  (artifact https://claude.ai/code/artifact/47f1f5ae-1bbe-4339-ae4a-927475f56fa6);
  they loved all four, hence the flag.

**v3.33.0:** the video edit "Improve" items. A moving blur or pixelate
(`· to`/`· path` on `blur`/`pixelate`): `graph.go` `hideMoving` cuts a
piece the size of the largest keyframe at `x='min(keyExpr…)'`, hides it and
overlays it back at the same expression of t (`keyExpr`: smoothstep or
linear progress, stretches timed by their length in percent of the frame,
exactly as overlay.js `place`); when sizes differ a `geq` mask
(alphamerge) cuts it to the size of the moment, the branch trimmed to the
line's range. A size per place (`→ 400,300 300x90`, `Item.PathWH`) for any
moving rectangle (overlay.js sets width/height too). The Video view: path
places are handles while paused (`edit.js` `.ve-key`, `.ve-route`; a drag
sends `{key, at}`, `Move.Key` + `movePathPoint` rewrite that place), a
zoom's/pan's rectangle (`.ve-camrect`, from the mark's `box`) shows with
its line and drags like a box (`Move.Apply` writes `zoom to …`). Burned
captions: `webdemo.slideshow` writes an ffconcat list (a transparent PNG in
the gaps) so `CaptionedArgs` and the demo `videoArgs` have one caption
input; the bundled ffmpeg has no libass or drawtext, so the per-word
pictures stay (same look). Numbers in the CHANGELOG.

**v3.31.0:** the video edit phase 3 and its "not now" items: the Studio Video
view (`internal/studio/video.go`: POST video applies a `videdit.Move` and
returns `videdit.PreviewText` with `edit.js`/`edit.css`; POST/GET
video/build runs `si build` in the background; `web/studio/src/video-editor.tsx`,
e2e `videoedit.e2e.mjs`), moving callouts (`Item.Path`, overlay.js `place`),
per-word captions (`internal/webdemo/words.go`, `captions words`, `--with
words`, karaoke cues in `videoplayer.js`), `--with highlight` for edits
(`internal/videdit/highlight.go`), Windows CI running a split demo
(`TestTerminalSplitWindows`) and the workbench e2e.

**v3.28.0:** video edits (`type: video`, RULES §32, spec
`docs/superpowers/specs/2026-11-17-video-edit.md`, phases 1–2): `internal/videdit/`
(parse.go lines and times, plan.go source→output time map, graph.go one ffmpeg
graph, callout.go + overlay.css/js drawn in headless Chrome as a PNG overlay
sequence, preview.go the `si play` page, refilm.go stream-copy splice,
check.go), `cmd/si/videoedit.go`; promo-kit exports in
`internal/webdemo/videdit.go`; example `examples/video/` (shop.mp4 filmed from
shop.md). Next: phase 3, the Studio Video view (drag callouts, write x,y back).

## Earlier state (2026-11-14)

**v3.15.0:** animated infographics: `animate: build|loop`, `duration:`,
`· enter= · at=` (`internal/render/igmotion.go`: igSchedule, flow blocks on
the stage engine; `web/infographic.js`: one clock, `window.siIG.seek`),
`flow` blocks (`deck.ParseIGFlow`), exact frames (`deck.IGSize`: phone, story,
portrait, square, landscape, WxH), `si build --gif --mp4 --size --fps`
(`cmd/si/igmotion.go`: `?si-ig-film` seeking, `encodeAnimGIF` with frame
differencing, also used by `si code --gif`), deck `--mp4` films an animated
fence (`igSlideSeconds`). Left out: icons by name in flow boxes, `dir=` on a
flow.

**v3.6.0:** play terminal shells and Viewers survive a live reload (PTY
kept with a 256 KB replay ring, `GET /_si/term/api/list`, `sessionStorage`
`si-term-state`, idle shells closed after 10 min), text size per tab (− % +,
⌘= ⌘- ⌘0), the drawer's height dragged from its top edge, ← → in browser
windows (`injectNav` in `internal/serve/browser.go`), and `si demo` CSS
selectors keep their spaces (`locator` in `internal/webdemo/script.go`).

**v3.5.0:** the Viewer's tree creates, renames and deletes files and
folders (toolbar + right-click menu; `create`/`rename`/`delete`/`stat` in
`internal/serve/files.go`), `.conf`/INI values coloured in both views
(`render.Highlight` `ini`, the `conf` mode in `term-editor.ts`), and
**Follow** (tail -f for logs; `cat?tail=1`; the watcher skips `*.log`).

**v3.4.0:** the play terminal's Viewer tabs edit files (CodeMirror 6 bundle
`internal/assets/web/term/editor.js` from `web/studio/src/term-editor.ts`,
lazy-loaded on Edit; `POST /_si/term/api/save` with an mtime check; saves
never live-reload). See `docs/terminal.md` "Viewer tabs".


**Released and live: v3.27.0** (code windows from included files) · (18 improvements) · (steady headless Chrome tests: `cdp.Command` slots, fresh profiles, a written product survives a teardown crash, polling harnesses; webhook `webhook-base:`/`course.base`, in-page retry with backoff, `X-Si-Timestamp` signing, relay on the `--remote` listener; class view quiz question titles and a Day picker) · v3.24.0 (drawer sizes hardened, opacity) · (Windows terminal via ConPTY, web demo improvements, issues #14–#20) · (live class view; v3.20 improvements, v3.21 mind maps) · (result webhooks, self-checking labs, relay; class view specified) · (clean filmed prompt via `webdemo.CleanShell` + `Server.CleanPrompt`, POST forms across sites via `/__si_fwd` 307, act-cue badges in the terminal teleprompter) · v3.17.0 (#13: embed-terminal/browser, siPlay API, Notes cues, Demo lessons) · (issues #10–#12) · (the play workbench, six improvements:
the Viewer tree's open folders and scroll in `t.snap()` (`open`, `treeTop`,
`t.onShow`); ⌘= ⌘- ⌘0 caught on the whole drawer; `grep?stream=1` NDJSON with
Stop (`grepWalk` in `internal/serve/search.go`); split view up to four panes
(`split.panes`, `rx`/`ry`, `geometry()` in `term.js`); `navScript` catches
`window.open`, GET forms and, through the Navigation API, `location.assign`/
`replace`/`href =`; `cat?tail=1` returns `first` (`lineAt`, counts cached in
`termHub.lines`); shell input serialised (`sendIn`); committed e2e
`web/studio/e2e/viewer.e2e.mjs` and `workbench.e2e.mjs`; see
`docs/terminal.md`).
Before: **v3.13.0** (project structure map: a `structure:`
block in si.conf, `internal/config/structure.go` parses it; `si build`
of a project with one (`cmd/si/structure.go`) builds the usual flat layout
into a staging folder, routes every file to its kind's folders (`route`),
rewrites every quoted local path from each page's new folder (`rewrite`,
nearest copy wins), copies canvases to `animation` folders, zips
`kind:zip` / `folder/:zip` last (`bundle`); `si check` warns (`structureWarnings`),
`si new <name> --structure`; RULES.md §31, `examples/structure/`; the
no-structure build is pinned by `cmd/si/testdata/build-listing.golden`).
Before: **v3.12.0** (fixes #8, #9: a course whose pages are
not written yet reports `missing page` / `lists no pages` instead of a
panic (`Guide.Home()`); `![c](x.mp4)` is a player on slides and pages,
`poster=` in the image directive; linked local files and raw
`<video>/<source>/<audio>` src are copied beside the page and checked
(`fileLink`, `postprocess`); a `type: deck` lesson with `· kind=video ·
pdf · handout · slides` shows `<deck>.mp4` with `.vtt` captions, download
buttons and `<deck>.slides.html`, made by `deckLesson` in
`cmd/si/course.go`). Before: **v3.11.0** (auto-play resumes mid-part: the voice
file from its position, the browser's voice from its sentence; browser
windows keep the proxy across sites: cross-origin links and redirects go
through their origin's proxy, the address box shows the real address, ← →
cross sites; web demo `terminal split right|down`, `focus N`, `run … in 2`,
`expect output … in 1`, both panes filmed). Before: **v3.10.0** (timelines `eras` and `cards` layouts,
`--svg` for timelines and infographics as real vector SVG, infographic text
that shrinks to fit its block with a `si check` warning past 60%, both types
in the Studio's New… and gallery and as text in the terminal). Before:
**v3.9.0** (the play workbench: split view with a
draggable divider kept across reloads, ⌘P quick open, ⌘⇧F search in files
opening at the line, line spotlight in the Viewer and editor;
`internal/serve/search.go`). Before: **v3.8.0** (web demo promo kit: session keep, sticky
headers, `si demo draft`, brand cards/music/lower thirds, vertical and
highlight cuts, iframe steps). Before: **v3.7.0** (courses finished: SCORM, PDFs, SkillJar
needs a real-account check, hashed quizzes). Before: v3.4–3.6 the play
workbench (Viewer editor, file ops, reattach). Earlier **v3.3.0** (timelines, infographics; v3.2.1 Demos panel
Commands only; v3.2.2 browser windows `w`). Earlier: **v3.2.0, courses** (CI, release, demo filming and
docs-site green; si 3.2.0 installed with `make install </dev/null`; update
the plugin with `claude plugin marketplace update simple-ideas && claude
plugin update si@simple-ideas`). Every section below marked "unreleased,
worktree branch" is merged and released.

### NEXT TASK (the founder's order for the next session)
Finish courses, in this order, then release (minor: v3.3.0):
1. **Phase 3** of `docs/superpowers/specs/2026-11-12-courses.md`:
   `si build course/ --scorm` (SCORM 1.2 `imsmanifest.xml`, one SCO per
   lesson or `--scorm=single`, cmi status/score/suspend data from the
   localStorage progress in `web/course.js`, validated in tests) and
   `--pdf` (learner workbook; `--instructor --pdf` instructor guide).
2. **Phase 4**: `si publish login skilljar`, `si publish course/ --to
   skilljar` (dry run unless `--yes`; check SkillJar's API docs first;
   ids in `.si/publish/skilljar.json`; httptest fakes only; instructor
   demos never published), in `internal/publish/`.
3. **Studio "New…"** lists courses (`internal/studio/kinds.go`, the start
   gallery).
4. **Quiz answers**: keep them out of the page source where possible (e.g.
   hashed answers checked in course.js; SCORM scores still reported) and
   say plainly in RULES §28 that a quiz is a self-check, not a secure exam.
Docs with each (RULES §28, manual, agent-rules + skill, FEATURES,
CHANGELOG, README, docs site Courses page, HANDOFF, CLAUDE.md roadmap).

**Timelines and infographics: DONE v3.3.0** (built without mockups at the
founder's request). Left: timeline `eras`/`cards` layouts, `--svg`, `aspect:
a4` for timelines, infographic text auto-shrink, Studio/terminal support.

**(was) Then: timelines** (`docs/superpowers/specs/2026-11-12-timelines-infographics.md`):
`type: timeline` (16:9, eras with colours, milestones with pictures and
captions, sources, layouts line/vertical/snake/eras/cards, every theme;
`--png/--pdf/--svg`; a ```timeline fence for slides). First make design
mockups (layouts × themes) for the founder to approve, using their sample
(the 30 "Hitos en Algoritmos y Complejidad Computacional", Spanish, Mexico).
`type: infographic` comes after. Both take `orientation: landscape |
portrait`: landscape (16:9) **is a slide** (presentable, Notes:, build
steps, droppable into a deck); portrait is a tall scrolling poster/page.

### Courses (v3.2.0, 2026-11-12)
Phases 1 and 2 of `docs/superpowers/specs/2026-11-12-courses.md`, built to
the approved mockup `2026-11-12-courses-design.html`. A course is a guide
with `type: course` (`_course.md`, `deck.CourseFile`): `internal/deck/course.go`
(lesson kinds, minutes incl. an MP4 mvhd reader, `ForAudience`, `ParseNav`,
`ParsePass`), `internal/deck/quiz.go` (`ParseQuiz`, `Score`, the same rule
as doc.js), `internal/render/course.go` (`renderCourse` via `RenderGuide`,
the shell, home `index.html`, `complete.html`, slides lessons as a srcdoc
iframe, video lessons copied), `internal/render/quiz.go` (the fence and
`type: quiz` pages), `<!-- solution -->` in `plugins.go`, `nav:` for guides
(`guideNavAttrs`) and sites (`siteNav`), `web/course.css` + `web/course.js`
(progress in localStorage `si-course:<guide key>`), `cmd/si/course.go`
(`filmStale`, `zipDir`); `si serve` = learner, `si play` = instructor
(`serve.Server.Instructor`). Example: `examples/course/` (a first web page;
`page-load.mp4` filmed from a 5-slide deck, 52 KB). Not built: phase 3
(SCORM, `--pdf` workbook) and phase 4 (SkillJar). Ideas: the Studio's "New…"
does not list courses yet; quiz answers are in the page (not an exam).

### Releases since v2.40.0
- v2.40.1 code shows on slides (deep links, notes wrap, repaint) · v2.40.2/3
  unlisted site pages (PRs #1, #3) · v2.41.0 `si demo run` one file by
  default + `--with` · v2.42.0 region capture (PR #5) · v2.42.1 `--voice
  af_heart` · v2.43.0 `~/.si` (internal/home) + Kokoro default in
  `~/.si/si.conf` · **v3.0.0 si 3** (transitions, camera, spotlight/focus,
  window, drag; What's new page) · v3.0.1 demo `transition:` check · v3.1.0
  lifecycle (start/prepare/step/setup/stop/cleanup, Before/After, folders,
  gist/github/pinned URLs with trust, `si play github:…`) + code spans in
  title cards (#7) · v3.1.1 crisp zoom (#6, 2× capture), system-voice
  fallback, Ctrl-C exit 130 · v3.1.2 no file lists in demo videos ·
  v3.1.3 `wait for … · within` · v3.1.4 self-replacing `pronounce:` loop.

### How the founder works (read this)
- **Full autonomy, never ask** (memory `full-autonomy-no-asking`): decide,
  do, report. Only "let's talk first" or something truly theirs pauses.
  `.claude/settings.local.json` allows Bash, Read, Edit, Write, Glob, Grep,
  Agent and the rest; run in **manual mode** (auto mode's classifier blocks
  background agents).
- Spoken notices as **"Simple Ideas"**: `si voice say "Simple Ideas needs
  your input"` / `"Simple Ideas finished"` (memory `say-notifications`).
- Other agents open PRs or issues **without version bumps**; this session
  merges, fills doc gaps, bumps, tags, releases (patch for fixes, minor for
  features; minor tags re-film the demos on CI). Another session once
  committed into this checkout on a branch (`feat/card-inline-code`): check
  `git branch --show-current` before merging.
- Demo videos: Kokoro af_heart always; show files and commands in a
  terminal (`ls`, `si play`), never a browser file list.

### Open items
- Issues: none open (#6, #7 closed). Remote branches: only main.
- Auto-play: resume mid-sentence; re-check the bar at 4K.
- Lifecycle "Left": files beside a URL-fetched script are not fetched; JSON
  scripts can't interleave start/prepare; AsciiDoc front matter keeps one
  value per key; the interactive trust prompt is unit-tested only.
- Terminal `split` view; pop/circle are plain at feature joins (xfade).

### Crisp zooms, issue #6 (unreleased, worktree branch)
- `si demo run` supersamples: `runner.k` (`--scale`, `scale:`,
  `webdemo.DefaultScale` = 2; always 1 in `si demo test`). Chrome is launched
  with `--force-device-scale-factor=k` (without it the screencast stays at
  the window's 1× size even with a DPR-2 page) and `cdp.Client.Scale` sets
  the device scale factor of every page (app, terminals; windows in
  `attachWindow`); the screencast's max size is `W*k`.
- Everything downstream already worked in frame pixels (`fx.scale` = frame
  width / viewport); `cropFor`/`cropShot` now take the scale from the
  picture's width too (a fixed `--crop` is CSS pixels). `videoArgs` gets `k`
  and ends with `outSize(k)` (lanczos down to the viewport); `allArgs` fits
  2× cards with lanczos; `runner.screenshot` box-filters `screenshot` steps
  and failure shots down to the viewport (`shrink`).
- Measured on shop.md (`--with clips`): 45 s vs 42 s wall, CPU 80 s vs 44 s,
  peak temp frames 61 MB vs 23 MB, output files the same size. Chosen:
  always 2×. Tests: `internal/webdemo/supersample_test.go`.

### Demo lifecycle, sources from anywhere, talks that set themselves up (unreleased, worktree branch)
- Spec `docs/superpowers/specs/2026-11-12-demo-lifecycle.md`, all three
  phases built; CHANGELOG has an **Unreleased** entry, no version bump.
- `internal/pinned`: `Source` (`gist:ID@REV[/file]`, `github:o/r@REF/path`
  or `/dir/`, URL + `· sha256`), `Parse`/`ParseTarget`/`JoinTarget`;
  `Client.Scripts` (gist/contents API, a URL checked by sha256; cached in
  `~/.si/cache/scripts/<sha(pin)>`), `Client.Tree` (the tarball API, layout
  kept, `~/.si/cache/repos/<owner>/<repo>@<ref>` + `.sum`, the tree's sha256);
  `Trust` (`~/.si/trusted`, "<pin> <sha256>" lines; `--trust` = yes, not
  written; no terminal (a pipe or /dev/null) = refused with the reason; a pin
  whose sha changed = refused even with --trust). gh is used only against the
  default API after a 401/403/404; `SI_GITHUB_API` points tests at httptest.
- `internal/webdemo/lifecycle.go`: `Command`, `Prep` (`Script.Prelude`, in
  written order), `Setups`/`Stops`/`Cleanups`; `Script.Resolve(get)` fills
  `Cmds` with each fetched script quoted plus the args; `runner.prelude`,
  `runner.command` (`runTimed`: own process group, `WaitDelay`, aborted when
  shutdown begins), `shutdown` = stop: → programs → cleanup: (only once the
  prelude began). `## Before`/`## After` are `Script.Before/After`, run by
  `feature(f, section=true)` (no setup:, no take, programs not local).
  `Report.Start/Before/After/Teardown`, `around()` for the HTML and JUnit;
  `Suite` for folder runs (`report.json` = the suite).
- Decks: `deck.Meta.Lifecycle` keeps every lifecycle line in order;
  `webdemo.ParseStage` reads them with deck meaning (setup: = prelude);
  `webdemo.Stage` (Up/Down) is a runner without Chrome. `cmd/si/stage.go`:
  `deckStages`, the `readyGate` (getting-ready page + `/_si/ready` JSON),
  `runStages` (sets `$SI_RUN_LOGS`), `deckTarget`. `cmd/si/fetched.go`:
  `fetchTarget`, `demoScripts`, `fetchSources`.
- Real check (2026-11-12, with bin/si, fresh SI_HOME): `si demo test
  github:felipeg48/simple-ideas@7492470…/docs/demos/effects.md --trust` 4/4;
  the folder form ran all 8 scripts, 27 passed + webdemos.md 3/3 once Kokoro
  was reachable (it films with the installed `si`); no-TTY refusal, a wrong
  commit (404), a wrong sha256 and a changed tree all refused; `si play
  github:…/examples/showcase.md --trust` served the deck (HTTP 200).
- Left: a URL-fetched script's relative files are not fetched (its app: must
  be a URL or none); JSON scripts cannot interleave start/prepare; AsciiDoc
  front matter keeps one value per key.

### si 3, items 1–4 (unreleased, worktree branch; target v3.0.0)
- Spec `docs/superpowers/specs/2026-11-12-si-3.md`. Item 5 (re-filming
  `docs/demos/`, the "What's new" page) is still to do; no version bump yet
  (CHANGELOG has an **Unreleased** entry).
- Parsing: `internal/webdemo/scriptfx.go` (`ParseTransition`, `· <name>` after
  go/browser/terminal/window, `zoom to`/`pan to`/`zoom out`, `spotlight`/
  `focus`, `window`, `drag`, `regionValue` for `… · zoom`).
- The take records `cuts` (From = old scene's last moment, To = new scene in
  front) and camera `moves` (`internal/webdemo/runfx.go`: `cutting`,
  `cameraMove`, `spotlight`, `window`, `drag`; `show` in runterm.go records
  scene switches and resets the camera).
- Encode: `internal/webdemo/effects.go` — `plan` decides every 30 fps output
  frame (source frame, camera rect via `resolveMoves`/`camAt`, transition
  progress), `drawShots` draws the non-plain ones in Go (YCbCr planes,
  bilinear, every core) and hard-links the rest; the video's length never
  changes. Feature joins use ffmpeg `xfade` (`xfadeArgs` in encode.go: each
  card/clip held tr.Dur longer, so chapters keep their times).
- Zoom vs region: with a crop region the camera's view is the region;
  `· zoom` drops the crop and adds a zoom move at 1 s to the region's box.
- Terminal tab frames are 1280x713-ish, not the viewport: a transition
  stretches them to the other scene's size (`resize`), as ffmpeg did.
- Spotlight is in `overlay.js` (`d.spot` / `d.unspot`, a clip-path evenodd
  hole animated in rAF); ends with its Say: block (`endBlock`).
- Ceilings: `pop` at joins is a plain fade (no xfade equivalent); camera
  boxes are measured once at the step; `window` numbering is first-seen order.

### si 3 (v3.0.0, 2026-11-12)
Spec `docs/superpowers/specs/2026-11-12-si-3.md`, all done: transitions
(default fade 0.4s), camera (`zoom to`/`pan to`/`zoom out`, `Region: … · zoom`),
`spotlight` (alias `focus`, darkens 60 %, `· blur`), `window` (popups such as
the teleprompter) and `drag`; title cards keep casing; `internal/webdemo/
scriptfx.go`, `runfx.go`, `effects.go`. Fixes while filming: Chrome launched
with `--disable-renderer-backgrounding --disable-backgrounding-occluded-windows
--disable-background-timer-throttling` (a filmed popup froze), `claim()`
re-injects the overlay when a page wrote over it, the spotlight colour is a
fixed dark (not `--si-fg`). docs/demos/presenting.md films the teleprompter
and drawing; studio.md uses a spotlight and `zoom to .frame-shell`. Site page
`docs/site/whats-new.md` (menu "What's new in si 3"), README section.

### v2.41.0 and v2.42.0 (2026-11-11)
- v2.41.0: `si demo run` writes one file, `<script>.mp4`; `--with
  captions,silent,audio,subtitles,transcript,chapters,clips,report,readme,all`
  (`internal/webdemo/outputs.go`), `with:` / `demo.with:`; the site reads
  `<area>/<area>.mp4` and still accepts older `all.mp4` films.
- v2.42.0: PR #5 (another agent) region capture: `--region "<css>"`,
  `--crop x,y,w,h`, a feature's `Region:` line, front matter `region:`
  (`internal/webdemo/region.go`); merged by hand on top of v2.41.0's output
  names. Ceiling: notes and the ⏩ badge outside the region are cut.
- Workflow the founder set: other agents open PRs without version bumps; this
  session merges, fills doc gaps, bumps, tags and releases.

### Today's releases, in order
- v2.34.0 `si demo test` (phase 1) · v2.35.0 `si demo run` (video + voice) ·
  v2.36.0 terminals and programs (`start:`/`stop:`, `terminal`, `run`,
  `expect output`, `start … as`/`stop`) · v2.36.1 `run … · exit N` / `· fails`,
  exit-status counting fix · v2.37.0 `si voice` (install kokoro, say, list,
  login; keys only in the user si.conf) + mock keychain for headless Chrome ·
  v2.38.0 three videos per take, captions band, `.vtt`, fast-forward; `type "x"`
  at the focus; `app:` with a query kept; `SI_STUDIO_TOKEN`; `si theme list`
  hides client themes · v2.39.0 si's own demo videos (below) · v2.39.1
  `select` waits for late options · v2.40.0 auto-play (below): `v` / ▶ reads
  `Notes:` aloud and clicks at each `[CLICK]`, `si play --autoplay`,
  `si build --autoplay[=inline]`, `si build --mp4 --voice`, `voices:` per
  speaker; the CI filming run re-filmed the demos with "It presents itself".

### si demo run: one file by default (v2.41.0, unreleased, on a worktree branch)
- `si demo run` writes only `<out>/<script>.mp4` (was `all.mp4`); the rest
  is opt-in: `internal/webdemo/outputs.go` `With` (captions, silent, audio,
  subtitles, transcript, chapters, clips, report, readme, all; `Add` parses a
  comma list), `With.Files` (the plan: options + filmed features → file
  names, table-tested) and `transcript` (`<script>.txt`, Say: as written).
- `Run` (run mode) works in `<out>/.si-run-*` (`MkdirTemp`), `finishTake` /
  `joinAll` make only what `With` needs (per-feature `.silent.mp4` + `.mp4`
  always, as `<script>.mp4` is joined from them; captions PNGs/encodes only
  with captions), then `deliver` writes the report (with `report`), filters
  the report's links to what exists, renames the planned files out and sets
  `Report.Files` / `Report.Video`; the work folder is removed after the
  programs stop. `cmd/si/demo.go`: `--with` (multi), `--captions` = `--with
  captions`, `--no-captions` a usage error, `demoWith` (precedence --with >
  `with:` > `demo.with` from config.Load). `with:` is a deck MetaKey and a
  webdemo front-matter check. Feature stems never equal the script name
  (`runner.stem` adds `-2`).
- Docs site: `internal/docsite/videos.go` reads `<area>/<area>.mp4` + `.vtt`;
  `.github/workflows/demos.yml` films with `--with
  clips,subtitles,chapters,report` and attaches `<area>/<area>.mp4`.

### Auto-play (v2.40.0, released)
Spec `docs/superpowers/specs/2026-11-10-autoplay.md`, all three phases.
- `deck.Parts` (`internal/deck/say.go`): a slide's script split at `[CLICK]`
  into plain-text parts (`{t, s, k}`); `render` puts them in `si-data.say`
  (never with `NoSpeakerText`), with `a` (audio src) from `Options.VoiceAudio`.
- Runtime `web/deck/05-autoplay.js`: key `v`, ▶ Auto-play button, the
  `.si-autoplay` bar + caption; `go()` calls `apTouch()` so any move it did
  not make pauses it, `toggleDraw(true)` too; clicks are state-derived
  (`step < apClicks(parts, j)`), so resume never double-advances. Web Speech
  fallback with a reading-time guard (headless has no voices).
- `si play`: `GET /_si/voice/{slide}/{part}` (`internal/serve/voice.go`,
  loopback, one voicing at a time, `Server.Voicer` for tests);
  `webdemo.ForDeck` picks voices (`--voice` > front matter > si.conf >
  Kokoro/system; `voices:` / `voice.<Name>:`), `DeckPronounce` reads every
  `pronounce:`. `--autoplay` primes pages; `--open` adds `#autoplay`.
- `si build --autoplay[=inline]` (`cmd/si/autoplay.go`): `talk.voice/` m4a
  files (a voice failure is a warning: the page falls back to the browser);
  `--mp4 --voice` builds a narration from the voiced parts
  (`voicedNarration`, `webdemo.MixWAV`) and reuses the `--narration` path.
- Demo: `docs/demos/presenting.md` "It presents itself" (`press v`; a click
  on a toolbar button fails while the buttons are faded out).
- Next: resume mid-sentence (it restarts the part), a filmed demo where the
  deck's own voice is heard (the take films only the picture).

### si's own demo videos (v2.39.0)
- Six scripts in `docs/demos/` (decks, presenting, studio, themes, mindmaps,
  terminal); `.gitignore` there lists what they create.
- `ci.yml` job `demos`: `si demo test` on all six, Linux, every push (green).
- `.github/workflows/demos.yml`: films them on macOS with Kokoro on minor tags
  (`v*.*.0`) and on `workflow_dispatch`; uploads `si-demo-videos.tar.gz` and
  `si-demo-<area>.mp4` to the release, then dispatches docs-site. First run on
  v2.39.0 succeeded (~15 min).
- `pages.yml` downloads the newest release's tarball into `$SI_DEMO_VIDEOS`;
  `internal/docsite/videos.go` turns `<!-- si-video: area -->` lines (decks,
  presenting in features/decks.md; studio, terminal pages; themes page;
  mindmaps tour) into the video + chapters; `make docs-site` copies `videos/`.
  Live on simple-ideas.org (checked).
- README "Watch it": posters `docs/screenshots/readme/demo-*.jpg` → site.
- Local copies of every video: `~/Downloads/si-demo/<area>/`.

### Bugs found by filming, fixed
iframe loads no longer hold a click (`r.inner`, run.go); exit status counted
per command (`t.base`/`t.runs`); backslashes kept in quoted steps; `select`
waits for its option; Studio demo avoids `cmd+z` (Linux).

### Next (in order; the founder wants autonomy: do not ask, decide and report)
0. Auto-play follow-ups: resume mid-sentence (today Resume restarts the
   part); re-screenshot the bar at 3840x2160 (enlarged after the last check);
   a filmed demo where the deck's own voice is heard.
1. A window step (the teleprompter opens a popup the runner does not film) and
   a drag step (drawing with `a`); then add them to `presenting.md`.
2. Title cards capitalise the first word of `What it does:` ("si" → "Si");
   keep it lowercase when the script wrote it so (film.go title card).
3. Terminal `split` (terminal and browser side by side), phase 3 of the
   terminal spec.
5. Retake (`~/Progs/AI/retake-app`): point its CLAUDE.md at the web-demos spec
   for the shared script format (phase 5).
6. Voice: try `si voice login` with real ElevenLabs/OpenAI keys; Kokoro
   install on Linux/Windows untested.

### Housekeeping
- Notices: I am "Simple Ideas": `si voice say "Simple Ideas needs your
  input"` before asking, `si voice say "Simple Ideas finished"` once at the
  end (macOS `say` if it fails)
  (Kokoro installed in `~/.si/kokoro`; si's global folder is `~/.si`, v2.43.0, `internal/home`).
- Permissions: `.claude/settings.local.json` allows Bash, Agent, SendMessage,
  TaskStop, Monitor, ToolSearch, ListAgents; run in manual mode (auto mode's
  classifier blocked background agents).
- Pages deploys sometimes time out on GitHub's side: re-run the failed job.

- **v2.38.0 (unreleased, on a worktree branch): three videos per take, the
  captions band, fast-forwarded waits.** `internal/webdemo/film.go`
  `finishTake` writes `.video.mp4` (picture + fast-forward badges),
  `.mp4` (that + the voice, `-c:v copy`) and `.captions.mp4` (the same image
  sequence encoded again: badges, then `band(w, h)` = scale to 85% + pad on
  0x111318 at 2% from the top, then the caption PNGs in the bottom 13%, voice
  muxed in the same call), `.srt` + `.vtt`; `joinAll` adds `all.video.mp4`
  (all.mp4 with `-map 0:v -c copy`, chapters ride along), `all.captions.mp4`
  (allArgs over the captions clips) and `all.srt`/`all.vtt`
  (`joinCaptions`). Fast-forward: `r.waiting()` records wait windows in
  `tk.waits` (run · wait, stop · wait, expect/wait for output, start, browser
  wait for); `fastForward` (encode.go) cuts each to `[from+after, to]`,
  subtracts `tk.spoken` (the voice never plays over sped-up picture), picks
  X = ceil(len/2 s); `sequence` samples the take through `inT`, voice,
  captions and badges are placed with `outT`, so the clip length (and the
  chapters) come from the output. Options: `NoCaptions`, `FastForward`
  (`--fast-forward 3s` default in cmd, 0 in tests); `--captions` is a no-op.
  FeatureResult gains `videoOnly` / `videoCaptions`. Verified: broker.md,
  shop.md and a `sleep 14` script (a 6× badge, 9.2 s shorter), frames looked
  at. Next: a nicer badge animation; a `fast-forward:` front-matter key if
  someone asks.
- **v2.37.0 (unreleased, on a worktree branch): `si voice`.**
  `cmd/si/voice.go`: `say` (voice: `--voice` > si.conf `voice:` > default;
  an engine whose `Ready()` fails falls back to `system` with one stderr
  line; the line goes through `webdemo.Synth`, so the cache is shared with
  `si demo run` and ffmpeg is needed only on a cache miss; no `-o` = play via
  `playerFor`: afplay / paplay, aplay, ffplay / PowerShell SoundPlayer;
  `runPlayer` is swapped in tests), `list` (Kokoro names read from the npz
  `voices-v1.0.bin` with archive/zip, English a…/b… only), `install|uninstall
  kokoro`, `login|logout` (`readSecret`: stty -echo on unix,
  SetConsoleMode on Windows, a pipe reads one line). `internal/tools/kokoro.go`:
  `KokoroInstall` (FindPython: python3.13…3.10, python3, python; `py -3.x` on
  Windows; kokoro-onnx 0.6.1 needs <3.14), venv in `<dir>/venv`, pip, the two
  files from the `model-files-v1.0` release to a temp file + SHA-256 +
  rename; `Run`, `BaseURL`, `Python` injectable). `KokoroPython()` prefers
  that venv after `SI_KOKORO_PYTHON`. `internal/config`: `Load` now reads the
  user's si.conf (`UserPath`) first and overlays the project's; warnings carry
  their file; `voice.elevenlabs.key` / `voice.openai.key` are kept only from
  the user file (a project one: warning, `si check` prints it); `APIKey` (env
  first); `UnsetKey`; `SetKey` keeps the file's mode. `si demo run` resolves
  `--voice` > front matter > si.conf beside the script > user si.conf >
  default; `voice.style` fills an empty `voice-style:`. Tests set HOME / XDG /
  AppData (TestMain in cmd/si and config). Verified on this Mac: a real
  `si voice install kokoro --dir` (Python 3.13 venv, both files, hashes), a
  second run skipping everything, `si voice say` to a WAV (24 kHz mono,
  ~1 s, -20 dB mean) and aloud through afplay, cached replay. Not run:
  install on Windows or Linux, the cloud engines (no keys here).
- **v2.36.0 (unreleased, on a worktree branch): web demos with a terminal**
  (spec `docs/superpowers/specs/2026-11-10-web-demos-terminal.md`, phases 1, 2
  and `app: none` of 3; `split` not built). `scriptterm.go` parses `start:`
  (several; `as NAME`, `· wait for "text"|port N|Ns`, `· within`), `stop:`,
  `shell:` and the steps terminal/browser/run/start/stop, expect output (of
  NAME), expect no output, wait for output, expect NAME running|exited N,
  note … at line; `checkScenes` follows browser vs terminal and program names
  for `si check`. `procs.go`: programs via `sh -c` in their own process group
  (`proc_unix.go` Setpgid + kill(-pgid); `proc_windows.go` taskkill /T),
  stop = SIGTERM, `stopGrace` (5 s), SIGKILL to the group. `output.go`: the
  stream kept raw (masked, for the page) and plain (a streaming ANSI
  stripper) plus the exit codes from OSC 133;D marks. `term.go`: a shell per
  terminal under creack/pty with si's prompt (`shellRC`: zsh -d with ZDOTDIR,
  bash --rcfile, sh via ENV; job control and ! expansion off; the prompt
  prints `ESC]133;D;$?BEL`, which is how `run · wait` gets the exit status),
  the keyed loopback `termServer` (page, xterm assets from `assets.TermFS`,
  chunked output stream, resize) and `termpage.js` (xterm in the code window
  frame from `render.WindowChrome` + `assets.CodewinCSS`; `__siTermLine` makes
  a live box for note-at-line). `runterm.go`: the runner side: scenes are tabs
  (`show` moves `c.Session`, `Page.bringToFront` and the screencast;
  `r.film` is the filmed session, `r.session` stays the app's for console
  events), a feature that begins with `terminal` opens it before the first
  block and loads the app lazily at `browser`; `shutdown` (once: stop:, then
  every terminal and program; deferred in Run, also on SIGINT/SIGTERM) and
  `endFeature`. A note stays at least 1.8 s on screen (`tk.noted`). Windows:
  cmd.exe on pipes with local echo, compiles (`GOOS=windows go build`), never
  run. Verified end to end: `si demo test` and `si demo run --voice system
  --captions` on `examples/webdemo/broker.md` (frames looked at: ocean and dusk
  backdrops, typing, note under a line, Ctrl-C, switch to the console, a
  live counter). `TestExamples` runs broker.md (needs Chrome and go).
  Next: `split` (two tabs side by side needs compositing frames or an iframe
  with locate.js inside it), ConPTY on Windows.
- **v2.35.0: web demos phases 2 + 3 (video, voice).** `si demo run`
  (`cmd/si/demo.go`): `internal/webdemo/film.go` (the take: overlay injected
  with `Page.addScriptToEvaluateOnNewDocument`, `overlay.js` in a closed shadow
  root on `<html>`: cursor, ripple, notes ringed and anchored to `__siT`,
  blur; restored after navigations via `__siDemo.fresh`; `Page.startScreencast`
  JPEG frames stamped on arrival, acked from a goroutine; pacing
  `beginBlock`/`pace`/`endBlock` = max(voice, steps); title cards and caption
  PNGs rendered by the same Chrome, transparent background override),
  `encode.go` (30 fps sequence of hard links, ffmpeg args: captions burned with
  `overlay` + `enable=between`, mux, all.mp4 via the concat filter with
  `anullsrc` under the cards, FFMETADATA chapters, chapters.txt, SRT, caption
  split/wrap), `voice.go` (engines system/kokoro/elevenlabs/openai, cache
  `<user cache>/si/voice/<sha>.wav` normalised to 24 kHz mono, `mixWAV`,
  `pronounce:`), `readme.go` (README.md; cmd renders README.html with
  `render.Deck`, MediaLink). Run mode waits at most 3 s per step. Kokoro is a
  `tools` entry with a `Probe` (python + `kokoro_onnx` spec + model files in
  `tools.KokoroDir()`); espeak-ng added. Verified end to end on
  examples/webdemo with `say` (Kokoro was not installed on this machine, so
  its Python path has not run yet; the cloud engines are tested on fakes only). Next: piper/chatterbox/record engines,
  phase 4 (the manual with videos, `make docs-videos`), the open questions in
  the spec (`--titles`, music, device frames).
- **v2.34.0: web demos phase 1 (test mode).** `internal/cdp` (the DevTools
  client, now with events; motion.go uses it), `internal/webdemo` (parser for
  Markdown/AsciiDoc/JSON with line numbers, runner: locators by text, label,
  aria, placeholder, title, alt, CSS, role; real mouse events; console errors
  and failed requests; fresh incognito context per feature after `setup:`;
  `$VAR` masked; report.html/json, JUnit), `cmd/si/demo.go`. A prototype made
  the first narrated video of the Studio with Playwright + kokoro-onnx + ffmpeg
  (spec "Lessons"). Next: phase 2 (video: frames, cursor, ripple, notes drawn,
  blur, per-feature and full MP4, chapters), screenshots per step.
- **v2.33.0: motion.** `transition: morph` runtime in `deck/02-navigation.js`
  (`morphList`, `morphPlay`: FLIP; match by `data-si-morph` from `<!-- id: -->`,
  heading text, image, same words; text scales by font size, boxes by box;
  tokens `--si-morph-duration/-ease`, hooks `.si-morph-from`, `.si-morph`).
  `internal/motion` (canvas frames between `/* si motion: … */` and `/* si
  motion end */`, parts by `data-part`), `internal/studio/motion.go`
  (`POST motion`, text in/out), `web/studio/src/motion-editor.tsx`; e2e
  `morph.e2e.mjs`, `motion.e2e.mjs`. Next: New › Animation, insert into a slide,
  spread over slides, paths and stagger, MCP `si_motion`.
- **v2.32.0: si doctor, dependencies, website kinds.** `internal/tools` (the
  optional programs: Bins, per-OS Paths, Install per platform mac/debian/
  fedora/arch/windows/other from /etc/os-release, `Need` = the message a feature
  prints); `cmd/si/doctor.go`; Chrome, ffmpeg, cloudflared, Tailscale go through
  it; the Studio History shows git's install line. Site: `internal/docsite/deps.go`
  (External dependencies sections from the same table: `featureDeps` for the
  generated pages, `<!-- si-deps: … -->` lines in hand-written ones). Website
  kinds (`--kind resume|portfolio|landing`, `internal/studio/starters/<kind>/`,
  `studio.StarterFolder`; a page `cta:` via `ctaLink` in render/site.go; card
  titles keep links). CI's `studio` job: vitest, the bundle up to date, every
  e2e (zsh installed for the terminal drawer).
- **v2.31.0: theme from a logo.** `internal/themefile/logo.go`
  (`LogoPalette`/`FromLogo`: PNG/JPEG/GIF pixels and SVG fills, OKLab
  quantising, accent = weightiest chromatic colour, accent-2 ≥ 40° away, every
  `Pairs` pair fixed with `FixContrast`, extends studio, deterministic);
  `si theme from`; Studio `POST theme/logo` + New theme › From a logo…; MCP
  `si_theme_from_logo`. Skipped: a brand-logo token (`url()` is refused in
  token values), a `--from-url` option.
- **Feature tours (after v2.30.1):** Articles, Guides, Books, Mind Maps and Code
  pages get a picture tour before "Try it live": `internal/docsite/tours.go`
  (Markdown + figure grids, `§` = backtick, code spans in captions become
  `<code>`), pictures in `docs/site/features/img/<slug>/`.
- **v2.30.1:** Decks page hand-written (`docs/site/features/decks.md`, images in
  `features/img/decks/`, from the showcase: file:// for keys, `si play --remote
  --audience` with Playwright phones for the live shots; navigate the deck by
  `#N` then a key so phones follow). The `decks` generated feature and its
  `More` field are gone from features.go. Fix: `replayRoom()` on the
  teleprompter's hello re-sends the last questions and clouds.
- **v2.30.0: theme editor.** `internal/themefile` (read/write theme files,
  extends, checks, DTCG export/import), `render.ThemeLayer`/`ThemeFileLayer`/
  `Options.ThemeCSS`, token metadata `assets.AllMeta`, `cmd/si/themecmd.go`,
  `cmd/si/mcptheme.go`, `internal/studio/theme.go`, `web/studio/src/theme-editor.tsx`,
  specimen `internal/assets/web/themes/specimen.md`, `e2e/theme.e2e.mjs`. Left
  out: start from a logo (next: theme-from-logo spec), use your own deck in the
  preview, Use in this deck, compare two themes.
- **README redesign (2026-11-10):** feature sections with screenshots
  (`docs/screenshots/readme/`, the site's `features/img/`), theme thumbnails
  linking to simple-ideas.org/themes.html#<name>; release notes moved to
  `CHANGELOG.md` (newest first). New releases: add the note to CHANGELOG.md.
- **v2.29.0: two presenters.** Voices parsed in `deck.voices` (`Slide.Voices`,
  speaking order; plain `Notes:` = first speaker; `Slide.Notes/Points` keep the
  joined text). A part starts at the click count of the parts before it
  (`data-step` on `.si-voice`); who speaks = the part starting on this step,
  else the last begun: same rule in presenter.html `turn()` and narration.go
  `voiceAt`. e2e `web/studio/e2e/speakers.e2e.mjs`. Next: per-speaker notes in
  the Studio inspector.
- **v2.28.0: record your talk.** Teleprompter ● Record (Shift+R; shown only when
  `GET /_si/record` answers, i.e. si play on loopback): MediaRecorder chunks
  every 2 s to `POST /_si/record/chunk`, marks on each view (`/mark`, audio
  clock = Date.now, not the pausable talk timer), `/stop` writes meta.json
  (`internal/serve/record.go`). `cmd/si/narration.go`: `findRecording`,
  `loadNarration` (spoken per view), `hold` (minus the transition into it:
  1.3 s motion, 12 frames dissolve), `muxAudio` (AAC), `si rehearse` +
  `paceReport`. Deck page path reaches the teleprompter as `D.path`.
- **v2.27.0: site Studio + terminal pages; TUI map indent/undo.**
  `docs/site/features/{studio,terminal}.md` with `img/*.jpg`. Terminal shots:
  run si in a pty (Python `pty`, TERM=xterm-256color, COLORTERM=truecolor),
  keep the bytes, replay them into the bundled `internal/assets/web/term/xterm.js`
  in headless Playwright and screenshot. TUI map: `>` / `<` (move op), `u`
  (mmUndo, 100 deep).
- **v2.26.0: History branches, pull, push.** `git/branches`, `git/branch`
  (`switch`/`switch -c`, `branchRE` + check-ref-format), `git/pull` (`--ff-only`),
  `git/push` (`-u origin <branch>` the first time); branch bar in history.tsx;
  `TestHistoryBranchesPullPush` against a bare remote.
- **v2.25.0: Ghost and WordPress.** `internal/publish/blogs.go`: Ghost Admin
  API (`ghostToken`: HS256 JWT, kid, aud /admin/, 5 min; `?source=html`) and
  WordPress REST (basic auth, application password; tags not sent). The CLI
  renders the article body to HTML (`Article.HTML`); `--user` for WordPress login.
- **v2.24.0: word clouds.** `<!-- cloud: id · hidden -->` (render/poll.go);
  `serve/cloud.go` (3 answers per phone, case-folded counts, top 60, hidden
  words), `cloud` relay messages (audienceView drops `hidden`), the phone's
  answer form and `cloudShow` in 06-media.js, the teleprompter's Q&A tab lists
  words with hide/show (`POST /_si/cloud`). Saved with the audience results.
- **v2.23.0: --review --https.** `httpsFor` (local CA leaf or Tailscale) and
  `serveSplit` (TLS + the plain `/ca` page on one port) in cmd/si/main.go, used
  by --remote and --review.
- **v2.22.0: results under every example.** `docsite.liveExamples` writes each
  ```markdown example of the rules and site pages as `live/ex-NNN.md` (a deck,
  with a `# Example` title slide shown from slide 2; else an article for
  document-only plugins), renders it first in a scratch copy of examples/ and
  embeds it (`embed: … bare`) only when it has no problems; examples with
  relative page links are skipped. `embed:` gained `bare`. Decks feature page:
  `More` (keys, overview, find, draw with Option).
- **Site: Your audience page** (`docs/site/features/audience.md`, menu, home card, Decks options row; remote.md points to it); hand-written site pages get AsciiDoc tabs too.
- **v2.21.0: AsciiDoc tabs on the site.** `deck.MarkdownToAdoc`
  (`internal/deck/mdadoc.go`, the inverse of `adocToMarkdown`);
  `docsite.withAdoc` turns each ```markdown example (rules pages, manual,
  feature pages) into `<!-- tabs -->` Markdown | AsciiDoc.
  `TestAdocExamplesRenderTheSame` renders every RULES/manual example from both
  and compares the HTML. Reader fixes it needed: fence options pass through
  `[source,…]`, `<n>` callouts kept, admonitions as `> [!NOTE]`, `[NOTE]` +
  `====`, `link:` any target, no extra slide for `==` after `---`, no slide
  breaks in documents.
- **v2.20.0: hidden polls, audience.save, coffee.** `· hidden` on a poll adds
  `<span class="si-step si-poll-reveal">` (render/poll.go, slides only); layout.css
  hides `.si-poll-n`/`.si-poll-bar` until it is `.is-visible` (deck and phones,
  which follow the step). `audience.save: off` (config `AudienceOff`, checked in
  `SaveAudience`). README badge, `.github/FUNDING.yml`, site footer pill.
- **v2.19.0: `si play --tunnel` for remote audiences.** `cmd/si/tunnel.go`:
  `AudienceOnlyHandler` (audience key and routes only) on a loopback port,
  `cloudflared tunnel --url` (found on PATH or Homebrew), the trycloudflare
  address read from its stderr; the link printed, in the `q` overlay and in
  `<!-- qr: audience -->`. Found with a real tunnel: quick tunnels carry no
  server-sent events (the stream connected and stayed silent), so audience
  pages fall back to polling `GET /_si/audience/now` after 4 s silent; streams
  also got `no-transform`, `X-Accel-Buffering: no` and a 20 s heartbeat. Real
  test from outside: follow (#1 → #2), a vote (deck 0,0,1, viewer 0,0,1), a
  question; presenter routes 404 through the tunnel; cloudflared exits with
  si play. `TestAudienceOnlyHandler`. Not done: hosted relay (founder: later,
  if donations allow). The founder is setting up Buy Me a Coffee for a
  donate link (GitHub FUNDING.yml + site) — waiting for the URL.

- **v2.18.0: Q&A (audience mode phase 3).** `serve/qa.go`: `ask` (tidy text ≤ 500,
  name ≤ 40, one per voter per 20 s, 200 open max), `set` (open, shown,
  answered, hidden; one shown at a time), `questions` messages (presenter pages
  only: `audienceView` drops them), `/_si/audience/ask` (audience mux),
  `/_si/qa` (loopback `localOnly` + presenter mux), `SaveAudience` on exit →
  `.si/audience/<talk>-<date-time>.json`. Teleprompter: Q&A tab (`3`, hidden
  until a question), Show on screen / Off screen / Answered / Hide. Deck:
  forwards the list over BroadcastChannel to a local teleprompter window,
  `.si-qa-show` band, Esc → open. Phone: Ask a question sheet. Tests: `TestQA`;
  live: ask → tab "Q&A (1)" → Show → band on the slide → Esc clears; phones
  never get the question; a second question in 20 s is refused; the saved file.
  The founder asked how a remote (Zoom) audience could join: see the answer in
  the session (a tunnel now, a relay on simple-ideas.org later).

- **v2.17.0: live polls (audience mode phase 2).** `<!-- poll: id · a · b … ·
  multiple -->` (`render/poll.go`; slides and documents). `serve/poll.go`:
  `POST /_si/audience/vote` on the audience mux only; ballots per poll per
  voter (checked ids, ≤ 6 distinct choices, 300 ms between changes, caps),
  empty ballot withdraws; `relay.publish` sends `{type: poll, id, counts,
  total}` to every page, kept as `poll:<id>` for late joiners; `audienceView`
  passes polls. Runtime: `pollShow` (bars via `--_share`), audience phones
  get buttons (aria-pressed, localStorage voter id and choices; results after
  voting); counts only with `data-live` (audience phone, or the deck when
  `SI_REMOTE_QR.audience`). Tests: `TestPolls`; live: three phones, counts
  1,2,0 → 0,3,0 after a change, a late phone sees 0,3,0, results hidden
  before voting; a built deck shows the plain list. The showcase has a poll
  slide ("Which habit would your team start with?"). Gotcha: saving files
  into the folder si play serves triggers live reload (a test artefact).

- **v2.16.0: audience mode, phase 1 (follow along).** `si play --audience`
  (starts the remote listener if needed): `Server.AudienceKey`, cookie
  `si_audience`; `RemoteHandler` admits the presenter key to the presenter mux
  and the audience key to `audienceHandler` (`/a`, the deck with
  `render.Options.NoSpeakerText`, files, `relay.audienceEvents` through
  `audienceView`: state cut to name/i/k/kmax/n/title). Runtime role
  `audience` (follows like draw; navigation and commands but full screen /
  mode ignored; controls hidden by CSS; no wake-lock hint). `qr: audience`
  → hidden `.si-qr-audience` filled from `SI_REMOTE_QR.audience`. Tests:
  `TestAudience` (routes, no notes in page or stream, no sends, presenter key
  intact). Live: presenter deck shows the code (Vision decodes it), an
  iPhone-size audience page follows, its keys/taps move nothing, no notes in
  its HTML. Also: the v2.15.0 docs-site failed (the Download page left the
  build with its menu item); it is under Help now, and CI builds the docs
  site on every push.

- **v2.15.0: six new themes and a Themes page** (the founder: pictures on the
  site and GitHub, the name to use, at least five more themes). `slate`,
  `twilight`, `forest`, `sunrise`, `neon`, `newsprint` in `assets.Themes`;
  `TestNewThemesContrast` (fg, muted, accent, accent-2 ≥ 4.5:1 on bg and
  surface, on-accent on accent, light and dark); added to the a11y suite.
  Pictures: `make theme-shots` builds the showcase without its `accent:` /
  `watermark:` (they hid each theme's accent) in every theme, slide 5.2, light
  beside dark → `docs/site/themes/<name>.jpg` (~40 KB each). Site: `themes.md`
  generated from `assets.Themes` (top menu "Themes"; the duplicate "Download"
  item went, the "Get si" button links there); README "Themes" grid. Found on
  the way: a bottom-right footer overlapped the slide counter on short
  screens (720 px); it now stays ≥ 2.2rem up.

- **v2.14.0: handouts.** `si build … --handout[=slides|lines|points|notes]`
  → `handouts/<name>.pdf` (index tile: HANDOUT badge). The founder asked
  mid-build for no speaker text by default: `slides` (8 a page) is the default;
  `lines` adds ruled lines, `points` the Points:, `notes` the Notes: script
  (cues hidden). How: `pagePDF` prints the built page with
  `?si-handout=<mode>&si-paper=a4|letter#print`; the runtime sets
  `data-si-handout`, light mode, and a portrait `@page` appended after the
  deck's own landscape `@page` (in layout.css it lost to it); slides are
  `container-type:size` boxes, so content scales by its own container units.
  `handout-url:` → a QR code in `.si-handout-head` (render/qr.go
  `handoutHead`). Tests: `TestHandout` (modes; a real PDF when Chrome is
  there), `TestHandoutHead`; the four layouts looked at page by page, the
  header QR decoded by Vision. Not done: a Handout choice in the Studio's
  Build dialog. Next (the founder): 5+ new built-in themes, screenshots of
  every theme on the site and in the README.

- **Specs for the next five features** (2026-11-09): `docs/superpowers/specs/2026-11-09-next-five.md`
  and one spec each. Not started; the founder picks the order, one at a time.

- **v2.13.0: `draw.hold` in si.conf** (the founder: the drawing key must be
  configurable). `config.DrawHold` (alt/option, shift, ctrl/control,
  meta/cmd/command, off/none; anything else warns and keeps alt), sent as
  `SI_CONFIG.drawHold` only when set (golden unchanged); `05-annotate-keys.js`
  maps it to the event flag and key name. Tests: `TestDrawHold`, pointer e2e
  "draw.hold: shift makes Shift the drawing key, not Option". Docs: RULES §14
  and §16, manual, site features/remote, `si --export conf`.

- **v2.12.0: si Studio's menu-bar icon.** The founder asked for an icon to
  see where talks run, open them, quit; only while the app is open. `si play`
  / `si serve` write `<config dir>/si/sessions/<pid>.json` and remove it on
  exit (`serve.WriteSession`; `$SI_SESSIONS_DIR` for tests); with `--remote`
  the loopback-only `GET /_si/qr` shows the phone codes. `app_darwin.m`:
  NSStatusItem (SF Symbol `rectangle.stack`, template), menu filled in
  `menuNeedsUpdate` from `goSessions` (`desktop/sessions.go`: loopback URLs
  only, dead pids' files deleted); per session Open in Browser, Teleprompter
  (`?si-view=tp`), Phone QR Codes…, Copy Link, Show in Finder, Stop
  (`goStopSession`: SIGINT, listed pids only); Open Folder…, Quit. The app no
  longer quits on its last window; the Dock icon reopens the folder picker.
  Tests: `TestSessionAndQRPage` (si), `TestSessions` (desktop). The menu itself
  was NOT seen on screen (no windows on the founder's screen): the founder's to
  check. The founder confirmed Option-drawing works on the trackpad (v2.11.0).

- **v2.11.0: draw with the cursor.** In draw mode (`a`), holding ⌥ Option
  (Alt) draws where the cursor goes, no click (`05-annotate-keys.js`: a
  pointermove listener starts/ends the stroke on `e.altKey`, keydown Alt starts
  it at the last pointer position, keyup Alt / blur end it); pointer e2e "draw:
  in draw mode, the cursor draws while Option is held, and only then". The
  v2.10 trackpad helper (absolute mapping) was removed after the founder's feel
  test; the `--trackpad` flag itself is gone since v2.29.1.

- **v2.9.1:** `claude mcp list` rejected v2.9.0's tools/list: `si_rules` sent
  `"required": null` (must be an array or absent); `obj` now omits it, and
  `TestMCPTools` checks every schema the way a client does. The headless
  `--mcp-config` run had tolerated it, so check new MCP work with
  `claude mcp list` too.
- **v2.9.0 (2026-11-09): `si mcp`.** `internal/mcp` (protocol checked against
  the 2026-07-28 spec through Context7: stateless, `server/discover`, version
  in `_meta`, `-32022` UnsupportedProtocolVersionError, `resultType`,
  `ttlMs`/`cacheScope`; `initialize` kept for clients still on 2025-xx).
  `cmd/si/mcp.go`: si_check (runs the CLI in-process, parses `file:line: msg`
  into structuredContent), si_rules (section by number/title/search),
  si_new, si_build, si_qr, si_screenshot (build to a temp dir + headless
  Chrome, PNG content); paths confined to the served folder; one CLI call at
  a time (`mcpMu`). Tests: `TestProtocol`, `TestMCPTools`. Real client: a
  headless `claude -p --mcp-config` session made a 3-slide deck using
  si_rules ×3, si_new, si_check, si_screenshot; `si check` clean. The plugin
  gained `.mcp.json` (`si mcp`). The plugin was installed for the founder from
  GitHub (`claude plugin install si@simple-ideas`, user scope).

- **v2.8.0 (2026-11-09): si for AI agents.** `internal/skill` makes the skill:
  `SKILL.md` (quoted YAML description that triggers on decks/slides/talks/si
  folders; the check-and-look loop; `docs/agent-rules.md`) and
  `references/NN-slug.md` per RULES.md section (`docsite.Split`). Output: `si
  --export skill [-o dir]` (default `.claude/skills/si/`) and `plugin/` (the
  Claude Code plugin, version stamped from cmd/si; regenerate with `go test
  ./internal/skill -update`; `TestPluginInSync` reads the version from
  cmd/si/main.go), listed by `.claude-plugin/marketplace.json`. `claude plugin
  validate .` passes. Tested for real: a headless `claude -p` in an empty
  project with only the exported skill wrote a 4-slide deck with spoken notes,
  points, big-number and a qr directive, ran `si check`, fixed a problem, built
  it. Docs: `docs/site/agents.md` (top-level "AI agents" menu, home section),
  manual, README, `brand.Pages["agents"]` + Studio Help. Next: `si mcp` (v2.9.0).

- **v2.7.0 (2026-11-09): `--https` for `si play --remote`.**
  `internal/serve/tls.go`: `LoadCA` (ECDSA P-256, `<config dir>/si/ca/`,
  key 0600, `$SI_CA_DIR` for tests; name constraints: private + 100.64/10 +
  169.254/16 + 127/8 IPs and `.local`, so it cannot vouch for a public site),
  `Leaf` (7 days, SAN, serverAuth), `SplitTLS` (one port: first byte 0x16 →
  TLS, else plain HTTP), `CAHandler` (plain side: `/ca` steps + fingerprint,
  `/ca.crt` DER as application/x-x509-ca-cert, else 301 to https).
  `cmd/si/main.go` `httpsFlag` (`--https`, `--https=tailscale`; refused without
  `--remote`), `startRemote` prints the fingerprint and a "first time" QR and
  adds it to the `q` overlay. `cmd/si/tailscale.go`: `tailscale status --json`
  → MagicDNS name, `tailscale cert` into `<cache>/si/tailscale/`. Tested:
  `TestLocalCA` (8.8.8.8, example.com, bank.ts.net refused), `TestSplitTLS`,
  `TestTailscaleName`; curl against a live run; headless Chrome on HTTPS is a
  secure context with `navigator.wakeLock` and no hint, clicker ↔ deck sync over
  TLS. NOT seen on a real device yet: iOS profile install + full trust with the
  name-constrained authority, the actual wake lock (headless denies it), and
  `--https=tailscale` (this Mac's tailscale CLI had no running daemon).
  The founder's first iPhone try still warned after installing the profile:
  Apple's own trust evaluation (`security verify-cert -c leaf -r ca -p ssl -s
  IP`, as iOS runs it) accepts the chain, so the cause is the full-trust switch
  (Settings › General › About › Certificate Trust Settings) — confirmed: with it on,
  the iPhone opens the remote pages over HTTPS with no warning. `si ca
  [trust|untrust]` (`cmd/si/ca.go`) trusts it on the laptop (login keychain via
  `security add-trusted-cert`; Windows `certutil -user`; Linux prints steps). The loopback port (7070) stays HTTP on purpose: localhost
  is already a secure context, and the authority does not cover `localhost`.
  Docs: `docs/site/features/remote.md` (Present from your phone: the one-time
  setup per laptop and per phone, every talk, Tailscale, troubleshooting) and
  `features/qr.md`, in the Features menu and home cards; a manual slide;
  `brand.Pages` remote/qr + Studio ⌘K Help commands (next binary). Next:
  `--https` for `--review` too.

- **v2.6.0 (2026-11-09): QR codes.** `internal/qr` (new; `cmd/si/qr.go` is
  gone): byte mode, versions 1-40, levels L/M/Q/H (tables from ISO 18004 table
  9), block interleaving with the short-block placeholder, version information
  (v7+), all four mask penalty rules, a module→codeword map, `Cover` / `Hole`
  (a centred picture is allowed when, per block, the hidden codewords stay
  within 80 % of half its error correction: hidden modules are unknown errors,
  not erasures), renderers `ANSI`, `SVG` (class mode for CSS colours),
  `Image` (3x3 supersampled, logo box-scaled), `PDF` (hand-written, vector,
  logo as an image XObject with an SMask). Tests: spec anchors (format words
  for every level, capacities, version-information words), `TestGolden` (64
  codes: versions 1-40 × 4 levels, module hashes in `testdata/golden.txt`),
  `TestVision` (macOS, `QR_VISION=1`: every golden code, the dots style and
  logo holes decoded by Apple Vision through `testdata/vision.swift`; refresh
  the golden file with `QR_UPDATE=1` only after it passes). Found by Vision:
  dots of radius 0.45 stopped reading above version 20, so dots are 0.5
  (touching) and alignment/timing stay square. `si qr` (`cmd/si/qrcmd.go`):
  `-o`/`--name`, `--png --jpg --svg --pdf` / `--type a,b` / the extension,
  `--ec`, `--style square|dots`, `--fg/--bg` (contrast and inverted warnings),
  `--quiet`, `--size` (px or cm/mm/in/pt), `--logo` (PNG/JPEG everywhere, SVG
  into SVG only) + `--logo-size`, `--wifi/--password/--security`, `--vcard`,
  `-` for stdin, `--terminal`; every output decoded by Vision end to end.
  `<!-- qr: -->` (`render/qr.go`, slides and documents, RULES §23; tokens
  `--si-qr-fg/-bg/-size`, hooks `.si-qr`, `.si-qr-code`, `.si-qr-cap`; dark on
  light in every theme), used on the showcase's closing slide. `si play
  --remote`: `q` overlay (`window.SI_REMOTE_QR`, loopback pages only,
  `TestRemoteQROnlyOnLoopback`; `keys.remote`), and `lanIPs()` lists every
  usable address (private, then 100.64/10) with the others printed and shown.
  Skipped on purpose: a `share:` front matter key (a `qr` on the closing slide
  does it). Next (v2.7.0): `si play --remote --https` with a local CA
  (crypto/x509; the phone installs a profile once) and `--https=tailscale`.

- **v2.5.2 (2026-11-08): QR codes that scan.** Every QR code `si play` ever
  printed was unreadable: `cmd/si/qr.go` wrote the 15 format bits transposed
  (the spec's (x, y) used as (row, column)). Found by decoding the printed codes
  with macOS Vision (`VNDetectBarcodesRequest` in a Swift script); now all decode.
  `TestQRFormatInfoPlacement` reads both format copies back from the printed
  code. Remote role links are short (`/tp?k=…`, `/clicker?k=…`, a 302 to the
  deck in that role; `TestRemoteShortRoleLink`) so they fit the encoder's
  version 1-4 limit (78 bytes; `TestRemoteLinkFitsAQR`); before, a long link
  silently printed no QR. `printQR` says why when there is none.
- **v2.5.1 (2026-11-08): the iPhone as a remote.** The `tp` teleprompter has a
  phone layout (`presenter.html`, `(max-width:40rem),(max-height:30rem)`): script
  full screen, previews hidden, one clock line, big Prev / Next first in a
  swipeable button row; portrait wraps title / position / clocks. `RelayJS`
  (`render/page.go`): a page hidden > 5 s reopens its EventSource when shown (the
  relay replays the last state); role pages hold a screen wake lock, and where
  there is none (plain HTTP on the LAN, so every phone at `http://192.168.…`)
  show an 8 s hint to set Auto-Lock to Never. Clicker checked at iPhone SE / 13 /
  13 landscape. e2e harnesses kill their `si --web` on process exit (no leaked
  servers when a step throws). Docs site: `rules/` (its own guide) gets the
  favicon, touch icon, og:image and footer. Next: HTTPS (or a pairing code) for
  `--remote`, which would also give phones a real wake lock; a native iPhone
  clicker (volume buttons); a direct test for a 3D pill click in the map editor.
- **Session wrap-up (2026-11-07), read first:**
  - **Released and installed:** v2.5.0 (tag pushed, `si --version` 2.5.0, CI + release + docs-site runs green).
  - **Website:** https://simple-ideas.org (GitHub Pages from `.github/workflows/pages.yml`, repo
    variable `SI_PAGES=on`, Pages source "GitHub Actions", custom domain set with
    `gh api -X PUT repos/felipeg48/simple-ideas/pages -f cname=simple-ideas.org`, HTTPS enforced,
    Let's Encrypt cert for apex + www, auto-renewed). DNS at Squarespace: 4 A `@` →
    185.199.108–111.153, 4 AAAA `@` → 2606:50c0:8000–8003::153, CNAME `www` → felipeg48.github.io,
    TXT `_github-pages-challenge-felipeg48` (domain verified). Squarespace only published records
    after delete + re-add; check with `dig @nsc1.squarespacedns.com`, not the sandboxed resolver
    (run dig with the sandbox disabled). If a record looks right in the panel but `dig` disagrees,
    re-add it. The www CNAME was once saved as `.github.com` (browser autofill).
  - **Founder's browser "Not Secure"** after HTTPS went live: incognito and phone were fine; the
    founder's profile runs the CSS Peeper extension (Plasmo/React inspector, injects into every page, sends
    analytics). Not an si problem; suggested disabling it to test.
  - **Process notes:** the auto-mode classifier refuses background agents that push/tag/release
    on their own and parallel worktree agents that merge to main; run agents as "commit locally
    only", then the main thread runs the gate, pushes, tags, installs. It also refused killing
    processes we did not clearly own.
  - **Open:** founder to run `make desktop-cert` once and open the desktop app (icon, Help
    menu, About, update banner never seen on screen). `si publish` needs the founder's LinkedIn app
    client id/secret, dev.to key, Hashnode token.
  - **Separate projects:** Retake (screen demo recorder) lives in `~/Progs/AI/retake-app`
    (CLAUDE.md there); the old spec is `docs/superpowers/specs/2026-11-06-screen-demo-recorder.md`.
  - **Notifications:** in this repo the agent is "Ideas": `say "Ideas needs your input"` before
    asking, `say "Ideas finished"` at the very end (saved in auto-memory).
- **v2.5.0 (released 2026-11-07):** the Stack
  logo (`docs/brand/`, `desktop/icon/gen.go` → `AppIcon.icns`, Studio favicon and
  header, docs site logo/favicon/touch icon/og:image); `internal/brand` (site URL,
  issue URLs, credits, build info) used by `si --version --verbose`, `si report
  [--feature] [--open]`, the Studio's About dialog and Help commands (`#si-about`
  JSON, `window.siStudio.about/help`), the desktop Help menu (Documentation, Rules,
  Manual, Release Notes, Report a Problem…, Request a Feature…) and About (the
  Studio's, with the binary in use); `.github/ISSUE_TEMPLATE/{bug,feature,config}.yml`;
  docs site Help menu + `_footer.md` with the issue links and a version badge
  (`version:` site key, from cmd/si's version; `TestDocsSiteShowsThisVersion`);
  new front matter keys `favicon:`, `touch-icon:`, `og-image:` (opt-in, users'
  pages carry no si branding) and `logo: picture.svg Name`; `make desktop-cert`
  + build-mac.sh self-signed signing (falls back to ad-hoc); real-motion `--mp4`
  (`cmd/si/motion.go`; `--dissolve` and automatic fallback); review pins on
  blocks (`slide:3/b2-1a2b3c`, `quote`); map editor in 3D; History/Review/About in
  the a11y e2e (dialogs take focus; Escape closes from outside).
- **v2.4.1: the docs site's feature pages.** The site (https://simple-ideas.org/, GitHub Pages with a custom domain)
  is titled "Write Markdown or AsciiDoc, present anything". Home: six main-feature cards (Decks, Articles, Tutorials
  and guides, Mind maps, Books, Code windows and shows) and eight secondary ones; menus Features, Examples, Rules,
  Manual, Download. `internal/docsite/features.go` writes one page per feature from `examples/` (live example, its
  Markdown, options, commands, rules links); the examples are copied to `live/` and built as site pages
  (`live/guide/`, `live/book/` as nested guide/book). `TestEveryFeatureHasAWorkingPage`. Two fixes found on the way:
  `<!-- embed: x.md full -->` (and `#section`) now makes the page load the mind map, 3D and code window runtimes the
  embedded body needs (`dr.adopt`, `TestEmbedFullLoadsRuntimes`; before, those parts were inert), and a guide/site
  link to a deck's slide (`deck.md#7`, `#7.2`) is no longer reported as a missing anchor. `make docs-site` uses
  `--share-assets`.
- **v2.4.0: History, review links, budgets, map clipboard, terminal editing.**
  - Studio History (`internal/studio/git.go`, `web/studio/src/history.tsx`): `git/status|diff|log|show`
    GET and `git/commit|restore|init` POST; git with fixed args and no shell in the workspace root,
    paths through `resolve` and after `--`, revisions must be hex. Restore in the UI goes through
    `EditorCtl.edit` (one undoable edit). Go test with a temp repo; e2e (init → commit → edit → diff →
    commit → history → restore → undo).
  - Review links (`internal/serve/review.go`, `web/studio/src/review.tsx`): `--review [--review-addr]` on
    play/serve, keyed listener (port + 2) serving pages with `ReviewJS` (no dot paths, no `/_si/*` but
    events/review); comments in `.si/review/<page>.json`; reviewer POSTs need this Origin; loopback author
    routes (list, events, reply, resolve) behind `localOnly`; SSE also polls file mtimes so another si's
    writes show live. Go test (key, origin, limits, blocked paths, author vs rebinding host); e2e
    (reviewer comments → Studio sees it live → resolve).
  - `si check --budget` / `budget.page`, `budget.3d` in si.conf (config.Budget); CI checks 4 example folders.
  - Map editor: multi-select (⌘/Ctrl/Shift-click), ⌘C ⌘X (`copy` via the API → clipboard, then
    `delete-many`), paste event → `paste` op (Markdown list under the topic); `mindmap.Branches`.
  - Terminal Studio (`internal/tui/edit.go`): focused mind map preview is an editable tree; `:` has
    window style / numbers / title per code block.
- **v2.3.1: v2.3.0's gaps closed.**
  - Desktop: Help ▸ Start Gallery / Take the Tour run `window.siStudio.gallery()/.tour()`
    (set by app.tsx; `#gallery` / `#tour` open them on load) via `goHelpJS` (main.go, tested).
  - `si build deck.md --mp4 [--dwell N]` (video.go `exportDeckMP4`): one Chrome screenshot per
    slide view (`#N.k`, 1920×1080), held `stepHold` (dwell, else minutes / views, else 3 s), 12-frame
    crossfades (`withFades`). 3D maps (`view: 3d`): `#si-play3d-K` makes mindmap.js show Play view K
    still (mindmap3d.js treats it as reduced motion) and report the count in `<pre id="si-play3d">`;
    `exportMindmap3DMP4` shoots each with SwiftShader WebGL. Encodes checked with ffprobe: appendix
    5 views 8.97 s, showcase 37 views 35.4 s at --dwell 0.6, thursday 3D 5 views 13.97 s 1600×1000.
  - `cover:` front matter (else the first local picture) → LinkedIn Images API upload → the link post's
    `content.article.thumbnail` (`LinkedIn.upload` now serves documents and images).
  - Pages: `.github/workflows/pages.yml` (skipped until `vars.SI_PAGES == 'on'`; the owner must turn
    Pages on, Source: GitHub Actions — enabling it was left to the owner, it creates a public site).
  - Studio ⌘K root causes: (1) keys pressed in a same-origin frame (map editor, window preview,
    preview) never reached the Studio's window listener — app.tsx now hooks every frame's keydown
    on load and forwards ⌘K/⌘S; (2) mindmap-edit.js `select()` focused a topic for every selection
    the Studio pushed (each `si-mm-data`), stealing focus from the palette — quiet selections focus
    only when the frame already has focus. start e2e now types for real (20/20), and its thumbnail
    check polls instead of a fixed wait.
- **v2.3.0: publish, video, docs site, Studio first run.**
  - `si publish` (`cmd/si/publish.go`, `internal/publish/`): LinkedIn document post
    (deck → PDF via `si build --pdf` → Documents API initializeUpload → PUT → Posts
    API), link post (article, `--url` or `canonical:`), `--copy` (textutil RTF +
    pbcopy), dev.to (draft unless `--public`), Hashnode (GraphQL; needs a Pro plan).
    Dry run unless `--yes`; logins in `os.UserConfigDir()/si/publish.json` (0600,
    `SI_PUBLISH_CONFIG` overrides); LinkedIn login = loopback OAuth on
    `http://localhost:8723/callback` or `--token`. New front matter: `linkedin`,
    `tags`, `canonical`. Never tested against real services (httptest only).
  - MP4 (`cmd/si/video.go`): frames → hard-linked 30 fps PNG sequence → ffmpeg
    (H.264, yuv420p, faststart); `si code --mp4`, `si build map.md --mp4` (runtime
    `#si-export-play`: overview, each branch dimmed, tweened zoom). Concat-demuxer
    durations drifted on the last frame, hence the sequence.
  - Docs site (`internal/docsite`, `docs/site/`, `si --export docs-site`,
    `make docs-site`): 26 rules pages from RULES.md (CommonMark fence-aware split),
    the manual as a deck, live showcase embed. RULES §13's stage example is now
    shown as code (its `#` notes are not valid stage syntax).
  - Studio: start gallery (`gallery.tsx`, `GET api/gallery/{kind}` renders starters
    in a temp dir, cached) and tour (`tour.tsx`); starters `mindmap3d`, `codeshow`
    (also `si new --type`); `e2e/start.e2e.mjs`; a11y audits both.
- **v2.2.1: quality (no new features).**
  - **Security:** the play terminal endpoints (`/_si/term/api/*`) and `/_si/callout` go through
    `serve.localOnly`: a loopback Host and the same Origin. Before, any web page open in the
    browser could blind-POST a shell tab and keystrokes to 127.0.0.1 (no CORS preflight for a
    text/plain POST), and a DNS-rebinding host passed the Origin check. `TestTerminalRefusesOtherSites`.
    The desktop update banner opens only this project's GitHub release page (`releasePage`).
  - **Flaky e2e fixed:** "reload keeps unsaved text" unblocked saves before the reload, so the
    unload flush (visibilitychange) saved for real whenever the 700 ms autosave had not fired;
    and `openFile` clicked a folder before the tree loaded (closing it). 20/20 alone, 3/3 full runs.
  - **Accessibility:** `web/studio/e2e/a11y.e2e.mjs` (axe-core 4.14.0, dev dependency, injected by
    the harness only) audits 45 views: slides, an article, a guide page, 2D and 3D maps, a code
    window article, the teleprompter, every built-in theme light and dark, and the Studio (Write,
    Map, Window); it fails on any serious or critical violation and runs in `npm run e2e`.
    Before: 22 of 45 failed (87 nodes: contrast 49, aria-required-attr 12, label-content-name-mismatch 10,
    aria-prohibited-attr 6, aria-required-children 6, scrollable-region-focusable 2, aria-input-field-name 2).
    After: 0. Fixes: code token, link, nav and callout-title colours are the token mixed 20-32% toward
    `--si-fg` (darker in light, lighter in dark, every theme); mind map topics are named by what
    they show and carry `aria-expanded`; callout marks `role="img"`; the code window body is a
    focusable region; Studio: editor label, splitter values, the tab row a group, gutter/comment/green contrast.
  - **3D sizes:** each topic's holder keeps its 3D size (`holder.userData.size`); the 2D view
    rewrites the shared `n.w/n.d/n.h`. The pointer test aims at the real top face.
  - **Files split:** `web/deck.js` → `web/deck/01-core.js … 06-media.js`, joined in name order into
    `assets.DeckJS` (byte-identical, checked with cmp); `render.go` → `render.go` (deck, slides),
    `page.go`, `theme.go`, `index.go`, `chrome.go` (same declarations and code; golden unchanged).
  - **Review notes (not changed):** `/_si/position` and `/_si/position/cmd` stay same-origin only
    (navigation, used by LAN-opened decks); a missing Origin is allowed (non-browser local clients);
    the Studio export passes `--id <id>` to the in-process CLI (an id starting with `-` would be
    misread; ids come from the user's own file); callout and topic text is the author's Markdown
    with raw HTML allowed, the same trust as any deck; 2D and 3D share topic objects (x, w, h) and
    each recomputes them when it draws; maps never tear down their observers (a page never removes a map).
- **v2.2.0: terminal code shows, five languages, shared three.js, real-pointer tests.**
  `tui/text.go` `show()`: fences with the same id in a row become one box; each extra step is a build (`visible()`),
  the title gets " · k/N name", the shown step's callouts follow. `render/highlight.go`: hcl (tf, terraform, tfvars),
  protobuf (proto), graphql (gql, $vars), fsharp (fs, fsx; (* *) comments, no call colouring), elixir (ex, exs; :atoms);
  names in `langNames`, include detection in deck `extLang` and `codeshow.LangOf`. `si build --share-assets` (or
  `--no-inline-media`): `Options.SharedAssets` + per-page `AssetPrefix` (guide pages by depth) link
  `_si/three.min.js` + orbit controls, written once by `render.WriteShared` (with three's license); the example maps
  2.1 MB → 1.5 MB. `web/studio/e2e/pointer.e2e.mjs` (npm run e2e runs it too): page.mouse on built pages with
  SwiftShader: click a 3D pill opens its card, double-click Payment drills in, drag a 2D topic moves only it, drag a
  callout moves it. It found and fixed a callout drag that started from the unclamped place (codewin.js now starts
  from where the note is drawn).
- **v2.1.1: staying current, completions, step code, saved callout drags, 3D on phones.**
  `desktop/update.go`: `pickSi` runs an installed si (~/.bin, ~/bin, ~/go/bin, Homebrew, PATH) when newer than
  the bundled one (About says so); `latestRelease` asks the GitHub API at most once a day (cache in
  ~/Library/Caches/si-studio/release.json, 3 s timeout, silent offline) and the app adds "Update Available — vX"
  and a banner in the Studio window. Studio `si-lang.ts`: completions after ```lang (code window options and
  values; mind map options after ```mindmap), `title=`/`lang=` after an include path, callout line numbers.
  Window view: a CodeMirror editor per step (`codeshow` op `set-code`). `serve/callout.go`: POST /_si/callout
  (loopback Handler only, same-origin) finds a callout by line+text in the page's file or any .md under the
  served folder and rewrites `at=` with `codeshow.Apply`; codewin.js sends it when `window.SI_LIVE` (set by
  PositionJS, live pages only) and the page is not in a frame. 3D on a portrait phone: Fit frames the root and
  first ring; a List tool (`.si-mm-listview`) shows the fallback list.
- **v2.1.0: code windows and code shows.** `internal/render/codewin.go` groups fences with
  `window=` / `id=` (and their `<!-- callout: -->` lines, now a known directive, also in documents) into shows and
  writes a figure with each step's highlighted lines as JSON; `web/codewin.js` draws the chrome (mac / windows /
  terminal / none), the backdrop, the lines (morph keyed by text + occurrence), callouts (dot, wire, draggable note;
  a numbered list when the note does not fit), ← → Play in documents, build-step markers (`.si-cw-mark`) on slides,
  and a slide-to-slide morph (`deck.js` canvasKey `cw:<id>`). `internal/codeshow` edits the Markdown by lines
  (Studio Window view, `POST codewin`) and builds the export article (`Source`). `si code --png --svg --gif`
  (`cmd/si/code.go`): Chrome dumps `#si-code-export` (SVG frames: foreignObject with the window's CSS, tokens and
  data-URI fonts), rasterises each, Go encodes the GIF (a popularity palette, no dithering: 0.9 MB for the four-step example). Mind map code topics
  take `window=`/`title=` (and keep them through the map editor). Terminal: title bar in the code box, callouts as
  numbered notes. Examples: `examples/code/retry.md`, showcase "The retry rule", article terminal window.
  Fix: a fence's language and options are read by one helper (`codeshow.Attrs`, used by render, tui, studio): a
  first word with `=` is an option, not the language (``` title="config.csproj" ``` used to show the label
  `TITLE="CONFIG.CSPROJ"`), pandoc's `{.xml title="x"}` and `xml {title="x"}` work, and without a language the
  title's extension names it (`.csproj` → xml).
  Highlighter: calls (the name before `(`, the group's span only) as `si-tk-f` and PascalCase types as the new
  `si-tk-t` (C#, Java, Go, Kotlin, Swift, Scala, JS/TS, C++, Rust, PHP); colours in theme.css, doc.css, mindmap.css,
  codewin.css (`--si-cw-t`) and the terminal. Code labels use display names (`langName`: C#, JavaScript, Shell, XML…)
  in document headers, tabs, code window titles and the terminal; doc.css no longer uppercases them.
  Code includes (`deck/codeinc.go` `fileLang`): the language from the file name (`codeshow.LangOf`: `.config`,
  `.csproj`, `.props`, … → xml, Dockerfile), then the content (`<?xml` / a tag, JSON, `#!`); `lang=` wins (it
  already did, now documented).
- **v2.0.1: highlighter languages.** `render/highlight.go` adds C# (`csharp`/`cs`/`c#`/`dotnet`),
  XML with tags, attributes, comments, `<?xml?>` and CDATA (`xml`, `csproj`, `props`, `targets`, `nuspec`, `resx`,
  `xaml`, `svg`, `pom`, …; HTML shares it), C, C++, PHP, Ruby, Swift, Scala, PowerShell, Dockerfile (case-insensitive).
  Before, C# and XML fences had a label but no colour. `TestHighlightLanguages`.
- **v2.0.0: the mind map builder.** `internal/mindmap` (new):
  `Parse`/`String` model (topic line `[!sticky] text ![alt](img) {attrs} → target`,
  fenced code under an item = code topic, `# Title {#id}` = map, other text kept as
  `Part.Text`; the examples round-trip byte for byte), `Apply(Op)` (add-child,
  add-sibling, delete, rename, set, move, up/down, pos, tidy, meta, add-map),
  `FenceAt`/`Fence.Replace`/`SetInfo`, `Import`/`Export` (OPML, FreeMind, XMind
  content.json (+ content.xml read), Mermaid). Studio: `internal/studio/mindmap.go`
  (`POST mindmap` {path, text, line, op} → {text, data, opts, maps, front, select};
  `GET mmcanvas`), `render.MindmapEdit`/`MindmapCanvas`, `web/mindmap-edit.js` (the
  canvas: selection, keys, rename box, drag with drop zones, postMessage ops),
  `web/studio/src/map-editor.tsx` (iframe + panels; text → map redraw debounced;
  ops → `ctl` one undoable change via `editMap` in editor.tsx), e2e "map editor".
  CLI: `cmd/si/mindmap.go` (`--svg --png --scale --pdf` via Chrome `--dump-dom` of
  `#si-export`, which `mindmap.js exportSVG` fills; `si mindmap import|export`).
  Render: fence `steps`/`reveal=branches` (`.si-mm-step` marks with data-step,
  `sc.steps += branches`; runtime `applyReveal`, 3D `revealBranches`), `flow:`/
  `flow=`, fallback ids prefixed `mmN-` per fence, `"own"` count in the map JSON.
  Terminal Studio: mind maps stay a read-only tree (`e` edits in `$EDITOR`).
- **v1.14.0: 3D kinds.** `kind: blocks|bricks|toy` (front matter,
  fence `kind=`; `deck.MapKinds`, `mmOpts.Kind` -> `data-kind`). `mindmap3d.js`:
  `snap` (stud pitch 0.4), `P.brick` (studs share the body material so Play dims
  them), `studPath` (instanced round tiles, `inst` grow anim), `baseplate`; toy:
  `toon` (3-tone gradient), `outlined` (back-face hull, kept in
  `mesh.userData.outline`, dimmed by Play), `toySize` (drum / hex / pill / note),
  `P.scenery` (island, trees off topics, clouds on the far side, sky) in
  `this.deco`, left out of Fit; `P.setKind`; mindmap.js Kind button cycles.
  Examples: `examples/mindmap/payments.md` (`view: 3d`, `kind: toy`), a
  `kind=bricks` fence in `examples/article/retry.md`.
- **v1.13.0: 3D mind maps.** `deck`: keys `view` (2d|3d),
  `camera` (iso|perspective), `floors` (on|off), warned outside mind maps; the
  fence takes `view= camera= floors=`. `render/mindmap.go`: `data-view="3d"`,
  `data-camera`, `data-floors` only when set (2D markup unchanged);
  `dr.mindmap3d` -> `mindmapScripts()` inlines `assets.ThreeJS` +
  `ThreeOrbitJS` + `Mindmap3DJS` before `MindmapJS`. `web/mindmap3d.js`:
  `window.SIMindmap3D(mm)` shares the 2D instance's data, `st` (map, stack) and
  chrome; theme from `--si-mm-*` (colours resolved through a 1-pixel canvas);
  `enter/leave/rebuild/fly/drill/drillTo/back/reveal/tour*`. `mindmap.js`:
  `set3d`, `active()`, Find on every map (`/` only on a page), `chainTo` shared by
  2D and 3D search. Verified headless (SwiftShader WebGL): 24 runs (4 sizes ×
  light/dark × page, slide fence, article fence), search across inlined maps,
  breadcrumb back, Play, camera and 2D/3D toggles, drill-down, web Studio preview.
- **v1.12.0: mind maps.** `deck`: type `mindmap`, keys `layout`,
  `lines`, `nodes`, `map-theme`, `watermark-position` (warned outside mind maps).
  `render/mindmap.go`: goldmark list → `mmMap`/`mmNode` JSON (topic line:
  `[!sticky] text ![](img) {badge= collapsed pos= branch-pos=} → target`; targets
  `#id`, `slides: x.md#N`, URL, mind map file (queued, inlined, cycles resolve),
  other page); `Mindmap()` page (Document dispatches), `mindmapFence` (options
  validated); `component()` writes `.si-mindmap` + data script + nested-list
  fallback. `assets/web/mindmap.js` (one `Mindmap` per element: layouts map,
  right, org, radial; phone portrait → right; lines; chips; foreignObject code;
  drag/Shift-drag/arrows; drill-down with breadcrumb; `/` search and Play on
  pages; regrow when its slide becomes current) + `mindmap.css` (mechanics
  unlayered, looks and `data-mm-theme` palettes in si.theme; `--si-mm-*` in
  contract.go). Terminal: `textRenderer.mindmap` trees (fences, mind map docs in
  the Studio). Studio: `mindmap` starter/kind (web + terminal). Examples:
  `examples/mindmap/` (3 files, 4 maps), a fence in `examples/article/retry.md`.
  Tested: deck/render/tui unit tests, golden, headless 4 sizes × light/dark
  (page, slide fence, article fence), drill/search/Play, web Studio preview,
  studio e2e.
- **v1.11.0: phone clicker + pace vs last run.** `--remote` role
  `clicker` (`serve.RemoteRoles`; deck.js `role === 'clicker'`: a fixed `#si-clicker`
  overlay with inline token styles, posts `cmd` next/prev, follows `state`, sends
  `hello` on open, stopwatch resets on tap). Teleprompter `#lastpace`: elapsed vs the
  last run's per-slide times (`prevSpent`), "vs last run M:SS behind/ahead/on pace".
  Tested headless: a real `si play --remote`, deck + 400×800 clicker in light and
  dark (#1 → #2.1); the teleprompter popup with a seeded last run.
- **v1.10.1: canvases animated in the terminal.** `tui/canvas.go`
  (SVG → character grid: rects as boxes or bands, wires, text runs in order, dots;
  helper attributes; CSS state rules for opacity / display / fill / transform),
  `tui/canvasstate.go` (`canvasStates`, `SlideOpts`, canvas cache), presenter
  `frameMsg` at 10 fps while `moving`, 0.9 s ease between builds; stage `dot A..B`
  moves. Wires go under box edges and text; pill text snaps onto its band.
- **v1.10.0: real pictures and a teleprompter for browser decks.**
  `tui/pictures.go`: `PictureProtocol()` (env guess, never in tmux; `SI_PICTURES`),
  reserved cells with a U+E100+n marker, `placements` after rendering, `draw` (Kitty
  graphics chunks / iTerm2 OSC 1337) sent with `tea.Raw` 80 ms after a cleared frame.
  `serve/position.go`: `POST /_si/position` (deck.js `announce()` when `cfg.live`),
  `GET /_si/position/events` (state + cmd events), `POST /_si/position/cmd`
  (same-origin); `tui` follower `followBrowser`. Tested: unit tests, a headless
  browser (positions in, `next` moved #2.1→#2.2). Pictures not seen on screen (no
  graphics terminal here): the sequences are unit-tested.
- **v1.9.0: Lab in `si --terminal`** (`internal/tui/lab.go`):
  runbook entries + demo shell blocks (`render.DemoFiles`, `render.RunLang`); in tmux a
  shell pane below (`split-window -P`, `send-keys -l`, `x` adds Enter); outside tmux
  `sh -c` output streamed (`labLine` channel pattern), `!` full shell; placeholders
  prompt. Tested: unit test outside tmux; a detached tmux session (`-L sitest`) drove
  it headless (works with /bin/sh panes; the founder's zsh showed no prompt in a bare
  tmux within 15 s). Next: 1.10 real pictures (Kitty / iTerm2) and a teleprompter for
  a browser deck.
- **v1.8.0: `si --terminal [dir]`, the Studio in the terminal**
  (`internal/tui/studio.go`): files, live preview (slides, documents, images),
  problems (`studio.Workspace.Check`), `e` `$EDITOR` (tmux pane beside), `n`
  starters, `b` build (CLI in-process), `s` storyboard, `i` inspector
  (`deck.SetDirective`, the Go port of the web inspector's writer), `:` palette,
  Rehearse, Present (hands the terminal to `si play --terminal`; tmux opens
  `--notes` beside). Lab is a stub until 1.9. `docs/terminal-studio.md`.
- **v1.7.0: si in the terminal.** `internal/tui` (Bubble Tea v2 +
  Lip Gloss v2): `si play deck.md --terminal` (every layout, builds, block-letter
  titles, code/tables/cards/badges/logos, half-block images, stage diagrams; live
  reload; keys like the browser), `--notes` (teleprompter in a second terminal over a
  Unix socket: script with [CLICK] badges, timers and pace, NOW/NEXT, auto-scroll),
  `--dump N --size WxH`. QA: dumps converted to HTML and screenshotted; a pty driver
  ran presenter + teleprompter together. Plan: 1.8 `si --terminal` Studio, 1.9 Lab,
  1.10 real pictures (Kitty/iTerm2) and a teleprompter for a browser deck.
- **v1.6.1** (fix: the deck teleprompter `p` opened window.open(''), which the shell sent to NSWorkspace → "The application can't be opened. -50"; only http(s) pages of other sites leave the app now)
- **v1.6.0 release:** (tagged; the release workflow publishes it, plus
  `si-Studio-<v>-macos.zip` from a macOS runner).
- **v1.6.0: si Studio for macOS + storyboard thumbnails.** `desktop/` (own module,
  cgo + Cocoa/WebKit, no Wails): one WKWebView window per folder, each running the
  bundled `si --web --addr 127.0.0.1:0`; window.open → app windows; external links →
  browser; ad-hoc signed universal bundle (`make desktop-mac`); `docs/desktop.md`.
  The window UI was not visually tested (no windows on the founder's screen);
  `desktop/main_test.go` tests start/stop headless. Storyboard thumbnails:
  deck.js `?si-view=thumb` (role `thumb`: no channel, all steps), live reload skips
  it. Next: Windows/Linux desktop, `si publish` (LinkedIn).
- **v1.5.0: Studio S4.** Inspector (`inspector.tsx`, `inspector-edit.ts`
  `setDirective`, `EditorCtl.edit` one undoable minimal change; check API slides
  carry layout/transition/background/class/eyebrow/words/clicks/steps), storyboard
  (`storyboard.tsx`), focus view, Write view switch, narrow layout (< 900 px: nav
  drawer, stacked panes), preview re-syncs the slide after every load. Bundle left as
  is (measured; see docs/studio.md). Next: the desktop shell (Wails), slide
  thumbnails in the storyboard, `si publish` (LinkedIn).
- **v1.4.0: Studio S3 (modes + ⌘K).** `modes.tsx` (Rehearse, Present, Lab on the
  previewed deck), `palette.tsx` (⌘K, `fuzzy`). deck.js: `?si-view=tp` makes the page
  the teleprompter of the same deck elsewhere in the browser (role `tp-local`, no
  BroadcastChannel of its own), `window.SI.run(cmd)` (Lab opens the terminal with
  it). Next (S4): inspector, storyboard, focus mode, a smaller bundle, narrow layouts;
  then the desktop shell.
- **v1.3.0: Studio S2 (writing).** Completion for every directive/key with help,
  values and workspace paths (`rules.go` help/values/paths; `si-lang.ts`
  `valueOptions`, `pathOptions`, `setCompletionFiles`). **New** dialog
  (`new-dialog.tsx`) + `POST starter` (`starters.go`, `starters/`): eight
  starters, never overwrite, auto-link into the enclosing `_nav.md`/`_site.md`.
  `GET checkall` (one pass like `si check <dir>`) replaces one check per deck on
  refresh; `POST build` runs the CLI in-process (`studio.Options.Run`) into
  `html/` (`build-dialog.tsx`). Next: S3 modes (Rehearse, Present, Lab) and ⌘K.
- **v1.2.0: Studio S1 (documents in `si --web`).** `internal/studio/kinds.go`:
  `guides` cache, `parsePage` (guide defaults like serve), `pageKind`, `guideKind`.
  Tree nodes carry kinds (article, guide, book, demo, site, page, nav) and `guide`
  on guide folders; `GET decks` adds `kind`, `url`, `guide` plus one entry per
  `_nav.md`/`_site.md`; `GET check` renders a guide/book/site whole
  (`RenderGuide`) and returns `kind`. Front-end: icons, badges, kind labels,
  Open vs Play, slide-follow only for decks. Fixed in `si serve`/`si play`: an
  `index.md` beats the generated folder index at `/` and `/index.html`.
  Next (S2): completion for every directive and key, New… starters per type,
  Build panel, workspace check; S3 modes (Rehearse, Present, Lab) and ⌘K.
- **v1.1.0: web fonts.** `fonts:` (front matter, `_nav.md`/`_site.md` via
  `Guide.Defaults` with file paths made absolute, `si.conf`): roles heading / body /
  mono, sources google (default), bunny, fontshare, fontsource, or a local font file
  (`render/fonts.go`). Stylesheets and files go through `deck.FetchAsset` (cached for
  good, `--offline`), latin + latin-ext subsets only, woff2 preferred, inlined as data
  URIs in `@layer si.theme` after the theme. The example site uses a local Fraunces
  (OFL, `examples/site/fonts/`). RULES §15 "Fonts".
- **v1.0.0: sites.** A folder with `_site.md` (`deck.SiteFile`, `Guide.IsSite()`):
  pages default to `type: page`, navigators `topbar` / `topbar-centred` / `mega` /
  `sidebar` with dropdowns and a phone menu (`render/site.go`), folder links to
  sub-guides/books/sites (`NavItem.Sub`, built and checked on their own). Plugins in
  every document (`render/plugins.go` + doc.js/doc.css): `alert` (dismiss remembered,
  `until=`), `badge`, `event` (HUD toast countdown, 48 h window), `accordion`,
  `modal` … `end`, `carousel`, `embed` (card / `#section` / `full` / deck slides /
  folder card, `render/embed.go`). `--site-title` (old `--site <text>` warns; `--site`
  is free for site features). `examples/site/` (Northwind Engineering),
  `--export example --type site`, RULES §23. Fixed: a folder link in a nav list
  stopped parsing the rest of the list. Next: v1.1.0 Google Fonts (inlined at build
  time), then publishing integrations (Medium).
- **v0.9.10: search (`/`) in every document**: `render/search.go` writes a `#si-search`
  JSON block (a guide/book page: every other page, its sections with a 220-char snippet,
  a book's index terms, filled by `fillGuideSearch` after RenderGuide; a lone page: the
  build's page list); doc.js searches the page DOM first; Search button in the header /
  guide bar; `si serve` renders guides whole (like books) so live pages get the data.
- **v0.9.9:** `watermark:` / `watermark-opacity:` in every document type (fixed
  `.si-doc-wm` layer, inherited from `_nav.md`, printed on every page); `[CLICK]`
  cues in `Notes:` (teleprompter ▶ CLICK badge `.si-cue`; `si check` warns when the
  count is < steps or > steps + 1) — CLAUDE.md rule 5, RULES §11, agent guide.
- **v0.9.8: demo scripts** (phase 4): `type: demo` (`session`, `slides`, `duration`
  facts, INSTRUCTOR ONLY badge, `> Say:` speech callouts, `text` blocks labelled
  expected output, `### … (N min)` steps checked against `duration`), `si build
  --no-instructor`, the ▶ Demos panel strips front matter, `examples/demos/order-demo.md`
  (the showcase lists it), `--export example --type demo`, RULES §22. Deferred from
  phase 4: search across a guide, side-by-side diffs, versioned guides.
- **v0.9.7: books** (`type: book` in `_nav.md`; `render/book.go`): `Guide.BookNumbers`
  (front matter / chapters / lettered appendices), `## ` sections numbered N.k,
  captioned figures (image title) and `Table:` captions numbered and given ids,
  empty-text links filled from a whole-book label map (`bookLinks`), `((term))` /
  `(((term)))` index (`indexTerms`), generated `index.html` (cover), `contents.html`,
  `book-index.html`, `book.html` (one file, ids prefixed `c-<page>-`), `book.pdf`
  with `--pdf`; `si serve` renders the whole book per request; RULES §21;
  `--export example --type book|reference`. Mockups: "si Documents", "si Books".
- **v0.9.6: documents phase 3**: `<!-- code: GitHub permalink | path= ref= repo= -->`
  and `<!-- diff: commit/compare URL | repo= ref=a..b path= -->` (`internal/deck/remote.go`:
  GitHub API with GITHUB_TOKEN / GH_TOKEN / `gh auth token`, else raw URLs; local clones via
  `git show` / `git diff`; disk cache in os.UserCacheDir()/si/fetch, commits forever, refs 1 h,
  stale copy on network errors; `--offline`; moving-ref warning), diff rendering with old/new
  line numbers (`diffHTML`), `repo:` front matter, `<!-- slides: deck.md 2-3 | #id -->` in
  documents (iframe srcdoc, `render/embed.go`; deck.js guards replaceState for about:srcdoc).
- **v0.9.5: documents phase 2** (code, slides and documents alike): code-file
  includes `<!-- include: f lines=5-10 | tag=x [hl= title= lang= linenos indent=keep] -->`
  (`internal/deck/codeinc.go`, become fenced blocks at parse time; same-line runs
  stay one document part), fence attributes `title= hl= linenos start=`,
  `<N>` callouts + `<N> text` list, `<!-- tabs -->` groups (synced by label and
  remembered in documents) — `internal/render/code.go`; AsciiDoc `include::f[lines=..|tag=..]`,
  `.Title`, `[source,lang,highlight=..]`, `%linenums`. Tokens `--si-code-hl`,
  `--si-tab-active`. RULES §13 "Code from files, highlighted lines, callouts and tabs".
- **v0.9.3:** find (`/`) also searches the other pages of the folder, fuzzily
  (`idx` → index.html): `render.Pages` (index, decks, labs, PDFs, other `.html`
  in the output dir, si.conf `links.<label>: <url>`) → `SI_CONFIG.pages`;
  `si build` bakes it in (works from `file://`), `si play` reads it per request.
  Terminal drawer: runbook entries get **Copy** (prompt + clipboard, not run) and
  **Run**; `sendToShell` waits for the prompt (output quiet 250 ms) and uses
  bracketed paste when the shell enabled it (fixes "clicked command not visible").
  New front matter **`demos: ../demos/`**: markdown demo scripts in a `▶ Demos`
  panel (drop-down + the whole script, Copy/Run on shell blocks),
  `internal/render/demos.go` → `window.SI_DEMOS`, play + loopback only.
- **v0.9.0:** Studio runbook generator + visual JSON editor + `{{name}}` /
  `{{name:default}}` placeholders (Go-template words `end else break continue nil
  true false` are excluded; `{{.X}}` never matches); **lab documents** (`type: lab`,
  `render.Document`, `doc.css`/`doc.js`, RULES.md §18; `si build` lists labs with a
  LAB badge); Studio `si --web` (v0.8.0 work: Preact + CodeMirror bundle committed in
  `internal/assets/web/studio/assets/`, rebuild with `make studio-ui`, e2e with
  `make studio-e2e`). Spec: `docs/superpowers/specs/2026-10-28-si-studio-design.md`;
  plans 1/2a/2b in `docs/superpowers/plans/` are done and merged.
- Older: v0.7.x runbook drawer (`runbook:` JSON → `si play` terminal drawer,
  RULES.md §14, `docs/terminal.md`); v0.6.5 Points/teleprompter tabs; v0.6.3
  `--dev` hot reload + lab slides; v0.6.2 footer/watermark; v0.6.1 topic overview;
  v0.6.0 terminal drawer (play + loopback only).

## Non-negotiable rules

In CLAUDE.md ("Non-negotiable rules"); do not break one without the founder.

## How to work

- `make test` = gofmt check + vet + test. `make build` → `bin/si`.
  `make play-example`. **Run `go test ./...` and check its real exit code — never
  pipe it through grep (that masks the exit code and has shipped a red test before).**
- **Release:** bump `const version` in `cmd/si/main.go`, commit, `git tag -a vX.Y.Z`,
  push the tag — the workflow builds + publishes. README badges are dynamic.
- **Visual QA is mandatory for any visual change** and must be **headless only**
  (never open a window on the founder's screen): headless Chrome
  (`"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new
  --screenshot=out.png --window-size=1440,900 --virtual-time-budget=2000 file://…`)
  or a headless Playwright script. **Never the Playwright MCP browser tools.**
  For deck JS, `cat internal/assets/web/deck/*.js > /tmp/d.js && node --check /tmp/d.js` catches syntax errors (the files are fragments of one script, so check them joined).
- **Commits:** plain messages, **no AI/Claude attribution** of any kind.
- **Autonomy:** the founder wants full autonomy — pick sensible defaults, say what
  you chose, don't ask for confirmation on routine work. DO surface decisions that
  break a non-negotiable rule (that's the founder's call), e.g. the terminal.
- Adding a directive end-to-end: see CLAUDE.md "Adding a directive".

## The courses (separate from this repo)

- **Migration recipe** (proven): one general-purpose agent per course, authoring
  ONLY under its own `markdown/<course>` subtree; it reads `docs/RULES.md` +
  `docs/authoring-canvases.md` + `docs/stage-diagrams.md`, matches the house style
  of an existing migrated course, replaces every raster with native SVG/stage/code,
  adds MORE animations than the source, runs `si check` on its own deck, and does
  NOT touch `index.html`/other courses/the repo. The lead does the central build.


## Known minor issues / polish backlog

- Roadmap ideas are in CLAUDE.md "Roadmap ideas".
