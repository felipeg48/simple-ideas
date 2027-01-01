# 49. House style and extensions

A project's `si.conf` can hold its house style, as lint rules, and its own
AsciiDoc macros and HTML rewrites, as extensions. si reads them from the
`si.conf` nearest the page: the page's folder, then each folder above it, up
to the folder that holds `.git`. The si CLI (`si check`, `si play`,
`si build`) and the native app read the same file. The native catalog
(`si_native_catalog`) lists every rule kind and extension, with the
project's own rules and extensions marked `source: si.conf`.

### Lint rules

Each rule is one `lint.<rule>:` line. A severity can follow the value after
` · `: `error` (`si check` fails), `warn` (the default), or `off`.

```text
lint.heading-depth: 3 · warn                 # no heading deeper than ### (or ===)
lint.banned: obviously, basically · warn     # whole words or phrases, case ignored
lint.prefer: utilize => use, e-mail => email · warn
lint.require: description, author · error    # front matter keys (AsciiDoc: header attributes)
lint.link-style: labelled · warn             # inline, reference or labelled
lint.sentence-length: 30 · warn              # words in one sentence
lint.vale: on                                # also the .vale.ini beside si.conf
```

| Rule | What it reports |
|---|---|
| `heading-depth` | a heading with more `#` (Markdown) or `=` (AsciiDoc) than the number |
| `banned` | each banned word or phrase |
| `prefer` | each word on the left of `=>`, with the word to use |
| `require` | a page whose front matter (or AsciiDoc header) does not set the key |
| `link-style` | `inline`: a Markdown reference link `[text][ref]`; `reference`: a URL written in the link (Markdown `[text](https://…)`, AsciiDoc `https://…[text]`; use `[text][ref]` or `{url-name}[text]`); `labelled`: a bare URL or an `<https://…>` autolink |
| `sentence-length` | a sentence with more words than the number |
| `vale` | the `existence` and `substitution` rules of the styles the `.vale.ini` names |

si reads the page's own text, table cells and footnotes included, and skips
front matter, code, comments, directives, URLs, tags, math (`$…$`, `$$…$$`,
AsciiDoc `stem:[…]`) and passthroughs (`pass:[…]`, `+++…+++`, `+…+`). `si check` prints each finding with its file,
line and column (`guide/reset.adoc:12:8: "simply" is a banned word
(lint.banned)`). The native app gets the same findings as diagnostics with
`column` and `end_column`, so it can underline the word.

A `lint.*` or extension line si cannot use is a warning at its `si.conf`
line, in `si check` (once per project) and in the native app:
`lint.banned:` with no value, `lint.sentence-length: -5`, a template file
that is not there (`si.conf:4: inline-macro.m: template not found:
m/nope.md`).

**Vale.** With `lint.vale: on`, si reads `StylesPath` and `BasedOnStyles`
from `.vale.ini` and the `existence` and `substitution` rules of those
styles (`tokens:`, `swap:`, `message:`, `level:`, `ignorecase:`,
`nonword:`). The other Vale rule kinds need Vale's own language tools, so si
skips them, and it says which ones: a warning at the rule file's
`extends:` line (`styles/Acme/Cap.yml:1: lint.vale: Acme.Cap: extends:
capitalization is skipped`), once in `si check` and in the native app's
diagnostics. Run Vale itself for those. The native catalog names each Vale
rule's file relative to the project.

### Extensions

An extension is a template. It is never code. si runs no program for it and
opens no network connection. There are four kinds:

```text
block-macro.youtube: [▶ Watch the talk](https://youtu.be/{target})
inline-macro.issue: [issue {target}](https://github.com/acme/lab/issues/{target})
block-style.shout: <p class="shout">{body}</p>
postprocess.wide: <table(?: class="([^"]*)")?> => <table class="wide $1">
```

| Key | AsciiDoc it reads | What it writes |
|---|---|---|
| `block-macro.NAME` | `NAME::target[attrs]` on its own line | the template, as si Markdown (HTML is allowed) |
| `inline-macro.NAME` | `NAME:target[attrs]` in text | the template, inline |
| `block-style.NAME` | `[NAME]` on a delimited block or a paragraph | the template, with the block's lines as `{body}` |
| `postprocess.NAME` | every page, Markdown too | `REGEX => REPLACEMENT` on each rendered block of HTML and each slide title (`$1` for a group) |

In a template, `{target}` is the macro's target and `{text}` is everything
between the brackets. `{1}` to `{9}` are the values by position, and `{key}`
is a value by name (`width=50%` gives `{width}`). `{attrs}` gives the named
values as ` key=value` fence options, and `{body}` gives a block's lines as
written. Every value but `{body}` and `{attrs}` is escaped for where it
stands: HTML-escaped inside an HTML tag (or on a block template's line that
starts with one), and Markdown-escaped too everywhere else, so a `)` or `]`
in a value stays text and cannot end a link. Where the template is writing
a URL (a link's destination, `href=`, `src=`), a value is percent-encoded
too: `w=a b` in `(https://example.com/?w={w})` gives `?w=a%20b`. A value
that is a `javascript:` URL is left out, with a warning; so is any
`javascript:`, `vbscript:` or `data:` URL an expansion would link to or
load, whoever wrote it (the template's own `(javascript:{target})`, a
`data:text/html,…` target; a `data:image/…` picture is kept), and one a
`postprocess` rule writes. A placeholder with no value
is left empty. Write `\n` for a new line, or
`@macros/card.md` to read the template from a file inside the project (64 KB
at most). A ` #` in a `si.conf` value starts a comment, so write `[#{target}]`
rather than ` #{target}`. Postprocessors use Go regular expressions, which
run in linear time, and they only see the page's content (slide titles
included), never si's own scripts. Markdown tables are `<table>` and
AsciiDoc ones `<table class="tableblock …">`, so the example above matches
both and keeps Asciidoctor's classes.

```asciidoc
See issue:118[] before you reset the lab.
```

**Built in.** si's own extensions are written the same way:

| AsciiDoc | Becomes |
|---|---|
| `[mermaid]`, `[sequence]`, `[flowchart]`, `[class]`, `[state]`, `[kanban]`, `[gantt]`, `[chart]`, `[stage]`, `[flow]`, `[mindmap]` … on a `....` or `----` block | si's fence of that name (Asciidoctor Diagram's syntax); named attributes become fence options |
| `[tabs]` on a `====` block, one `Term::` per tab, each holding a code block | si's `<!-- tabs -->` (Asciidoctor Tabs' syntax), the term as each tab's label |
| `term:API[Application Programming Interface]` | a glossary term, `<abbr title="…">API</abbr>`: the meaning shows on hover |

```asciidoc
[tabs]
====
Docker::
+
[source,bash]
----
docker compose down
----
Podman::
+
[source,bash]
----
podman compose down
----
====
```

A project template with the same name replaces si's.
