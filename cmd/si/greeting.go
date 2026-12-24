package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/themefile"
	"github.com/felipeg48/simple-ideas/internal/tools"
)

// Greeting cards for many people and for social posts (RULES §44):
// --for names.csv makes a card per row, and --png, --gif and --mp4 make
// pictures and films of a card.

// gcColumns are the columns --for reads: the card's keys, name (the
// file's name; else the to: column) and email (si publish --to email).
var gcColumns = []string{"name", "to", "from", "occasion", "photo", "message", "email"}

// greetingVariants is a copy of card d for each row of the CSV file: the
// columns replace its front matter; each copy is written as <card>-<name>.
// Photos in the CSV are found beside the CSV file.
func greetingVariants(d *deck.Deck, csvPath string) ([]*deck.Deck, error) {
	f, err := os.Open(csvPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.TrimLeadingSpace = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("--for %s: %v", csvPath, err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("--for %s: wants a header line (to, from, name, occasion, photo, message) and a line per card", csvPath)
	}
	head := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		head[i] = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		if !slices.Contains(gcColumns, head[i]) {
			return nil, fmt.Errorf("--for %s: column %q: use %s", csvPath, h, strings.Join(gcColumns, ", "))
		}
	}
	var out []*deck.Deck
	seen := map[string]bool{}
	for n, row := range rows[1:] {
		v := *d
		name := ""
		for i, cell := range row {
			if i >= len(head) {
				break
			}
			cell = strings.TrimSpace(cell)
			switch head[i] {
			case "name":
				name = cell
			case "to":
				v.Meta.To = cell
			case "from":
				if cell != "" {
					v.Meta.From = cell
				}
			case "occasion":
				if cell != "" {
					if !slices.Contains(deck.Occasions, strings.ToLower(cell)) {
						return nil, fmt.Errorf("--for %s line %d: occasion %q: use %s", csvPath, n+2, cell, strings.Join(deck.Occasions, ", "))
					}
					v.Meta.Occasion = strings.ToLower(cell)
				}
			case "photo":
				if cell != "" {
					p := cell
					if !filepath.IsAbs(p) {
						p = filepath.Join(filepath.Dir(csvPath), p)
					}
					if rel, err := filepath.Rel(filepath.Dir(d.Path), p); err == nil {
						p = rel
					}
					v.Meta.Photo = p
				}
			case "message":
				if cell != "" {
					v.Meta.Message = cell
				}
			}
		}
		if name == "" {
			name = v.Meta.To
		}
		if name == "" {
			name = fmt.Sprint(n + 1)
		}
		v.Name = d.Name + "-" + themefile.Slug(name)
		for k := 2; seen[v.Name]; k++ {
			v.Name = fmt.Sprintf("%s-%s-%d", d.Name, themefile.Slug(name), k)
		}
		seen[v.Name] = true
		out = append(out, &v)
	}
	return out, nil
}

// gcPictureCSS keeps a picture of a card to the card: no Open button, no
// entrance, and an inside picture without the turn half done.
const gcPictureCSS = `(function(){var s=document.createElement('style');s.textContent='.si-gc-open{visibility:hidden}.si-gc-leaf{animation:none!important}%s';document.head.appendChild(s)})()`

// exportGreeting writes a card's pictures and films: --png the front
// (<name>.png) and the inside (<name>-inside.png); --mp4 the front, then the
// card opening, filmed as it moves; --gif the same film as a looping GIF.
// The frame is --size landscape (default), square, story or portrait.
func exportGreeting(chrome, dest, out string, d *deck.Deck, o *options, stdout io.Writer) error {
	size, ok := reelSizes[o.size]
	if !ok {
		size = reelSizes["landscape"]
	}
	w, h := size[0], size[1]
	abs, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	url := fileURL(abs)
	if o.png {
		scale := max(o.scale, 1)
		for _, side := range []struct{ file, js string }{
			{d.Name + ".png", fmt.Sprintf(gcPictureCSS, "")},
			{d.Name + "-inside.png", fmt.Sprintf(gcPictureCSS, ".si-gc-turn{transition:none!important}") + `;document.querySelector('.si-gc').classList.add('is-open')`},
		} {
			shot := pageShot{W: w, H: h, Scale: scale, PNG: filepath.Join(out, side.file), JS: side.js}
			if err := shot.take(chrome, url); err != nil {
				return err
			}
			fmt.Fprintf(stdout, "  %-28s (png, %d × %d)\n", side.file, int(float64(w)*scale), int(float64(h)*scale))
		}
	}
	if !o.mp4 && !o.gif {
		return nil
	}
	ff := tools.Find("ffmpeg")
	if ff == "" {
		return fmt.Errorf("%s", tools.Need("ffmpeg", "--mp4 and --gif"))
	}
	tmp, err := os.MkdirTemp("", "si-greeting-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	c, err := cdp.Start(chrome, w, h)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := slowOpen(c, url, 1); err != nil {
		return err
	}
	if _, err := c.Eval(fmt.Sprintf(gcPictureCSS, "")); err != nil {
		return err
	}
	const front, opening = 2.5, 4.5 // page seconds: the front moving, then the turn and the inside
	a, err := film(c, front, tmp, "a", nil)
	if err != nil {
		return err
	}
	b, err := film(c, opening, tmp, "b", func() error {
		_, err := c.Eval(`document.querySelector('.si-gc-leaf').click()`)
		return err
	})
	if err != nil {
		return err
	}
	c.Close() // Chrome's memory back before ffmpeg starts (#54)
	mp4 := filepath.Join(out, d.Name+".mp4")
	if !o.mp4 {
		mp4 = filepath.Join(tmp, d.Name+".mp4")
	}
	if err := encodeMP4(append(on30(a, front), on30(b, opening)...), mp4); err != nil {
		return err
	}
	if o.mp4 {
		fmt.Fprintf(stdout, "  %-28s (mp4, %d × %d, %d KB)\n", d.Name+".mp4", w, h, fileKB(mp4))
	}
	if o.gif {
		gif := filepath.Join(out, d.Name+".gif")
		vf := fmt.Sprintf("fps=15,scale=%d:-2:flags=lanczos,split[a][b];[a]palettegen=stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=4", min(w, 800))
		if raw, err := exec.Command(ff, "-y", "-loglevel", "error", "-i", mp4, "-vf", vf, "-loop", "0", gif).CombinedOutput(); err != nil {
			return fmt.Errorf("gif: %v: %s", err, strings.TrimSpace(string(raw)))
		}
		fmt.Fprintf(stdout, "  %-28s (gif, %d KB)\n", d.Name+".gif", fileKB(gif))
	}
	return nil
}
