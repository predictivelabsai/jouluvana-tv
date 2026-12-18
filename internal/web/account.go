package web

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"strings"

	"github.com/predictivelabsai/jouluvana-tv/internal/call"
	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func (s *Server) callRoute(w http.ResponseWriter, r *http.Request, v *view, tail string) {
	p := s.requireParent(w, r, v)
	if p == nil {
		return
	}
	id, action, _ := strings.Cut(tail, "/")
	child, err := s.Store.Child(id, p.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		if !s.checkCSRF(r) {
			http.Error(w, "csrf", http.StatusBadRequest)
			return
		}
		switch action {
		case "start":
			s.startCall(w, r, v, p, child)
			return
		case "turn":
			s.turnCall(w, r, v, p, child)
			return
		case "end":
			s.endCall(w, r, v, p, child)
			return
		}
	}
	if action != "" && r.Method == http.MethodGet {
		http.NotFound(w, r)
		return
	}
	s.showCall(w, r, v, p, child, "")
}

func (s *Server) showCall(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent, child store.Child, errMsg string) {
	if r.Method == http.MethodGet {
		s.lockParent(w, r)
	}
	cv := callView{Child: child, Minutes: s.Cfg.MaxCallSeconds / 60}
	if active, err := s.Store.ActiveCallForChild(child.ID, p.ID); err == nil && r.Method == http.MethodGet && r.URL.Query().Get("keep") == "" {
		// A page load never resumes a call: the child taps again. No idle minutes.
		_ = s.Calls.End(r.Context(), p.ID, active.ID)
	} else if err == nil {
		cv.Active = true
		cv.Call = active
		cv.Lines, _ = s.Store.Lines(active.ID)
		cv.Notice = v.D.Notices[active.Notice]
		cv.Sandbox = active.Sandbox
		if cv.Minutes > active.MaxSeconds/60 {
			cv.Minutes = active.MaxSeconds / 60
		}
		if cv.Minutes < 1 {
			cv.Minutes = 1
		}
	}
	v.Call = cv
	e, h := kidFace(child.ID)
	v.Kids = []kidCard{{ID: child.ID, Name: child.FirstName, Emoji: e, Hue: h}}
	v.BodyClass = "kids callpage"
	v.Kid = true
	v.NavMode = "kid"
	v.FormError = errMsg
	v.OGTitle = v.Wordmark + " — " + v.D.CallTitle
	s.render(w, r, "call", v)
}

func (s *Server) startCall(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent, child store.Child) {
	if child.ConsentAt == "" {
		if r.FormValue("consent") == "yes" {
			if err := s.Store.SetConsent(child.ID, p.ID); err != nil {
				s.showCall(w, r, v, p, child, v.D.ErrGeneric)
				return
			}
			child.ConsentAt = "yes"
		} else {
			s.showCall(w, r, v, p, child, v.D.ErrConsent)
			return
		}
	}
	started, err := s.Calls.Start(r.Context(), *p, child, v.Lang, v.Profile)
	wantsJSON := strings.Contains(r.Header.Get("Accept"), "application/json")
	if err != nil {
		log.Printf("call start refused: %v", err)
		if wantsJSON {
			writeJSON(w, http.StatusConflict, map[string]string{"error": limitMessage(v, err)})
			return
		}
		s.showCall(w, r, v, p, child, limitMessage(v, err))
		return
	}
	if wantsJSON {
		writeJSON(w, http.StatusOK, map[string]string{"call_id": started.ID, "mode": started.Mode, "notice": v.D.Notices[started.Notice]})
		return
	}
	http.Redirect(w, r, langPath(v.Lang, "/call/"+child.ID)+"?keep=1", http.StatusFound)
}

func (s *Server) turnCall(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent, child store.Child) {
	active, err := s.Store.ActiveCallForChild(child.ID, p.ID)
	if err != nil {
		s.showCall(w, r, v, p, child, v.D.ErrGeneric)
		return
	}
	text := strings.TrimSpace(r.FormValue("text"))
	if text == "" {
		http.Redirect(w, r, langPath(v.Lang, "/call/"+child.ID), http.StatusFound)
		return
	}
	if _, err := s.Calls.Turn(r.Context(), p.ID, active.ID, text); err != nil {
		s.showCall(w, r, v, p, child, limitMessage(v, err))
		return
	}
	http.Redirect(w, r, langPath(v.Lang, "/call/"+child.ID), http.StatusFound)
}

func (s *Server) endCall(w http.ResponseWriter, r *http.Request, v *view, p *store.Parent, child store.Child) {
	active, err := s.Store.ActiveCallForChild(child.ID, p.ID)
	if err != nil {
		http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
		return
	}
	reason := strings.TrimSpace(r.FormValue("reason"))
	if reason == "" {
		reason = "user_hangup"
	}
	telemetry := strings.TrimSpace(r.FormValue("telemetry"))
	_ = s.Calls.EndWithReason(r.Context(), p.ID, active.ID, reason, telemetry)
	http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
}

func writeJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func limitMessage(v *view, err error) string {
	if lim, ok := err.(call.ErrLimited); ok {
		switch lim.Reason {
		case "per_child":
			return v.D.ErrLimitChild
		case "daily":
			return v.D.ErrLimitDay
		case "concurrent":
			return v.D.ErrLimitNow
		}
	}
	if err == call.ErrClosed {
		return v.D.ErrConsent
	}
	return v.D.ErrGeneric
}

func sendMagic(cfg config.Config, to, brand, link string) error {
	addr := fmt.Sprintf("%s:%d", cfg.SMTPHost, cfg.SMTPPort)
	var a smtp.Auth
	if cfg.SMTPUser != "" {
		a = smtp.PlainAuth("", cfg.SMTPUser, cfg.SMTPPass, cfg.SMTPHost)
	}
	from := cfg.SMTPFrom
	if from == "" {
		from = cfg.ContactEmail
	}
	body := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s\r\n", from, to, brand, link)
	return smtp.SendMail(addr, a, from, []string{to}, []byte(body))
}
