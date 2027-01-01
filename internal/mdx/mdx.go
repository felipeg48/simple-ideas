// Package mdx is si's one Markdown dialect: every part of si that reads
// Markdown (slides and documents, the terminal, book exports, flash cards,
// demo panels) builds its goldmark from here, so a feature never works in one
// output and not another.
//
// The dialect is CommonMark + GFM (tables, task lists, strikethrough,
// autolinks), footnotes, definition lists, heading attributes
// (`## Title {#id .class}`), ==highlight==, GitHub alerts (`> [!NOTE]`) as
// callouts, and math ($…$ inline, $$…$$ on
// its own lines, drawn as MathML). Typographer (curly quotes, dashes,
// ellipses) is opt-in.
package mdx

import (
	"github.com/yuin/goldmark"
	gast "github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	ghtml "github.com/yuin/goldmark/renderer/html"
)

// Options switch the opt-in parts of the dialect.
type Options struct {
	Typographer bool // "quotes" -> “quotes”, -- -> –, ... -> …
	NoMath      bool // $ is only a dollar sign (math off)
}

// FootnotePrefix is the document meta key whose value prefixes footnote ids
// (a deck sets it per slide, so slide 3's note 1 is not slide 5's note 1).
const FootnotePrefix = "si-fn-prefix"

// Extensions are the dialect's goldmark extensions for o.
func Extensions(o Options) []goldmark.Extender {
	ext := []goldmark.Extender{
		extension.GFM,
		extension.DefinitionList,
		extension.NewFootnote(extension.WithFootnoteIDPrefixFunction(footnotePrefix)),
		highlightExt{},
		alertExt{},
	}
	if !o.NoMath {
		ext = append(ext, mathExt{})
	}
	if o.Typographer {
		ext = append(ext, extension.Typographer)
	}
	return ext
}

func footnotePrefix(n gast.Node) []byte {
	if d := n.OwnerDocument(); d != nil {
		if p, ok := d.Meta()[FootnotePrefix].(string); ok {
			return []byte(p)
		}
	}
	return nil
}

// New is the dialect's goldmark with o, raw HTML allowed (si's own
// directives are HTML comments), plus the caller's own options.
func New(o Options, more ...goldmark.Option) goldmark.Markdown {
	opts := []goldmark.Option{
		goldmark.WithExtensions(Extensions(o)...),
		goldmark.WithParserOptions(parser.WithAttribute()),
		goldmark.WithRendererOptions(ghtml.WithUnsafe()),
	}
	return goldmark.New(append(opts, more...)...)
}
