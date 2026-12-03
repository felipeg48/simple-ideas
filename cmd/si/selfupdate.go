package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/ui"
)

// releases is the repo's releases page. selfupdate reads the latest tag from
// the redirect of releases/latest and downloads from releases/download/<tag>/:
// plain github.com, so the API's 60 calls an hour per address (a shared
// office or VPN address runs out of them: 403) never apply.
var releases = "https://github.com/felipeg48/simple-ideas/releases"

// selfUpdate downloads the latest release binary for this OS/arch, verifies it
// against the release SHA256SUMS.txt, and replaces the running executable.
// Stdlib only: no auto-update framework, just the GitHub releases API.
func selfUpdate(stdout, stderr io.Writer) int {
	if exe, err := os.Executable(); err == nil {
		if r, err := filepath.EvalSymlinks(exe); err == nil {
			exe = r
		}
		if how := packaged(exe); how != "" {
			fmt.Fprintf(stderr, "si: selfupdate: %s belongs to a package manager; %s\n", exe, how)
			return exitProblems
		}
	}
	client := &http.Client{Timeout: 90 * time.Second}

	tag, err := latestTag(client)
	if err != nil {
		fmt.Fprintf(stderr, "si: selfupdate: %v\n", err)
		return exitProblems
	}
	if !semverLess(version, strings.TrimPrefix(tag, "v")) {
		fmt.Fprintf(stdout, "si %s is already up to date (latest release %s)\n", version, tag)
		return exitOK
	}

	name := fmt.Sprintf("si_%s_%s_%s", tag, runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	base := releases + "/download/" + tag + "/"
	binURL, sumsURL := base+name, base+"SHA256SUMS.txt"

	fmt.Fprintf(stdout, "Downloading si %s for %s/%s\n", tag, runtime.GOOS, runtime.GOARCH)
	var bar io.Writer
	if ui.Terminal(stderr) {
		bar = stderr
	}
	data, err := download(client, binURL, bar)
	if err != nil {
		fmt.Fprintf(stderr, "si: selfupdate: %s has no binary for %s/%s: %v\n", tag, runtime.GOOS, runtime.GOARCH, err)
		return exitProblems
	}
	// Verify the checksum: a tampered or truncated binary must never be installed.
	{
		sums, err := download(client, sumsURL, nil)
		if err != nil {
			fmt.Fprintf(stderr, "si: selfupdate: checksums: %v\n", err)
			return exitProblems
		}
		want := sha256From(string(sums), name)
		if want == "" {
			fmt.Fprintf(stderr, "si: selfupdate: %s missing from SHA256SUMS.txt\n", name)
			return exitProblems
		}
		got := sha256.Sum256(data)
		if hex.EncodeToString(got[:]) != want {
			fmt.Fprintf(stderr, "si: selfupdate: checksum mismatch for %s (refusing)\n", name)
			return exitProblems
		}
	}

	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(stderr, "si: selfupdate: %v\n", err)
		return exitProblems
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if err := replaceExecutable(exe, data); err != nil {
		fmt.Fprintf(stderr, "si: selfupdate: %v\n", err)
		return exitProblems
	}
	fmt.Fprintf(stdout, "si updated %s -> %s (%s)\n", version, tag, exe)
	return exitOK
}

// latestTag is the newest release's tag, read from where releases/latest
// redirects (…/releases/tag/v4.11.2) without following it.
func latestTag(client *http.Client) (string, error) {
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	req, _ := http.NewRequest(http.MethodHead, releases+"/latest", nil)
	req.Header.Set("User-Agent", "si-selfupdate")
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	_, tag, ok := strings.Cut(resp.Header.Get("Location"), "/tag/")
	if !ok || tag == "" {
		return "", fmt.Errorf("no latest release at %s/latest (%s)", releases, resp.Status)
	}
	return tag, nil
}

// download fetches url; with bar (a terminal) it draws a text progress bar
// as the bytes arrive, then ends the line.
func download(client *http.Client, url string, bar io.Writer) ([]byte, error) {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	req.Header.Set("User-Agent", "si-selfupdate")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	if bar == nil {
		return io.ReadAll(resp.Body)
	}
	p := &progress{w: bar, total: resp.ContentLength}
	data, err := io.ReadAll(io.TeeReader(resp.Body, p))
	p.draw(true)
	return data, err
}

// progress draws "[██████░░░░░░] 45%  14.9 / 33.1 MB" on one line, at most
// once per whole percent (or per 512 KB when the size is unknown).
type progress struct {
	w           io.Writer
	total, done int64
	last        int64
}

func (p *progress) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	p.draw(false)
	return len(b), nil
}

func (p *progress) draw(end bool) {
	mb := func(n int64) string { return strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64) }
	if p.total <= 0 {
		if end || p.done-p.last >= 512<<10 {
			p.last = p.done
			fmt.Fprintf(p.w, "\r  %s MB", mb(p.done))
		}
	} else {
		pct := p.done * 100 / p.total
		if !end && pct == p.last && p.done != p.total {
			return
		}
		p.last = pct
		const width = 30
		n := int(pct) * width / 100
		fmt.Fprintf(p.w, "\r  [%s%s] %3d%%  %s / %s MB", strings.Repeat("█", n), strings.Repeat("░", width-n), pct, mb(p.done), mb(p.total))
	}
	if end {
		fmt.Fprintln(p.w)
	}
}

// semverLess reports whether version a is older than b, comparing dotted numeric
// components (v-prefix and any -prerelease suffix ignored). Guards selfupdate
// against downgrading a dev build that is ahead of the latest release.
func semverLess(a, b string) bool {
	as := strings.Split(strings.TrimPrefix(a, "v"), ".")
	bs := strings.Split(strings.TrimPrefix(b, "v"), ".")
	n := len(as)
	if len(bs) > n {
		n = len(bs)
	}
	num := func(s []string, i int) int {
		if i >= len(s) {
			return 0
		}
		v, _ := strconv.Atoi(strings.SplitN(s[i], "-", 2)[0])
		return v
	}
	for i := 0; i < n; i++ {
		if x, y := num(as, i), num(bs, i); x != y {
			return x < y
		}
	}
	return false
}

// sha256From finds the hex digest for file `name` in SHA256SUMS.txt content
// (lines of "<hex>  <name>"). Returns "" when absent.
func sha256From(sums, name string) string {
	for _, line := range strings.Split(sums, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[len(f)-1] == name {
			return f[0]
		}
	}
	return ""
}

// replaceExecutable atomically swaps the file at exe with data. It writes a temp
// file in the same directory (so os.Rename stays on one filesystem). On Windows a
// running .exe can't be renamed over, so the old one is moved aside first.
func replaceExecutable(exe string, data []byte) error {
	dir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(dir, "si-update-*")
	if err != nil {
		return fmt.Errorf("cannot write to %s (try reinstalling, or sudo): %w", dir, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once renamed
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(exe); err == nil && runtime.GOOS == "windows" { // a running .exe cannot be overwritten, only renamed
		_ = os.Remove(exe + ".old")
		if err := os.Rename(exe, exe+".old"); err != nil {
			return err
		}
	}
	return os.Rename(tmpName, exe)
}

// packaged says how to upgrade an si that a package manager installed (and so
// must not be replaced in place), or "" for a binary the user put there.
func packaged(exe string) string {
	exe = strings.ReplaceAll(exe, `\`, "/")
	switch {
	case strings.Contains(exe, "/Cellar/si/"):
		return "upgrade it with: brew upgrade si"
	case strings.Contains(strings.ToLower(exe), "/scoop/apps/si/"):
		return "upgrade it with: scoop update si"
	case strings.Contains(strings.ToLower(exe), "/winget/packages/simple-ideas.si"):
		return "upgrade it with: winget upgrade simple-ideas.si"
	case exe == "/usr/bin/si":
		return "install the newer .deb or .rpm from https://github.com/felipeg48/simple-ideas/releases/latest"
	}
	return ""
}
