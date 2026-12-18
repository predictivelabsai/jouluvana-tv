package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/call"
	"github.com/predictivelabsai/jouluvana-tv/internal/moderate"
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func (s *Server) apiTurn(w http.ResponseWriter, r *http.Request) {
	p := s.parent(r)
	if p == nil || !s.checkCSRF(r) {
		http.Error(w, "auth", http.StatusUnauthorized)
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 8000)).Decode(&body)
	if strings.TrimSpace(body.Text) == "" {
		body.Text = r.FormValue("text")
	}
	call, err := s.Store.CallForParent(r.PathValue("id"), p.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	reply, err := s.Calls.Turn(r.Context(), p.ID, call.ID, body.Text)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"reply": reply})
}

func (s *Server) apiEnd(w http.ResponseWriter, r *http.Request) {
	p := s.parent(r)
	if p == nil || !s.checkCSRF(r) {
		http.Error(w, "auth", http.StatusUnauthorized)
		return
	}
	var reason, telemetry string
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var body struct {
			Reason    string          `json:"reason"`
			Telemetry json.RawMessage `json:"telemetry"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body)
		reason = body.Reason
		if len(body.Telemetry) > 0 {
			telemetry = string(body.Telemetry)
		}
	} else {
		reason = r.FormValue("reason")
		telemetry = r.FormValue("telemetry")
	}
	if reason == "" {
		reason = "user_hangup"
	}
	if err := s.Calls.EndWithReason(r.Context(), p.ID, r.PathValue("id"), reason, telemetry); err != nil {
		http.Error(w, "end", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// apiLive hands the signed-in parent's browser the LiveKit join details for
// its own open call. The LiveAvatar API key never leaves the server.
func (s *Server) apiLive(w http.ResponseWriter, r *http.Request) {
	p := s.parent(r)
	if p == nil {
		http.Error(w, "auth", http.StatusUnauthorized)
		return
	}
	session, err := s.Store.CallForParent(r.PathValue("id"), p.ID)
	if err != nil || session.EndedAt != "" {
		http.NotFound(w, r)
		return
	}
	url, token, ok := s.Calls.LiveInfo(session.ID)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]string{"mode": session.Mode, "livekit_url": url, "token": token})
}

func (s *Server) callWS(w http.ResponseWriter, r *http.Request) {
	p := s.parent(r)
	if p == nil {
		http.Error(w, "auth", http.StatusUnauthorized)
		return
	}
	session, err := s.Store.CallForParent(r.PathValue("id"), p.ID)
	if err != nil || session.EndedAt != "" {
		http.NotFound(w, r)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	ctx := r.Context()
	if session.Mode == "lite" {
		_ = s.Calls.AttachSTT(ctx, session.ID)
	}
	unsub := s.Calls.Subscribe(session.ID, func(ev call.Event) {
		buf, _ := json.Marshal(ev)
		_ = conn.Write(ctx, websocket.MessageText, buf)
	})
	defer unsub()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var msg struct {
			Type       string `json:"type"`
			Text       string `json:"text"`
			Audio      string `json:"audio"`
			SampleRate int    `json:"sample_rate"`
		}
		if json.Unmarshal(data, &msg) != nil {
			continue
		}
		switch msg.Type {
		case "audio":
			_ = s.Calls.ForwardAudio(ctx, session.ID, msg.Audio, msg.SampleRate)
		case "ready":
			go s.Calls.Hello(session.ID)
		case "barge_in":
			s.Calls.Interrupt(session.ID)
		case "text":
			_, _ = s.Calls.Turn(ctx, p.ID, session.ID, msg.Text)
		}
	}
}

func (s *Server) llm(w http.ResponseWriter, r *http.Request) {
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	got = strings.TrimSpace(got)
	if !auth.Equal(got, s.Calls.ProxySecret()) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	raw, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	var req struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		Stream bool `json:"stream"`
	}
	if json.Unmarshal(raw, &req) != nil || len(req.Messages) == 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var user string
	var hist []santa.Line
	for _, m := range req.Messages {
		if m.Role == "system" {
			continue
		}
		role := "child"
		if m.Role == "assistant" {
			role = "santa"
		}
		hist = append(hist, santa.Line{Role: role, Text: m.Content})
	}
	if len(hist) > 0 && hist[len(hist)-1].Role == "child" {
		user = hist[len(hist)-1].Text
		hist = hist[:len(hist)-1]
	}
	in := santa.Input{Profile: "ee", Lang: "en", Name: "friend", Age: 7, History: hist, User: user}
	var matched store.Call
	var child store.Child
	if c, ch, ok := s.Calls.MatchFullCall(string(raw)); ok {
		matched = c
		child = ch
		in.Profile = c.Profile
		in.Lang = c.Language
		in.Name = ch.FirstName
		in.Age = ch.Age
	}
	t0 := time.Now()
	reply, tr, err := s.Calls.Brain.ReplyDetailed(r.Context(), in)
	if err != nil || strings.TrimSpace(reply) == "" {
		reply = santa.Opening(in.Profile, in.Lang, in.Name)
	}
	if matched.ID != "" && child.ID != "" && strings.TrimSpace(user) != "" {
		s.Calls.Observe(matched.ID, hist, user)
		redacted := moderate.Redact(strings.TrimSpace(user))
		_ = s.Store.AddLine(matched.ID, "child", redacted)
		_ = s.Store.AddLine(matched.ID, "santa", reply)
		s.Calls.RecordFullTurn(matched.ID, in.Lang, len([]rune(redacted)), tr, time.Since(t0).Milliseconds())
	}
	if req.Stream {
		w.Header().Set("Content-Type", "text/event-stream")
		id := "chatcmpl-jouluvana"
		chunk := map[string]any{
			"id": id, "object": "chat.completion.chunk",
			"choices": []any{map[string]any{"index": 0, "delta": map[string]string{"role": "assistant", "content": reply}, "finish_reason": nil}},
		}
		buf, _ := json.Marshal(chunk)
		fmtWrite(w, "data: "+string(buf)+"\n\n")
		done := map[string]any{
			"id": id, "object": "chat.completion.chunk",
			"choices": []any{map[string]any{"index": 0, "delta": map[string]string{}, "finish_reason": "stop"}},
		}
		buf, _ = json.Marshal(done)
		fmtWrite(w, "data: "+string(buf)+"\n\ndata: [DONE]\n\n")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"id": "chatcmpl-jouluvana", "object": "chat.completion", "model": s.Cfg.MistralModel,
		"choices": []any{map[string]any{
			"index": 0, "finish_reason": "stop",
			"message": map[string]string{"role": "assistant", "content": reply},
		}},
	})
}

func fmtWrite(w http.ResponseWriter, s string) { _, _ = w.Write([]byte(s)) }
