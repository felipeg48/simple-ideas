package render

import (
	"path/filepath"
	"strings"
	"testing"
)

const testGreeting = "---\ntype: greeting\ntitle: Happy Holidays\noccasion: christmas\nto: Ada\nfrom: The Northwind team\n---\n\n## Front\n\n# Happy Holidays\n\n## Inside\n\nThank you for the year.\n\n## Back\n\nPrinted in December\n"

func TestGreetingPage(t *testing.T) {
	dir := writeFiles(t, map[string]string{"card.md": testGreeting,
		"fold.md": "---\ntype: greeting\noccasion: none\nprint: fold\n---\n\n## Front\n\n# Hi\n"})
	res, page := renderLab(t, filepath.Join(dir, "card.md"), Options{})
	if len(res.Problems) != 0 {
		t.Errorf("problems: %v", res.Problems)
	}
	for _, want := range []string{
		`<body class="si-gc-page" data-si-doc="greeting">`, `<figure class="si-gc has-back" data-occasion="christmas">`,
		`<span class="si-gc-to">To Ada</span>`, `<div class="si-gc-say"><h1>Happy Holidays</h1>`,
		`<p>Thank you for the year.</p>`, `<p class="si-gc-from">The Northwind team</p>`, `<p>Merry Christmas</p>`,
		`<p>Printed in December</p>`, `font-family:"Fraunces"`, `@page{size:210mm 148mm;margin:0}`,
		`class="si-gc-open"`, "window.siGreeting", `<canvas class="si-gc-sky"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, `font-family:"Creepster"`) || strings.Contains(page, "data-step=") {
		t.Error("a page carries only its occasion's face, and its card is not a build step")
	}
	_, fold := renderLab(t, filepath.Join(dir, "fold.md"), Options{})
	if !strings.Contains(fold, `@page{size:210mm 297mm;margin:0}`) || !strings.Contains(fold, `setAttribute('data-si-print','fold')`) ||
		!strings.Contains(fold, `data-occasion="none"`) || strings.Contains(fold, "@font-face{font-family:") {
		t.Error("print: fold, occasion: none")
	}
}

func TestGreetingOnASlide(t *testing.T) {
	dir := writeFiles(t, map[string]string{"card.md": testGreeting,
		"talk.md": "---\ntitle: T\n---\n\n# T\n\n---\n\n## Thanks\n\n<!-- greeting: card.md -->\n\nNotes: [CLICK] Inside.\n\n---\n\n## Gone\n\n<!-- greeting: nope.md -->\n"})
	res, page := renderLab(t, filepath.Join(dir, "talk.md"), Options{})
	for _, want := range []string{`<figure class="si-gc has-back" data-occasion="christmas" data-step="1">`, "window.siGreeting", `font-family:"Fraunces"`} {
		if !strings.Contains(page, want) {
			t.Errorf("deck lacks %q", want)
		}
	}
	if strings.Contains(page, `class="si-gc-open"`) {
		t.Error("a slide's card opens on the click, with no button")
	}
	if len(res.Problems) != 1 || !strings.Contains(res.Problems[0].Msg, "greeting: nope.md") {
		t.Errorf("problems: %v", res.Problems)
	}
}

func TestGreetingPhotoAndMessage(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"card.md": "---\ntype: greeting\noccasion: valentine\nphoto: ada.png\nmessage: https://example.com/v/ada\n---\n\n# Hi\n",
		"ada.png": "\x89PNG\r\n\x1a\n",
		"gone.md": "---\ntype: greeting\noccasion: farewell\nphoto: nope.png\n---\n\n# Bye\n",
	})
	res, page := renderLab(t, filepath.Join(dir, "card.md"), Options{})
	if len(res.Problems) != 0 {
		t.Errorf("problems: %v", res.Problems)
	}
	for _, want := range []string{`<figure class="si-gc has-photo" data-occasion="valentine">`, `<div class="si-gc-photo"><img src="data:image/png;base64,`,
		`<figure class="si-gc-qr"><a href="https://example.com/v/ada"><svg`, `<p>With all my heart</p>`, `font-family:"Great Vibes"`} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(page, `class="si-gc-art"`) {
		t.Error("the photo takes the drawing's place")
	}
	res, page = renderLab(t, filepath.Join(dir, "gone.md"), Options{})
	if len(res.Problems) != 1 || !strings.Contains(res.Problems[0].Msg, "photo: nope.png") || !strings.Contains(page, `class="si-gc-art"`) {
		t.Errorf("a missing photo: a problem and the drawing; %v", res.Problems)
	}
}
