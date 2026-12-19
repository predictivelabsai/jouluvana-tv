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

// defaultChatModel is Mistral Large 3. Pin this snapshot rather than
// mistral-large-latest: Large 4 emits thinking blocks incompatible with
// the 180-token voice cap as-is.
const defaultChatModel = "mistral-large-2512"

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

// ChatResult holds the assistant text plus real model and token usage returned by Mistral.
type ChatResult struct {
	Text             string
	Model            string
	PromptTokens     int
	CompletionTokens int
	LatencyMS        int64
}

// ChatDetailed returns the assistant text, actual model name, token usage, and latency.
// A 403 from guardrails becomes ErrBlocked.
func (c Client) ChatDetailed(ctx context.Context, messages []Message) (ChatResult, error) {
	if !c.enabled() {
		return ChatResult{}, ErrNoKey
	}
	model := c.Model
	if model == "" {
		model = defaultChatModel
	}
	body, _ := json.Marshal(map[string]any{
		"model":       model,
		"temperature": 0.7,
		"max_tokens":  180,
		"messages":    messages,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return ChatResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	t0 := time.Now()
	resp, err := c.http().Do(req)
	elapsed := time.Since(t0).Milliseconds()
	if err != nil {
		return ChatResult{Model: model, LatencyMS: elapsed}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusForbidden {
		return ChatResult{Model: model, LatencyMS: elapsed}, ErrBlocked
	}
	if resp.StatusCode != http.StatusOK {
		return ChatResult{Model: model, LatencyMS: elapsed}, fmt.Errorf("mistral: status %d", resp.StatusCode)
	}
	var parsed struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ChatResult{Model: model, LatencyMS: elapsed}, err
	}
	if len(parsed.Choices) == 0 {
		return ChatResult{Model: model, LatencyMS: elapsed}, errors.New("mistral: empty choices")
	}
	usedModel := strings.TrimSpace(parsed.Model)
	if usedModel == "" {
		usedModel = model
	}
	return ChatResult{
		Text:             strings.TrimSpace(parsed.Choices[0].Message.Content),
		Model:            usedModel,
		PromptTokens:     parsed.Usage.PromptTokens,
		CompletionTokens: parsed.Usage.CompletionTokens,
		LatencyMS:        elapsed,
	}, nil
}

// Chat returns the assistant text. A 403 from guardrails becomes ErrBlocked.
func (c Client) Chat(ctx context.Context, messages []Message) (string, error) {
	res, err := c.ChatDetailed(ctx, messages)
	return res.Text, err
}

// Verdict is what Mistral's moderation says about one text.
type Verdict struct {
	// Category: Mistral marked one of the serious categories (sexual, hate, violence, dangerous, selfharm).
	Category bool
	// SexualScore, SelfharmScore: the category scores.
	SexualScore   float64
	SelfharmScore float64
}

// Flagged reports whether the verdict is unsafe for a child.
func (v Verdict) Flagged() bool {
	return v.Category || v.SexualScore >= 0.2 || v.SelfharmScore >= 0.2
}

// Moderate asks Mistral's moderation about one text. Network and parse errors return an error
// so the caller can fall back to the local list.
func (c Client) Moderate(ctx context.Context, text string) (Verdict, error) {
	if !c.enabled() {
		return Verdict{}, ErrNoKey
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
		return Verdict{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http().Do(req)
	if err != nil {
		return Verdict{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return Verdict{}, fmt.Errorf("mistral moderation: status %d", resp.StatusCode)
	}
	var parsed struct {
		Results []struct {
			Categories     map[string]bool    `json:"categories"`
			CategoryScores map[string]float64 `json:"category_scores"`
		} `json:"results"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return Verdict{}, err
	}
	if len(parsed.Results) == 0 {
		return Verdict{}, nil
	}
	r := parsed.Results[0]
	v := Verdict{SexualScore: r.CategoryScores["sexual"], SelfharmScore: r.CategoryScores["selfharm"]}
	for _, k := range []string{"sexual", "hate_and_discrimination", "violence_and_threats", "dangerous_and_criminal_content", "selfharm"} {
		if r.Categories[k] {
			v.Category = true
		}
	}
	return v, nil
}

// Flagged reports whether Mistral's classifier marked the text unsafe for a child.
// Network and parse errors return (false, err) so the caller can fall back to the local list.
func (c Client) Flagged(ctx context.Context, text string) (bool, error) {
	v, err := c.Moderate(ctx, text)
	if err != nil {
		return false, err
	}
	return v.Flagged(), nil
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
		model = defaultChatModel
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
