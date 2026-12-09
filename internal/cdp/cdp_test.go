package cdp

import (
	"os"
	"strings"
	"testing"
	"time"
)

// A Chrome command that never receives a reply must not hold a demo forever.
func TestCallTimeoutRemovesPendingRequest(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	c := &Client{w: w, pending: map[int]chan reply{}}
	start := time.Now()
	err = c.callIn("", "Page.captureScreenshot", nil, nil, 20*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "did not reply within") {
		t.Fatalf("timeout error: %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("CDP call kept waiting after its deadline")
	}
	if len(c.pending) != 0 {
		t.Fatalf("timed-out requests remain pending: %d", len(c.pending))
	}
}
