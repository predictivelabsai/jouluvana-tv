package mistral

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChatDetailedParsesUsageAndModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "mistral-small-2503",
			"choices": []any{
				map[string]any{"message": map[string]string{"content": "Ho ho ho! What a lovely wish!"}},
			},
			"usage": map[string]int{
				"prompt_tokens":     312,
				"completion_tokens": 24,
			},
		})
	}))
	defer srv.Close()

	c := Client{Key: "test-key", Base: srv.URL, Model: "mistral-large-2512"}
	res, err := c.ChatDetailed(context.Background(), []Message{{Role: "user", Content: "I want a red bike"}})
	if err != nil {
		t.Fatalf("ChatDetailed: %v", err)
	}
	if res.Text != "Ho ho ho! What a lovely wish!" {
		t.Fatalf("unexpected text: %q", res.Text)
	}
	if res.Model != "mistral-small-2503" {
		t.Fatalf("unexpected model: %q", res.Model)
	}
	if res.PromptTokens != 312 || res.CompletionTokens != 24 {
		t.Fatalf("unexpected tokens: in=%d out=%d", res.PromptTokens, res.CompletionTokens)
	}
}

func TestChatFallsBackToPinnedLarge3(t *testing.T) {
	var gotModel string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotModel = body.Model
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":   body.Model,
			"choices": []any{map[string]any{"message": map[string]string{"content": "Ho ho ho!"}}},
		})
	}))
	defer srv.Close()

	c := Client{Key: "test-key", Base: srv.URL}
	if _, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}}); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if gotModel != "mistral-large-2512" {
		t.Fatalf("empty Model sent %q, want mistral-large-2512", gotModel)
	}
}
