// Package mistral calls the Mistral chat and moderation APIs.
// An empty key never touches the network.
package mistral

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
)

const defaultBase = "https://api.mistral.ai/v1"

// ErrBlocked means moderation refused the text.
var ErrBlocked = errors.New("mistral: blocked")

// ErrNoKey means MISTRAL_API_KEY is empty.
var ErrNoKey = errors.New("mistral: no key")

// Message is one chat turn.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Client is a small OpenAI-compatible Mistral client.
type Client struct {
	Key             string
	Base            string
	Model           string
	ModerationModel string
	HTTP            *http.Client
}

func (c Client) enabled() bool { return strings.TrimSpace(c.Key) != "" }

func (c Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 45 * time.Second}
}

func (c Client) base() string {
	b := strings.TrimRight(c.Base, "/")
	if b == "" {
		return defaultBase
	}
	return b
}

// Chat returns the assistant text. A 403 from guardrails becomes ErrBlocked.
func (c Client) Chat(ctx context.Context, messages []Message) (string, error) {
	if !c.enabled() {
		return "", ErrNoKey
	}
	model := c.Model
	if model == "" {
		model = "mistral-small-latest"
	}
	body, _ := json.Marshal(map[string]any{
		"model":       model,
		"temperature": 0.7,
		"max_tokens":  180,
		"messages":    messages,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusForbidden {
		return "", ErrBlocked
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("mistral: status %d", resp.StatusCode)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("mistral: empty choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), nil
}

// Flagged reports whether Mistral's classifier marked the text unsafe for a child.
// Network and parse errors return (false, err) so the caller can fall back to the local list.
func (c Client) Flagged(ctx context.Context, text string) (bool, error) {
	if !c.enabled() {
		return false, ErrNoKey
	}
	model := c.ModerationModel
	if model == "" {
		model = "mistral-moderation-2603"
	}
	body, _ := json.Marshal(map[string]any{
		"model": model,
		"input": []string{text},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/moderations", bytes.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http().Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("mistral moderation: status %d", resp.StatusCode)
	}
	var parsed struct {
		Results []struct {
			Categories     map[string]bool    `json:"categories"`
			CategoryScores map[string]float64 `json:"category_scores"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return false, err
	}
	if len(parsed.Results) == 0 {
		return false, nil
	}
	r := parsed.Results[0]
	serious := []string{
		"sexual",
		"hate_and_discrimination",
		"violence_and_threats",
		"dangerous_and_criminal_content",
		"selfharm",
	}
	for _, k := range serious {
		if r.Categories[k] {
			return true, nil
		}
	}
	if r.CategoryScores["sexual"] >= 0.2 || r.CategoryScores["selfharm"] >= 0.2 {
		return true, nil
	}
	return false, nil
}

// Usage is the token count Mistral reports for one request.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
}

// ChatJSON asks for a JSON object at temperature 0 and returns the raw text and token usage.
func (c Client) ChatJSON(ctx context.Context, messages []Message, maxTokens int) (string, Usage, error) {
	if !c.enabled() {
		return "", Usage{}, ErrNoKey
	}
	model := c.Model
	if model == "" {
		model = "mistral-small-latest"
	}
	body, _ := json.Marshal(map[string]any{
		"model":           model,
		"temperature":     0,
		"max_tokens":      maxTokens,
		"messages":        messages,
		"response_format": map[string]string{"type": "json_object"},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", Usage{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http().Do(req)
	if err != nil {
		return "", Usage{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", Usage{}, fmt.Errorf("mistral: status %d", resp.StatusCode)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage Usage `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", Usage{}, err
	}
	if len(parsed.Choices) == 0 {
		return "", parsed.Usage, errors.New("mistral: empty choices")
	}
	return strings.TrimSpace(parsed.Choices[0].Message.Content), parsed.Usage, nil
}
