package bookexport

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// twoChapters is a book whose two chapters both have {#cost} and link to it.
func twoChapters(t *testing.T) *Book {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("_nav.md", "---\ntitle: Costs\ntype: book\n---\n\n- [One](ch1.md)\n- [Two](ch2.md)\n")
	write("ch1.md", "# One\n\nPrice is \\$20 and \\*no star\\* &amp; more.\n\n## Cost {#cost .wide}\n\nSee [the cost](#cost).\n")
	write("ch2.md", "# Two\n\n## Cost {#cost}\n\nSee [this cost](#cost).\n")
	g, err := deck.LoadGuide(dir)
	if err != nil {
		t.Fatal(err)
	}
	b, err := FromGuide(g, nil)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Issue #91.1: \$ is a dollar in every export, and the Markdown export's
// escape reads back as the same text.
func TestEscapesInExports(t *testing.T) {
	b := twoChapters(t)
	const text = "Price is $20 and *no star* & more."
	if got := b.Chapters[0].Blocks[0].Runs[0].Text; got != text {
		t.Fatalf("model text = %q, want %q", got, text)
	}
	md := chapterMarkdown(b.Chapters[0], nil, 1)
	if !strings.Contains(md, `Price is \$20 and \*no star\* & more.`) {
		t.Errorf("md:\n%s", md)
	}
	c := newConv(nil)
	c.slugs = map[string]bool{}
	back := c.blocks(md, "", "", "", "")
	if got := back[1].Runs[0].Text; got != text {
		t.Errorf("md read back = %q, want %q", got, text)
	}
	data, err := EPUB(b, Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, files := unzip(t, data)
	if ch := string(files["OEBPS/ch01.xhtml"]); !strings.Contains(ch, "Price is $20 and *no star* &amp; more.") {
		t.Errorf("epub:\n%s", ch)
	}
	data, err = Docx(b, Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, files = unzip(t, data)
	if doc := string(files["word/document.xml"]); !strings.Contains(doc, "Price is $20 and *no star* &amp; more.") {
		t.Errorf("docx:\n%s", doc)
	}
	if rtf := RTF(b, Options{}); !strings.Contains(rtf, "Price is $20 and *no star* & more.") {
		t.Errorf("rtf lacks the plain text")
	}
}

// Issue #91.2 and .4: ids are unique per book in the one-file Markdown and the
// .docx, prefixed as the one-file HTML book does, links following; a chapter's
// own file keeps its ids; classes are kept.
func TestIDsUniquePerBook(t *testing.T) {
	b := twoChapters(t)
	md := Markdown(b, nil)
	for _, want := range []string{"## Cost {#c-ch1-cost .wide}", "See [the cost](#c-ch1-cost).", "## Cost {#c-ch2-cost}", "See [this cost](#c-ch2-cost)."} {
		if !strings.Contains(md, want) {
			t.Errorf("book.md lacks %q:\n%s", want, md)
		}
	}
	if one := chapterMarkdown(b.Chapters[0], nil, 1); !strings.Contains(one, "{#cost .wide}") || !strings.Contains(one, "(#cost)") {
		t.Errorf("a chapter's own file keeps its ids:\n%s", one)
	}
	data, err := Docx(b, Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, files := unzip(t, data)
	doc := string(files["word/document.xml"])
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`<w:bookmarkStart w:id="\d+" w:name="([^"]*)"`).FindAllStringSubmatch(doc, -1) {
		if seen[m[1]] {
			t.Errorf("bookmark %q twice", m[1])
		}
		seen[m[1]] = true
	}
	for _, want := range []string{`w:name="c-ch1-cost"`, `w:name="c-ch2-cost"`, `<w:hyperlink w:anchor="c-ch1-cost">`, `<w:hyperlink w:anchor="c-ch2-cost">`} {
		if !strings.Contains(doc, want) {
			t.Errorf("document.xml lacks %s", want)
		}
	}
}

// Issue #91.3: the .docx holds Word's own equations for the common LaTeX.
func TestOMML(t *testing.T) {
	for _, c := range []struct {
		tex  string
		want []string
	}{
		{`\frac{a}{b}`, []string{`<m:f><m:num><m:r><m:t xml:space="preserve">a</m:t></m:r></m:num><m:den>`}},
		{`x^2 + y_i`, []string{`<m:sSup><m:e>`, `<m:sSub><m:e>`}},
		{`x_i^2`, []string{`<m:sSubSup>`}},
		{`\sqrt{x}`, []string{`<m:rad><m:radPr><m:degHide m:val="1"/></m:radPr><m:deg/><m:e>`}},
		{`\sqrt[3]{x}`, []string{`<m:rad><m:deg><m:r><m:t xml:space="preserve">3</m:t></m:r></m:deg>`}},
		{`\alpha \le \Omega \times \infty`, []string{"α", "≤", "Ω", "×", "∞"}},
		{`\sum_{i=1}^{n} i^2`, []string{`<m:nary><m:naryPr><m:chr m:val="∑"/><m:limLoc m:val="undOvr"/></m:naryPr><m:sub>`, `<m:e><m:sSup>`}},
		{`\int_0^1 f(x)\,dx`, []string{`<m:chr m:val="∫"/><m:limLoc m:val="subSup"/>`}},
		{`\int f`, []string{`<m:r><m:t xml:space="preserve">∫</m:t></m:r>`}},
		{`\prod_{k} a_k`, []string{`<m:chr m:val="∏"/>`, `<m:supHide m:val="1"/>`}},
		{`\lim_{x \to 0} \sin x`, []string{`<m:limLow><m:e><m:r><m:rPr><m:sty m:val="p"/></m:rPr><m:t xml:space="preserve">lim</m:t>`, `<m:func><m:fName>`}},
		{`\sin^2 x`, []string{`<m:sSup><m:e><m:r><m:rPr><m:sty m:val="p"/></m:rPr><m:t xml:space="preserve">sin</m:t>`}},
		{`\text{rate} = {a + b}`, []string{`<m:rPr><m:nor/></m:rPr><m:t xml:space="preserve">rate</m:t>`}},
		{`\left( \frac{a}{b} \right)`, []string{`<m:d><m:dPr><m:begChr m:val="("/><m:endChr m:val=")"/></m:dPr><m:e><m:f>`}},
		{`\binom{n}{k}`, []string{`<m:fPr><m:type m:val="noBar"/></m:fPr>`, `<m:begChr m:val="("/>`}},
		{`\hat{x} + \bar{y} + \vec{v}`, []string{`<m:acc><m:accPr><m:chr m:val="` + "\u0302" + `"/>`, `<m:bar>`}},
		{`\mathbf{v} \in \mathbb{R}`, []string{`<m:sty m:val="b"/>`, `<m:scr m:val="double-struck"/>`}},
		{`\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, []string{`<m:m><m:mPr>`, `<m:count m:val="2"/>`, `<m:mr><m:e>`}},
		{`f(x) = \begin{cases} 1 & x > 0 \\ 0 & \text{else} \end{cases}`, []string{`<m:begChr m:val="{"/><m:endChr m:val=""/>`, `<m:mcJc m:val="left"/>`, "&gt;"}},
	} {
		for _, display := range []bool{false, true} {
			got, ok := OMML(c.tex, display)
			if !ok {
				t.Errorf("%s: no OMML", c.tex)
				continue
			}
			wellFormed(t, c.tex, []byte(`<w:p xmlns:w="w" xmlns:m="m">`+got+`</w:p>`))
			if strings.HasPrefix(got, `<m:oMathPara><m:oMath>`) != display || strings.Contains(got, "\u2061") {
				t.Errorf("%s (display %v): %s", c.tex, display, got)
			}
			for _, want := range c.want {
				if !strings.Contains(got, want) {
					t.Errorf("%s lacks %s:\n%s", c.tex, want, got)
				}
			}
		}
	}
	if got, ok := OMML(`\notacommand{x}`, false); ok {
		t.Errorf("an unknown command has no OMML, got %s", got)
	}
}

// The .docx writes the equation, and the LaTeX only where there is none.
func TestDocxMath(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "note.md")
	os.WriteFile(p, []byte("---\ntype: article\ntitle: Math\n---\n\n# Math\n\nRate $\\frac{w}{r}$ and $\\notacommand{x}$[^n].\n\n$$\n\\sum_i w_i\n$$\n\n[^n]: With $x^2$.\n"), 0o600)
	d, err := deck.Parse(p)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Docx(FromDeck(d, nil), Options{})
	if err != nil {
		t.Fatal(err)
	}
	_, files := unzip(t, data)
	doc, notes := string(files["word/document.xml"]), string(files["word/footnotes.xml"])
	wellFormed(t, "word/document.xml", files["word/document.xml"])
	wellFormed(t, "word/footnotes.xml", files["word/footnotes.xml"])
	for _, want := range []string{`xmlns:m="http://schemas.openxmlformats.org/officeDocument/2006/math"`, `<m:oMath><m:f>`, `<m:oMathPara><m:oMath><m:nary>`,
		`<w:rFonts w:ascii="Cambria Math" w:hAnsi="Cambria Math"/><w:i/></w:rPr><w:t xml:space="preserve">\notacommand{x}</w:t>`} {
		if !strings.Contains(doc, want) {
			t.Errorf("document.xml lacks %s:\n%s", want, doc)
		}
	}
	if !strings.Contains(notes, `xmlns:m=`) || !strings.Contains(notes, `<m:oMath><m:sSup>`) {
		t.Errorf("footnotes.xml: %s", notes)
	}
}
