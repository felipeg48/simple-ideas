package mdx

import (
	"bytes"
	"strings"
	"testing"
)

func render(t *testing.T, o Options, src string) string {
	t.Helper()
	var b bytes.Buffer
	if err := New(o).Convert([]byte(src), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestDialect(t *testing.T) {
	for _, c := range []struct{ in, want, not string }{
		{"Energy $E=mc^2$ here", `<math display="inline">`, ""},
		{"Costs $5 and $10 each", "$5 and $10", "<math"},
		{`A \$5 note $x$`, `$5 note <math`, ""},
		{"$$\n\\frac{a}{b}\n$$\n", `<math display="block"><semantics><mrow><mfrac>`, "<p>"},
		{"$$ x^2 $$\n", `<math display="block">`, "<p>"},
		{"price $5.00 and then a formula $a+b$.", "price $5.00 and then a formula <math", ""},
		{`costs $5 and $10 … \$20 … $x<y$`, "costs $5 and $10 … $20 … <math", ""},
		{"$5-$10 and USD$5", "$5-$10 and USD$5", "<math"},
		{"an inline $$ x^2 $$ double", `an inline <math display="block">`, ""},
		{"Text[^1].\n\n[^1]: The note.\n", `class="footnote-ref"`, ""},
		{"Term\n: Its meaning\n", "<dl>\n<dt>Term</dt>\n<dd>Its meaning</dd>", ""},
		{"## Jitter {#jit .wide}\n", `<h2 id="jit" class="wide">Jitter</h2>`, ""},
		{"## Jitter {#jit data-x=1 data-y=\"2\" data-z=1.5 data-on=true}\n", `<h2 id="jit" data-x="1" data-y="2" data-z="1.5" data-on="true">Jitter</h2>`, ""},
		{"A ==marked== word", `<span class="hl">marked</span>`, ""},
		{"| a |\n|---|\n| b |\n", "<table>", ""},
		{"`$x$`", "<code>$x$</code>", "<math"},
		// issue #91.6: pandoc's closing rule, one line break, a bar in a table cell
		{"$x$5 and $x$y", `<p>$x$5 and <math display="inline"><semantics><mrow><mi>x</mi></mrow>`, "<mn>5</mn>"},
		{"$a and $b$", `<p>$a and <math display="inline"><semantics><mrow><mi>b</mi></mrow>`, "<mi>a</mi>"},
		{"$a +\nb$ ok", `<p><math display="inline"><semantics><mrow><mi>a</mi><mo>+</mo><mi>b</mi></mrow>`, "$"},
		{"$a +\nb +\nc$ no", "<p>$a +\nb +\nc$ no</p>", "<math"},
		{"costs $a lot\nand $5", "<p>costs $a lot\nand $5</p>", "<math"},
		{"| a |\n|---|\n| $a \\| b$ |\n", `<mi>a</mi><mo>|</mo><mi>b</mi>`, "‖"},
		{"$a \\| b$", `<mo>‖</mo>`, ""},
		{"$$\nx\n$$", `<math display="block">`, "$"},
		{"\"quoted\" -- yes...", `&quot;quoted&quot; -- yes...`, "&ldquo;"},
	} {
		got := render(t, Options{}, c.in)
		if !strings.Contains(got, c.want) || c.not != "" && strings.Contains(got, c.not) {
			t.Errorf("%q:\n got %s\nwant %s (not %q)", c.in, got, c.want, c.not)
		}
	}
	if got := render(t, Options{Typographer: true}, `"quoted" -- yes...`); !strings.Contains(got, "&ldquo;quoted&rdquo; &ndash; yes&hellip;") {
		t.Errorf("typographer: %s", got)
	}
	if got := render(t, Options{NoMath: true}, "$x$"); strings.Contains(got, "<math") {
		t.Errorf("no math: %s", got)
	}
	// a $$ with no closing $$ says so, with its line, for si check
	if got := render(t, Options{}, "one\n\n$$\nx\n\nmore text\n"); !strings.Contains(got, `<math data-si-math-open="2" display="block">`) {
		t.Errorf("unclosed $$: %s", got)
	}
	if got := render(t, Options{}, "$$\nx\n$$\n\ntext"); strings.Contains(got, Unclosed) {
		t.Errorf("a closed $$: %s", got)
	}
	if got := render(t, Options{}, `$\nope$`); !strings.Contains(got, `data-si-math-error="unknown \nope"`) {
		t.Errorf("math error: %s", got)
	}
}
