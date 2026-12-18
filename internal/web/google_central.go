package web

import (
	"crypto/sha256"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// Central Google callback (GOOGLE_CALLBACK_BASE, e.g. https://talktosanta.tv).
//
// Google only returns to one registered redirect URI, on the central host. The domain
// where the sign-in started keeps a random browser-binding token in an HttpOnly cookie
// (jv_gauth_bind) and stores the pending sign-in, with the hash of that token, in the
// shared database under the hash of the OAuth state. The central callback consumes the
// state once, verifies the Google ID token, and either finishes on the spot (sign-in
// started on the central host itself) or sends the browser back to the starting domain
// with a 60-second single-use handoff token. The starting domain only accepts the
// handoff in the browser that holds the matching binding cookie, which stops login CSRF.

const (
	googleBindCookie = "jv_gauth_bind"
	googleStateTTL   = 10 * time.Minute
	googleHandoffTTL = 60 * time.Second
)

func (s *Server) setGoogleBind(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: googleBindCookie, Value: value, Path: "/auth/google",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: maxAge,
	})
}

func bindMatches(r *http.Request, bindHash string) bool {
	c, err := r.Cookie(googleBindCookie)
	return err == nil && c.Value != "" && bindHash != "" && auth.Equal(auth.HashToken(c.Value), bindHash)
}

func (s *Server) googleStartCentral(w http.ResponseWriter, r *http.Request, lang, mode string) {
	w.Header().Set("Cache-Control", "no-store")
	returnHost := hostOf(r)
	if !s.googleReturnTrusted(returnHost) {
		http.Error(w, "unknown host", http.StatusBadRequest)
		return
	}
	state, _, err1 := auth.NewToken()
	nonce, _, err2 := auth.NewToken()
	verifier, _, err3 := auth.NewToken()
	bind, bindHash, err4 := auth.NewToken()
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	err := s.Store.CreateGoogleState(state, store.GoogleState{
		Nonce: nonce, Verifier: verifier, Lang: lang, Mode: mode,
		ReturnOrigin: s.requestOrigin(r), BindHash: bindHash,
	}, googleStateTTL)
	if err != nil {
		log.Printf("google: store state: %v", err)
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	s.setGoogleBind(w, bind, 600)
	sum := sha256.Sum256([]byte(verifier))
	prompt := "select_account"
	if mode == "unlock" || mode == "admin" {
		prompt = "login"
	}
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
	http.Redirect(w, r, s.google.AuthURL+"?"+q.Encode(), http.StatusFound)
}

// googleFailBack reports a failed Google sign-in. When it started on another domain the
// browser is sent back there, so the message shows on the site the visitor was using.
func (s *Server) googleFailBack(w http.ResponseWriter, r *http.Request, st store.GoogleState, haveState bool) {
	lang := st.Lang
	if !haveState || !validLang(lang) {
		lang = s.Cfg.Sites.Language(hostOf(r))
	}
	if haveState && st.Mode == "admin" {
		if st.ReturnOrigin != s.requestOrigin(r) && s.googleReturnTrusted(originHost(st.ReturnOrigin)) {
			http.Redirect(w, r, st.ReturnOrigin+"/admin", http.StatusFound)
			return
		}
		s.adminRefuse(w, r, "Google sign-in failed or was cancelled.")
		return
	}
	to := langPath(lang, "/account/login")
	if haveState && st.ReturnOrigin != s.requestOrigin(r) && s.googleReturnTrusted(originHost(st.ReturnOrigin)) {
		to = st.ReturnOrigin + to
	} else {
		s.flash(w, "gfail")
	}
	http.Redirect(w, r, to, http.StatusFound)
}

func (s *Server) googleCallbackCentral(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	q := r.URL.Query()
	st, err := s.Store.ConsumeGoogleState(q.Get("state"))
	if err != nil {
		s.googleFailBack(w, r, st, false)
		return
	}
	if !validLang(st.Lang) {
		st.Lang = s.Cfg.Sites.Language(hostOf(r))
	}
	if q.Get("error") != "" || q.Get("code") == "" {
		s.googleFailBack(w, r, st, true)
		return
	}
	claims, err := s.googleExchange(r, q.Get("code"), st.Verifier, st.Nonce)
	if err != nil {
		s.googleFailBack(w, r, st, true)
		return
	}
	here := s.requestOrigin(r)
	if st.ReturnOrigin == here {
		// Started on this host: the binding cookie must come back with it.
		if !bindMatches(r, st.BindHash) {
			s.googleFailBack(w, r, st, true)
			return
		}
		s.setGoogleBind(w, "", -1)
		s.googleComplete(w, r, st.Lang, st.Mode, func() (googleClaims, error) { return claims, nil })
		return
	}
	if !s.googleReturnTrusted(originHost(st.ReturnOrigin)) {
		s.googleFailBack(w, r, st, false)
		return
	}
	h, err := s.Store.CreateGoogleHandoff(store.GoogleHandoff{
		Sub: claims.Sub, Email: claims.Email, Lang: st.Lang, Mode: st.Mode,
		ReturnOrigin: st.ReturnOrigin, BindHash: st.BindHash,
	}, googleHandoffTTL)
	if err != nil {
		log.Printf("google: store handoff: %v", err)
		s.googleFailBack(w, r, st, true)
		return
	}
	http.Redirect(w, r, st.ReturnOrigin+"/auth/google/finish?h="+url.QueryEscape(h), http.StatusFound)
}

// googleFinish completes a cross-domain Google sign-in on the domain where it started.
func (s *Server) googleFinish(w http.ResponseWriter, r *http.Request) {
	if !s.Cfg.GoogleEnabled() || !s.googleCentral() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	lang := s.Cfg.Sites.Language(hostOf(r))
	ho, err := s.Store.ConsumeGoogleHandoff(r.URL.Query().Get("h"))
	bound := err == nil && ho.ReturnOrigin == s.requestOrigin(r) && bindMatches(r, ho.BindHash)
	s.setGoogleBind(w, "", -1)
	if err != nil {
		s.flash(w, "gfail")
		http.Redirect(w, r, langPath(lang, "/account/login"), http.StatusFound)
		return
	}
	if validLang(ho.Lang) {
		lang = ho.Lang
	}
	if !bound {
		if ho.Mode == "admin" {
			s.adminRefuse(w, r, "Google sign-in failed: it was started in a different browser.")
			return
		}
		s.flash(w, "gfail")
		http.Redirect(w, r, langPath(lang, "/account/login"), http.StatusFound)
		return
	}
	claims := googleClaims{Sub: ho.Sub, Email: strings.ToLower(strings.TrimSpace(ho.Email)), EmailVerified: []byte("true")}
	s.googleComplete(w, r, lang, ho.Mode, func() (googleClaims, error) { return claims, nil })
}
