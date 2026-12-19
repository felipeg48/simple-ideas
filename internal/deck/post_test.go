package deck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPost(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "v.mp4"), []byte("x"), 0o644)
	write := func(name, text string) *Deck {
		p := filepath.Join(dir, name)
		os.WriteFile(p, []byte(text), 0o644)
		d, err := Parse(p)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	d := write("post.md", "---\ntype: post\nto: youtube, Instagram\nvideo: v.mp4\ntags: markdown, study\npublish: Wednesday 2099-12-09 10:00\n---\n\n# Flash cards in 30 seconds\n\nOne Markdown file.\n\n```text\n## YouTube\n```\n\n## YouTube\n#Shorts\n\n## Instagram\n#opensource\n")
	if len(d.Problems) > 0 {
		t.Fatalf("problems %v", d.Problems)
	}
	p := d.Post
	if p.Title != "Flash cards in 30 seconds" || strings.Join(p.To, ",") != "youtube,instagram" || len(p.Tags) != 2 || p.PublishAt.Year() != 2099 {
		t.Errorf("post %+v", p)
	}
	if y := p.Description("youtube"); !strings.HasPrefix(y, "One Markdown file.") || !strings.Contains(y, "```text\n## YouTube\n```") || !strings.HasSuffix(y, "#Shorts") || strings.Contains(y, "opensource") {
		t.Errorf("youtube text %q", y)
	}
	if g := p.Description("instagram"); !strings.HasSuffix(g, "#opensource") || strings.Contains(g, "Shorts") {
		t.Errorf("instagram text %q", g)
	}

	d = write("post.adoc", "= Cards\n:type: post\n:to: instagram\n:video: v.mp4\n\nShared.\n\n== Instagram\n\n#si\n")
	if len(d.Problems) > 0 || d.Post.Title != "Cards" || d.Post.Description("instagram") != "Shared.\n\n#si" {
		t.Errorf("adoc post %+v %v", d.Post, d.Problems)
	}

	d = write("bad.md", "---\ntype: post\nto: youtube, tiktok\nvideo: gone.mp4\npublish: soon\n---\n\n"+strings.Repeat("#tag ", 31)+"\n")
	all := ""
	for _, pr := range d.Problems {
		all += pr.Msg + "\n"
	}
	for _, want := range []string{`"tiktok" is not a platform`, "gone.mp4 is not there", "publish: want", "YouTube needs a title"} {
		if !strings.Contains(all, want) {
			t.Errorf("problems lack %q:\n%s", want, all)
		}
	}
	os.WriteFile(filepath.Join(dir, "cover.png"), []byte("png"), 0o644)
	d = write("thumb.md", "---\ntype: post\nto: youtube\nvideo: v.mp4\nthumbnail: cover.png\n---\n\n# T\n\nText.\n")
	if len(d.Problems) > 0 || filepath.Base(d.Post.Thumbnail) != "cover.png" {
		t.Errorf("thumbnail: %v %q", d.Problems, d.Post.Thumbnail)
	}
	d = write("thumb2.md", "---\ntype: post\nto: youtube\nvideo: v.mp4\nthumbnail: cover.gif\n---\n\n# T\n\nText.\n")
	if len(d.Problems) != 1 || !strings.Contains(d.Problems[0].Msg, "not a .png or .jpg") {
		t.Errorf("a gif thumbnail: %v", d.Problems)
	}
	d = write("ig.md", "---\ntype: post\nto: instagram\nvideo: v.mp4\n---\n\n"+strings.Repeat("#tag ", 31)+"\n")
	if len(d.Problems) != 1 || !strings.Contains(d.Problems[0].Msg, "31 hashtags") {
		t.Errorf("hashtags: %v", d.Problems)
	}
}

func TestMusicFile(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bed.mp3"), []byte("x"), 0o644)
	for v, want := range map[string]float64{"Hackbeat · 10%": 0.1, "bed.mp3": 0.15, "bed.mp3 · 12%": 0.12, "bed.mp3 · 0.3": 0.3} {
		d := &Deck{Path: filepath.Join(dir, "r.md"), Meta: Meta{Music: v}}
		if _, _, vol, err := d.MusicFile(); err != nil || vol != want {
			t.Errorf("%q: %v %v", v, vol, err)
		}
	}
	for _, v := range []string{"gone.mp3", "bed.mp3 · loud"} {
		d := &Deck{Path: filepath.Join(dir, "r.md"), Meta: Meta{Music: v}}
		if _, _, _, err := d.MusicFile(); err == nil {
			t.Errorf("%q passed", v)
		}
	}
}

func TestSetPostKey(t *testing.T) {
	dir := t.TempDir()
	md := filepath.Join(dir, "post.md")
	os.WriteFile(md, []byte("---\ntype: post\nyoutube: old\n---\n\n# T\n"), 0o644)
	SetPostKey(md, "youtube", "https://youtu.be/X")
	SetPostKey(md, "instagram", "https://www.instagram.com/reel/Y/")
	if b, _ := os.ReadFile(md); string(b) != "---\ntype: post\nyoutube: https://youtu.be/X\ninstagram: https://www.instagram.com/reel/Y/\n---\n\n# T\n" {
		t.Errorf("md:\n%s", b)
	}
	ad := filepath.Join(dir, "post.adoc")
	os.WriteFile(ad, []byte("= T\n:type: post\n\nText.\n"), 0o644)
	SetPostKey(ad, "youtube", "https://youtu.be/X")
	if b, _ := os.ReadFile(ad); string(b) != "= T\n:type: post\n:youtube: https://youtu.be/X\n\nText.\n" {
		t.Errorf("adoc:\n%s", b)
	}
}
