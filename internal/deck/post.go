package deck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Posts (`type: post`, RULES §27): what a video says where it is published.
// The front matter names the platforms (`to: youtube, instagram`), the
// video, its subtitles, tags and a publish date; the `# Title` is YouTube's
// title, the text under it goes to every platform, and a `## YouTube` or
// `## Instagram` section adds text for that platform only.

// Platforms are the places `si publish` posts a video to.
var Platforms = []string{"youtube", "instagram"}

// Post is a post file read for si publish. Paths are absolute.
type Post struct {
	To        []string
	Title     string
	Text      string            // every platform's text
	Parts     map[string]string // a platform's own text, by platform
	Video     string
	Subtitles string
	Thumbnail string // a .png or .jpg, at most 2 MB (YouTube)
	Tags      []string
	PublishAt time.Time // zero: now
}

// Description is the text a platform shows: the shared text, then its own.
func (p *Post) Description(platform string) string {
	return strings.TrimSpace(p.Text + "\n\n" + p.Parts[platform])
}

// IsPost reports whether the file is a post (`type: post`).
func (d *Deck) IsPost() bool { return d.Meta.Type == "post" }

var (
	postPartRE = regexp.MustCompile(`(?i)^##\s+(youtube|instagram)\s*$`)
	postDateRE = regexp.MustCompile(`\d{4}-\d\d-\d\d(?: \d\d:\d\d)?`)
)

// buildPost reads the post and checks it against each platform's limits.
func (d *Deck) buildPost(lines []srcLine) {
	p := &Post{Parts: map[string]string{}}
	d.Post = p
	file, dir := d.Path, filepath.Dir(d.Path)
	for _, t := range strings.Split(d.Meta.To, ",") {
		t = strings.ToLower(strings.TrimSpace(t))
		switch {
		case t == "":
		case contains(Platforms, t):
			p.To = append(p.To, t)
		default:
			d.problem(file, 0, "to: %q is not a platform si publishes to (%s)", t, strings.Join(Platforms, ", "))
		}
	}
	if d.Meta.To == "" {
		d.problem(file, 0, "a post says where it goes: to: %s", strings.Join(Platforms, ", "))
	}
	if d.Meta.Video == "" {
		d.problem(file, 0, "a post names its video: video: name.mp4")
	} else if p.Video = filepath.Join(dir, d.Meta.Video); !exists(p.Video) {
		d.problem(file, 0, "video: %s is not there", d.Meta.Video)
	}
	if d.Meta.Subtitles != "" {
		if p.Subtitles = filepath.Join(dir, d.Meta.Subtitles); !exists(p.Subtitles) {
			d.problem(file, 0, "subtitles: %s is not there", d.Meta.Subtitles)
		}
	}
	if d.Meta.Thumbnail != "" {
		p.Thumbnail = filepath.Join(dir, d.Meta.Thumbnail)
		switch ext := strings.ToLower(filepath.Ext(p.Thumbnail)); {
		case ext != ".png" && ext != ".jpg" && ext != ".jpeg":
			d.problem(file, 0, "thumbnail: %s is not a .png or .jpg", d.Meta.Thumbnail)
		case !exists(p.Thumbnail):
			d.problem(file, 0, "thumbnail: %s is not there", d.Meta.Thumbnail)
		default:
			if st, err := os.Stat(p.Thumbnail); err == nil && st.Size() > 2<<20 {
				d.problem(file, 0, "thumbnail: %s is %.1f MB; YouTube takes 2 MB", d.Meta.Thumbnail, float64(st.Size())/(1<<20))
			}
		}
	}
	for _, t := range strings.Split(d.Meta.Tags, ",") {
		if t = strings.TrimSpace(t); t != "" {
			p.Tags = append(p.Tags, t)
		}
	}
	if d.Meta.Publish != "" {
		m := postDateRE.FindString(d.Meta.Publish)
		layout := "2006-01-02 15:04"
		if len(m) == 10 {
			layout = "2006-01-02"
		}
		at, err := time.ParseInLocation(layout, m, time.Local)
		if err != nil {
			d.problem(file, 0, "publish: want a date and time like 2026-12-09 10:00, not %q", d.Meta.Publish)
		} else if p.PublishAt = at; at.Before(time.Now()) {
			d.Warnings = append(d.Warnings, Problem{File: rel(file), Msg: "publish: " + m + " is in the past; si publish refuses it for YouTube"})
		}
	}

	var text strings.Builder
	parts := map[string]*strings.Builder{}
	cur := &text
	var ft fenceTracker
	for _, l := range lines {
		if !ft.inFence(l.text) {
			if m := postPartRE.FindStringSubmatch(titleIDRE.ReplaceAllString(strings.TrimSpace(l.text), "")); m != nil { // ## Instagram {#_instagram} from AsciiDoc too
				k := strings.ToLower(m[1])
				if parts[k] == nil {
					parts[k] = &strings.Builder{}
				}
				cur = parts[k]
				continue
			}
			if m := h1RE.FindStringSubmatch(l.text); m != nil && p.Title == "" && cur == &text && strings.TrimSpace(text.String()) == "" {
				p.Title = m[1]
				continue
			}
		}
		cur.WriteString(l.text + "\n")
	}
	p.Text = strings.TrimSpace(text.String())
	for k, b := range parts {
		p.Parts[k] = strings.TrimSpace(b.String())
	}
	if p.Title == "" {
		p.Title = d.Meta.Title
	}
	for _, to := range p.To {
		desc := p.Description(to)
		switch to {
		case "youtube":
			switch {
			case p.Title == "":
				d.problem(file, 0, "YouTube needs a title: a # Title line")
			case len([]rune(p.Title)) > 100:
				d.problem(file, 0, "the title is %d characters; YouTube takes 100", len([]rune(p.Title)))
			}
			if len(desc) > 5000 {
				d.problem(file, 0, "the YouTube description is %d bytes; YouTube takes 5000", len(desc))
			}
			if strings.ContainsAny(p.Title+desc, "<>") {
				d.problem(file, 0, "YouTube refuses < and > in a title or description")
			}
		case "instagram":
			if desc == "" {
				d.problem(file, 0, "Instagram needs a caption: text under the title, or a ## Instagram section")
			}
			if n := len([]rune(desc)); n > 2200 {
				d.problem(file, 0, "the Instagram caption is %d characters; Instagram takes 2200", n)
			}
			if n := strings.Count(desc, "#"); n > 30 {
				d.problem(file, 0, "the Instagram caption has %d hashtags; Instagram takes 30", n)
			}
		}
	}
}

// SetPostKey writes key: value into a post's front matter (Markdown) or
// header (AsciiDoc :key: value), replacing the key's line or adding one;
// si publish records there what it has posted.
func SetPostKey(path, key, value string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	adoc := strings.EqualFold(filepath.Ext(path), ".adoc")
	line := key + ": " + value
	start, end := 1, -1 // the header's lines are [start, end)
	if adoc {
		line, start = ":"+key+": "+value, 0
		for i, l := range lines {
			if strings.TrimSpace(l) == "" && i > 0 {
				end = i
				break
			}
		}
	} else if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				end = i
				break
			}
		}
	}
	if end < 0 {
		return fmt.Errorf("%s: no front matter to record %s in", filepath.Base(path), key)
	}
	prefix := key + ":"
	if adoc {
		prefix = ":" + key + ":"
	}
	for i := start; i < end; i++ {
		if strings.HasPrefix(strings.TrimSpace(lines[i]), prefix) {
			lines[i] = line
			return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
		}
	}
	lines = append(lines[:end], append([]string{line}, lines[end:]...)...)
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}
