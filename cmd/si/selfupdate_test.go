package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSHA256From(t *testing.T) {
	sums := "abc123  si_v0.2.0_linux_amd64\n" +
		"def456  si_v0.2.0_darwin_arm64\n" +
		"999aaa  si_v0.2.0_windows_amd64.exe\n"
	cases := map[string]string{
		"si_v0.2.0_linux_amd64":       "abc123",
		"si_v0.2.0_darwin_arm64":      "def456",
		"si_v0.2.0_windows_amd64.exe": "999aaa",
		"si_v0.2.0_linux_arm64":       "", // absent
	}
	for name, want := range cases {
		if got := sha256From(sums, name); got != want {
			t.Errorf("sha256From(%q)=%q, want %q", name, got, want)
		}
	}
}

func TestSemverLess(t *testing.T) {
	less := [][2]string{{"0.2.0", "0.3.0"}, {"v0.2.0", "0.10.0"}, {"0.3.0", "1.0.0"}, {"0.3.0", "0.3.1"}}
	for _, c := range less {
		if !semverLess(c[0], c[1]) {
			t.Errorf("semverLess(%q,%q)=false, want true", c[0], c[1])
		}
	}
	notLess := [][2]string{{"0.3.0", "0.3.0"}, {"0.3.0", "v0.2.0"}, {"1.0.0", "0.9.9"}} // equal or newer -> no downgrade
	for _, c := range notLess {
		if semverLess(c[0], c[1]) {
			t.Errorf("semverLess(%q,%q)=true, want false", c[0], c[1])
		}
	}
}

func TestPackagedSelfUpdate(t *testing.T) {
	for exe, how := range map[string]string{"/opt/homebrew/Cellar/si/4.5.0/bin/si": "brew", "/home/linuxbrew/.linuxbrew/Cellar/si/4.5.0/bin/si": "brew", "/usr/bin/si": ".deb",
		`C:\Users\ana\scoop\apps\si\4.5.0\si.exe`: "scoop", `C:\Users\ana\AppData\Local\Microsoft\WinGet\Packages\simple-ideas.si_Microsoft.Winget.Source_8wekyb3d8bbwe\si.exe`: "winget"} {
		if h := packaged(exe); !strings.Contains(h, how) {
			t.Errorf("%s: %q", exe, h)
		}
	}
	for _, exe := range []string{"/usr/local/bin/si", "/Users/ana/bin/si", `C:\Tools\si.exe`} {
		if h := packaged(exe); h != "" {
			t.Errorf("%s should update in place, got %q", exe, h)
		}
	}
}

// latestTag reads the tag from the releases/latest redirect, never the API
// (rate limited: 403 for a shared address).
func TestLatestTagFromRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/r/latest" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/r/tag/v9.1.0", http.StatusFound)
	}))
	defer srv.Close()
	old := releases
	releases = srv.URL + "/r"
	defer func() { releases = old }()
	tag, err := latestTag(srv.Client())
	if err != nil || tag != "v9.1.0" {
		t.Fatalf("latestTag = %q, %v; want v9.1.0", tag, err)
	}
	releases = srv.URL + "/none"
	if _, err := latestTag(srv.Client()); err == nil {
		t.Error("no redirect: want an error")
	}
}
