package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"

	"github.com/predictivelabsai/jouluvana-tv/internal/call"
	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, v *view) {
	p := s.requireParent(w, r, v)
	if p == nil {
		return
	}
	s.loadDash(v, p.ID)
	s.render(w, r, "dash", v)
}

func (s *Server) loadDash(v *view, parentID string) {
	kids, _ := s.Store.Children(parentID)
	for _, k := range kids {
		card := childCard{Child: k}
		wishes, _ := s.Store.Wishes(k.ID)
		for _, w := range wishes {
			gifts, _ := s.Store.Gifts(w.ID)
			card.Wishes = append(card.Wishes, wishCard{Wish: w, Gifts: gifts})
		}
		card.Calls, _ = s.Store.CallsByChild(k.ID)
		v.Dash.Children = append(v.Dash.Children, card)
	}
	v.Dash.Letters, _ = s.Store.Letters(parentID)
}

func (s *Server) addChild(w http.ResponseWriter, r *http.Request, v *view) {
	p := s.requireParent(w, r, v)
	if p == nil || !s.checkCSRF(r) {
		if p != nil {
			http.Error(w, "csrf", http.StatusBadRequest)
		}
		return
	}
	name, ok := cleanName(r.FormValue("name"))
	age, err := strconv.Atoi(strings.TrimSpace(r.FormValue("age")))
	lang := r.FormValue("language")
	if !ok {
		s.failDash(w, r, v, p.ID, v.D.ErrName)
		return
	}
	if err != nil || age < 1 || age > 14 {
		s.failDash(w, r, v, p.ID, v.D.ErrAge)
		return
	}
	if !validLang(lang) {
		lang = v.Lang
	}
	child, err := s.Store.CreateChild(p.ID, name, lang, age)
	if err != nil {
		s.failDash(w, r, v, p.ID, v.D.ErrGeneric)
		return
	}
	if r.FormValue("consent") == "yes" {
		if err := s.Store.SetConsent(child.ID, p.ID); err == nil {
			http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
			return
		}
	}
	s.flash(w, "saved")
	http.Redirect(w, r, langPath(v.Lang, "/account"), http.StatusFound)
}

func (s *Server) failDash(w http.ResponseWriter, r *http.Request, v *view, parentID, msg string) {
	v.FormError = msg
	s.loadDash(v, parentID)
	s.render(w, r, "dash", v)
}

func (s *Server) childAction(w http.ResponseWriter, r *http.Request, v *view, tail string) {
	p := s.requireParent(w, r, v)
	if p == nil {
		return
	}
	if r.Method != http.MethodPost || !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	id, action, ok := strings.Cut(tail, "/")
	if !ok || id == "" {
		http.NotFound(w, r)
		return
	}
	switch action {
	case "consent":
		if r.FormValue("consent") != "yes" {
			s.failDash(w, r, v, p.ID, v.D.ErrConsent)
			return
		}
		if err := s.Store.SetConsent(id, p.ID); err != nil {
			s.failDash(w, r, v, p.ID, v.D.ErrGeneric)
			return
		}
	case "delete":
		if err := s.Store.DeleteChild(id, p.ID); err != nil {
			s.failDash(w, r, v, p.ID, v.D.ErrGeneric)
			return
		}
	default:
		http.NotFound(w, r)
		return
	}
	s.flash(w, "saved")
	http.Redirect(w, r, langPath(v.Lang, "/account"), http.StatusFound)
}

func (s *Server) deleteAccount(w http.ResponseWriter, r *http.Request, v *view) {
	p := s.requireParent(w, r, v)
	if p == nil {
		return
	}
	if !s.checkCSRF(r) || r.FormValue("confirm") != "yes" {
		s.failDash(w, r, v, p.ID, v.D.ErrGeneric)
		return
	}
	if err := s.Store.DeleteParent(p.ID); err != nil {
		s.failDash(w, r, v, p.ID, v.D.ErrGeneric)
		return
	}
	if c, err := r.Cookie("jv_session"); err == nil {
		_ = s.Store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "jv_session", Value: "", Path: "/", MaxAge: -1})
	s.flash(w, "deleted")
	http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
}

func (s *Server) export(w http.ResponseWriter, r *http.Request, v *view) {
	p := s.requireParent(w, r, v)
	if p == nil {
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=jouluvana.txt")
	fmt.Fprintf(w, "account %s\n\n", p.Email)
	kids, _ := s.Store.Children(p.ID)
	for _, k := range kids {
		fmt.Fprintf(w, "child %s age %d lang %s consent %s\n", k.FirstName, k.Age, k.Language, k.ConsentAt)
		wishes, _ := s.Store.Wishes(k.ID)
		for _, wish := range wishes {
			fmt.Fprintf(w, "  wish %s\n", wish.Body)
		}
		calls, _ := s.Store.CallsByChild(k.ID)
		for _, c := range calls {
			fmt.Fprintf(w, "  call %s %s mode %s\n", c.StartedAt, c.Language, c.Mode)
			lines, _ := s.Store.Lines(c.ID)
			for _, ln := range lines {
				fmt.Fprintf(w, "    %s: %s\n", ln.Role, ln.Body)
			}
		}
	}
}

func (s *Server) transcript(w http.ResponseWriter, r *http.Request, v *view, id string) {
	p := s.requireParent(w, r, v)
	if p == nil {
		return
	}
	c, err := s.Store.CallForParent(id, p.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	child, _ := s.Store.Child(c.ChildID, p.ID)
	lines, _ := s.Store.Lines(c.ID)
	v.Transcript = transcriptView{ChildName: child.FirstName, When: c.StartedAt, Lines: lines}
	s.render(w, r, "transcript", v)
}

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
		http.Redirect(w, r, langPath(v.Lang, "/account"), http.StatusFound)
		return
	}
	_ = s.Calls.End(r.Context(), p.ID, active.ID)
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
