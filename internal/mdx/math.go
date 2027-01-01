package mdx

import (
	"bytes"
	"fmt"
	"html"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/mathml"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

// Math: $x^2$ inline and $$…$$ as a block (on its own lines), LaTeX drawn as
// MathML (internal/mathml). A dollar opens only before a non-space that is
// not a digit and closes only after a non-space and not before a digit
// (pandoc's rule, plus: an amount never opens), so "$5 and $10" and
// "$5.00 … $a+b$" stay money; \$ is always a dollar. The first $ after the
// opening one is the closing one or there is no math ("$x$5 and $x$y" is
// "$x$5 and", then x, then y), and the formula may run over one line break.
// $$…$$ inside a line is display math, as on a line of its own.

// KindMath and KindMathBlock are the AST kinds of inline and block math.
var (
	KindMath      = ast.NewNodeKind("Math")
	KindMathBlock = ast.NewNodeKind("MathBlock")
)

// Math is inline math; Display is $$…$$ inside a line.
type Math struct {
	ast.BaseInline
	TeX     string
	Display bool
}

func (n *Math) Kind() ast.NodeKind { return KindMath }
func (n *Math) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"TeX": n.TeX}, nil)
}

// MathBlock is $$…$$ on lines of its own. Closed is false when the opening $$
// has no closing one (everything below it became the formula); At is where
// the opening $$ is in the source.
type MathBlock struct {
	ast.BaseBlock
	Closed bool
	At     int
}

// Unclosed is the data-si-math-open attribute's name: a $$ block without its
// closing $$ carries it, with the 0-based line of the $$ in the text read,
// for si check.
const Unclosed = "data-si-math-open"

func (n *MathBlock) Kind() ast.NodeKind { return KindMathBlock }
func (n *MathBlock) IsRaw() bool        { return true }
func (n *MathBlock) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, nil, nil)
}

// TeXOf is a math block's formula.
func (n *MathBlock) TeXOf(src []byte) string {
	var b bytes.Buffer
	for i := 0; i < n.Lines().Len(); i++ {
		s := n.Lines().At(i)
		b.Write(s.Value(src))
	}
	return strings.TrimSpace(b.String())
}

type mathInline struct{}

func (mathInline) Trigger() []byte { return []byte{'$'} }

func (mathInline) Parse(parent ast.Node, block text.Reader, pc parser.Context) ast.Node {
	line, _ := block.PeekLine()
	if block.PrecendingCharacter() == '\\' || block.PrecendingCharacter() == '$' {
		return nil
	}
	if bytes.HasPrefix(line, []byte("$$")) {
		end := bytes.Index(line[2:], []byte("$$"))
		if end <= 0 {
			return nil
		}
		tex := string(line[2 : 2+end])
		block.Advance(end + 4)
		return &Math{TeX: strings.TrimSpace(tex), Display: true}
	}
	if len(line) < 3 || line[1] == ' ' || line[1] == '\t' || line[1] == '\n' || line[1] >= '0' && line[1] <= '9' {
		return nil // "$ x" and "$5": a dollar sign, never the start of math
	}
	j, found := closing(line, 2)
	if found && j < 0 {
		return nil
	}
	if found {
		block.Advance(j + 1)
		return &Math{TeX: cellTeX(parent, string(line[1:j]))}
	}
	if line[len(line)-1] != '\n' {
		return nil
	}
	l, pos := block.Position() // the formula may close on the next line
	block.AdvanceLine()
	next, _ := block.PeekLine()
	if j, found = closing(next, 0); !found || j < 0 {
		block.SetPosition(l, pos)
		return nil
	}
	block.Advance(j + 1)
	return &Math{TeX: cellTeX(parent, string(line[1:])+string(next[:j]))}
}

// closing is the index of the first $ in line at or after from that is not
// escaped; found is false when the line has none. The index is -1 when that
// $ cannot close a formula: after a space (or first on its line), or before
// a digit.
func closing(line []byte, from int) (j int, found bool) {
	for j = from; j < len(line); j++ {
		switch line[j] {
		case '\\':
			j++
		case '$':
			if j == 0 || line[j-1] == ' ' || line[j-1] == '\t' || line[j-1] == '\n' || j+1 < len(line) && line[j+1] >= '0' && line[j+1] <= '9' {
				return -1, true
			}
			return j, true
		}
	}
	return 0, false
}

// cellTeX is a formula's LaTeX as written: in a table cell a | is written \|
// (the table would end the cell there), so \| is a bar, not LaTeX's ‖.
func cellTeX(parent ast.Node, tex string) string {
	for p := parent; p != nil; p = p.Parent() {
		if p.Kind() == east.KindTableCell {
			return strings.ReplaceAll(tex, `\|`, "|")
		}
	}
	return tex
}

type mathBlockParser struct{}

func (mathBlockParser) Trigger() []byte { return []byte{'$'} }

func (mathBlockParser) Open(parent ast.Node, reader text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, seg := reader.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 {
		return nil, parser.NoChildren
	}
	t := bytes.TrimSpace(line[pos:])
	if !bytes.HasPrefix(t, []byte("$$")) {
		return nil, parser.NoChildren
	}
	rest := bytes.TrimSpace(t[2:])
	n := &MathBlock{At: seg.Start + bytes.Index(line, []byte("$$"))}
	if len(rest) > 0 { // $$ x $$ on one line, or $$ x … closed below
		if bytes.HasSuffix(rest, []byte("$$")) {
			body := rest[:len(rest)-2]
			if bytes.Contains(body, []byte("$$")) {
				return nil, parser.NoChildren // $$a$$ text $$b$$: inline
			}
			start := seg.Start + bytes.Index(line, body)
			n.Lines().Append(text.NewSegment(start, start+len(body)))
			n.Closed = true
			advanceLine(reader, line)
			return n, parser.Close
		}
		start := seg.Start + bytes.Index(line, rest)
		n.Lines().Append(text.NewSegment(start, seg.Stop))
	}
	advanceLine(reader, line)
	return n, parser.NoChildren
}

// advanceLine moves to the end of line, before its line break: the last line
// of a text has none.
func advanceLine(reader text.Reader, line []byte) {
	n := len(line)
	if n > 0 && line[n-1] == '\n' {
		n--
	}
	reader.Advance(n)
}

func (mathBlockParser) Continue(node ast.Node, reader text.Reader, pc parser.Context) parser.State {
	line, seg := reader.PeekLine()
	if util.IsBlank(line) && len(line) == 0 {
		return parser.Close
	}
	t := bytes.TrimRight(line, " \t\r\n")
	if bytes.HasSuffix(t, []byte("$$")) {
		body := t[:len(t)-2]
		node.Lines().Append(text.NewSegment(seg.Start, seg.Start+len(body)))
		node.(*MathBlock).Closed = true
		advanceLine(reader, line)
		return parser.Close
	}
	node.Lines().Append(seg)
	advanceLine(reader, line)
	return parser.Continue | parser.NoChildren
}

func (mathBlockParser) Close(node ast.Node, reader text.Reader, pc parser.Context) {}
func (mathBlockParser) CanInterruptParagraph() bool                                { return true }
func (mathBlockParser) CanAcceptIndentedLine() bool                                { return false }

// Render draws a formula as MathML; a formula with commands it does not know
// carries data-si-math-error, which si check reports.
func Render(tex string, display bool) string {
	out, err := mathml.TeX(tex, display)
	if err != nil {
		out = strings.Replace(out, "<math ", `<math data-si-math-error="`+html.EscapeString(err.Error())+`" `, 1)
	}
	return out
}

type mathRenderer struct{}

func (mathRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(KindMath, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			m := n.(*Math)
			w.WriteString(Render(m.TeX, m.Display))
		}
		return ast.WalkSkipChildren, nil
	})
	reg.Register(KindMathBlock, func(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			m := n.(*MathBlock)
			out := Render(m.TeXOf(src), true)
			if !m.Closed { // si check names the line
				out = strings.Replace(out, ` display="`, fmt.Sprintf(` %s="%d" display="`, Unclosed, bytes.Count(src[:m.At], []byte("\n"))), 1)
			}
			w.WriteString(out + "\n")
		}
		return ast.WalkSkipChildren, nil
	})
}

type mathExt struct{}

func (mathExt) Extend(m goldmark.Markdown) {
	m.Parser().AddOptions(
		parser.WithInlineParsers(util.Prioritized(mathInline{}, 150)),
		parser.WithBlockParsers(util.Prioritized(mathBlockParser{}, 150)),
	)
	m.Renderer().AddOptions(renderer.WithNodeRenderers(util.Prioritized(mathRenderer{}, 150)))
}
