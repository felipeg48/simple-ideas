---
title: CLI help
description: Find si commands by topic, search help in the terminal, or export JSON, tab-separated and HTML references.
---

# Find the command you need

Start with `si help`. Its short index lists the commands people use most.
Choose a topic to see its commands and options:

```bash
si help
si help build
si help voice
si help topics
```

`si help topics` lists every topic. `si help all` and `si --help` print the
complete reference. Topics such as `book`, `audio` and `pdf` lead to the
`build` commands.

## Search in the terminal

```bash
si help --pretty
si help build --pretty
```

Use ↑/↓ or Space to scroll, `/` to search, `n` and `N` to move between
matches, and `q` to quit. The viewer also follows links with Tab and Enter.
When output is piped, `--pretty` prints plain text instead.

## Export help

```bash
si help --format json > help.json
si help --format tab > help.tsv
si help --format html > help.html
si help build --format json > build-help.json
```

JSON includes a `schema_version`, si version, topics with commands, and
flags. `tab` (also `tsv`) writes `kind`, `topic`, `syntax` and `description`
columns; embedded line breaks are escaped as `\\n`. HTML is one searchable
file with its styles and script included, in the Wayfinding theme (light and
dark). `--format` and `--pretty` are
separate display choices.

[Read the user manual](manual.md) · [Read the format rules](rules/)
