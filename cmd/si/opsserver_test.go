package main

import (
	"strings"
	"testing"
)

func TestOpsTokenNoteHidesAnEnvToken(t *testing.T) {
	t.Setenv("SI_OPERATOR_TOKEN", "")
	if got := opsTokenNote("sio_abc"); !strings.Contains(got, "sio_abc") {
		t.Fatalf("a token si made must be printed once: %q", got)
	}
	t.Setenv("SI_OPERATOR_TOKEN", "sio_secret")
	if got := opsTokenNote("sio_secret"); strings.Contains(got, "sio_secret") {
		t.Fatalf("a token from the environment must stay off the screen: %q", got)
	}
}
