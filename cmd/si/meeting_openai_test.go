package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMeetingOpenAI(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("request headers: %s %s", r.Method, r.Header.Get("Authorization"))
		}
		var body struct {
			Model string `json:"model"`
			Input string `json:"input"`
			Store bool   `json:"store"`
			Text  struct {
				Format struct {
					Type string `json:"type"`
				} `json:"format"`
			} `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if body.Model != "test-model" || body.Input != "private transcript" || body.Store || body.Text.Format.Type != "json_object" {
			t.Errorf("request: %+v", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"{\"title\":\"Review\"}"}]}]}`))
	}))
	defer server.Close()
	out, err := meetingOpenAIAt(context.Background(), server.URL, "test-key", "test-model", "private transcript")
	if err != nil || string(out) != `{"title":"Review"}` {
		t.Fatalf("draft: %q, %v", out, err)
	}
	if _, err = meetingOpenAIAt(context.Background(), server.URL, "test-key", "", "x"); err == nil {
		t.Fatal("accepted empty model")
	}
}

func TestMeetingOpenAIFailureIsPrivate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("private transcript test-key"))
	}))
	defer server.Close()
	_, err := meetingOpenAIAt(context.Background(), server.URL, "test-key", "test-model", "private transcript")
	if err == nil || strings.Contains(err.Error(), "private transcript") || strings.Contains(err.Error(), "test-key") {
		t.Fatalf("unsafe error: %v", err)
	}
}
