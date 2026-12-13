package jutusta

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// fakeTTS answers like Jutusta: every cancel gets a cancelDone (also when nothing is playing),
// and every flushed text gets one audio chunk and isFinal.
func fakeTTS(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		ctx := context.Background()
		for {
			_, data, err := c.Read(ctx)
			if err != nil {
				return
			}
			var m struct {
				Text   string
				Flush  bool
				Cancel bool
			}
			_ = json.Unmarshal(data, &m)
			switch {
			case m.Cancel:
				_ = c.Write(ctx, websocket.MessageText, []byte(`{"cancelDone":true}`))
			case m.Flush && strings.TrimSpace(m.Text) != "":
				a := base64.StdEncoding.EncodeToString(make([]byte, 480))
				_ = c.Write(ctx, websocket.MessageText, []byte(`{"audio":"`+a+`"}`))
				_ = c.Write(ctx, websocket.MessageText, []byte(`{"isFinal":true}`))
			}
		}
	}))
}

// Regression: Santa went silent after the child's first words. The interrupt sent a cancel while the greeting
// had already ended; its cancelDone stayed in the socket and every later reply stopped on it ("speak: context canceled").
func TestSpeakAfterCancelWhileQuiet(t *testing.T) {
	srv := fakeTTS(t)
	defer srv.Close()
	c := Client{Key: "k", Base: srv.URL}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tts, err := c.OpenTTS(ctx, "tanel", "en")
	if err != nil {
		t.Fatal(err)
	}
	defer tts.Close()
	say := func(text string) (int, error) {
		n := 0
		err := tts.Speak(ctx, text, func(p []byte) error { n += len(p); return nil })
		return n, err
	}
	if n, err := say("Ho ho ho!"); err != nil || n == 0 {
		t.Fatalf("greeting: %d %v", n, err)
	}
	_ = tts.Cancel(ctx) // the child spoke: interrupt
	_ = tts.Cancel(ctx) // the reply cancels once more before speaking
	for i, line := range []string{"A big soft bunny!", "What else?"} {
		if n, err := say(line); err != nil || n == 0 {
			t.Fatalf("reply %d after a quiet cancel: %d bytes, %v", i, n, err)
		}
	}
}
