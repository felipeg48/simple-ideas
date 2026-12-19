package music

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestFindAndCatalog(t *testing.T) {
	if Find("Hackbeat") == nil || Find(" hackbeat ") == nil || Find("nope") != nil || Find("Bit Shift").Name != "bit-shift" {
		t.Error("find")
	}
	seen := map[string]bool{}
	for _, tr := range Catalog {
		if seen[tr.Name] || (tr.URL != "" && (len(tr.SHA256) != 64 || !strings.Contains(tr.Credit, tr.Title) || tr.License == "")) {
			t.Errorf("track %+v", tr)
		}
		seen[tr.Name] = true
	}
}

func TestGetChecksSum(t *testing.T) {
	t.Setenv("SI_HOME", t.TempDir())
	body := "not really an mp3"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
	defer srv.Close()
	sum := sha256.Sum256([]byte(body))
	tr := &Track{Name: "t", URL: srv.URL, SHA256: hex.EncodeToString(sum[:])}
	f, err := Get(context.Background(), tr)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(f); string(b) != body {
		t.Errorf("file %q", b)
	}
	bad := &Track{Name: "u", URL: srv.URL, SHA256: strings.Repeat("0", 64)}
	if _, err := Get(context.Background(), bad); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("a wrong file was kept: %v", err)
	}
	if _, err := os.Stat(Dir() + "/u.mp3"); err == nil {
		t.Error("u.mp3 written")
	}
}
