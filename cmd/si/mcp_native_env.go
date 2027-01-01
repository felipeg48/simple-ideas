package main

// The settings every native render runs with, and the private folders of a
// si mcp process (issues #80 and #81, docs/native-preview.md).

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// nativeEnv holds the package settings of native renders while one or more
// run: offline, a private empty SI_HOME (no user si.conf, no fetch cache),
// theme files cached, and stills made only for videos in a session's
// snapshot. The first render to start sets them and the last to end puts the
// prior values back; an si command (a writer of mcpMu) never runs
// meanwhile. Renders read no working folder (paths are absolute), so they
// run side by side (issue #80).
var nativeEnv struct {
	sync.Mutex
	n              int
	home           string
	offline, cache bool
	priorHome      string
	hadHome        bool
	poster         func(video, still string) bool
}

// nativeShared runs f as a native render: beside other native renders,
// never beside an si command.
func nativeShared(f func()) error {
	mcpMu.RLock()
	defer mcpMu.RUnlock()
	if err := nativeEnter(); err != nil {
		return err
	}
	defer nativeLeave()
	f()
	return nil
}

// nativeExclusive runs f (a whole si build, which sets package settings of
// its own) alone, with the native settings.
func nativeExclusive(f func()) error {
	mcpMu.Lock()
	defer mcpMu.Unlock()
	if err := nativeEnter(); err != nil {
		return err
	}
	defer nativeLeave()
	f()
	return nil
}

func nativeEnter() error {
	nativeEnv.Lock()
	defer nativeEnv.Unlock()
	if nativeEnv.n == 0 {
		if nativeEnv.home == "" {
			home, err := os.MkdirTemp("", nativeTempPrefix("si-native-home-"))
			if err != nil {
				return err
			}
			nativeEnv.home = home
		}
		nativeEnv.priorHome, nativeEnv.hadHome = os.LookupEnv("SI_HOME")
		nativeEnv.offline, nativeEnv.cache, nativeEnv.poster = deck.Offline, render.CacheThemeFiles, render.MakePoster
		os.Setenv("SI_HOME", nativeEnv.home)
		deck.Offline, render.CacheThemeFiles, render.MakePoster = true, true, nativePoster
	}
	nativeEnv.n++
	return nil
}

func nativeLeave() {
	nativeEnv.Lock()
	defer nativeEnv.Unlock()
	if nativeEnv.n--; nativeEnv.n > 0 {
		return
	}
	deck.Offline, render.CacheThemeFiles, render.MakePoster = nativeEnv.offline, nativeEnv.cache, nativeEnv.poster
	if nativeEnv.hadHome {
		os.Setenv("SI_HOME", nativeEnv.priorHome)
	} else {
		os.Unsetenv("SI_HOME")
	}
}

// removeNativeHome removes the private SI_HOME: si mcp is ending.
func removeNativeHome() {
	nativeEnv.Lock()
	defer nativeEnv.Unlock()
	if nativeEnv.home != "" && nativeEnv.n == 0 {
		os.RemoveAll(nativeEnv.home)
		nativeEnv.home = ""
	}
}

// nativePoster makes the still of a video in a session's snapshot (as si
// build does); a video anywhere else (the workspace itself) gets none, so a
// native call never writes beside the user's files.
func nativePoster(video, still string) bool {
	nativeSessions.Lock()
	var s *nativeSession
	for _, c := range nativeSessions.m {
		if strings.HasPrefix(video, c.snap()+string(filepath.Separator)) {
			s = c
		}
	}
	nativeSessions.Unlock()
	return s != nil && s.poster(video, still)
}

// nativeTempPrefix names a private folder after this process, so a later si
// mcp can tell it is stale once the process is gone (killed: nothing removed
// it).
func nativeTempPrefix(prefix string) string {
	return fmt.Sprintf("%sp%d-", prefix, os.Getpid())
}

// nativeStaleAge is how old a private folder of an si before 7.3 (no process
// id in its name) must be to be taken for stale.
const nativeStaleAge = 24 * time.Hour

var sweepNativeOnce sync.Once

// sweepNativeTemp removes the private folders (sessions, bundles, homes) of
// si mcp processes that are gone (issue #81). Once per process, when its
// first session starts.
func sweepNativeTemp() {
	sweepNativeOnce.Do(func() { sweepNativeDir(os.TempDir()) })
}

// sweepNativeDir removes the stale private folders in dir.
func sweepNativeDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		for _, prefix := range []string{"si-native-session-", "si-native-bundles-", "si-native-home-"} {
			if rest, ok := strings.CutPrefix(e.Name(), prefix); ok && nativeFolderStale(rest, e) {
				os.RemoveAll(filepath.Join(dir, e.Name()))
			}
		}
	}
}

// nativeFolderStale reads a folder name's rest after its prefix: p<pid>-…
// is stale when that process is gone; an older name when it is a day old.
func nativeFolderStale(rest string, e os.DirEntry) bool {
	if pid, tail, ok := strings.Cut(strings.TrimPrefix(rest, "p"), "-"); ok && strings.HasPrefix(rest, "p") && tail != "" {
		n, err := strconv.Atoi(pid)
		if err == nil && n > 0 {
			return n != os.Getpid() && !processAlive(n)
		}
	}
	fi, err := e.Info()
	return err == nil && time.Since(fi.ModTime()) > nativeStaleAge
}
