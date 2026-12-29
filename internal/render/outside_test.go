package render

import (
	"strings"
	"testing"
)

func TestOutsideScripts(t *testing.T) {
	h := `<p>a</p><style>p{}</style><b>b</b><script>if((x))y()</script><i>c</i><script>open`
	got := outsideScripts(h, strings.ToUpper)
	want := `<P>A</P><style>p{}</style><B>B</B><script>if((x))y()</script><I>C</I><script>open`
	if got != want {
		t.Fatalf("got %s", got)
	}
}
