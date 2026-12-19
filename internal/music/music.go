// Package music is si's music library for narrated videos (`music:` in a
// deck, si music): a catalog of tracks that are free to use, fetched on
// first use into ~/.si/music and checked against a pinned SHA-256, and
// "bed", a quiet pad si makes itself (no download, no credit). Stdlib only.
package music

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/home"
)

// Track is one piece of music in the catalog.
type Track struct {
	Name    string // what a deck writes: music: hackbeat · 12%
	Title   string
	Artist  string
	Mood    string
	Seconds int
	URL     string
	SHA256  string
	License string
	Credit  string // the line to put where the video is published
}

func incompetech(name, title, mood string, secs int, sum string) Track {
	return Track{Name: name, Title: title, Artist: "Kevin MacLeod", Mood: mood, Seconds: secs,
		URL:     "https://incompetech.com/music/royalty-free/mp3-royaltyfree/" + url.PathEscape(title) + ".mp3",
		SHA256:  sum,
		License: "CC BY 4.0",
		Credit:  fmt.Sprintf(`Music: "%s" by Kevin MacLeod (incompetech.com), licensed under Creative Commons: By Attribution 4.0 (creativecommons.org/licenses/by/4.0/)`, title)}
}

// Catalog is every track si knows, "bed" first.
var Catalog = []Track{
	{Name: "bed", Title: "si bed", Artist: "si", Mood: "quiet pad, made by si (no download, no credit)", Seconds: 8, License: "none needed"},
	incompetech("hackbeat", "Hackbeat", "upbeat electronic, tech", 242, "be06327a3578250c84c189ad89c9e6c2f8b326bf342a701775824e9cbedfea64"),
	incompetech("funkorama", "Funkorama", "funky, energetic", 201, "6be229815d85a0b99382b944d31098b882702c04ac7ad899e44ab7f8ba89b5ad"),
	incompetech("bit-shift", "Bit Shift", "chiptune, playful tech", 192, "0d76175482b0d1742b43922624e3a3ecb8f5d43f1d6f7bb8b84abae186aeb589"),
	incompetech("inspired", "Inspired", "uplifting, building", 286, "40b1af74145cedac77814d060155ad4658e04efa14d1b649decedc98fbb25f69"),
	incompetech("wholesome", "Wholesome", "warm, optimistic", 364, "9eadc79a1a2cb68cd63be1432ebf8f8ae3387cb9d2e85f9b8dbc74ba5a96b231"),
	incompetech("carefree", "Carefree", "light, happy", 205, "8433b770a630d9b1594fd484442c677907ece899a4d149954cd2e74fd733e311"),
	incompetech("easy-lemon", "Easy Lemon", "easy, bright", 126, "2486b8ecfe4575f9ab31613a2c03c2ee45e6e5280301d05b4dd7237c9e1c2531"),
	incompetech("life-of-riley", "Life of Riley", "breezy, cheerful", 235, "1916f05cd1860949f9241e17966d334c39852b531329e4a05802720bb154c564"),
	incompetech("pixel-peeker", "Pixel Peeker Polka - faster", "quirky, fast", 202, "b2609a077fae292679f25b83519f470ed308abb40d11f89bff8c6f896deefed3"),
	incompetech("sneaky-snitch", "Sneaky Snitch", "playful, sneaky", 137, "db1710333d68a215277f77e4e17e1a64bf4ed38f87c70f8d0f56b16b6aa4f884"),
	incompetech("monkeys", "Monkeys Spinning Monkeys", "silly, bouncy", 125, "a5bb345c23849ad0786aa0bc5157a9f2d4039660fe00282e55754d475f36dc14"),
	incompetech("fluffing-a-duck", "Fluffing a Duck", "comic, bouncy", 67, "cb23b1833c35e391de10d998d6a40cfc760565ce31d23014c86025523ca8239b"),
	incompetech("elevator", "Local Forecast - Elevator", "lounge, laid back", 189, "8c46b44e65324bc339fbbc3e770611d671f6c74a40f3ec8dd50332c082b25cc9"),
	incompetech("airport-lounge", "Airport Lounge", "chill, smooth", 308, "e20d316b541c72690a3b0311c9f3d40fd00717359ab7567d7df82a9316c1dec4"),
	incompetech("night-in-venice", "Night in Venice", "calm, evening", 218, "c61435f6f86853b5aefcf4479f3a1266f8887da97d8022c8f1137798076129e4"),
	incompetech("investigations", "Investigations", "suspense, curious", 93, "699f7a3cd227dfe5c1e88099b45af57202bfe9d56f86b8b43e4252b65dd96768"),
}

// Find is the track called name (case and spaces loose), or nil.
func Find(name string) *Track {
	n := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(name)), " ", "-")
	for i := range Catalog {
		if Catalog[i].Name == n {
			return &Catalog[i]
		}
	}
	return nil
}

// Names are the catalog's names, sorted.
func Names() []string {
	var out []string
	for _, t := range Catalog {
		out = append(out, t.Name)
	}
	sort.Strings(out)
	return out
}

// Dir is where fetched tracks are kept.
func Dir() string { return home.Path("music", home.Cache) }

var client = &http.Client{Timeout: 3 * time.Minute}

// Get is the track's file, fetched and checked on first use ("bed" made
// with ffmpeg). A file whose checksum does not match is never used.
func Get(ctx context.Context, t *Track) (string, error) {
	dir := Dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	file := filepath.Join(dir, t.Name+".mp3")
	if t.URL == "" { // bed: a soft chord with a slow swell, looped by the mixer
		if _, err := os.Stat(file); err == nil {
			return file, nil
		}
		ff, err := exec.LookPath("ffmpeg")
		if err != nil {
			return "", fmt.Errorf("music bed needs ffmpeg")
		}
		tmp := file + ".tmp.mp3"
		src := "aevalsrc='0.18*sin(2*PI*220*t)*(0.6+0.4*sin(2*PI*0.5*t))+0.12*sin(2*PI*277.18*t)+0.1*sin(2*PI*329.63*t)':s=44100:d=8"
		if b, err := exec.CommandContext(ctx, ff, "-hide_banner", "-loglevel", "error", "-y", "-f", "lavfi", "-i", src,
			"-af", "afade=t=in:d=0.3,afade=t=out:st=7.7:d=0.3", "-ac", "2", "-b:a", "64k", tmp).CombinedOutput(); err != nil {
			return "", fmt.Errorf("music bed: %v: %s", err, b)
		}
		return file, os.Rename(tmp, file)
	}
	if ok, _ := matches(file, t.SHA256); ok {
		return file, nil
	}
	req, err := http.NewRequestWithContext(ctx, "GET", t.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "si (simple-ideas)")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("music %s: %v", t.Name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("music %s: %s from %s", t.Name, resp.Status, t.URL)
	}
	tmp := file + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), resp.Body)
	f.Close()
	if err == nil && hex.EncodeToString(h.Sum(nil)) != t.SHA256 {
		err = fmt.Errorf("music %s: the download does not match its pinned checksum; not used", t.Name)
	}
	if err != nil {
		os.Remove(tmp)
		return "", err
	}
	return file, os.Rename(tmp, file)
}

func matches(file, sum string) (bool, error) {
	f, err := os.Open(file)
	if err != nil {
		return false, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false, err
	}
	return hex.EncodeToString(h.Sum(nil)) == sum, nil
}
