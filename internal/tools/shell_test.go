package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// The newest chrome-headless-shell in the caches wins, and SI_CHROME beats it.
func TestFindShellNewestAndOverride(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("cache layout checked on Unix")
	}
	dir := t.TempDir()
	t.Setenv("SI_HOME", filepath.Join(dir, "si"))
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(dir, ".cache"))
	t.Setenv("PATH", "")
	put := func(p string) string {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x"), 0o755)
		return p
	}
	put(filepath.Join(dir, ".cache", "ms-playwright", "chromium_headless_shell-998", "chrome-headless-shell-linux64", "chrome-headless-shell"))
	put(filepath.Join(dir, ".cache", "ms-playwright", "chromium_headless_shell-1254", "chrome-headless-shell-linux64", "chrome-headless-shell"))
	want := put(filepath.Join(dir, "si", "chrome-headless-shell", "mac_arm-131.0.6778.85", "chrome-headless-shell-mac-arm64", "chrome-headless-shell"))
	put(filepath.Join(dir, "si", "chrome-headless-shell", "mac_arm-99.0.1.1", "chrome-headless-shell-mac-arm64", "chrome-headless-shell"))
	if got := Find("chrome"); got != want {
		t.Fatalf("chrome = %q, want the newest shell %q", got, want)
	}
	other := put(filepath.Join(dir, "bin", "my-chrome"))
	t.Setenv("SI_CHROME", other)
	if got := Find("chrome"); got != other {
		t.Fatalf("SI_CHROME ignored: %q", got)
	}
}
