// Package liveavatar mints session tokens on the server and drives a LITE command socket.
// The browser receives only a LiveKit client token, never the API key.
package liveavatar

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"crypto/rand"
	"encoding/hex"

	"github.com/coder/websocket"
)

// ErrNoKey means LIVEAVATAR_API_KEY is empty.
var ErrNoKey = errors.New("liveavatar: no key")

// Client calls api.liveavatar.com.
type Client struct {
	Key  string
	Base string
	HTTP *http.Client
}

// Session is what Start returns. SessionToken stays on the server.
type Session struct {
	SessionID    string
	SessionToken string
	LiveKitURL   string
	LiveKitToken string
	WSURL        string
	MaxDuration  int
}

func (c Client) enabled() bool { return strings.TrimSpace(c.Key) != "" }

func (c Client) base() string {
	b := strings.TrimRight(strings.TrimSpace(c.Base), "/")
	if b == "" {
		return "https://api.liveavatar.com"
	}
	return b
}

func (c Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 30 * time.Second}
}

type envelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
	Msg  string          `json:"message"`
}

func (c Client) post(ctx context.Context, path, token string, body any, dest any) error {
	if !c.enabled() {
		return ErrNoKey
	}
	var buf []byte
	if body == nil {
		buf = []byte(`{}`)
	} else {
		var err error
		buf, err = json.Marshal(body)
		if err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base()+path, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-KEY", c.Key)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("liveavatar: %s status %d%s", path, resp.StatusCode, errDetail(raw))
	}
	if dest == nil {
		return nil
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return err
	}
	if len(env.Data) == 0 || string(env.Data) == "null" {
		return errors.New("liveavatar: empty data")
	}
	return json.Unmarshal(env.Data, dest)
}

// LITEToken is the JSON body for a bring-your-own-agent session.
type LITEToken struct {
	Mode               string `json:"mode"`
	AvatarID           string `json:"avatar_id"`
	IsSandbox          bool   `json:"is_sandbox"`
	MaxSessionDuration int    `json:"max_session_duration,omitempty"`
}

// StartLITE mints a token and starts the session.
func (c Client) StartLITE(ctx context.Context, avatarID string, sandbox bool, maxSec int) (Session, error) {
	body := LITEToken{Mode: "LITE", AvatarID: avatarID, IsSandbox: sandbox, MaxSessionDuration: maxSec}
	var tok struct {
		SessionID    string `json:"session_id"`
		SessionToken string `json:"session_token"`
	}
	if err := c.post(ctx, "/v1/sessions/token", "", body, &tok); err != nil {
		return Session{}, err
	}
	return c.start(ctx, tok.SessionID, tok.SessionToken)
}

// FULLToken is a managed-agent session that calls our OpenAI-compatible proxy.
type FULLToken struct {
	Mode               string            `json:"mode"`
	AvatarID           string            `json:"avatar_id"`
	IsSandbox          bool              `json:"is_sandbox"`
	MaxSessionDuration int               `json:"max_session_duration,omitempty"`
	LLMConfigurationID string            `json:"llm_configuration_id,omitempty"`
	AvatarPersona      map[string]any    `json:"avatar_persona,omitempty"`
	DynamicVariables   map[string]string `json:"dynamic_variables,omitempty"`
}

// StartFULL mints a FULL-mode token. language is the LiveAvatar language code (ru, en).
func (c Client) StartFULL(ctx context.Context, avatarID, voiceID, contextID, llmID, lang string, sandbox bool, maxSec int, vars map[string]string) (Session, error) {
	persona := map[string]any{"language": lang}
	if voiceID != "" {
		persona["voice_id"] = voiceID
	}
	if contextID != "" {
		persona["context_id"] = contextID
	}
	body := FULLToken{
		Mode:               "FULL",
		AvatarID:           avatarID,
		IsSandbox:          sandbox,
		MaxSessionDuration: maxSec,
		LLMConfigurationID: llmID,
		AvatarPersona:      persona,
		DynamicVariables:   vars,
	}
	var tok struct {
		SessionID    string `json:"session_id"`
		SessionToken string `json:"session_token"`
	}
	if err := c.post(ctx, "/v1/sessions/token", "", body, &tok); err != nil {
		return Session{}, err
	}
	return c.start(ctx, tok.SessionID, tok.SessionToken)
}

func (c Client) start(ctx context.Context, id, token string) (Session, error) {
	var data struct {
		SessionID          string `json:"session_id"`
		LiveKitURL         string `json:"livekit_url"`
		LiveKitClientToken string `json:"livekit_client_token"`
		WSURL              string `json:"ws_url"`
		MaxSessionDuration int    `json:"max_session_duration"`
	}
	if err := c.post(ctx, "/v1/sessions/start", token, map[string]any{}, &data); err != nil {
		return Session{}, err
	}
	if data.SessionID == "" {
		data.SessionID = id
	}
	return Session{
		SessionID:    data.SessionID,
		SessionToken: token,
		LiveKitURL:   data.LiveKitURL,
		LiveKitToken: data.LiveKitClientToken,
		WSURL:        data.WSURL,
		MaxDuration:  data.MaxSessionDuration,
	}, nil
}

// KeepAlive refreshes a session with its bearer token.
func (c Client) KeepAlive(ctx context.Context, token string) error {
	return c.post(ctx, "/v1/sessions/keep-alive", token, map[string]any{}, nil)
}

// Stop ends a session.
func (c Client) Stop(ctx context.Context, token string) error {
	return c.post(ctx, "/v1/sessions/stop", token, map[string]any{}, nil)
}

// CreateContext stores a Santa prompt. opening may contain ${child_name}.
func (c Client) CreateContext(ctx context.Context, name, prompt, opening string) (string, error) {
	var data struct {
		ID string `json:"id"`
	}
	err := c.post(ctx, "/v1/contexts", "", map[string]string{
		"name":         name,
		"prompt":       prompt,
		"opening_text": opening,
	}, &data)
	if err != nil {
		return "", err
	}
	return data.ID, nil
}

// errDetail returns a short, key-free reason from a LiveAvatar error body (FastAPI validation errors).
func errDetail(raw []byte) string {
	var e struct {
		Detail  json.RawMessage `json:"detail"`
		Message string          `json:"message"`
	}
	if json.Unmarshal(raw, &e) != nil {
		return ""
	}
	var items []struct {
		Loc []any  `json:"loc"`
		Msg string `json:"msg"`
	}
	if json.Unmarshal(e.Detail, &items) == nil && len(items) > 0 {
		var parts []string
		for _, it := range items {
			var loc []string
			for _, l := range it.Loc {
				loc = append(loc, fmt.Sprint(l))
			}
			parts = append(parts, strings.Join(loc, ".")+": "+it.Msg)
		}
		return " (" + strings.Join(parts, "; ") + ")"
	}
	if e.Message != "" {
		return " (" + e.Message + ")"
	}
	return ""
}

func (c Client) get(ctx context.Context, path string, dest any) error {
	if !c.enabled() {
		return ErrNoKey
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base()+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("X-API-KEY", c.Key)
	resp, err := c.http().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("liveavatar: GET %s status %d%s", path, resp.StatusCode, errDetail(raw))
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return err
	}
	// data is either a list or {"results": [...]}
	var wrapped struct {
		Results json.RawMessage `json:"results"`
	}
	if json.Unmarshal(env.Data, &wrapped) == nil && len(wrapped.Results) > 0 {
		return json.Unmarshal(wrapped.Results, dest)
	}
	if len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}
	return json.Unmarshal(env.Data, dest)
}

// Named is a stored LiveAvatar object found by name.
type Named struct {
	ID      string
	Name    string
	BaseURL string
	Model   string
}

type listItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	SecretName  string `json:"secret_name"`
	DisplayName string `json:"display_name"`
	BaseURL     string `json:"base_url"`
	ModelName   string `json:"model_name"`
}

func (i listItem) named() Named {
	n := i.Name
	if n == "" {
		n = i.SecretName
	}
	if n == "" {
		n = i.DisplayName
	}
	return Named{ID: i.ID, Name: n, BaseURL: i.BaseURL, Model: i.ModelName}
}

func (c Client) list(ctx context.Context, path string) ([]Named, error) {
	var items []listItem
	if err := c.get(ctx, path, &items); err != nil {
		return nil, err
	}
	out := make([]Named, 0, len(items))
	for _, i := range items {
		out = append(out, i.named())
	}
	return out, nil
}

// ListSecrets, ListLLMConfigs and ListContexts let callers reuse what already exists instead of
// creating a new object on every start.
func (c Client) ListSecrets(ctx context.Context) ([]Named, error) { return c.list(ctx, "/v1/secrets") }
func (c Client) ListLLMConfigs(ctx context.Context) ([]Named, error) {
	return c.list(ctx, "/v1/llm-configurations")
}
func (c Client) ListContexts(ctx context.Context) ([]Named, error) {
	return c.list(ctx, "/v1/contexts")
}

// CreateSecret stores the proxy bearer LiveAvatar will send back to us. LiveAvatar's secret types are
// provider keys; our proxy speaks the OpenAI protocol, so the secret is stored as an OPENAI_API_KEY.
func (c Client) CreateSecret(ctx context.Context, name, value string) (string, error) {
	var data struct {
		ID string `json:"id"`
	}
	err := c.post(ctx, "/v1/secrets", "", map[string]string{
		"secret_type":  "OPENAI_API_KEY",
		"secret_name":  name,
		"secret_value": value,
	}, &data)
	if err != nil {
		return "", err
	}
	return data.ID, nil
}

// CreateLLMConfig points FULL mode at our /api/llm proxy.
func (c Client) CreateLLMConfig(ctx context.Context, name, model, secretID, baseURL string) (string, error) {
	var data struct {
		ID string `json:"id"`
	}
	err := c.post(ctx, "/v1/llm-configurations", "", map[string]string{
		"display_name": name,
		"model_name":   model,
		"secret_id":    secretID,
		"base_url":     baseURL,
	}, &data)
	if err != nil {
		return "", err
	}
	return data.ID, nil
}

// Agent is the LITE command socket. PCM is forwarded and not stored.
type Agent struct {
	conn      *websocket.Conn
	cancel    context.CancelFunc
	ready     chan struct{}
	readyOnce sync.Once
}

// DialAgent connects to ws_url and reads events until Close.
func DialAgent(parent context.Context, wsURL string) (*Agent, error) {
	if strings.TrimSpace(wsURL) == "" {
		return nil, errors.New("liveavatar: empty ws url")
	}
	conn, _, err := websocket.Dial(parent, wsURL, nil)
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(8 << 20)
	ctx, cancel := context.WithCancel(context.Background())
	a := &Agent{conn: conn, cancel: cancel, ready: make(chan struct{})}
	go a.read(ctx)
	return a, nil
}

func (a *Agent) read(ctx context.Context) {
	defer a.readyOnce.Do(func() { close(a.ready) })
	for {
		_, data, err := a.conn.Read(ctx)
		if err != nil {
			return
		}
		var ev map[string]any
		if json.Unmarshal(data, &ev) != nil {
			continue
		}
		if ev["type"] == "session.state_updated" && ev["state"] == "connected" {
			a.readyOnce.Do(func() { close(a.ready) })
		}
	}
}

func (a *Agent) waitReady(ctx context.Context) {
	select {
	case <-a.ready:
	case <-ctx.Done():
	case <-time.After(8 * time.Second):
	}
}

func (a *Agent) send(ctx context.Context, eventType, eventID string, extra map[string]any) error {
	payload := map[string]any{"type": eventType}
	if eventID != "" {
		payload["event_id"] = eventID
	}
	for k, v := range extra {
		payload[k] = v
	}
	buf, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return a.conn.Write(ctx, websocket.MessageText, buf)
}

// WritePCM appends one chunk. end seals the utterance with agent.speak_end.
// eventID should stay the same for every chunk of one utterance.
func (a *Agent) WritePCM(ctx context.Context, eventID string, pcm []byte, end bool) error {
	a.waitReady(ctx)
	if len(pcm)%2 == 1 {
		pcm = pcm[:len(pcm)-1]
	}
	kind := "agent.speak"
	if end {
		kind = "agent.speak_end"
	}
	extra := map[string]any{}
	if len(pcm) > 0 {
		extra["audio"] = base64.StdEncoding.EncodeToString(pcm)
	}
	if kind == "agent.speak" && len(pcm) == 0 {
		return nil
	}
	return a.send(ctx, kind, eventID, extra)
}

// Interrupt is barge-in.
func (a *Agent) Interrupt(ctx context.Context) error {
	return a.send(ctx, "agent.interrupt", newEventID(), nil)
}

// KeepAlive is the websocket heartbeat.
func (a *Agent) KeepAlive(ctx context.Context) error {
	return a.send(ctx, "session.keep_alive", "", nil)
}

// Listen puts the avatar in the listening pose.
func (a *Agent) Listen(ctx context.Context) error {
	a.waitReady(ctx)
	return a.send(ctx, "agent.start_listening", "", nil)
}

func newEventID() string {
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// Close stops the read loop and the socket.
func (a *Agent) Close() error {
	a.cancel()
	return a.conn.Close(websocket.StatusNormalClosure, "")
}
