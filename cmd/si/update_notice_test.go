package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestNewerReleaseUsesCacheAndRefreshes(t *testing.T) {
	tag, calls := "v5.15.4", 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodHead || r.URL.Path != "/latest" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Location", "/tag/"+tag)
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()
	old := releases
	releases = srv.URL
	defer func() { releases = old }()
	path := filepath.Join(t.TempDir(), "si", "update-check.json")
	now := time.Now()
	for _, tc := range []struct {
		at      time.Time
		current string
		want    string
		calls   int
	}{
		{now, "5.15.3", "v5.15.4", 1},
		{now.Add(time.Minute), "5.15.3", "v5.15.4", 1},
		{now.Add(time.Minute), "5.15.4", "", 1},
		{now.Add(25 * time.Hour), "5.15.4", "v5.15.5", 2},
	} {
		if tc.calls == 2 {
			tag = "v5.15.5"
		}
		if got := newerRelease(path, tc.current, tc.at, srv.Client()); got != tc.want || calls != tc.calls {
			t.Errorf("at %v: got %q, requests %d; want %q, requests %d", tc.at, got, calls, tc.want, tc.calls)
		}
	}
}

func TestNewerReleaseFailureIsQuietAndCachedBriefly(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	old := releases
	releases = srv.URL
	defer func() { releases = old }()
	path := filepath.Join(t.TempDir(), "update-check.json")
	now := time.Now()
	for _, at := range []time.Time{now, now.Add(time.Minute), now.Add(2 * time.Hour)} {
		if got := newerRelease(path, "5.15.3", at, srv.Client()); got != "" {
			t.Errorf("unexpected notice %q", got)
		}
	}
	if calls != 2 {
		t.Errorf("requests = %d, want 2", calls)
	}
}
