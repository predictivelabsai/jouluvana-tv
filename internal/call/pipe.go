package call

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/jutusta"
	"github.com/predictivelabsai/jouluvana-tv/internal/liveavatar"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

type subscriber struct {
	id int
	fn func(Event)
}

// pipe is the live media side of one call. Audio is forwarded and never stored.
type pipe struct {
	mu          sync.Mutex
	call        store.Call
	token       string
	wsURL       string
	client      *Service
	agent       *liveavatar.Agent
	stt         *jutusta.STT
	tts         *jutusta.TTS
	subs        []subscriber
	nextSub     int
	speakCancel context.CancelFunc
	closed      bool
	lkURL       string
	lkToken     string
	greet       string
	greeted     bool
	partialAt   time.Time
}

func (p *pipe) connectAgent(wsURL, greet string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	agent, err := liveavatar.DialAgent(ctx, wsURL)
	if err != nil {
		log.Printf("avatar socket: %v", err)
		logTrace("liveavatar_agent_error", map[string]any{"call_id": p.call.ID, "lang": p.call.Language, "error": err.Error()})
		return
	}
	logTrace("liveavatar_agent_connected", map[string]any{"call_id": p.call.ID, "lang": p.call.Language})
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		_ = agent.Close()
		return
	}
	p.agent = agent
	p.greet = greet
	p.mu.Unlock()
	_ = agent.Listen(context.Background())
}

// sayHello speaks the greeting once, after the browser has joined the room,
// so the child does not miss it.
func (p *pipe) sayHello() {
	p.mu.Lock()
	if p.greeted || p.closed {
		p.mu.Unlock()
		return
	}
	p.greeted = true
	p.mu.Unlock()
	for i := 0; i < 40; i++ {
		p.mu.Lock()
		a, c, g := p.agent, p.closed, p.greet
		p.mu.Unlock()
		if c {
			return
		}
		if a != nil && g != "" {
			p.client.emit(p.call.ID, Event{Type: "line", Role: "santa", Text: g})
			p.speak(g)
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (p *pipe) speak(text string) { p.speakOnce("", time.Now(), text, true) }

func (p *pipe) speakTurn(turnID string, turnStart time.Time, text string) {
	p.speakOnce(turnID, turnStart, text, true)
}

func (p *pipe) dropTTS(t *jutusta.TTS) {
	p.mu.Lock()
	if p.tts == t {
		p.tts = nil
	}
	p.mu.Unlock()
	if t != nil {
		_ = t.Close()
	}
}

func (p *pipe) speakOnce(turnID string, turnStart time.Time, text string, retry bool) {
	if p.client.JT == nil || strings.TrimSpace(p.client.Cfg.JutustaKey) == "" {
		return
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	if p.speakCancel != nil {
		p.speakCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	p.speakCancel = cancel
	agent := p.agent
	tts := p.tts
	p.mu.Unlock()
	if agent == nil {
		cancel()
		return
	}
	tTTS := time.Now()
	var err error
	if tts == nil {
		tts, err = p.client.JT.OpenTTS(ctx, p.client.Cfg.JutustaVoice, p.call.Language)
		if err != nil {
			log.Printf("tts: %v", err)
			cancel()
			return
		}
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			_ = tts.Close()
			cancel()
			return
		}
		p.tts = tts
		p.mu.Unlock()
	} else {
		_ = tts.Cancel(context.Background())
	}
	_ = agent.Interrupt(context.Background())
	id := auth.NewID()
	buf := make([]byte, 0, 48000)
	got := 0
	var firstByteMS int64
	var avatarSendDur time.Duration
	err = tts.Speak(ctx, text, func(pcm []byte) error {
		if got == 0 && len(pcm) > 0 {
			firstByteMS = time.Since(tTTS).Milliseconds()
		}
		got += len(pcm)
		buf = append(buf, pcm...)
		if len(buf) < 24000*2 {
			return nil
		}
		chunk := append([]byte(nil), buf...)
		buf = buf[:0]
		ts := time.Now()
		werr := agent.WritePCM(ctx, id, chunk, false)
		avatarSendDur += time.Since(ts)
		return werr
	})
	if err != nil && ctx.Err() == nil && got == 0 && retry {
		// The socket is broken (or out of step): drop it and say the line once more on a fresh one.
		log.Printf("speak: %v (call %s); retrying on a new tts socket", err, p.call.ID)
		p.dropTTS(tts)
		cancel()
		p.speakOnce(turnID, turnStart, text, false)
		return
	}
	if err != nil {
		// A cancelled read closes the socket, so the next line must open a new one.
		p.dropTTS(tts)
	}
	if err != nil && ctx.Err() == nil {
		log.Printf("speak: %v", err)
	}
	if ctx.Err() == nil {
		ts := time.Now()
		_ = agent.WritePCM(context.Background(), id, buf, true)
		avatarSendDur += time.Since(ts)
		ttsTotalMS := time.Since(tTTS).Milliseconds()
		ttsAudioMS := int64(got / 48)
		avatarMS := avatarSendDur.Milliseconds()
		if err == nil {
			log.Printf("santa spoke (call %s): %d ms of audio", p.call.ID, ttsAudioMS)
		}
		if turnID != "" {
			totalMS := time.Since(turnStart).Milliseconds()
			_ = p.client.Store.UpdateTurnTTS(turnID, firstByteMS, ttsTotalMS, ttsAudioMS, avatarMS, totalMS)
			logTrace("turn_tts_trace", map[string]any{
				"call_id":           p.call.ID,
				"turn_id":           turnID,
				"lang":              p.call.Language,
				"tts_first_byte_ms": firstByteMS,
				"tts_total_ms":      ttsTotalMS,
				"tts_audio_ms":      ttsAudioMS,
				"avatar_send_ms":    avatarMS,
				"turn_total_ms":     totalMS,
			})
		}
	}
}

// logHeard records that speech was recognised. Real families' words never go to the log:
// only demo and test accounts (@example.com) get the text, for end-to-end proof.
func (p *pipe) logHeard(text string) {
	if par, err := p.client.Store.ParentByID(p.call.ParentID); err == nil && strings.HasSuffix(strings.ToLower(par.Email), "@example.com") {
		log.Printf("stt heard (call %s, %s, demo): %q", p.call.ID, p.call.Language, text)
		return
	}
	log.Printf("stt heard (call %s, %s): %d chars", p.call.ID, p.call.Language, len([]rune(text)))
}

func (p *pipe) keepAlive() {
	tick := time.NewTicker(25 * time.Second)
	defer tick.Stop()
	for range tick.C {
		p.mu.Lock()
		closed := p.closed
		token := p.token
		agent := p.agent
		p.mu.Unlock()
		if closed {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if p.client.LA != nil && token != "" {
			_ = p.client.LA.KeepAlive(ctx, token)
		}
		if agent != nil {
			_ = agent.KeepAlive(ctx)
		}
		cancel()
	}
}

func (p *pipe) readSTT(ctx context.Context) {
	for {
		ev, err := p.stt.Read(ctx)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("stt read ended (call %s): %v", p.call.ID, err)
			}
			return
		}
		switch ev.Type {
		case "partial_transcript":
			if strings.TrimSpace(ev.Text) != "" {
				p.mu.Lock()
				if p.partialAt.IsZero() {
					p.partialAt = time.Now()
				}
				p.mu.Unlock()
				p.client.emit(p.call.ID, Event{Type: "partial", Text: ev.Text})
			}
		case "committed_transcript":
			text := strings.TrimSpace(ev.Text)
			if text == "" {
				continue
			}
			var sttMS int64
			p.mu.Lock()
			if !p.partialAt.IsZero() {
				sttMS = time.Since(p.partialAt).Milliseconds()
				p.partialAt = time.Time{}
			}
			p.mu.Unlock()
			p.client.emit(p.call.ID, Event{Type: "heard", Text: text})
			p.logHeard(text)
			p.interrupt()
			if _, err := p.client.TurnWithSTT(ctx, p.call.ParentID, p.call.ID, text, sttMS); err != nil {
				log.Printf("stt turn: %v", err)
			}
		}
	}
}

func (p *pipe) interrupt() {
	p.mu.Lock()
	cancel := p.speakCancel
	agent := p.agent
	tts := p.tts
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	if tts != nil {
		_ = tts.Cancel(ctx)
	}
	if agent != nil {
		_ = agent.Interrupt(ctx)
	}
	p.client.emit(p.call.ID, Event{Type: "interrupted"})
}

func (p *pipe) close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	cancel := p.speakCancel
	agent := p.agent
	tts := p.tts
	stt := p.stt
	token := p.token
	p.agent, p.tts, p.stt = nil, nil, nil
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if agent != nil {
		_ = agent.Close()
	}
	if tts != nil {
		_ = tts.Close()
	}
	if stt != nil {
		_ = stt.Close()
	}
	if p.client.LA != nil && token != "" {
		ctx, stop := context.WithTimeout(context.Background(), 8*time.Second)
		_ = p.client.LA.Stop(ctx, token)
		stop()
	}
}
