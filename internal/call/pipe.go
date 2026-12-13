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
}

func (p *pipe) connectAgent(wsURL, greet string) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	agent, err := liveavatar.DialAgent(ctx, wsURL)
	if err != nil {
		log.Printf("avatar socket: %v", err)
		return
	}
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

func (p *pipe) speak(text string) {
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
	err = tts.Speak(ctx, text, func(pcm []byte) error {
		buf = append(buf, pcm...)
		if len(buf) < 24000*2 {
			return nil
		}
		chunk := append([]byte(nil), buf...)
		buf = buf[:0]
		return agent.WritePCM(ctx, id, chunk, false)
	})
	if err != nil && ctx.Err() == nil {
		log.Printf("speak: %v", err)
	}
	if ctx.Err() == nil {
		_ = agent.WritePCM(context.Background(), id, buf, true)
	}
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
				p.client.emit(p.call.ID, Event{Type: "partial", Text: ev.Text})
			}
		case "committed_transcript":
			text := strings.TrimSpace(ev.Text)
			if text == "" {
				continue
			}
			p.client.emit(p.call.ID, Event{Type: "heard", Text: text})
			p.interrupt()
			if _, err := p.client.Turn(ctx, p.call.ParentID, p.call.ID, text); err != nil {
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
