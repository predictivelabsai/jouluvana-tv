// Package jutusta is the server-side adapter for jutusta.ee.
// The API is ElevenLabs-shaped: header xi-api-key, base https://jutusta.ee/api/v1.
// Keys are never sent to the browser. Audio bytes are not stored.
package jutusta

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const defaultBase = "https://jutusta.ee/api/v1"

// ErrNoKey means JUTUSTA_API_KEY is empty.
var ErrNoKey = errors.New("jutusta: no key")

// Client talks to Jutusta from the server.
type Client struct {
	Key   string
	Base  string
	Voice string
	HTTP  *http.Client
}

func (c Client) enabled() bool { return strings.TrimSpace(c.Key) != "" }

func (c Client) base() string {
	b := strings.TrimRight(strings.TrimSpace(c.Base), "/")
	if b == "" {
		return defaultBase
	}
	return b
}

func (c Client) wsBase() string {
	b := c.base()
	b = strings.Replace(b, "https://", "wss://", 1)
	b = strings.Replace(b, "http://", "ws://", 1)
	return b
}

func (c Client) voice(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		v = c.Voice
	}
	if v == "" {
		v = "tanel"
	}
	return v
}

// STTURL is the realtime speech-to-text socket for a language.
// Estonian and Russian use dedicated streaming engines; English is also accepted.
func (c Client) STTURL(lang string) (string, error) {
	if !c.enabled() {
		return "", ErrNoKey
	}
	if lang != "et" && lang != "ru" && lang != "en" {
		lang = "et"
	}
	u, err := url.Parse(c.wsBase() + "/speech-to-text/realtime")
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("language_code", lang)
	q.Set("commit_strategy", "vad")
	q.Set("audio_format", "pcm_16000")
	q.Set("vad_silence_threshold_secs", "0.8")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// TTSURL is the streaming text-to-speech socket. Audio comes back as PCM 16-bit 24 kHz mono.
func (c Client) TTSURL(voice, lang string) (string, error) {
	if !c.enabled() {
		return "", ErrNoKey
	}
	if lang == "" {
		lang = "et"
	}
	u, err := url.Parse(c.wsBase() + "/text-to-speech/" + url.PathEscape(c.voice(voice)) + "/stream-input")
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("language", lang)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (c Client) dial(ctx context.Context, raw string) (*websocket.Conn, error) {
	conn, _, err := websocket.Dial(ctx, raw, &websocket.DialOptions{
		HTTPHeader: http.Header{"xi-api-key": []string{c.Key}},
	})
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(8 << 20)
	return conn, nil
}

// STTEvent is one realtime transcript frame. Partials are not stored.
type STTEvent struct {
	Type string
	Text string
}

// STT is one open recognition socket. Nothing is written to disk.
type STT struct {
	conn *websocket.Conn
}

// OpenSTT starts a realtime session.
func (c Client) OpenSTT(ctx context.Context, lang string) (*STT, error) {
	raw, err := c.STTURL(lang)
	if err != nil {
		return nil, err
	}
	conn, err := c.dial(ctx, raw)
	if err != nil {
		return nil, err
	}
	return &STT{conn: conn}, nil
}

// Send forwards a base64 PCM chunk. The server does not keep the bytes.
func (s *STT) Send(ctx context.Context, audioB64 string, sampleRate int) error {
	if sampleRate == 0 {
		sampleRate = 16000
	}
	payload, _ := json.Marshal(map[string]any{
		"message_type":  "input_audio_chunk",
		"audio_base_64": audioB64,
		"commit":        false,
		"sample_rate":   sampleRate,
	})
	return s.conn.Write(ctx, websocket.MessageText, payload)
}

// Read waits for the next JSON event.
func (s *STT) Read(ctx context.Context) (STTEvent, error) {
	_, data, err := s.conn.Read(ctx)
	if err != nil {
		return STTEvent{}, err
	}
	var msg struct {
		MessageType string `json:"message_type"`
		Text        string `json:"text"`
	}
	if err := json.Unmarshal(data, &msg); err != nil {
		return STTEvent{}, err
	}
	return STTEvent{Type: msg.MessageType, Text: msg.Text}, nil
}

// Close ends the socket.
func (s *STT) Close() error { return s.conn.Close(websocket.StatusNormalClosure, "") }

// TTS is one open synthesis socket. PCM is handed to the callback and dropped.
type TTS struct {
	conn *websocket.Conn
	// Every cancel is answered by one cancelDone. A cancel sent while Santa was already quiet leaves its
	// cancelDone in the socket, and the next Speak used to read it and stop before saying anything.
	mu        sync.Mutex
	cancels   int // cancels sent
	cancelAck int // cancelDone answers read
}

// OpenTTS starts a stream-input session and sends the required space init frame.
func (c Client) OpenTTS(ctx context.Context, voice, lang string) (*TTS, error) {
	raw, err := c.TTSURL(voice, lang)
	if err != nil {
		return nil, err
	}
	conn, err := c.dial(ctx, raw)
	if err != nil {
		return nil, err
	}
	if err := conn.Write(ctx, websocket.MessageText, []byte(`{"text":" "}`)); err != nil {
		conn.Close(websocket.StatusNormalClosure, "")
		return nil, err
	}
	return &TTS{conn: conn}, nil
}

// Speak sends text, flushes, and calls onPCM with each raw PCM chunk (s16le 24 kHz mono).
func (t *TTS) Speak(ctx context.Context, text string, onPCM func([]byte) error) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	// Read away what is left of earlier, cancelled speech: its audio and the cancelDone answers.
	if err := t.drain(ctx); err != nil {
		return err
	}
	t.mu.Lock()
	base := t.cancels
	t.mu.Unlock()
	payload, _ := json.Marshal(map[string]any{"text": text + " ", "flush": true})
	if err := t.conn.Write(ctx, websocket.MessageText, payload); err != nil {
		return err
	}
	for {
		_, data, err := t.conn.Read(ctx)
		if err != nil {
			return err
		}
		var msg struct {
			Audio      *string `json:"audio"`
			FlushDone  bool    `json:"flushDone"`
			CancelDone bool    `json:"cancelDone"`
			IsFinal    bool    `json:"isFinal"`
		}
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}
		if msg.CancelDone {
			t.mu.Lock()
			t.cancelAck++
			stale := t.cancelAck <= base
			t.mu.Unlock()
			if stale {
				continue // answer to a cancel sent before this text
			}
			return context.Canceled
		}
		if msg.Audio != nil && *msg.Audio != "" && onPCM != nil {
			pcm, err := base64.StdEncoding.DecodeString(*msg.Audio)
			if err != nil {
				return err
			}
			if err := onPCM(pcm); err != nil {
				return err
			}
		}
		if msg.FlushDone || msg.IsFinal {
			return nil
		}
	}
}

// Cancel drops audio that has not been spoken yet (barge-in).
func (t *TTS) Cancel(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.conn.Write(ctx, websocket.MessageText, []byte(`{"cancel":true}`)); err != nil {
		return err
	}
	t.cancels++
	return nil
}

// drainWait bounds how long Speak waits for answers to earlier cancels.
var drainWait = 3 * time.Second

func (t *TTS) drain(ctx context.Context) error {
	for {
		t.mu.Lock()
		left := t.cancels - t.cancelAck
		t.mu.Unlock()
		if left <= 0 {
			return nil
		}
		rctx, stop := context.WithTimeout(ctx, drainWait)
		_, data, err := t.conn.Read(rctx)
		stop()
		if err != nil {
			return err
		}
		var msg struct {
			CancelDone bool `json:"cancelDone"`
		}
		if json.Unmarshal(data, &msg) == nil && msg.CancelDone {
			t.mu.Lock()
			t.cancelAck++
			t.mu.Unlock()
		}
	}
}

// Close ends the socket.
func (t *TTS) Close() error { return t.conn.Close(websocket.StatusNormalClosure, "") }
