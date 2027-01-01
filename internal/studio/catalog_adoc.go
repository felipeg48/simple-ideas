package studio

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// AdocVersion is the version of the catalog's AsciiDoc section; raise it
// when an entry's shape changes (a new field is not a new version).
const AdocVersion = 1

// AsciidoctorVersion is the Asciidoctor whose HTML si's conformance test
// compares with (internal/render/adoc_conformance_test.go).
const AsciidoctorVersion = "2.0.26"

// Where an AsciiDoc entry applies, so a client completes in context.
const (
	InHeader    = "header"         // the document header, before the first blank line
	InAttrLine  = "attribute-line" // a block attribute line, [ … ]
	InBlock     = "block"          // the start of a line in the body
	InInline    = "inline"         // inside text
	InTable     = "table"          // inside a |=== table
	asciidocURL = "https://docs.asciidoctor.org/asciidoc/latest/"
)

// AdocAttr is one attribute an AsciiDoc entry takes.
type AdocAttr struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Values      []string `json:"values,omitempty"`
}

// AdocEntry is one AsciiDoc completion: what si's converter reads.
type AdocEntry struct {
	Name        string     `json:"name"`
	Kind        string     `json:"kind"` // block, style, admonition, block-macro, inline-macro, inline, attribute, directive, section, list, table, extension
	Description string     `json:"description"`
	Snippet     string     `json:"snippet"` // the text to insert; ${1:…} placeholders
	Doc         string     `json:"doc"`     // the Asciidoctor documentation page
	Where       []string   `json:"where"`
	Attributes  []AdocAttr `json:"attributes,omitempty"`
	Values      []string   `json:"values,omitempty"`
	Default     string     `json:"default,omitempty"`
	SI          string     `json:"si,omitempty"` // a built-in attribute si does not apply: value, unset or warns (adocSI*); empty: si reads it
}

// How si treats an Asciidoctor built-in attribute (AdocEntry.SI).
const (
	adocSIApplies = ""      // si reads it
	adocSIValue   = "value" // kept as a value for {name} references; it changes nothing else
	adocSIUnset   = "unset" // set by Asciidoctor, not by si: {name} stays as written
	adocSIWarns   = "warns" // si check warns and si does not apply it
)

// adocBuiltin is one row of Asciidoctor's document attributes reference
// (catalog_adocattrs.go).
type adocBuiltin struct {
	name, values, desc, doc, si string
	intrinsic, header           bool
}

// AdocCatalog is the catalog's AsciiDoc section.
type AdocCatalog struct {
	Version     int              `json:"version"`
	Asciidoctor string           `json:"asciidoctor"` // the Asciidoctor version whose rules si follows
	Entries     []AdocEntry      `json:"entries"`
	Snippets    []CatalogSnippet `json:"snippets"`
}

func a(name, desc string, values ...string) AdocAttr {
	return AdocAttr{Name: name, Description: desc, Values: values}
}

var (
	onOff      = []string{"", "!"}
	srcAttrs   = []AdocAttr{a("language", "the language, also the first value after source"), a("highlight", "lines to mark: 2..3;5"), a("linenums", "number the lines (an option)"), a("title", "si's code window title"), a("window", "si's code window", "mac", "windows", "terminal", "none"), a("id", "a code show id (si)"), a("step", "a code show step name (si)")}
	imageAttrs = []AdocAttr{a("alt", "alt text, the first value"), a("width", "a width: 50%, 20em (si keeps layouts fluid)"), a("height", "a height"), a("link", "a link around the image"), a("align", "the image's horizontal place", "left", "center", "right"), a("float", "text flows around the image on the other side", "left", "right"), a("role", "classes")}
	mediaOpts  = []AdocAttr{a("options", "how it plays: autoplay, loop, muted, nocontrols", "autoplay", "loop", "muted", "nocontrols"), a("poster", "a picture shown first, or youtube / vimeo"), a("start", "seconds"), a("end", "seconds"), a("width", "a width: 50%, 20em (si keeps layouts fluid)"), a("height", "a height")}
	linkAttrs  = []AdocAttr{a("text", "the label, the first value; label^ opens a new tab"), a("window", "_blank opens a new tab", "_blank"), a("role", "a class on the link")}
	tableAttrs = []AdocAttr{a("cols", "column specs: 1,3 · 3* · <,^,> align · .^ vertical · a l m s e h styles"), a("options", "the first row a header, the last a footer, or widths from the content", "header", "footer", "noheader", "autowidth"),
		a("frame", "the border around the table", "all", "ends", "sides", "none"), a("grid", "the lines between cells", "all", "rows", "cols", "none"), a("stripes", "which rows are shaded", "none", "even", "odd", "all", "hover"),
		a("width", "a width in %"), a("format", "the data format of the cells", "psv", "csv", "tsv", "dsv"), a("separator", "the cell separator")}
)

// adocCatalog lists what si's AsciiDoc converter reads (docs/asciidoc.md).
// TestAdocCatalogConverts converts every snippet and fails on an AsciiDoc:
// warning, so an entry the converter does not handle cannot be listed.
func adocCatalog() AdocCatalog {
	u := func(p string) string { return asciidocURL + p + "/" }
	block := []string{InBlock}
	e := []AdocEntry{
		// delimited blocks
		{Name: "listing", Kind: "block", Description: "A listing block: code kept as written, highlighted with [source].", Snippet: "----\n${1:code}\n----", Doc: u("verbatim/listing-blocks"), Where: block},
		{Name: "source", Kind: "block", Description: "A source block: a code fence with its language, highlighted lines, numbers and si's code window options.", Snippet: "[source,${1:go}]\n----\n${2:fmt.Println(\"hi\")}\n----", Doc: u("verbatim/source-blocks"), Where: []string{InAttrLine, InBlock}, Attributes: srcAttrs},
		{Name: "callouts", Kind: "block", Description: "Callout markers <1> in code, explained by a <1> list after it (si's code callouts).", Snippet: "[source,go]\n----\nx := 1 // <1>\n----\n<1> ${1:Explain it}", Doc: u("verbatim/callouts"), Where: block},
		{Name: "literal", Kind: "block", Description: "A literal block: preformatted text, not highlighted.", Snippet: "....\n${1:text}\n....", Doc: u("verbatim/literal-blocks"), Where: block},
		{Name: "example", Kind: "block", Description: "An example block; a .Title numbers it Example 1.", Snippet: ".${1:Title}\n====\n${2:Content}\n====", Doc: u("blocks/example-blocks"), Where: block},
		{Name: "sidebar", Kind: "block", Description: "A sidebar: content set aside from the text.", Snippet: "****\n${1:Aside}\n****", Doc: u("blocks/sidebars"), Where: block},
		{Name: "open", Kind: "block", Description: "An open block: groups blocks; its role or id goes on a <div>.", Snippet: "--\n${1:Content}\n--", Doc: u("blocks/open-blocks"), Where: block},
		{Name: "quote", Kind: "block", Description: "A quote, with the attribution and the source after the style.", Snippet: "[quote, ${1:Ada Reyes}, ${2:Warehouse lead}]\n____\n${3:Quoted words.}\n____", Doc: u("blocks/blockquotes"), Where: []string{InAttrLine, InBlock}, Attributes: []AdocAttr{a("attribution", "who said it, the second value"), a("citetitle", "where, the third value")}},
		{Name: "verse", Kind: "block", Description: "A verse: line breaks kept, the attribution below.", Snippet: "[verse, ${1:Author}]\n____\n${2:First line}\n${3:Second line}\n____", Doc: u("blocks/verses"), Where: []string{InAttrLine, InBlock}},
		{Name: "pass", Kind: "block", Description: "A passthrough block: raw HTML, as written.", Snippet: "++++\n<p>${1:raw HTML}</p>\n++++", Doc: u("pass/pass-block"), Where: block},
		{Name: "comment", Kind: "block", Description: "A comment block, dropped; // starts a comment line.", Snippet: "////\n${1:A note to yourself}\n////", Doc: u("comments"), Where: block},
		{Name: "stem block", Kind: "block", Description: "Display math, drawn as MathML when the page is built.", Snippet: "[stem]\n++++\n${1:sqrt(4) = 2}\n++++", Doc: u("stem"), Where: []string{InAttrLine, InBlock}, Values: []string{"stem", "asciimath", "latexmath"}},
		{Name: "markdown fence", Kind: "block", Description: "A Markdown code fence: si's own fences (stage, chart, mindmap, …) pass through.", Snippet: "```${1:go}\n${2:code}\n```", Doc: u("verbatim/source-blocks"), Where: block},
		// block styles
		{Name: "lead", Kind: "style", Description: "A lead paragraph (the role .lead).", Snippet: "[.lead]\n${1:The opening paragraph.}", Doc: u("blocks/paragraphs"), Where: []string{InAttrLine}},
		{Name: "hardbreaks", Kind: "style", Description: "Keep every line break of the paragraph.", Snippet: "[%hardbreaks]\n${1:First line}\n${2:Second line}", Doc: u("blocks/hard-line-breaks"), Where: []string{InAttrLine}},
		{Name: "abstract", Kind: "style", Description: "An abstract.", Snippet: "[abstract]\n${1:What this page is about.}", Doc: u("blocks/paragraphs"), Where: []string{InAttrLine}},
		{Name: "discrete", Kind: "style", Description: "A heading that is not a section: no slide, not in the contents.", Snippet: "[discrete]\n=== ${1:Heading}", Doc: u("blocks/discrete-headings"), Where: []string{InAttrLine}},
		{Name: "appendix", Kind: "style", Description: "An appendix section: Appendix A: Title.", Snippet: "[appendix]\n== ${1:Glossary}\n\nText.", Doc: u("sections/appendix"), Where: []string{InAttrLine}},
		{Name: "id and role", Kind: "style", Description: "An id, roles and options on the next block: [style#id.role%option].", Snippet: "[#${1:intro}.${2:wide}]\n${3:Text.}", Doc: u("attributes/id"), Where: []string{InAttrLine}},
		{Name: "anchor", Kind: "style", Description: "An anchor on the next block: [[id]] or [[id,reftext]].", Snippet: "[[${1:intro}]]\n${2:Text.}", Doc: u("attributes/id"), Where: []string{InBlock}},
		{Name: "block title", Kind: "style", Description: "A title for the next block (.Title).", Snippet: ".${1:Title}\n----\ncode\n----", Doc: u("blocks/add-title"), Where: []string{InBlock}},
		{Name: "thematic break", Kind: "style", Description: "A horizontal rule (--- is si's slide break).", Snippet: "'''", Doc: u("blocks/breaks"), Where: block},
		{Name: "page break", Kind: "style", Description: "A page break in documents and print.", Snippet: "<<<", Doc: u("blocks/breaks"), Where: block},
		// sections
		{Name: "section", Kind: "section", Description: "A section: a new slide in a deck, a heading in a document; === … ====== go deeper.", Snippet: "== ${1:Section}", Doc: u("sections/titles-and-levels"), Where: block},
		{Name: "toc", Kind: "block-macro", Description: "The table of contents here, with :toc: macro in the header.", Snippet: ":toc: macro\n\n== Part\n\ntoc::[]", Doc: u("toc"), Where: []string{InHeader, InBlock},
			Attributes: []AdocAttr{a("toc", "the header attribute: macro places the contents at toc::[]", "macro"), a("toc-title", "the header attribute: the contents' title"), a("toclevels", "the header attribute: how deep the contents go", "1", "2", "3", "4", "5")}},
		// macros
		{Name: "image", Kind: "block-macro", Description: "A figure; .Title is its caption.", Snippet: "image::${1:floor.svg}[${2:Floor plan}]", Doc: u("macros/images"), Where: block, Attributes: imageAttrs},
		{Name: "video", Kind: "block-macro", Description: "A video in the page; [youtube] and [vimeo] become a link, since a built page loads nothing from the network.", Snippet: "video::${1:talk.mp4}[]", Doc: u("macros/audio-and-video"), Where: block, Attributes: mediaOpts},
		{Name: "audio", Kind: "block-macro", Description: "An audio player.", Snippet: "audio::${1:clip.mp3}[]", Doc: u("macros/audio-and-video"), Where: block, Attributes: mediaOpts[:1]},
		{Name: "include", Kind: "directive", Description: "Another file's lines, converted with this file's attributes; in a listing, lines= or tag= pick lines.", Snippet: "include::${1:part.adoc}[]", Doc: u("directives/include"), Where: block, Attributes: []AdocAttr{a("lines", "5..10;14"), a("tag", "a // tag::name[] region"), a("tags", "a;b")}},
		{Name: "ifdef", Kind: "directive", Description: "Lines kept when an attribute is set: a,b (any), a+b (all).", Snippet: "ifdef::${1:draft}[]\n${2:Draft text.}\nendif::[]", Doc: u("directives/conditionals"), Where: block},
		{Name: "ifndef", Kind: "directive", Description: "Lines kept when an attribute is not set.", Snippet: "ifndef::${1:draft}[]\n${2:Final text.}\nendif::[]", Doc: u("directives/conditionals"), Where: block},
		{Name: "ifeval", Kind: "directive", Description: "Lines kept when a comparison holds (==, !=, <, <=, >, >=); no code runs.", Snippet: ":level: 2\n\nifeval::[{level} > ${1:1}]\n${2:Text.}\nendif::[]", Doc: u("directives/ifeval"), Where: block},
		{Name: "url", Kind: "inline-macro", Description: "A link; label^ or window=_blank opens a new tab.", Snippet: "https://${1:example.com}[${2:label}]", Doc: u("macros/url-macro"), Where: []string{InInline, InTable}, Attributes: linkAttrs},
		{Name: "link", Kind: "inline-macro", Description: "A link to a page or path.", Snippet: "link:${1:page.html}[${2:label}]", Doc: u("macros/link-macro"), Where: []string{InInline, InTable}, Attributes: linkAttrs},
		{Name: "mailto", Kind: "inline-macro", Description: "An email link.", Snippet: "mailto:${1:ada@example.com}[${2:Mail Ada}]", Doc: u("macros/mailto-macro"), Where: []string{InInline, InTable},
			Attributes: append(slices.Clip(linkAttrs), a("subject", "Asciidoctor's second value, the mail's subject (si keeps only the label)"), a("body", "Asciidoctor's third value, the mail's text (si keeps only the label)"))},
		{Name: "xref", Kind: "inline-macro", Description: "A link to a section or anchor here (<<id>>) or on another page (xref:other.adoc#id[]).", Snippet: "[[${1:setup}]]\nSetup.\n\nSee <<${1:setup}>>.", Doc: u("macros/xref"), Where: []string{InInline, InTable},
			Attributes: []AdocAttr{a("text", "the link text: <<id,text>> or xref:id[text]; none: the section's title")}},
		{Name: "anchor macro", Kind: "inline-macro", Description: "An inline anchor.", Snippet: "anchor:${1:here}[]Text.", Doc: u("attributes/id"), Where: []string{InInline}},
		{Name: "footnote", Kind: "inline-macro", Description: "A footnote, numbered and listed at the end of the slide or page; footnote:id[text] names it for reuse.", Snippet: "Text.footnote:[${1:The note.}]", Doc: u("macros/footnote"), Where: []string{InInline, InTable}},
		{Name: "inline image", Kind: "inline-macro", Description: "An image in text.", Snippet: "image:${1:icon.svg}[${2:Icon},20]", Doc: u("macros/images"), Where: []string{InInline, InTable}, Attributes: imageAttrs[:3]},
		{Name: "kbd", Kind: "inline-macro", Description: "Keys (with :experimental: set).", Snippet: "kbd:[${1:Ctrl+C}]", Doc: u("macros/keyboard-macro"), Where: []string{InInline, InTable}},
		{Name: "btn", Kind: "inline-macro", Description: "A button label (with :experimental: set).", Snippet: "btn:[${1:OK}]", Doc: u("macros/ui-macros"), Where: []string{InInline, InTable}},
		{Name: "menu", Kind: "inline-macro", Description: "A menu path (with :experimental: set).", Snippet: "menu:${1:File}[${2:Save}]", Doc: u("macros/ui-macros"), Where: []string{InInline, InTable}},
		{Name: "stem", Kind: "inline-macro", Description: "Inline math; latexmath:[] and asciimath:[] name the notation.", Snippet: "stem:[${1:sqrt(4)}]", Doc: u("stem"), Where: []string{InInline, InTable}},
		{Name: "indexterm", Kind: "inline-macro", Description: "An index term for books; ((term)) shows it, (((term))) does not.", Snippet: "((${1:promise}))", Doc: u("sections/user-index"), Where: []string{InInline}},
		{Name: "pass macro", Kind: "inline-macro", Description: "Text as written; +++raw+++ for raw HTML.", Snippet: "pass:[${1:<u>raw</u>}]", Doc: u("pass/pass-macro"), Where: []string{InInline, InTable}},
		// inline formatting
		{Name: "bold", Kind: "inline", Description: "Bold; **un**constrained inside a word.", Snippet: "*${1:strong}*", Doc: u("text/bold"), Where: []string{InInline, InTable}},
		{Name: "italic", Kind: "inline", Description: "Italic; __un__constrained inside a word.", Snippet: "_${1:emphasis}_", Doc: u("text/italic"), Where: []string{InInline, InTable}},
		{Name: "monospace", Kind: "inline", Description: "Code; `+literal+` keeps the text as written.", Snippet: "`${1:code}`", Doc: u("text/monospace"), Where: []string{InInline, InTable}},
		{Name: "highlight", Kind: "inline", Description: "Marked text; [.role]#text# is a span with that class.", Snippet: "#${1:mark}#", Doc: u("text/highlight"), Where: []string{InInline, InTable}},
		{Name: "superscript and subscript", Kind: "inline", Description: "^super^ and ~sub~.", Snippet: "E=mc^${1:2}^", Doc: u("text/subscript-and-superscript"), Where: []string{InInline, InTable}},
		{Name: "curly quotes", Kind: "inline", Description: "\"`double`\" and '`single`' curly quotes.", Snippet: "\"`${1:quoted}`\"", Doc: u("text/quotation-marks-and-apostrophes"), Where: []string{InInline, InTable}},
		{Name: "replacements", Kind: "inline", Description: "(C) (R) (TM) -- ... -> => <- <= become ©, ®, ™, dashes, an ellipsis and arrows; \\(C) keeps it.", Snippet: "(C) 2026 -- ${1:Acme}", Doc: u("subs/replacements"), Where: []string{InInline, InTable}},
		{Name: "hard break", Kind: "inline", Description: "A line break: + at the end of a line.", Snippet: "${1:First line} +\n${2:Second line}", Doc: u("blocks/hard-line-breaks"), Where: []string{InInline}},
		// lists
		{Name: "unordered list", Kind: "list", Description: "A bulleted list, nested by * count.", Snippet: "* ${1:First}\n** ${2:Nested}", Doc: u("lists/unordered"), Where: block},
		{Name: "ordered list", Kind: "list", Description: "A numbered list; [start=4], [%reversed] and a numbering style.", Snippet: ". ${1:First}\n. ${2:Second}", Doc: u("lists/ordered"), Where: block, Attributes: []AdocAttr{a("start", "the first number"), a("options", "reversed counts down", "reversed")}, Values: []string{"arabic", "decimal", "loweralpha", "upperalpha", "lowerroman", "upperroman", "lowergreek"}},
		{Name: "checklist", Kind: "list", Description: "A checklist.", Snippet: "* [x] ${1:Done}\n* [ ] ${2:To do}", Doc: u("lists/checklist"), Where: block},
		{Name: "description list", Kind: "list", Description: "Terms and their descriptions.", Snippet: "${1:Term}:: ${2:What it means}", Doc: u("lists/description"), Where: block},
		{Name: "horizontal", Kind: "list", Description: "A description list as two columns.", Snippet: "[horizontal]\n${1:Term}:: ${2:What it means}", Doc: u("lists/horizontal"), Where: []string{InAttrLine}},
		{Name: "qanda", Kind: "list", Description: "Questions and answers.", Snippet: "[qanda]\n${1:Why?}:: ${2:Because.}", Doc: u("lists/qanda"), Where: []string{InAttrLine}},
		{Name: "list continuation", Kind: "list", Description: "+ attaches the next block to the item.", Snippet: "* ${1:Item}\n+\n----\ncode\n----", Doc: u("lists/continuation"), Where: block},
		// tables
		{Name: "table", Kind: "table", Description: "A table; a plain one becomes a Markdown table, any other Asciidoctor's tableblock.", Snippet: "[cols=\"1,3\",options=header]\n|===\n|${1:Service} |${2:Port}\n|checkout |8080\n|===", Doc: u("tables/build-a-basic-table"), Where: []string{InAttrLine, InBlock}, Attributes: tableAttrs},
		{Name: "csv table", Kind: "table", Description: "A table from CSV (,===), DSV (:===) or format=tsv.", Snippet: ",===\n${1:Service},${2:Port}\ncheckout,8080\n,===", Doc: u("tables/data-format"), Where: block},
		{Name: "column widths", Kind: "table", Description: "Relative widths, repeats (3*) and ~ autowidth columns.", Snippet: "[cols=\"${1:1,3}\"]\n|===\n|a |b\n|===", Doc: u("tables/adjust-column-widths"), Where: []string{InAttrLine}},
		{Name: "column alignment", Kind: "table", Description: "< ^ > horizontal and .< .^ .> vertical alignment.", Snippet: "[cols=\"<,^,>\"]\n|===\n|left |center |right\n|===", Doc: u("tables/align-by-column"), Where: []string{InAttrLine}},
		{Name: "cell style", Kind: "table", Description: "a| AsciiDoc, l| literal, m| monospace, s| strong, e| emphasis, h| header.", Snippet: "|===\n|Name |Code\n|retry m|${1:retry()}\n|===", Doc: u("tables/format-column-content"), Where: []string{InTable}, Values: []string{"a", "l", "m", "s", "e", "h", "d"}},
		{Name: "cell span", Kind: "table", Description: "2+| spans columns, .3+| rows, 2.3+| both; 3*| repeats a cell.", Snippet: "[cols=\"1,1\"]\n|===\n2+|${1:Both columns}\n|a |b\n|===", Doc: u("tables/span-cells"), Where: []string{InTable}},
		{Name: "table frame and grid", Kind: "table", Description: "Borders around and between cells, and striped rows.", Snippet: "[frame=${1:ends},grid=${2:rows},stripes=${3:even}]\n|===\n|a |b\n|===", Doc: u("tables/borders"), Where: []string{InAttrLine}},
		{Name: "table width", Kind: "table", Description: "The table's width in %, or %autowidth.", Snippet: "[width=${1:50%}]\n|===\n|a |b\n|===", Doc: u("tables/table-ref"), Where: []string{InAttrLine}},
		{Name: "table footer", Kind: "table", Description: "The last row as a footer.", Snippet: "[%header%footer]\n|===\n|Item |Cost\n|Box |3\n|Total |3\n|===", Doc: u("tables/add-footer-row"), Where: []string{InAttrLine}},
		// extensions si adds (also the project's own: CatalogFor)
		{Name: "tabs", Kind: "extension", Description: "Asciidoctor Tabs: one tab per term, each holding a code block; si's <!-- tabs -->.", Snippet: "[tabs]\n====\n${1:Java}::\n+\n[source,java]\n----\nretry();\n----\n${2:Python}::\n+\n[source,python]\n----\nretry()\n----\n====", Doc: "https://github.com/asciidoctor/asciidoctor-tabs", Where: []string{InAttrLine, InBlock}},
		{Name: "term", Kind: "extension", Description: "A glossary term: its meaning shown on hover (<abbr>).", Snippet: "term:${1:API}[${2:Application Programming Interface}]", Doc: "https://docs.asciidoctor.org/asciidoctor/latest/extensions/inline-macro-processor/", Where: []string{InInline, InTable}},
	}
	// admonitions
	for _, n := range []string{"NOTE", "TIP", "IMPORTANT", "WARNING", "CAUTION"} {
		e = append(e,
			AdocEntry{Name: n, Kind: "admonition", Description: "An admonition paragraph (si's > [!" + n + "] alert).", Snippet: n + ": ${1:Text.}", Doc: u("blocks/admonitions"), Where: block},
			AdocEntry{Name: "[" + n + "]", Kind: "admonition", Description: "An admonition block: several blocks inside.", Snippet: "[" + n + "]\n====\n${1:Text.}\n====", Doc: u("blocks/admonitions"), Where: []string{InAttrLine, InBlock}})
	}
	// diagram blocks: Asciidoctor Diagram's [kind] + a literal block, as si's own fences
	styles := make([]string, 0, len(deck.BuiltinBlockStyles))
	for k := range deck.BuiltinBlockStyles {
		styles = append(styles, k)
	}
	sort.Strings(styles)
	for _, k := range styles {
		e = append(e, AdocEntry{Name: "[" + k + "]", Kind: "extension", Description: "A " + k + " diagram: the block becomes si's ```" + k + " fence; named attributes become its options.",
			Snippet: "[" + k + "]\n....\n${1:" + k + " lines (si rules " + k + ")}\n....", Doc: "https://docs.asciidoctor.org/diagram-extension/latest/", Where: []string{InAttrLine, InBlock}})
	}
	// attributes
	attr := func(name, desc, doc, def string, values ...string) AdocEntry {
		snip := ":" + name + ":"
		if len(values) > 0 && values[0] != "" {
			snip += " ${1:" + values[0] + "}"
		} else if def != "" {
			snip += " ${1:" + def + "}"
		}
		return AdocEntry{Name: name, Kind: "attribute", Description: desc, Snippet: snip, Doc: doc, Where: []string{InHeader, InBlock}, Values: values, Default: def}
	}
	e = append(e,
		AdocEntry{Name: "document title", Kind: "attribute", Description: "The title: title: and the title slide; the author and revision lines follow it.", Snippet: "= ${1:Title}\n${2:Ada Reyes <ada@example.com>}\nv${3:1.0}, 2026-11-04", Doc: u("document/header"), Where: []string{InHeader}},
		attr("toc", "The table of contents.", u("toc"), "", "auto", "left", "right", "macro", "preamble"),
		attr("toclevels", "How deep the contents go.", u("toc"), "2", "1", "2", "3", "4", "5"),
		attr("toc-title", "The contents' title.", u("toc"), "Table of Contents"),
		attr("sectnums", "Number the sections (1., 1.1.).", u("sections/numbers"), "", onOff...),
		attr("sectnumlevels", "How deep numbers go.", u("sections/numbers"), "3", "1", "2", "3", "4", "5"),
		attr("sectids", "Give sections ids (:sectids!: turns them off).", u("sections/auto-ids"), "", onOff...),
		attr("idprefix", "The start of a section's id.", u("sections/auto-ids"), "_"),
		attr("idseparator", "What joins the words of an id.", u("sections/auto-ids"), "_"),
		attr("experimental", "Turns on kbd:, btn: and menu:.", u("macros/keyboard-macro"), "", onOff...),
		attr("stem", "The notation of stem:[] and [stem].", u("stem"), "asciimath", "asciimath", "latexmath"),
		attr("source-language", "The language of a [source] block that names none.", u("verbatim/source-blocks"), "", "go", "java", "python", "bash"),
		attr("imagesdir", "Where image paths start.", u("macros/images"), "images"),
		attr("hardbreaks-option", "Keep line breaks in every paragraph.", u("blocks/hard-line-breaks"), "", onOff...),
		attr("appendix-caption", "The word before an appendix's letter.", u("sections/appendix"), "Appendix"),
		attr("table-frame", "Every table's frame.", u("tables/borders"), "all", "all", "ends", "sides", "none"),
		attr("table-grid", "Every table's grid.", u("tables/borders"), "all", "all", "rows", "cols", "none"),
		attr("table-stripes", "Every table's stripes.", u("tables/striping"), "none", "none", "even", "odd", "all", "hover"),
		attr("theme", "si's theme (front matter theme:).", u("document/header"), "studio", assets.ThemeNames()...),
		attr("type", "si's document type (front matter type:).", u("document/header"), "deck", deck.Types...),
		attr("description", "The page's description (front matter description:).", u("document/header"), "What this page is about"),
		attr("aspect", "A deck's shape (front matter aspect:).", u("document/header"), "16:9", "16:9", "4:3", "16:10"),
		AdocEntry{Name: "attribute reference", Kind: "attribute", Description: "An attribute's value; undefined ones stay as written and si check warns.", Snippet: ":${1:product}: Acme\n\n{${1:product}}", Doc: u("attributes/reference-attributes"), Where: []string{InInline, InTable}},
		AdocEntry{Name: "counter", Kind: "attribute", Description: "{counter:name} numbers, {counter2:name} counts silently, {counter:name:A} starts at a value.", Snippet: "Step {counter:${1:step}}.", Doc: u("attributes/counters"), Where: []string{InInline, InTable}},
		AdocEntry{Name: "character attributes", Kind: "attribute", Description: "Built-in characters: {nbsp} {sp} {empty} {zwsp} {amp} {lt} {gt} {quot} {apos} {plus} {vbar} {caret} {tilde} {startsb} {endsb} {deg} …", Snippet: "a{nbsp}b", Doc: u("attributes/character-replacement-ref"), Where: []string{InInline, InTable},
			Values: []string{"empty", "sp", "nbsp", "zwsp", "wj", "amp", "lt", "gt", "quot", "apos", "plus", "brvbar", "vbar", "caret", "backtick", "tilde", "startsb", "endsb", "deg", "two-colons", "two-semicolons", "cpp", "pp", "ldquo", "rdquo", "lsquo", "rsquo"}},
		AdocEntry{Name: "document attributes", Kind: "attribute", Description: "The file and the date: {docname}, {docfile}, {docdir}, {localdate}, {localtime}, {localyear}, {docdate}, {docyear}.", Snippet: "Built on {${1:localdate}}.", Doc: u("attributes/document-attributes-ref"), Where: []string{InInline, InTable},
			Values: []string{"docname", "docfile", "docdir", "docfilesuffix", "localdate", "localtime", "localyear", "docdate", "docyear"}},
	)
	e = append(e, builtinAttrs(attr, e)...)
	snippets := []CatalogSnippet{
		{"AsciiDoc deck", "A deck in AsciiDoc: the header, two slides and the teleprompter", "= ${1:Title}\n:theme: studio\n\n== ${2:First slide}\n\n${3:Key point}\n\nNotes: ${4:What you say.}\n\n== ${5:Second slide}\n\n* ${6:Point}\n", []string{"deck"}},
		{"AsciiDoc article", "An article in AsciiDoc with contents and a code listing", "= ${1:Title}\n:type: article\n:toc: left\n\n== ${2:Section}\n\n${3:Text.}\n\n[source,go]\n----\n${4:code}\n----\n", []string{"article"}},
		{"AsciiDoc tabs", "Code in tabs, one per language", "[tabs]\n====\n${1:Java}::\n+\n[source,java]\n----\n${2:retry();}\n----\n${3:Python}::\n+\n[source,python]\n----\n${4:retry()}\n----\n====\n", []string{"article", "guide"}},
	}
	return AdocCatalog{Version: AdocVersion, Asciidoctor: AsciidoctorVersion, Entries: e, Snippets: snippets}
}

var (
	adocPatternExample = map[string]string{"backend": "html5", "basebackend": "html", "doctype": "article", "filetype": "html"}
	adocPatternRE      = regexp.MustCompile(`<([a-z]+)>`)
	adocDefaultRE      = regexp.MustCompile(`\(([^)]+)\)`)
	adocValueRE        = regexp.MustCompile(`^\(?[a-z0-9][a-z0-9.-]*\)?$`)
	adocSINote         = map[string]string{
		adocSIValue: " si keeps it as a value for {%s} references; it changes nothing else.",
		adocSIUnset: " si does not set it, so {%s} stays as written.",
		adocSIWarns: " si check warns: si does not apply it.",
	}
)

// builtinAttrs are Asciidoctor's built-in document attributes that have no
// entry of their own in have: each with its description, documentation
// link and how si treats it.
func builtinAttrs(attr func(name, desc, doc, def string, values ...string) AdocEntry, have []AdocEntry) []AdocEntry {
	listed := map[string]bool{}
	for _, x := range have {
		if x.Kind == "attribute" {
			listed[x.Name] = true
		}
	}
	var out []AdocEntry
	for _, b := range adocBuiltinAttrs {
		if listed[b.name] {
			continue
		}
		desc := b.desc
		if v, ok := strings.CutPrefix(b.values, "any "); ok {
			desc += " Default: " + strings.Trim(v, "()") + "."
		} else if b.values != "" && b.values != "empty" && b.values != "any" {
			desc += " Values: " + b.values + "."
		}
		if adocPatternRE.MatchString(b.name) && b.si == adocSIUnset {
			desc += " si does not set it, so ifdef:: on it keeps nothing."
		} else if n, ok := adocSINote[b.si]; ok {
			desc += strings.Replace(n, "%s", b.name, 1)
		}
		var x AdocEntry
		switch {
		case adocPatternRE.MatchString(b.name): // backend-<backend>: set when the backend is that one
			name := adocPatternRE.ReplaceAllStringFunc(b.name, func(m string) string { return adocPatternExample[m[1:len(m)-1]] })
			x = AdocEntry{Name: b.name, Kind: "attribute", Description: desc, Snippet: "ifdef::" + name + "[]\n${1:Text.}\nendif::[]", Doc: b.doc, Where: []string{InBlock}}
		case b.intrinsic:
			x = AdocEntry{Name: b.name, Kind: "attribute", Description: desc, Snippet: "{" + b.name + "}", Doc: b.doc, Where: []string{InInline, InTable}}
		default:
			def := ""
			if m := adocDefaultRE.FindStringSubmatch(b.values); m != nil {
				def = m[1]
			} else if v, ok := strings.CutPrefix(b.values, "any "); ok {
				def = strings.Trim(v, "()")
			}
			var values []string
			for _, v := range strings.Fields(b.values) {
				if !adocValueRE.MatchString(v) || slices.Contains([]string{"any", "empty", "integer", "number", "character"}, v) {
					values = nil
					break
				}
				values = append(values, strings.Trim(v, "()"))
			}
			x = attr(b.name, desc, b.doc, def, values...)
			if b.values == "any" {
				x.Snippet += " ${1:text}"
			} else if def != "" {
				x.Snippet = ":" + b.name + ": ${1:" + def + "}"
			}
			if b.header {
				x.Where = []string{InHeader}
			}
		}
		x.SI = b.si
		out = append(out, x)
	}
	return out
}
