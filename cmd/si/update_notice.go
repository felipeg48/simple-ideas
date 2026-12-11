package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/ui"
)

// A terminal run checks once a day. A failed lookup is retried after an hour.
// Short-lived commands never wait more than the client's timeout.
type updateNoticeCache struct {
	Checked time.Time `json:"checked"`
	Tag     string    `json:"tag"`
}

func quickUpdateNotice(args []string, stdout, stderr io.Writer) {
	if len(args) == 0 || !ui.Terminal(stdout) || !ui.Terminal(stderr) || os.Getenv("SI_NO_UPDATE_CHECK") != "" {
		return
	}
	for _, arg := range args {
		if arg == "--offline" || arg == "selfupdate" || arg == "--help" || arg == "-h" || arg == "help" {
			return
		}
	}
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	client := &http.Client{Timeout: 800 * time.Millisecond}
	if tag := newerRelease(filepath.Join(cacheDir, "si", "update-check.json"), version, time.Now(), client); tag != "" {
		how := "si selfupdate"
		if exe, err := os.Executable(); err == nil {
			if resolved, err := filepath.EvalSymlinks(exe); err == nil {
				exe = resolved
			}
			if managed := packaged(exe); managed != "" {
				how = strings.TrimPrefix(managed, "upgrade it with: ")
			}
		}
		fmt.Fprintf(stderr, "si %s is available (you have %s). Update: %s\n", tag, version, how)
	}
}

func newerRelease(path, current string, now time.Time, client *http.Client) string {
	var cache updateNoticeCache
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &cache)
	}
	ttl := 24 * time.Hour
	if cache.Tag == "" {
		ttl = time.Hour
	}
	if cache.Checked.IsZero() || now.Before(cache.Checked) || now.Sub(cache.Checked) >= ttl {
		cache.Tag = ""
		if tag, err := latestTag(client); err == nil {
			cache.Tag = tag
		}
		cache.Checked = now
		if b, err := json.Marshal(cache); err == nil {
			if os.MkdirAll(filepath.Dir(path), 0o700) == nil {
				_ = os.WriteFile(path, b, 0o600)
			}
		}
	}
	if semverLess(current, strings.TrimPrefix(cache.Tag, "v")) {
		return cache.Tag
	}
	return ""
}
