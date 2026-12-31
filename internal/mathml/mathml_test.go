package mathml

import (
	"strings"
	"testing"
)

func TestTeX(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`x^2`, `<msup><mi>x</mi><mn>2</mn></msup>`},
		{`a_{ij}`, `<msub><mi>a</mi><mrow><mi>i</mi><mi>j</mi></mrow></msub>`},
		{`\frac{1}{2}`, `<mfrac><mrow><mn>1</mn></mrow><mrow><mn>2</mn></mrow></mfrac>`},
		{`\sqrt{x}`, `<msqrt><mrow><mi>x</mi></mrow></msqrt>`},
		{`\sqrt[3]{x}`, `<mroot><mrow><mi>x</mi></mrow><mrow><mn>3</mn></mrow></mroot>`},
		{`\alpha + \beta`, `<mi>α</mi><mo>+</mo><mi>β</mi>`},
		{`\sum_{i=1}^{n} i`, `<munderover><mo largeop="true">∑</mo>`},
		{`\int_0^1 f`, `<msubsup><mo largeop="true">∫</mo><mn>0</mn><mn>1</mn></msubsup>`},
		{`\text{if } x`, `<mtext>if </mtext>`},
		{`\left( x \right)`, `<mo fence="true" stretchy="true">(</mo><mi>x</mi><mo fence="true" stretchy="true">)</mo>`},
		{`\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, `<mtable><mtr><mtd><mi>a</mi></mtd><mtd><mi>b</mi></mtd></mtr><mtr><mtd><mi>c</mi></mtd><mtd><mi>d</mi></mtd></mtr></mtable>`},
		{`\mathbb{R}`, `<mi mathvariant="double-struck">R</mi>`},
		{`\hat{x}`, `<mover accent="true"><mrow><mi>x</mi></mrow><mo>^</mo></mover>`},
		{`\sin x`, `<mi mathvariant="normal">sin</mi><mo>&#x2061;</mo><mi>x</mi>`},
		{`E = mc^2`, `<mi>E</mi><mo>=</mo><mi>m</mi><msup><mi>c</mi><mn>2</mn></msup>`},
		{`3.14`, `<mn>3.14</mn>`},
		{`f'(x)`, `<msup><mi>f</mi><mo>′</mo></msup>`},
	} {
		got, err := TeX(c.in, false)
		if err != nil {
			t.Errorf("%s: %v", c.in, err)
		}
		if !strings.Contains(got, c.want) {
			t.Errorf("%s:\n got %s\nwant %s", c.in, got, c.want)
		}
	}
	got, err := TeX(`\foo x`, true)
	if err == nil || !strings.Contains(err.Error(), `\foo`) || !strings.Contains(got, "<merror>") || !strings.Contains(got, `display="block"`) {
		t.Errorf("unknown command: %q %v", got, err)
	}
	if got, _ := TeX(`a < b & c`, false); !strings.Contains(got, `<mo>&lt;</mo>`) {
		t.Errorf("escape: %s", got)
	}
}

func TestASCII(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`x^2`, `<msup><mi>x</mi><mn>2</mn></msup>`},
		{`sum_(i=1)^n i^2`, `<munderover><mo movablelimits="true">∑</mo><mrow><mi>i</mi><mo>=</mo><mn>1</mn></mrow><mi>n</mi></munderover>`},
		{`(a+b)/2`, `<mfrac><mrow><mi>a</mi><mo>+</mo><mi>b</mi></mrow><mn>2</mn></mfrac>`},
		{`sqrt(x)`, `<msqrt><mrow><mi>x</mi></mrow></msqrt>`},
		{`alpha -> oo`, `<mi>α</mi><mo>→</mo><mi>∞</mi>`},
		{`[[1,2],[3,4]]`, `<mtable><mtr><mtd><mn>1</mn></mtd><mtd><mn>2</mn></mtd></mtr><mtr><mtd><mn>3</mn></mtd><mtd><mn>4</mn></mtd></mtr></mtable>`},
		{`text(if any) x`, `<mtext>if any</mtext>`},
		{`sin x`, `<mi mathvariant="normal">sin</mi>`},
		{`a <= b`, `<mo>≤</mo>`},
		{`|x|`, `<mo fence="true">|</mo><mi>x</mi><mo fence="true">|</mo>`},
		{`bb(A)`, `<mstyle mathvariant="bold"><mrow><mi>A</mi></mrow></mstyle>`},
	} {
		got, _ := ASCII(c.in, false)
		if !strings.Contains(got, c.want) {
			t.Errorf("%s:\n got %s\nwant %s", c.in, got, c.want)
		}
	}
}
