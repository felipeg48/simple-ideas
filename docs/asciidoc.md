# AsciiDoc pages

`si` reads AsciiDoc as well as Markdown. Name a deck, article, guide page or
book chapter `*.adoc` or `*.asciidoc` and `si play`, `si build` and `si check`
treat it like any other page. si finds the format from the extension, so there
is nothing to set up.

si converts the AsciiDoc into the Markdown it already reads. The converter is
si's own code, with no Ruby and no Asciidoctor, and it follows Asciidoctor's
rules: the substitution order, constrained and unconstrained quotes, section
ids, the preprocessor and the block and list grammar. Every si feature works in
an `.adoc` page: layouts, steps, canvases, code windows, charts, themes and
notes. si's own directives (`<!-- layout: two-col -->`, `<!-- svg: … -->`,
`<!-- steps -->`) and fences (` ```stage `, ` ```chart `) pass through as they
are.

When a block has a Markdown form, it becomes Markdown, so it looks like the same
block in a `.md` page: a section, a list, a plain table, a code block, a quote,
an admonition, an image or a footnote. When it has no Markdown form, it becomes
the HTML that Asciidoctor writes, with the same class names, and si styles it
from the theme. Examples are example blocks, sidebars, verses, tables with
widths or spans, horizontal lists and the table of contents. A stylesheet
written for Asciidoctor still finds these blocks.

`si check` reports what the converter could not read, with the `.adoc` file,
the line of the construct itself and its columns (`one.adoc:9:5:` for the
image, the include, the xref or the attribute reference), in an included part
too: an undefined attribute, an xref to an id that does not
exist in the whole document (the including file and its parts), a duplicate id,
a short table row, an unknown block macro, or math that does not parse. In a
guide, book or site, a link to a page or an anchor that does not exist is
reported where it is written (`two.adoc#nope`): the file that holds it (an
included part is its own), its line and columns, once for every place it is
written; a short table row is reported at that row. A part that a page
includes is not a page of its own: it needs no entry in `_nav.md`. It also names what it keeps
as plain text or does not apply: a block or list style it does not know, an
inline macro such as `foo:bar[]`, the `:doctype:`, `:hide-uri-scheme:` and
`:showtitle:` attributes, and the `indent` option of `include::`.
The native app's catalog lists everything below, each entry with where it
applies (the header, a block attribute line, the start of a line, inline,
inside a table) and a link to the Asciidoctor documentation.

## The header becomes front matter

```asciidoc
= The Thursday Promise
Ada Reyes <ada@example.com>
v2.1, 2026-11-04
:theme: studio
:aspect: 16:9
:description: How one order crosses five teams.

== One promise, five hand-offs
```

The document title becomes `title:` and the title slide (`# The Thursday
Promise`). The author line becomes `author:`, and its address `email:` (a
`mailto:` link in a document's byline). Attribute entries may also come before
the title. The revision line becomes
`revnumber`, `revdate` and `revremark`. Any attribute entry whose name is a
front matter key (`theme`, `type`, `aspect`, `description`, `transition`,
`lang`, `fonts`, …) goes into the front matter. Other attributes stay AsciiDoc
attributes for `{name}` references. You can also start an `.adoc` file with an
si `---` front matter block, and si passes it through unchanged.

## Attributes and the preprocessor

| AsciiDoc | What it does |
|---|---|
| `:name: value`, `:name!:` | sets or unsets an attribute, in document order (an entry in the body applies from that line on) |
| a value ending with ` \` | continues on the next line, joined by a space; ` + \` keeps a line break there |
| `:imagesdir:` | the folder in front of the image targets below its line (`:imagesdir!:` ends it) |
| `{name}` | the attribute's value; an undefined one stays as written and `si check` warns (not inside `stem:[…]`, `pass:[…]` or a `+…+` passthrough, which keep it as written) |
| `{counter:fig}`, `{counter2:fig}`, `{fig}` | counters: number, letter, or a start value with `{counter:fig:A}` |
| `{empty}`, `{sp}`, `{nbsp}`, `{zwsp}`, `{amp}`, `{lt}`, `{gt}`, `{quot}`, `{apos}`, `{plus}`, `{brvbar}`, `{vbar}`, `{caret}`, `{backtick}`, `{tilde}`, `{startsb}`, `{endsb}`, `{deg}` … | the built-in character attributes |
| `{docdir}`, `{docfile}`, `{docname}`, `{localdate}`, `{localtime}`, `{localyear}` | the file and the date |
| `ifdef::a[]`, `ifdef::a,b[]` (any), `ifdef::a+b[]` (all), `ifndef::…[]`, `endif::[]` | conditional lines, nested; the one-line form `ifdef::a[text]` too |
| `ifeval::[{v} > 1]` | compares numbers or quoted strings with `==`, `!=`, `<`, `<=`, `>`, `>=`; no code runs; an attribute that is not set is empty, so `{nosuch} > 1` is false and drops the lines |
| `include::part.adoc[]` | si's `<!-- include: part.adoc -->`: paths relative to the including file, cycles refused, the part converted with the including file's attributes; a section id a part repeats gets `_2`, `_3` in document order, and xrefs reach anchors anywhere in the document |
| `include::part.adoc[leveloffset=+1]`, `:leveloffset: +1` … `:leveloffset!:` | the part's sections one level down (`= Part` becomes `== Part`); absolute (`2`) or relative (`+1`, `-1`) |
| `include::extra.adoc[opts=optional]` | skipped with no problem when the file is missing; without `optional` a missing include is an error |
| `include::App.java[lines=5..10;14]`, `[tag=setup]`, `[tags=a;b]` | inside a listing: those lines, or the lines between `// tag::setup[]` and `// end::setup[]` |
| `include::part.adoc[tag=intro]`, `[tags=a;b]`, `[lines=1..12]` | anywhere else: only that part of the page, converted like a whole one; a tag the file does not have is a `si check` warning |
| `\ifdef::a[]`, `\include::part.adoc[]` | the line as written, without the backslash |
| `//` line, `////` block | comments, dropped |

## Sections

| AsciiDoc | Becomes |
|---|---|
| `== Section` | a new slide in a deck (`---` and `## Section`), a heading in a document |
| `=== Sub` … `====== Sub` | `###` … `######` headings |
| `[[id]]`, `[#id]`, `[#id.role]` before a section | that id, and the role as a class: `## Section {#id .role}` |
| no id given | Asciidoctor's id: `_` + the title in lower case, words joined by `_` (`== Step 1: Reset` is `#_step_1_reset`, `== A -- B` is `#_ab`: replacements are made first); `:idprefix:`, `:idseparator:` and `:sectids!:` change it from the line where they are set, and `:idprefix!:` or `:idseparator!:` is `_` again; a link in the title gives its text only (with `:sectids!:` si still gives the heading a plain id for its contents entry) |
| `:sectnums:`, `:sectnumlevels: 2` | numbered titles (`1.`, `1.1.`), from the line where it is set; `:sectnums!:` stops the numbers there and a later `:sectnums:` carries on |
| `[appendix]` | `Appendix A: Title` (`:appendix-caption:`); with `:sectnums:` its sections are `A.1.`, `A.1.1.` |
| `[discrete]` | a heading that is not a section (no slide, not in the contents) |
| `:toc:`, `toc::[]` with `:toc: macro`, `:toc: preamble`, `:toclevels: 3`, `:toc-title:` | the table of contents (`<div id="toc" class="toc">`) |

In pages whose headings name things rather than sections (timelines,
infographics, posts, quizzes, flash cards, status boards, demos), a heading only
gets an id when you give it one.

## Blocks

| AsciiDoc | Becomes |
|---|---|
| paragraph, `[.lead]` paragraph, `a +` hard break, `[%hardbreaks]` | Markdown text; a role wraps it in `<div class="paragraph lead">` |
| `[source,go]` + `----` (or `[source,go]` on a paragraph) | ```` ```go ```` with `highlight=2..3` as `hl="2-3"`, `linenums` as `linenos`, `.Title` as `title=`, and si's fence options (`window=mac`, `numbers`, `id=retry`, `step="…"`) |
| `subs="+quotes"`, `+macros`, `+replacements`, `verbatim,quotes`, `normal` on a listing | Asciidoctor's listing block, with the bold, links or replacements made in the code, its `<1>` markers and its callout list; such a block has no highlighting or copy button (`subs="attributes+"` alone stays a code block) |
| `<1>` or `<.>` markers + a `<1> text` list | si's code callouts; `<.>` is numbered in order |
| `....` or an indented paragraph | plain preformatted text, with no language label (Asciidoctor's `literalblock`, with its `.Title`) |
| `[quote, Ada Reyes, Warehouse lead]` + `____` | a `>` quote; with an attribution, the quote block with its attribution line |
| a `"quoted paragraph"` with `-- Ada Reyes, Warehouse notes` on the line after it | the same quote block, with that attribution |
| `[verse, …]` + `____` | a verse block: lines kept, attribution below |
| `NOTE:` / `TIP:` / `IMPORTANT:` / `WARNING:` / `CAUTION:` or `[NOTE]` + `====` | si's alerts, `> [!NOTE]`; `[NOTE.role]` puts the alert in a `<div>` with that class; attached to a list item with `+` too |
| `====` | an example block; `.Title` numbers it `Example 1.` |
| `[%collapsible]` + `====`, `[example%collapsible]` on a paragraph | a `<details>` block, its `.Title` the summary (`Details` without one); `[%collapsible%open]` starts open |
| `****` | a sidebar |
| `--` | an open block (its role, if any, on a `<div>`) |
| `[comment]` paragraph, `[comment]` + `--` | not published |
| `++++` | raw HTML, passed through |
| `[stem]` / `[latexmath]` / `[asciimath]` + `++++` | display math as MathML (see Math), in Asciidoctor's `<div class="stemblock">` |
| `image::floor.svg[Floor plan,width=50%,align=center]` | an si figure (`.Title` is its caption); with a width, link, float or role, Asciidoctor's image block |
| `video::talk.mp4[]` | a video in the page; `video::ID[youtube]` and `[vimeo]` become a link, because a built page loads nothing from the network |
| `audio::clip.mp3[]` | an audio player |
| `'''` | a horizontal rule (`---` is si's slide break) |
| `<<<` | a page break in documents and print |

## Lists

| AsciiDoc | Becomes |
|---|---|
| `* item`, `** item`, `- item` | Markdown lists, nested by marker, to any depth |
| `. item`, `.. item`, `1. item` | numbered lists, nested to any depth; as in Asciidoctor `..` counts a, b, `...` i, ii, `....` A, B, `.....` I, II (and `a.`, `A.`, `i)`, `I)` start such a list); `[start=4]`, `[%reversed]`, the styles `[loweralpha]`, `[upperroman]` … and the lettered levels become HTML lists |
| `* [x] done`, `* [ ] todo` | checklists |
| `Term:: text` | a Markdown definition list; several terms on one definition, `[horizontal]` and `[qanda]` become Asciidoctor's lists |
| `+` between an item and a block | the block belongs to the item; a code block stays tight under its item |
| a blank line and then `+` | the block belongs to the item's parent, one level up for each blank line |
| `//-` or a bare `[]` line after a blank line | ends the list: the items after it are another list |
| a blank line inside a list | the list goes on, as in Asciidoctor; an item with a new marker after it nests in the item above |

## Tables

```asciidoc
.Ports
[cols="1,3",options=header,stripes=even]
|===
|Service |Port
|checkout |8080
2+|Both on the same host
|===
```

A plain table (a header row, one paragraph in each cell, no widths, spans,
styles or caption) becomes a Markdown table, so it looks like every other si
table. Any other table becomes Asciidoctor's `tableblock` HTML. That HTML keeps
column widths (`cols="1,3"`, `3*`, `~`), alignment (`<`, `^`, `>` and `.^`),
cell styles (`a|` AsciiDoc inside a cell, `l|` literal, `m|` monospace, `s|`
strong, `e|` emphasis, `h|` header), spans (`2+|`, `.3+|`, `2.3+|`),
duplication (`3*|`), `header`, `footer`, `noheader` and `autowidth`, `frame=`,
`grid=`, `stripes=`, `width=`, a `.Title` caption (`Table 1.`), and the CSV,
TSV and DSV formats (`[format=csv]`, `,===`, `:===`, `separator=`). With no
`cols`, the column count is that of the first row, which may wrap over lines:
it ends where a later line starts with a cell. A row that is short of cells is
a `si check` warning.

## Inline text

| AsciiDoc | Becomes |
|---|---|
| `*strong*`, `**un**constrained`, `_emphasis_`, `__un__constrained` | bold and italic |
| `` `code` ``, `` `+literal+` `` | inline code |
| `#mark#` | si's highlight, `==mark==`; `[.role]#text#` is a span with that class, `[#id.role]#text#` one with that id too |
| `^super^`, `~sub~` | superscript and subscript |
| `` "`double`" ``, `` '`single`' `` | curly quotes |
| `(C)`, `(R)`, `(TM)`, `--`, `...`, `->`, `=>`, `<-`, `<=`, `it's` | ©, ®, ™, an em dash (at the end of a line too), an ellipsis, arrows and a curly apostrophe (each one in `rock'n'roll`, and `` `'90s `` for one before a word); `\(C)` keeps it as written |
| `+text+`, `++text++`, `+++html+++`, `pass:[…]`, `$$text$$` | passthroughs: the text as written, `+++html+++` and `pass:[…]` as raw HTML; a `{name}` inside stays as written (`pass:a[…]` replaces it) |
| `https://example.com[label]`, `link:page.html[label]`, `<https://…>`, a bare URL, `mailto:a@b.c[mail]`, an email address | links; `label^` or `window=_blank` opens a new tab |
| `<<id>>`, `<<id,text>>`, `xref:other.adoc#id[text]` | links to the section or the block (named by its title, a block's `.Title`, or `reftext`), or to the other page |
| `<<Section Title>>`, `<<missing>>`, `xref:other.adoc#id[]` | an xref by a section's title reaches it (`<<A -- B>>` too: the title is compared as it reads); one that names nothing reads `[missing]` (and `si check` warns); one to another page with no text takes that section's `reftext` or title there, else the page's name |
| `[[id]]`, `anchor:id[]`, `[[[ref]]]` | anchors and bibliography entries; an id may hold Unicode letters, as in Asciidoctor (`[[début]]`, `<<début>>`) |
| `footnote:[text]`, `footnote:id[text]`, `footnote:id[]` | si's footnotes, numbered, listed at the end of the slide or page; the text runs to its matching `]`, so it may hold a link with text |
| `image:icon.svg[Icon,20]` | an inline image; with no alt text, Asciidoctor's alt from the file name, and `image:icon.svg[""]` for none |
| `kbd:[Ctrl+C]`, `btn:[OK]`, `menu:File[Save]`, `menu:File[Save > As]` | keys, buttons and menu paths (`>` between a menu's items), with `:experimental:` set (`si check` warns without it) |
| `stem:[sqrt(4)]`, `latexmath:[\frac{a}{b}]`, `asciimath:[…]` | math (see Math) |
| `indexterm:[…]`, `((term))`, `(((term)))` | index terms: a book lists them all in its index; on any page `((term))` and `indexterm2:[term]` show the term, `(((term)))` and `indexterm:[…]` show nothing |
| `\*not bold*`, `\https://example.com` | the backslash keeps the markup as written, and the address is not a link |

## Math

`stem:[…]` and `[stem]` blocks use AsciiMath unless `:stem: latexmath` is set.
`latexmath:[…]` and `asciimath:[…]` choose the notation themselves. si draws
the math as MathML when it builds the page, so math needs no script and prints
the same in a PDF. Math that does not parse is drawn in red, and `si check`
says why.

## Diagrams, tabs and glossary terms

si reads the syntax of two Asciidoctor extensions and one of its own:

| AsciiDoc | Becomes |
|---|---|
| `[mermaid]`, `[sequence]`, `[flowchart]`, `[class]`, `[state]`, `[activity]`, `[er]`, `[kanban]`, `[gantt]`, `[chart]`, `[stage]`, `[flow]`, `[mindmap]`, `[timeline]` … + a `....` or `----` block | si's fence of that name (Asciidoctor Diagram's syntax); named attributes and a `.Title` become fence options |
| `[tabs]` + a `====` block with one `Term::` per tab, each holding a code block | si's `<!-- tabs -->`, the term as the tab's label (Asciidoctor Tabs' syntax); a tab with no code block is written after the tabs, and `si check` warns |
| `term:API[Application Programming Interface]` | a glossary term: `<abbr>`, with its meaning on hover |

```asciidoc
[sequence,title=Checkout]
....
Shop → Bank: charge 42.00
Bank --> Shop: approved
....
```

## Your own macros

A project's `si.conf` adds block macros, inline macros and block styles as
templates, and HTML postprocessors as find and replace (RULES.md §49):

```text
block-macro.youtube: [▶ Watch the talk](https://youtu.be/{target})
inline-macro.issue: [issue {target}](https://github.com/acme/lab/issues/{target})
block-style.shout: <p class="shout">{body}</p>
postprocess.wide: <table(?: class="([^"]*)")?> => <table class="wide $1">
```

`youtube::dQw4w9WgXcQ[]`, `issue:118[]` and `[shout]` then work in every
`.adoc` page of the project, in `si play`, `si build`, `si check` and the
native app. A template is text: si runs no code for it and reaches no
network. A project template with the name of a built-in one replaces it.

## House style

`lint.*` lines in `si.conf` check the page's own text (RULES.md §49):
heading depth (`=` counted), banned and preferred words, required header
attributes (`lint.require: description` wants `:description:`), link style
(`reference` wants `{url-name}[text]` rather than `https://…[text]`), and
sentence length. `si check` prints each finding with the `.adoc` line and
column.

## Notes and si directives

Speaker notes use si's own lines in an `.adoc` deck. A `Notes: (N min)` line
holds what the speaker says, with `[CLICK]` cues. A `Points:` line holds the
speaker's own list. si keeps `[CLICK]`, `[TERM …]` and `[BROWSER …]` cues as
they are written. Every `<!-- … -->` directive works as it does in Markdown.

## Writing both

The docs site shows every Markdown example of the rules with an **AsciiDoc**
tab, and a test builds each one both ways and checks that the pages are the
same. When a Markdown feature has no AsciiDoc syntax, the AsciiDoc tab keeps
si's own syntax, which an `.adoc` page reads too.

## How close to Asciidoctor

si's tests carry a corpus of AsciiDoc files, one per construct on this page,
with the HTML that Asciidoctor 2.0.26 writes for each. Every run compares the
structure of si's page with Asciidoctor's: 108 of the 111 files match. The
three that differ do so on purpose: footnotes are one numbered list at the
end, as in a Markdown page (two files), and a figure's caption has no "Figure 1." (books and
guides number figures themselves). The Markdown side runs the CommonMark
0.31.2 and GFM 0.29 spec examples the same way; CI prints the three pass
rates on every push.
