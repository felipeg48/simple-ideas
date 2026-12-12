# 46. Screenplays and stage plays

`type: screenplay` writes a film or television script. `type: playscript`
(`type: play` is an alias) writes a stage play. Both are one self-contained
HTML reading page; `si build --pdf` prints a US Letter manuscript. The screen
page reflows on narrow devices, while print uses bundled 12-point Courier
Prime, a standard left binding margin, page numbers, and a separate title
page. All four font faces are inlined, so the HTML needs no font download.
Stage plays default to `script-format: modern`, with left-aligned character
cues and indented dialogue. `script-format: traditional` centres the cues and
dialogue blocks. Both use the same source text.

The source is readable Markdown with a small script vocabulary:

| Line | Screenplay | Stage play |
|---|---|---|
| `# Title` | title page | title page |
| `## INT. KITCHEN - DAY` | scene heading | — |
| `## Act One`, `### Scene One` | — | act and scene headings |
| `@MARA` | character cue; next paragraph is dialogue | character cue; next paragraph is dialogue |
| `(quietly)` after a cue | parenthetical | parenthetical |
| `[The door opens.]` | action direction | stage direction |
| `> CUT TO:` | transition | — |
| ordinary paragraph | action | action or setting |

A cue with no dialogue is a `si check` problem. Repeat `@NAME` for each new
turn. A blank line ends a dialogue paragraph. Directions are separate
bracketed lines, so they stay separate from spoken text.

```markdown
---
type: screenplay
title: The Last Bus
author: Ada Reyes
---

# The Last Bus

## EXT. BUS STOP - DAWN

The bus rounds the corner. Nora stays under the shelter.

@LUIS
(looking at the road)
You can still tell me yourself.

@NORA
I know.

> CUT TO:
```

```markdown
---
type: playscript
title: The Last Bus
author: Ada Reyes
script-format: traditional
---

# The Last Bus

## Act One

### Scene One

[A bus shelter at dawn. Rain is heard but never seen.]

@LUIS
You can still tell me yourself.

@NORA
I know.

[A bus approaches. Nora sets down her bag.]
```

```bash
si new last-bus --type screenplay
si new stage-bus --type playscript
si check last-bus.md
si build last-bus.md --pdf
si --export example --type screenplay
si --export example --type playscript
```

The complete examples are `examples/screenplay/last-bus.md` and
`examples/playscript/last-bus.md`. A stage manuscript can also use `type:
play`; its printed layout is the same as `playscript`.
