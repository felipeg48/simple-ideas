package render

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/brand"
)

// TestRemoteThemeFonts: a theme fetched from a URL brings the fonts beside it
// inline, so the built page stays one file.
func TestRemoteThemeFonts(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/t/theme.css":
			w.Write([]byte("/* si theme: Remote · extends studio */\n@font-face{font-family:X;src:url(\"fonts/x.woff2\") format(\"woff2\")}\n:root{--si-accent:#123456}\n"))
		case "/t/fonts/x.woff2":
			w.Write([]byte("wOF2fake"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	name, css, err := ThemeLayer(ts.URL+"/t/theme.css", "")
	if err != nil || name != "custom" {
		t.Fatalf("%s %v", name, err)
	}
	if !strings.Contains(css, "data:font/woff2;base64,d09GMmZha2U=") || !strings.Contains(css, "#123456") {
		t.Fatalf("font not inlined: %.300s", css)
	}
	if got := brand.CommunityTheme("community:Bistro@v1"); got != "https://raw.githubusercontent.com/felipeg48/simple-ideas-themes/v1/themes/bistro/theme.css" {
		t.Errorf("community address: %s", got)
	}
}
