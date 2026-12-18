// Package call runs a Santa conversation: limits, the brain, wishes, and the
// LiveAvatar / Jutusta sockets when keys are configured.
package call

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/gifts"
	"github.com/predictivelabsai/jouluvana-tv/internal/jutusta"
	"github.com/predictivelabsai/jouluvana-tv/internal/limits"
	"github.com/predictivelabsai/jouluvana-tv/internal/liveavatar"
	"github.com/predictivelabsai/jouluvana-tv/internal/moderate"
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// ErrClosed means the call is over or was refused by a limit.
var ErrClosed = errors.New("call closed")

// ErrLimited carries a limit reason: per_child, concurrent, daily.
type ErrLimited struct{ Reason string }

func (e ErrLimited) Error() string { return e.Reason }

// Event is pushed to a connected browser. Audio is never included.
type Event struct {
	Type string `json:"type"`
	Role string `json:"role,omitempty"`
	Text string `json:"text,omitempty"`
}

// Service is safe for concurrent calls.
type Service struct {
	Store  *store.Store
	Cfg    config.Config
	Brain  santa.Brain
	Gifts  gifts.Provider
	LA     *liveavatar.Client
	JT     *jutusta.Client
	secret string
	mu     sync.Mutex
	pipes  map[string]*pipe
	ctxs   map[string]string
	laMu   sync.Mutex // guards ctxs and llmID while objects are looked up or created at LiveAvatar
	llmID  string
}

// New builds a service. Providers may be empty; the call still runs in mock mode.
func New(st *store.Store, cfg config.Config, brain santa.Brain, g gifts.Provider, la *liveavatar.Client, jt *jutusta.Client) *Service {
	return &Service{
		Store: st, Cfg: cfg, Brain: brain, Gifts: g, LA: la, JT: jt,
		secret: cfg.LLMProxySecret,
		pipes:  map[string]*pipe{},
		ctxs:   map[string]string{},
	}
}

// ProxySecret is the bearer LiveAvatar sends to /api/llm. It is not the Mistral key.
func (s *Service) ProxySecret() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.secret != "" {
		return s.secret
	}
	path := filepath.Join(s.Cfg.DataDir, "llm_proxy_secret")
	if b, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(b))) >= 16 {
		s.secret = strings.TrimSpace(string(b))
		return s.secret
	}
	raw, _, err := auth.NewToken()
	if err != nil {
		raw = "dev-proxy-secret"
	}
	_ = os.MkdirAll(s.Cfg.DataDir, 0o755)
	_ = os.WriteFile(path, []byte(raw+"\n"), 0o600)
	s.secret = raw
	return s.secret
}

// Start opens a call for a child whose parent has already consented.
func (s *Service) Start(ctx context.Context, parent store.Parent, child store.Child, lang, profile string) (store.Call, error) {
	if child.ConsentAt == "" {
		return store.Call{}, ErrClosed
	}
	s.closeStale()
	// A new tap replaces an earlier attempt for the same child (a call that never connected must not hold a slot).
	if prev, err := s.Store.ActiveCallForChild(child.ID, parent.ID); err == nil {
		_ = s.EndWithReason(ctx, parent.ID, prev.ID, "replaced_by_new_call", "")
	}
	loc := tallinn()
	day := time.Now().In(loc).Format("2006-01-02")
	usage, err := s.Store.UsageOn(child.ID, day)
	if err != nil {
		return store.Call{}, err
	}
	decision := limits.Check(limits.Policy{
		MaxCallSeconds:     s.Cfg.MaxCallSeconds,
		CallsPerChildDay:   s.Cfg.CallsPerChildDay,
		GlobalDailyMinutes: s.Cfg.GlobalDailyMinutes,
		MaxConcurrent:      s.Cfg.MaxConcurrent,
		Sandbox:            s.Cfg.LiveAvatarSandbox,
	}, limits.Usage{
		ChildCallsToday:  usage.ChildCalls,
		CompletedSeconds: usage.CompletedSeconds,
		ReservedSeconds:  usage.ReservedSeconds,
		ActiveCalls:      usage.ActiveCalls,
	})
	if !decision.Allow {
		return store.Call{}, ErrLimited{Reason: decision.Reason}
	}
	if !langs.Valid(lang) {
		lang = child.Language
	}
	if !langs.Valid(lang) {
		lang = "et"
	}
	if profile != "intl" {
		profile = "ee"
	}
	mode, notice := chooseMode(s.Cfg, lang)
	call := store.Call{
		ChildID:    child.ID,
		ParentID:   parent.ID,
		Language:   lang,
		Mode:       mode,
		Sandbox:    s.Cfg.LiveAvatarSandbox && mode != "mock",
		MaxSeconds: decision.MaxSeconds,
		Notice:     notice,
		Day:        day,
		Profile:    profile,
	}
	var live liveavatar.Session
	if mode != "mock" {
		live, err = s.openLive(ctx, child, mode, lang, profile, decision.MaxSeconds)
		if err != nil {
			log.Printf("liveavatar start failed, using mock: %v", err)
			call.Mode = "mock"
			call.Sandbox = false
			call.Notice = "mock_live_failed"
			live = liveavatar.Session{}
		} else {
			call.ProviderSession = live.SessionID
		}
	}
	call, err = s.Store.CreateCall(call)
	if err != nil {
		return store.Call{}, err
	}
	greet := santa.Opening(profile, lang, child.FirstName)
	if err := s.Store.AddLine(call.ID, "santa", greet); err != nil {
		return store.Call{}, err
	}
	p := &pipe{
		call:    call,
		token:   live.SessionToken,
		wsURL:   live.WSURL,
		lkURL:   live.LiveKitURL,
		lkToken: live.LiveKitToken,
		client:  s,
	}
	s.mu.Lock()
	s.pipes[call.ID] = p
	s.mu.Unlock()
	if call.Mode == "lite" && live.WSURL != "" {
		go p.connectAgent(live.WSURL, greet)
	}
	if call.Mode == "lite" || call.Mode == "full" {
		go p.keepAlive()
	}
	logTrace("call_started", map[string]any{
		"call_id":  call.ID,
		"lang":     call.Language,
		"mode":     call.Mode,
		"provider": providerFor(call.Mode),
		"sandbox":  call.Sandbox,
		"notice":   call.Notice,
	})
	// The page connects within seconds of the tap. If nobody ever attaches, stop.
	s.endIfAbandoned(call.ID, parent.ID, 45*time.Second, "never_connected_timeout")
	return call, nil
}

func (s *Service) openLive(ctx context.Context, child store.Child, mode, lang, profile string, maxSec int) (liveavatar.Session, error) {
	if s.LA == nil || strings.TrimSpace(s.Cfg.LiveAvatarKey) == "" {
		return liveavatar.Session{}, liveavatar.ErrNoKey
	}
	avatar := s.Cfg.AvatarFor()
	if mode == "lite" {
		return s.LA.StartLITE(ctx, avatar, s.Cfg.LiveAvatarSandbox, maxSec)
	}
	llmID, err := s.ensureLLM(ctx)
	if err != nil {
		return liveavatar.Session{}, err
	}
	contextID, err := s.ensureContext(ctx, lang, profile)
	if err != nil {
		return liveavatar.Session{}, err
	}
	return s.LA.StartFULL(ctx, avatar, s.Cfg.VoiceFor(lang), contextID, llmID, langs.LiveAvatarCode(lang), s.Cfg.LiveAvatarSandbox, maxSec, map[string]string{
		"child_name": child.FirstName,
		"child_age":  itoa(child.Age),
	})
}

// Turn stores the child's line, answers, and may update the wish list.
func (s *Service) Turn(ctx context.Context, parentID, callID, text string) (string, error) {
	return s.TurnWithSTT(ctx, parentID, callID, text, 0)
}

// TurnWithSTT is like Turn but records the STT commit latency for spoken turns.
func (s *Service) TurnWithSTT(ctx context.Context, parentID, callID, text string, sttCommitMS int64) (string, error) {
	t0 := time.Now()
	call, err := s.Store.CallForParent(callID, parentID)
	if err != nil {
		return "", err
	}
	if call.EndedAt != "" || expired(call, time.Now()) {
		reason := "ended"
		if call.EndedAt == "" {
			reason = "max_duration"
		}
		_ = s.EndWithReason(ctx, parentID, callID, reason, "")
		return "", ErrClosed
	}
	text = moderate.Redact(strings.TrimSpace(text))
	if text == "" {
		return "", nil
	}
	lines, err := s.Store.Lines(callID)
	if err != nil {
		return "", err
	}
	child, err := s.Store.Child(call.ChildID, parentID)
	if err != nil {
		return "", err
	}
	hist := toSanta(lines)
	reply, tr, err := s.Brain.ReplyDetailed(ctx, santa.Input{
		Profile: call.Profile, Lang: call.Language, Name: child.FirstName, Age: child.Age, History: hist, User: text,
	})
	if err != nil {
		return "", err
	}
	s.Observe(callID, hist, text)
	if err := s.Store.AddLine(callID, "child", text); err != nil {
		return "", err
	}
	if err := s.Store.AddLine(callID, "santa", reply); err != nil {
		return "", err
	}
	turnID := auth.NewID()
	totalMS := time.Since(t0).Milliseconds()
	rec := store.TurnTrace{
		ID:                 turnID,
		CallID:             callID,
		Language:           call.Language,
		Mode:               call.Mode,
		Provider:           providerFor(call.Mode),
		STTCommitMS:        sttCommitMS,
		STTChars:           len([]rune(text)),
		MistralInputModMS:  tr.InputModMS,
		MistralChatMS:      tr.ChatMS,
		MistralOutputModMS: tr.OutputModMS,
		MistralModel:       tr.Model,
		PromptTokens:       tr.PromptTokens,
		CompletionTokens:   tr.CompletionTokens,
		TurnTotalMS:        totalMS,
		Source:             tr.Source,
	}
	_ = s.Store.RecordTurn(rec)
	logTrace("turn_trace", map[string]any{
		"call_id":               callID,
		"turn_id":               turnID,
		"lang":                  call.Language,
		"mode":                  call.Mode,
		"provider":              rec.Provider,
		"stt_commit_ms":         sttCommitMS,
		"stt_chars":             rec.STTChars,
		"mistral_input_mod_ms":  tr.InputModMS,
		"mistral_chat_ms":       tr.ChatMS,
		"mistral_output_mod_ms": tr.OutputModMS,
		"mistral_model":         tr.Model,
		"prompt_tokens":         tr.PromptTokens,
		"completion_tokens":     tr.CompletionTokens,
		"turn_total_ms":         totalMS,
		"source":                tr.Source,
	})
	s.captureWishes(ctx, child, call, hist, text)
	if p := s.pipe(callID); p != nil && call.Mode == "lite" {
		go p.speakTurn(turnID, t0, reply)
	}
	s.emit(callID, Event{Type: "line", Role: "child", Text: text})
	s.emit(callID, Event{Type: "line", Role: "santa", Text: reply})
	return reply, nil
}

// RecordFullTurn persists per-turn Mistral latency & token usage for FULL-mode /api/llm calls.
func (s *Service) RecordFullTurn(callID, lang string, sttChars int, tr santa.ReplyTrace, totalMS int64) {
	turnID := auth.NewID()
	rec := store.TurnTrace{
		ID:                 turnID,
		CallID:             callID,
		Language:           lang,
		Mode:               "full",
		Provider:           providerFor("full"),
		STTChars:           sttChars,
		MistralInputModMS:  tr.InputModMS,
		MistralChatMS:      tr.ChatMS,
		MistralOutputModMS: tr.OutputModMS,
		MistralModel:       tr.Model,
		PromptTokens:       tr.PromptTokens,
		CompletionTokens:   tr.CompletionTokens,
		TurnTotalMS:        totalMS,
		Source:             tr.Source,
	}
	_ = s.Store.RecordTurn(rec)
	logTrace("turn_trace", map[string]any{
		"call_id":               callID,
		"turn_id":               turnID,
		"lang":                  lang,
		"mode":                  "full",
		"provider":              rec.Provider,
		"stt_chars":             sttChars,
		"mistral_input_mod_ms":  tr.InputModMS,
		"mistral_chat_ms":       tr.ChatMS,
		"mistral_output_mod_ms": tr.OutputModMS,
		"mistral_model":         tr.Model,
		"prompt_tokens":         tr.PromptTokens,
		"completion_tokens":     tr.CompletionTokens,
		"turn_total_ms":         totalMS,
		"source":                tr.Source,
	})
}

// Observe records concerns in a child's line (distress, private details, rule-breaking) on the call,
// so the parent sees them next to the transcript. hist is the conversation before the line.
func (s *Service) Observe(callID string, hist []santa.Line, text string) {
	for _, kind := range santa.Concerns(text, hist) {
		if err := s.Store.FlagCall(callID, kind); err != nil {
			log.Printf("call flag: %v", err)
		}
	}
}

// End closes the call and releases the minute reservation.
func (s *Service) End(ctx context.Context, parentID, callID string) error {
	return s.EndWithReason(ctx, parentID, callID, "ended", "")
}

// EndWithReason closes the call, recording why it ended and optional client-side telemetry.
func (s *Service) EndWithReason(_ context.Context, parentID, callID, reason, clientTelemetry string) error {
	call, err := s.Store.CallForParent(callID, parentID)
	if err != nil {
		return err
	}
	if call.EndedAt != "" {
		return nil
	}
	start, err := time.Parse(time.RFC3339, call.StartedAt)
	dur := 0
	if err == nil {
		dur = int(time.Since(start).Seconds())
	}
	if dur < 0 {
		dur = 0
	}
	if dur > call.MaxSeconds {
		dur = call.MaxSeconds
	}
	reason = sanitizeEndReason(reason)
	tel := sanitizeTelemetry(clientTelemetry)
	if err := s.Store.EndCallWithReason(callID, dur, reason, tel); err != nil {
		return err
	}
	logTrace("call_ended", map[string]any{
		"call_id":          callID,
		"lang":             call.Language,
		"mode":             call.Mode,
		"duration_sec":     dur,
		"end_reason":       reason,
		"client_telemetry": tel,
	})
	s.drop(callID)
	return nil
}

// Subscribe registers a listener for transcript events. The function it returns detaches it.
func (s *Service) Subscribe(callID string, fn func(Event)) func() {
	p := s.pipe(callID)
	if p == nil {
		return func() {}
	}
	p.mu.Lock()
	id := p.nextSub
	p.nextSub++
	p.subs = append(p.subs, subscriber{id: id, fn: fn})
	p.mu.Unlock()
	return func() {
		p.mu.Lock()
		next := make([]subscriber, 0, len(p.subs))
		for _, sb := range p.subs {
			if sb.id != id {
				next = append(next, sb)
			}
		}
		p.subs = next
		empty := len(next) == 0
		p.mu.Unlock()
		if empty {
			s.endIfAbandoned(callID, p.call.ParentID, 20*time.Second, "ws_closed_abandoned")
		}
	}
}

// endIfAbandoned ends a call after d when no browser is attached to it, so
// closed tabs and forgotten phones do not burn avatar minutes.
func (s *Service) endIfAbandoned(callID, parentID string, d time.Duration, reason string) {
	time.AfterFunc(d, func() {
		p := s.pipe(callID)
		if p == nil {
			return
		}
		p.mu.Lock()
		n := len(p.subs)
		p.mu.Unlock()
		if n == 0 {
			_ = s.EndWithReason(context.Background(), parentID, callID, reason, "")
		}
	})
}

// AttachSTT opens Jutusta recognition for a LITE call. Audio is forwarded and not stored.
func (s *Service) AttachSTT(ctx context.Context, callID string) error {
	p := s.pipe(callID)
	if p == nil || s.JT == nil || strings.TrimSpace(s.Cfg.JutustaKey) == "" {
		return jutusta.ErrNoKey
	}
	if p.call.Mode != "lite" {
		return nil
	}
	stt, err := s.JT.OpenSTT(ctx, p.call.Language)
	if err != nil {
		return err
	}
	p.mu.Lock()
	if p.stt != nil {
		_ = p.stt.Close()
	}
	p.stt = stt
	p.mu.Unlock()
	go p.readSTT(ctx)
	return nil
}

// ForwardAudio sends one microphone chunk to Jutusta. The bytes are not written to disk.
func (s *Service) ForwardAudio(ctx context.Context, callID, b64 string, rate int) error {
	p := s.pipe(callID)
	if p == nil || p.stt == nil {
		return jutusta.ErrNoKey
	}
	return p.stt.Send(ctx, b64, rate)
}

// LiveInfo returns the LiveKit join details for the browser of an open call.
func (s *Service) LiveInfo(callID string) (url, token string, ok bool) {
	p := s.pipe(callID)
	if p == nil || p.lkURL == "" || p.lkToken == "" {
		return "", "", false
	}
	return p.lkURL, p.lkToken, true
}

// Hello makes Santa greet once the browser is in the room (LITE only).
func (s *Service) Hello(callID string) {
	if p := s.pipe(callID); p != nil && p.call.Mode == "lite" {
		p.sayHello()
	}
}

// Interrupt stops the current utterance (barge-in).
func (s *Service) Interrupt(callID string) {
	p := s.pipe(callID)
	if p == nil {
		return
	}
	p.interrupt()
}

func (s *Service) captureWishes(ctx context.Context, child store.Child, call store.Call, hist []santa.Line, text string) {
	found := santa.Collect(call.Language, hist, text)
	for _, raw := range found {
		// Store a short item name ("red bike"), not the child's whole sentence.
		w := santa.CleanWish(call.Language, raw)
		if short := s.Brain.ShortenWish(ctx, call.Language, raw); short != "" {
			w = santa.CleanWish(call.Language, short)
		}
		if w == "" {
			continue
		}
		has, err := s.Store.HasWish(child.ID, w)
		if err != nil || has {
			continue
		}
		if has, err = s.Store.HasSimilarWish(child.ID, w); err != nil || has {
			continue
		}
		saved, err := s.Store.AddWish(child.ID, call.ID, w)
		if err != nil {
			log.Printf("wish: %v", err)
			continue
		}
		if s.Gifts == nil {
			continue
		}
		ideas, err := s.Gifts.Ideas(ctx, gifts.Query{Wish: w, Age: child.Age, Lang: call.Language})
		if err != nil {
			continue
		}
		for _, idea := range ideas {
			_ = s.Store.AddGift(store.Gift{
				WishID: saved.ID, Title: idea.Title, Reason: idea.Reason, URL: idea.URL, Provider: idea.Provider,
			})
		}
	}
}

func (s *Service) pipe(id string) *pipe {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pipes[id]
}

func (s *Service) emit(id string, ev Event) {
	p := s.pipe(id)
	if p == nil {
		return
	}
	p.mu.Lock()
	subs := append([]subscriber{}, p.subs...)
	p.mu.Unlock()
	for _, sb := range subs {
		sb.fn(ev)
	}
}

func (s *Service) drop(id string) {
	s.mu.Lock()
	p := s.pipes[id]
	delete(s.pipes, id)
	s.mu.Unlock()
	if p != nil {
		p.close()
	}
}

func (s *Service) closeStale() {
	active, err := s.Store.ActiveCalls()
	if err != nil {
		return
	}
	now := time.Now()
	for _, c := range active {
		// A call with no live pipe in this process (the server restarted, or the page never attached) cannot recover: release its slot.
		orphan := false
		if s.pipe(c.ID) == nil {
			if st, err := time.Parse(time.RFC3339, c.StartedAt); err == nil && now.Sub(st) > 60*time.Second {
				orphan = true
			}
		}
		if orphan || expired(c, now) {
			start, err := time.Parse(time.RFC3339, c.StartedAt)
			dur := c.MaxSeconds
			if err == nil {
				dur = int(now.Sub(start).Seconds())
				if dur > c.MaxSeconds {
					dur = c.MaxSeconds
				}
			}
			reason := "max_duration"
			if orphan {
				reason = "orphan_cleanup"
			}
			_ = s.Store.EndCallWithReason(c.ID, dur, reason, "")
			s.drop(c.ID)
		}
	}
}

func chooseMode(cfg config.Config, lang string) (mode, notice string) {
	hasLA := strings.TrimSpace(cfg.LiveAvatarKey) != ""
	hasJT := strings.TrimSpace(cfg.JutustaKey) != ""
	if langs.Extra(lang) {
		// Jutusta speaks only et/en/fi, so the added languages use LiveAvatar FULL like Russian:
		// LiveAvatar recognition and the stock Santa voice, Mistral behind /api/llm.
		if !hasLA {
			return "mock", "mock_no_avatar"
		}
		if !cfg.PublicBase() {
			return "mock", "mock_needs_public"
		}
		return "full", "full_lang"
	}
	switch lang {
	case "ru":
		if !hasLA {
			return "mock", "mock_no_avatar"
		}
		if !cfg.PublicBase() {
			return "mock", "mock_needs_public"
		}
		return "full", "full"
	case "en":
		// English prefers LiveAvatar FULL mode (native English STT + British English voice + Mistral behind /api/llm).
		// Falls back to LITE (Jutusta) when not on a public base URL (e.g. local dev).
		if hasLA && cfg.PublicBase() {
			return "full", "full_en"
		}
		if hasLA && hasJT {
			return "lite", "lite"
		}
		if !hasLA {
			return "mock", "mock_no_avatar"
		}
		return "mock", "mock_needs_public"
	default:
		if hasLA && hasJT {
			return "lite", "lite"
		}
		if !hasJT {
			return "mock", "mock_et_needs_jutusta"
		}
		return "mock", "mock_no_avatar"
	}
}

func expired(c store.Call, now time.Time) bool {
	start, err := time.Parse(time.RFC3339, c.StartedAt)
	if err != nil {
		return true
	}
	return !now.Before(start.Add(time.Duration(c.MaxSeconds) * time.Second))
}

func toSanta(lines []store.Line) []santa.Line {
	out := make([]santa.Line, 0, len(lines))
	for _, ln := range lines {
		out = append(out, santa.Line{Role: ln.Role, Text: ln.Body})
	}
	return out
}

func tallinn() *time.Location {
	loc, err := time.LoadLocation("Europe/Tallinn")
	if err != nil {
		return time.UTC
	}
	return loc
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// MatchFullCall finds the open FULL call a proxy request belongs to.
func (s *Service) MatchFullCall(messagesJSON string) (store.Call, store.Child, bool) {
	active, err := s.Store.ActiveCalls()
	if err != nil {
		return store.Call{}, store.Child{}, false
	}
	var full []store.Call
	for _, c := range active {
		if c.Mode == "full" && c.EndedAt == "" {
			full = append(full, c)
		}
	}
	if len(full) == 0 {
		return store.Call{}, store.Child{}, false
	}
	chosen := full[0]
	if len(full) > 1 {
		for _, c := range full {
			child, err := s.Store.Child(c.ChildID, c.ParentID)
			if err == nil && strings.Contains(strings.ToLower(messagesJSON), strings.ToLower(child.FirstName)) {
				chosen = c
				break
			}
		}
	}
	child, err := s.Store.Child(chosen.ChildID, chosen.ParentID)
	if err != nil {
		return store.Call{}, store.Child{}, false
	}
	return chosen, child, true
}

// ensureLLM returns the LiveAvatar LLM configuration for FULL mode, reusing one that already exists
// (looked up by name and endpoint) and creating the secret and configuration only when missing.
func (s *Service) ensureLLM(ctx context.Context) (string, error) {
	if s.Cfg.LiveAvatarLLMConfig != "" {
		return s.Cfg.LiveAvatarLLMConfig, nil
	}
	s.laMu.Lock()
	defer s.laMu.Unlock()
	if s.llmID != "" {
		return s.llmID, nil
	}
	baseURL := strings.TrimRight(s.Cfg.BaseURL, "/") + "/api/llm"
	const cfgName = "Jouluvana Mistral"
	if cfgs, err := s.LA.ListLLMConfigs(ctx); err == nil {
		for _, c := range cfgs {
			if c.Name == cfgName && strings.TrimRight(c.BaseURL, "/") == baseURL && (c.Model == "" || c.Model == s.Cfg.MistralModel) {
				s.llmID = c.ID
				return c.ID, nil
			}
		}
	} else {
		log.Printf("liveavatar: list llm configs: %v", err)
	}
	// The secret name carries a short hash of the proxy secret, so a rotated secret gets a new entry.
	sum := sha256.Sum256([]byte(s.ProxySecret()))
	secretName := "Jouluvana LLM proxy " + hex.EncodeToString(sum[:4])
	secretID := ""
	if secrets, err := s.LA.ListSecrets(ctx); err == nil {
		for _, x := range secrets {
			if x.Name == secretName {
				secretID = x.ID
				break
			}
		}
	}
	if secretID == "" {
		id, err := s.LA.CreateSecret(ctx, secretName, s.ProxySecret())
		if err != nil {
			return "", err
		}
		secretID = id
	}
	id, err := s.LA.CreateLLMConfig(ctx, cfgName, s.Cfg.MistralModel, secretID, baseURL)
	if err != nil {
		return "", err
	}
	s.llmID = id
	return id, nil
}

func (s *Service) ensureContext(ctx context.Context, lang, profile string) (string, error) {
	if lang == "ru" && s.Cfg.LiveAvatarContextRU != "" {
		return s.Cfg.LiveAvatarContextRU, nil
	}
	if lang == "en" && s.Cfg.LiveAvatarContextEN != "" {
		return s.Cfg.LiveAvatarContextEN, nil
	}
	key := profile + ":" + lang
	s.laMu.Lock()
	defer s.laMu.Unlock()
	if id := s.ctxs[key]; id != "" {
		return id, nil
	}
	prompt := santa.SystemPrompt(profile, lang, "${child_name}", 0)
	prompt = strings.ReplaceAll(prompt, "0 years old", "${child_age} years old")
	opening := santa.Opening(profile, lang, "${child_name}")
	// The name carries a hash of the text, so a changed prompt makes a new context and an unchanged one is reused.
	sum := sha256.Sum256([]byte(prompt + "\n" + opening))
	name := "Santa " + lang + " " + profile + " " + hex.EncodeToString(sum[:4])
	if len(name) > 64 {
		name = name[:64]
	}
	if ctxs, err := s.LA.ListContexts(ctx); err == nil {
		for _, c := range ctxs {
			if c.Name == name {
				s.ctxs[key] = c.ID
				return c.ID, nil
			}
		}
	} else {
		log.Printf("liveavatar: list contexts: %v", err)
	}
	id, err := s.LA.CreateContext(ctx, name, prompt, opening)
	if err != nil {
		return "", err
	}
	s.ctxs[key] = id
	return id, nil
}
