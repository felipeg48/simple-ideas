package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestInstallDir(t *testing.T) {
	home := "/home/ana"
	cases := []struct{ path, existing, want string }{
		{"/usr/bin", "/opt/tools/si", "/opt/tools"},     // replace the si already on the PATH
		{"/usr/bin:/home/ana/bin", "", "/home/ana/bin"}, // a home bin folder already on the PATH
		{"/usr/bin", "", "/home/ana/.local/bin"},        // else ~/.local/bin
		{"/home/ana/.local/bin:/home/ana/bin", "", "/home/ana/.local/bin"},
	}
	for _, c := range cases {
		if got := installDir(c.path, home, "linux", c.existing, ""); got != c.want {
			t.Errorf("installDir(%q, %q) = %q, want %q", c.path, c.existing, got, c.want)
		}
	}
}

func TestPathHelp(t *testing.T) {
	for shell, want := range map[string]string{
		"/bin/zsh":      `echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc`,
		"/bin/bash":     `>> ~/.bashrc`,
		"/usr/bin/fish": "fish_add_path $HOME/.local/bin",
		"":              "~/.profile",
	} {
		if got := pathHelp("/home/ana/.local/bin", "/home/ana", shell, "linux"); !strings.Contains(got, want) {
			t.Errorf("pathHelp(%s) = %q, want it to contain %q", shell, got, want)
		}
	}
	if got := pathHelp(`C:\Users\ana\si`, "", "", "windows"); !strings.Contains(got, `SetEnvironmentVariable("Path"`) {
		t.Errorf("windows: %q", got)
	}
}

func TestProgressBar(t *testing.T) {
	var out bytes.Buffer
	p := &progress{w: &out, total: 4 << 20}
	for i := 0; i < 64; i++ {
		p.Write(make([]byte, 64<<10))
	}
	p.draw(true)
	s := out.String()
	if !strings.Contains(s, "100%  4.0 / 4.0 MB") || !strings.Contains(s, " 50%") || !strings.HasSuffix(s, "\n") {
		t.Errorf("progress output: %q", s[max(0, len(s)-120):])
	}
	if n := strings.Count(s, "\r"); n > 102 {
		t.Errorf("drew %d times, want at most once per percent", n)
	}
}
