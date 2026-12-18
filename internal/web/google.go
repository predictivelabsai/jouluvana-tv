package web

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// googleEndpoints are overridable so tests can run a fake Google.
type googleEndpoints struct {
	AuthURL  string
	TokenURL string
	Client   *http.Client
}

func defaultGoogle() googleEndpoints {
	return googleEndpoints{
		AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL: "https://oauth2.googleapis.com/token",
		Client:   &http.Client{Timeout: 12 * time.Second},
	}
}

const googleCookie = "jv_gauth"

// googleBase is the origin used to build the redirect URI. It is the request
// host when that host is one of ours, so each domain keeps its own callback.
func (s *Server) googleBase(r *http.Request) string {
	host := hostOf(r)
	if s.secure() && s.Cfg.Sites.Public[host] {
		return "https://" + host
	}
	return s.Cfg.BaseURL
}

// googleRedirectURI is the redirect_uri sent to Google, both when the browser is sent
// there and when the code is exchanged. With GOOGLE_CALLBACK_BASE set it is always that
// one origin's callback, so Google only needs a single registered redirect URI.
func (s *Server) googleRedirectURI(r *http.Request) string {
	if s.Cfg.GoogleCallbackBase != "" {
		return s.Cfg.GoogleCallbackBase + "/auth/google/callback"
	}
	return s.googleBase(r) + "/auth/google/callback"
}

// googleCentral reports whether Google sign-in goes through the central callback.
func (s *Server) googleCentral() bool { return s.Cfg.GoogleCallbackBase != "" }

// requestOrigin is the origin of the current request, built like googleBase.
func (s *Server) requestOrigin(r *http.Request) string {
	host := hostOf(r)
	if s.secure() && s.Cfg.Sites.Public[host] {
		return "https://" + host
	}
	return s.Cfg.BaseURL
}

// googleReturnTrusted reports whether a sign-in may start on, or return to, host.
func (s *Server) googleReturnTrusted(host string) bool {
	if s.secure() {
		return s.Cfg.Sites.Public[host]
	}
	u, err := url.Parse(s.Cfg.BaseURL)
	return err == nil && configHost(u.Host) == host
}

func originHost(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Host == "" || u.Path != "" || u.RawQuery != "" {
		return ""
	}
	return configHost(u.Host)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

// googleStart sends the browser to Google. mode is signin, unlock or link.
func (s *Server) googleStart(w http.ResponseWriter, r *http.Request) {
	if !s.Cfg.GoogleEnabled() {
		http.NotFound(w, r)
		return
	}
	lang := r.URL.Query().Get("lang")
	if !validLang(lang) {
		lang = s.Cfg.Sites.Language(hostOf(r))
	}
	mode := r.URL.Query().Get("mode")
	switch mode {
	case "admin":
		// admin sign-in never needs or touches a parent session
	case "unlock", "link":
		if s.parent(r) == nil {
			http.Redirect(w, r, langPath(lang, "/parents"), http.StatusFound)
			return
		}
	default:
		mode = "signin"
	}
	if s.googleCentral() {
		s.googleStartCentral(w, r, lang, mode)
		return
	}
	state, _, err1 := auth.NewToken()
	nonce, _, err2 := auth.NewToken()
	verifier, _, err3 := auth.NewToken()
	if err1 != nil || err2 != nil || err3 != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	sum := sha256.Sum256([]byte(verifier))
	prompt := "select_account"
	if mode == "unlock" || mode == "admin" {
		prompt = "login"
	}
	http.SetCookie(w, &http.Cookie{
		Name: googleCookie, Value: strings.Join([]string{state, nonce, verifier, lang, mode}, "."), Path: "/auth/google",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: 600,
	})
	q := url.Values{}
	q.Set("client_id", s.Cfg.GoogleClientID)
	q.Set("redirect_uri", s.googleRedirectURI(r))
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("nonce", nonce)
	q.Set("code_challenge", b64(sum[:]))
	q.Set("code_challenge_method", "S256")
	q.Set("prompt", prompt)
	q.Set("hl", lang)
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, s.google.AuthURL+"?"+q.Encode(), http.StatusFound)
}

type googleClaims struct {
	Iss           string          `json:"iss"`
	Aud           json.RawMessage `json:"aud"`
	Exp           float64         `json:"exp"`
	Nonce         string          `json:"nonce"`
	Sub           string          `json:"sub"`
	Email         string          `json:"email"`
	EmailVerified json.RawMessage `json:"email_verified"`
}

func (c googleClaims) verified() bool {
	v := strings.Trim(string(c.EmailVerified), "\" ")
	return v == "true"
}

func (c googleClaims) audience(clientID string) bool {
	var one string
	if json.Unmarshal(c.Aud, &one) == nil {
		return one == clientID
	}
	var many []string
	if json.Unmarshal(c.Aud, &many) == nil {
		for _, a := range many {
			if a == clientID {
				return true
			}
		}
	}
	return false
}

var errGoogle = errors.New("google sign-in failed")

// exchange trades the code for an ID token. The token comes straight from
// Google's token endpoint over TLS, so its claims are trusted after the
// issuer, audience, expiry and nonce checks below.
func (s *Server) googleExchange(r *http.Request, code, verifier, nonce string) (googleClaims, error) {
	form := url.Values{}
	form.Set("code", code)
	form.Set("client_id", s.Cfg.GoogleClientID)
	form.Set("client_secret", s.Cfg.GoogleClientSecret)
	form.Set("redirect_uri", s.googleRedirectURI(r))
	form.Set("grant_type", "authorization_code")
	form.Set("code_verifier", verifier)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, s.google.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return googleClaims{}, errGoogle
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.google.Client.Do(req)
	if err != nil {
		return googleClaims{}, errGoogle
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return googleClaims{}, errGoogle
	}
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if json.Unmarshal(body, &tok) != nil || tok.IDToken == "" {
		return googleClaims{}, errGoogle
	}
	parts := strings.Split(tok.IDToken, ".")
	if len(parts) != 3 {
		return googleClaims{}, errGoogle
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return googleClaims{}, errGoogle
	}
	var c googleClaims
	if json.Unmarshal(raw, &c) != nil {
		return googleClaims{}, errGoogle
	}
	if (c.Iss != "https://accounts.google.com" && c.Iss != "accounts.google.com") ||
		!c.audience(s.Cfg.GoogleClientID) || float64(time.Now().Unix()) > c.Exp ||
		!auth.Equal(c.Nonce, nonce) || c.Sub == "" || !c.verified() || !validEmail(c.Email) {
		return googleClaims{}, errGoogle
	}
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	return c, nil
}

func (s *Server) googleCallback(w http.ResponseWriter, r *http.Request) {
	if !s.Cfg.GoogleEnabled() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	lang := s.Cfg.Sites.Language(hostOf(r))
	c, err := r.Cookie(googleCookie)
	http.SetCookie(w, &http.Cookie{Name: googleCookie, Value: "", Path: "/auth/google", MaxAge: -1})
	var state, nonce, verifier, mode string
	if err == nil {
		if f := strings.Split(c.Value, "."); len(f) == 5 {
			state, nonce, verifier, mode = f[0], f[1], f[2], f[4]
			if validLang(f[3]) {
				lang = f[3]
			}
		}
	}
	fail := func(code, to string) {
		s.flash(w, code)
		http.Redirect(w, r, langPath(lang, to), http.StatusFound)
	}
	if s.googleCentral() {
		s.googleCallbackCentral(w, r)
		return
	}
	q := r.URL.Query()
	if state == "" || !auth.Equal(state, q.Get("state")) {
		fail("gfail", "/account/login")
		return
	}
	if q.Get("error") != "" || q.Get("code") == "" {
		fail("gfail", "/parents")
		return
	}
	code := q.Get("code")
	s.googleComplete(w, r, lang, mode, func() (googleClaims, error) { return s.googleExchange(r, code, verifier, nonce) })
}

// googleComplete finishes sign-in on the host whose cookies the browser holds: the
// callback host in the legacy and same-origin flows, or the return host in finish.
// exchange returns the verified Google claims (or the claims carried by a handoff).
func (s *Server) googleComplete(w http.ResponseWriter, r *http.Request, lang, mode string, exchange func() (googleClaims, error)) {
	fail := func(code, to string) {
		s.flash(w, code)
		http.Redirect(w, r, langPath(lang, to), http.StatusFound)
	}
	if mode == "admin" {
		claims, err := exchange()
		s.adminGoogleDone(w, r, claims, err)
		return
	}
	claims, err := exchange()
	if err != nil {
		fail("gfail", "/account/login")
		return
	}
	device := s.parent(r)
	switch mode {
	case "link":
		if device == nil {
			fail("gfail", "/parents")
			return
		}
		if other, err := s.Store.ParentByIdentity("google", claims.Sub); err == nil && other.ID != device.ID {
			fail("gtaken", "/parents/settings")
			return
		}
		if err := s.Store.LinkIdentity("google", claims.Sub, device.ID, claims.Email); err != nil {
			fail("gfail", "/parents/settings")
			return
		}
		if err := s.unlockParent(w, device.ID); err != nil {
			fail("gfail", "/parents")
			return
		}
		fail("saved", "/parents/settings")
		return
	case "unlock":
		p, err := s.Store.ParentByIdentity("google", claims.Sub)
		if device == nil || err != nil || p.ID != device.ID {
			fail("gfail", "/parents")
			return
		}
		if err := s.unlockParent(w, p.ID); err != nil {
			fail("gfail", "/parents")
			return
		}
		http.Redirect(w, r, langPath(lang, "/parents"), http.StatusFound)
		return
	}
	p, err := s.Store.ParentByIdentity("google", claims.Sub)
	if errors.Is(err, store.ErrNotFound) {
		if _, byMail := s.Store.ParentByEmail(claims.Email); byMail == nil {
			// An account with this address exists and Google is not linked to it yet.
			// Email is not verified at password sign-up, so do not merge automatically.
			fail("gexists", "/account/login")
			return
		}
		p, err = s.Store.CreateParent(claims.Email, "", lang)
		if err == nil {
			err = s.Store.LinkIdentity("google", claims.Sub, p.ID, claims.Email)
		}
	}
	if err != nil {
		fail("gfail", "/account/login")
		return
	}
	if err := s.loginParent(w, p.ID); err != nil {
		fail("gfail", "/account/login")
		return
	}
	http.Redirect(w, r, langPath(lang, "/parents"), http.StatusFound)
}
