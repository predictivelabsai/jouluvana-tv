package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	h := s.Cfg.Health()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok": true, "liveavatar": h.LiveAvatar, "jutusta": h.Jutusta,
		"mistral": h.Mistral, "sandbox": h.Sandbox, "mock": h.Mock,
		"google": s.Cfg.GoogleEnabled(),
	})
}

func (s *Server) home(w http.ResponseWriter, r *http.Request, v *view) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	v.OGTitle = v.Wordmark + " — " + v.D.HeroTitle
	v.BodyClass = "kids"
	v.Kid = true
	v.NavMode = "kid"
	// Logged-out landing page: show the full site footer, including the sister-channel link.
	// A logged-in family's child home and the call screen keep the kid footer without it.
	v.LandingFooter = !v.LoggedIn
	s.lockParent(w, r)
	v.SantaHref = langPath(v.Lang, "/account/register")
	if p := s.parent(r); p != nil {
		s.loadKids(v, p.ID)
		switch len(v.Kids) {
		case 0:
			v.SantaHref = langPath(v.Lang, "/parents")
		case 1:
			v.SantaHref = v.Kids[0].Href
		default:
			v.SantaHref = ""
		}
	}
	s.render(w, r, "home", v)
}

func (s *Server) article(w http.ResponseWriter, r *http.Request, v *view, slug string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	page, ok := v.D.Pages[slug]
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		s.render(w, r, "missing", v)
		return
	}
	v.Page = page
	v.HasPage = true
	v.OGTitle = v.Wordmark + " — " + page.Title
	s.render(w, r, "article", v)
}

func (s *Server) faq(w http.ResponseWriter, r *http.Request, v *view) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	v.OGTitle = v.Wordmark + " — " + v.D.FAQTitle
	s.render(w, r, "faq", v)
}

func (s *Server) letter(w http.ResponseWriter, r *http.Request, v *view) {
	if r.Method == http.MethodPost {
		s.saveLetter(w, r, v)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	s.fillLetter(v)
	v.OGTitle = v.Wordmark + " — " + v.D.LetterTitle
	s.render(w, r, "letter", v)
}

func (s *Server) fillLetter(v *view) {
	if !v.LoggedIn {
		return
	}
	p := parentByEmail(s, v.Email)
	if p == nil {
		return
	}
	kids, _ := s.Store.Children(p.ID)
	v.Dash.Children = make([]childCard, len(kids))
	for i, k := range kids {
		v.Dash.Children[i].Child = k
	}
}

func (s *Server) saveLetter(w http.ResponseWriter, r *http.Request, v *view) {
	if !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	p := s.parent(r)
	if p == nil {
		v.FormError = v.D.LetterLogin
		s.render(w, r, "letter", v)
		return
	}
	child, err := s.Store.Child(r.FormValue("child"), p.ID)
	body := strings.TrimSpace(r.FormValue("body"))
	if err != nil || len([]rune(body)) < 2 || len([]rune(body)) > 2000 {
		v.FormError = v.D.ErrGeneric
		s.fillLetter(v)
		s.render(w, r, "letter", v)
		return
	}
	if err := s.Store.AddLetter(p.ID, child.ID, body); err != nil {
		v.FormError = v.D.ErrGeneric
		s.fillLetter(v)
		s.render(w, r, "letter", v)
		return
	}
	s.flash(w, "letter")
	http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request, v *view) {
	v.AuthMode = "login"
	if r.Method == http.MethodGet {
		s.render(w, r, "auth", v)
		return
	}
	if r.Method != http.MethodPost || !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	p, err := s.Store.ParentByEmail(email)
	if err != nil || !auth.CheckPassword(p.PasswordHash, r.FormValue("password")) {
		v.FormError = v.D.ErrLogin
		s.render(w, r, "auth", v)
		return
	}
	if err := s.loginParent(w, p.ID); err != nil {
		v.FormError = v.D.ErrGeneric
		s.render(w, r, "auth", v)
		return
	}
	http.Redirect(w, r, safeNext(r.FormValue("next"), v.Lang), http.StatusFound)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request, v *view) {
	v.AuthMode = "register"
	if r.Method == http.MethodGet {
		s.render(w, r, "auth", v)
		return
	}
	if r.Method != http.MethodPost || !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	pw := r.FormValue("password")
	if !validEmail(email) {
		v.FormError = v.D.ErrEmail
		s.render(w, r, "auth", v)
		return
	}
	if len(pw) < 8 || len(pw) > 200 {
		v.FormError = v.D.ErrPassword
		s.render(w, r, "auth", v)
		return
	}
	if pw != r.FormValue("password2") {
		v.FormError = v.D.ErrMatch
		s.render(w, r, "auth", v)
		return
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		v.FormError = v.D.ErrGeneric
		s.render(w, r, "auth", v)
		return
	}
	p, err := s.Store.CreateParent(email, hash, v.Lang)
	if err == store.ErrEmailTaken {
		v.FormError = v.D.ErrLogin
		s.render(w, r, "auth", v)
		return
	}
	if err != nil {
		v.FormError = v.D.ErrGeneric
		s.render(w, r, "auth", v)
		return
	}
	_ = s.loginParent(w, p.ID)
	http.Redirect(w, r, langPath(v.Lang, "/parents"), http.StatusFound)
}

func (s *Server) magicSend(w http.ResponseWriter, r *http.Request, v *view) {
	if !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	v.AuthMode = "magic"
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if !validEmail(email) {
		v.FormError = v.D.ErrEmail
		s.render(w, r, "auth", v)
		return
	}
	raw, err := s.Store.CreateMagicLink(email, 20*time.Minute)
	if err != nil {
		v.FormError = v.D.ErrGeneric
		s.render(w, r, "auth", v)
		return
	}
	link := s.abs(r, langPath(v.Lang, "/account/magic/"+raw))
	if s.Cfg.SMTPHost != "" {
		if err := sendMagic(s.Cfg, email, v.Wordmark, link); err != nil {
			v.FormError = v.D.ErrGeneric
			s.render(w, r, "auth", v)
			return
		}
		v.Flash = v.D.MagicSent
		s.render(w, r, "auth", v)
		return
	}
	if s.Cfg.Production() {
		v.FormError = v.D.NoSMTP
		s.render(w, r, "auth", v)
		return
	}
	v.DevLink = link
	v.Flash = v.D.MagicSent
	s.render(w, r, "auth", v)
}

func (s *Server) magicOpen(w http.ResponseWriter, r *http.Request, v *view, token string) {
	email, err := s.Store.ConsumeMagicLink(token)
	if err != nil {
		v.AuthMode = "login"
		v.FormError = v.D.ErrLogin
		s.render(w, r, "auth", v)
		return
	}
	p, err := s.Store.ParentByEmail(email)
	if err == store.ErrNotFound {
		secret, _, _ := auth.NewToken()
		hash, herr := auth.HashPassword(secret)
		if herr != nil {
			http.Error(w, "auth", http.StatusInternalServerError)
			return
		}
		p, err = s.Store.CreateParent(email, hash, v.Lang)
	}
	if err != nil {
		http.Error(w, "auth", http.StatusInternalServerError)
		return
	}
	_ = s.loginParent(w, p.ID)
	http.Redirect(w, r, langPath(v.Lang, "/parents"), http.StatusFound)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, v *view) {
	if !s.checkCSRF(r) {
		http.Error(w, "csrf", http.StatusBadRequest)
		return
	}
	s.lockParent(w, r)
	if c, err := r.Cookie("jv_session"); err == nil {
		_ = s.Store.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "jv_session", Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, langPath(v.Lang, "/"), http.StatusFound)
}

func parentByEmail(s *Server, email string) *store.Parent {
	p, err := s.Store.ParentByEmail(email)
	if err != nil {
		return nil
	}
	return &p
}

func validEmail(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s) < 6 || len(s) > 200 || strings.ContainsAny(s, " \t") {
		return false
	}
	at := strings.IndexByte(s, '@')
	if at < 1 || at >= len(s)-3 {
		return false
	}
	return strings.Contains(s[at+1:], ".")
}

func cleanName(s string) (string, bool) {
	s = strings.Join(strings.Fields(s), " ")
	n := []rune(s)
	if len(n) < 2 || len(n) > 40 {
		return "", false
	}
	for _, r := range n {
		if r == ' ' || r == '-' || r == '\'' || r == '’' || unicode.IsLetter(r) {
			continue
		}
		return "", false
	}
	return s, true
}

func safeNext(next, lang string) string {
	if strings.HasPrefix(next, "/et/") || strings.HasPrefix(next, "/ru/") || strings.HasPrefix(next, "/en/") {
		return next
	}
	return langPath(lang, "/parents")
}
