package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/config"
)

// The explicit openai:MODEL option is the only network path in si meeting.
// Never persist the response or the key until the draft has passed validation.
func meetingOpenAI(ctx context.Context, model, prompt string) ([]byte, error) {
	key, _ := config.APIKey("openai")
	if key == "" {
		return nil, errors.New("OpenAI key required: si voice login openai or OPENAI_API_KEY")
	}
	return meetingOpenAIAt(ctx, "https://api.openai.com/v1/responses", key, model, prompt)
}

func meetingOpenAIAt(ctx context.Context, endpoint, key, model, prompt string) ([]byte, error) {
	if strings.TrimSpace(model) == "" {
		return nil, errors.New("--ai openai:MODEL needs a model")
	}
	request := map[string]any{
		"model": model, "input": prompt, "store": false,
		"text": map[string]any{"format": map[string]string{"type": "json_object"}},
	}
	data, _ := json.Marshal(request)
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenAI request: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		// Provider bodies may echo private input or credentials.
		return nil, fmt.Errorf("OpenAI response: HTTP %d", res.StatusCode)
	}
	var reply struct {
		Status string `json:"status"`
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type    string `json:"type"`
				Text    string `json:"text"`
				Refusal string `json:"refusal"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&reply); err != nil {
		return nil, fmt.Errorf("OpenAI response JSON: %w", err)
	}
	if reply.Status != "completed" {
		return nil, fmt.Errorf("OpenAI response status %q", reply.Status)
	}
	for _, item := range reply.Output {
		if item.Type != "message" {
			continue
		}
		for _, part := range item.Content {
			if part.Type == "refusal" || part.Refusal != "" {
				return nil, errors.New("OpenAI refused to draft this meeting")
			}
			if part.Type == "output_text" && part.Text != "" {
				return []byte(part.Text), nil
			}
		}
	}
	return nil, errors.New("OpenAI returned no draft text")
}
