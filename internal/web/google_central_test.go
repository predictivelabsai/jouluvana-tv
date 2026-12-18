package web

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// ---- centralized Google callback (GOOGLE_CALLBACK_BASE) ----

const (
	cCentral = "talktosanta.tv"
	cOther   = "babbonatale.chat"
	cEvil    = "evil.example"
)

type gresp struct {
	code    int
	loc     string
	cache   string
	cookies []*http.Cookie
}

func (g gresp) cookie(name string) *http.Cookie {
	for _, c := range g.cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func (g gresp) has(name string) bool {
	c := g.cookie(name)
	return c != nil && c.Value != "" && c.MaxAge >= 0
}

// greq sends one request to the test server as if it arrived on host, with explicit cookies.
func greq(t *testing.T, raw, host string, cookies map[string]string) gresp {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, raw, nil)
	req.Host = host
	for k, v := range cookies {
		if v != "" {
			req.AddCookie(&http.Cookie{Name: k, Value: v})
		}
	}
	cl := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	return gresp{code: res.StatusCode, loc: res.Header.Get("Location"), cache: res.Header.Get("Cache-Control"), cookies: res.Cookies()}
}

func centralSrv(t *testing.T) (*Server, string, *fakeGoogle) {
	t.Helper()
	srv, ts := newTestSrv(t)
	t.Cleanup(ts.Close)
	srv.Cfg.BaseURL = "https://talktosanta.tv"
	srv.Cfg.Sites.Public[cCentral] = true
	srv.Cfg.Sites.Public["www."+cCentral] = true
	srv.Cfg.Sites.Public[cOther] = true
	srv.Cfg.Sites.Public["www."+cOther] = true
	srv.Cfg.GoogleCallbackBase = "https://" + cCentral
	srv.Cfg.GoogleClientID, srv.Cfg.GoogleClientSecret = "client-1", "shh"
	srv.Cfg.SessionSecret = "test-secret"
	srv.Cfg.AdminEmails = []string{adminMail}
	f := newFakeGoogle(t)
	srv.google.AuthURL, srv.google.TokenURL = "https://accounts.example/auth", f.srv.URL
	return srv, ts.URL, f
}

type gstart struct {
	state, bind string
	loc         *url.URL
	res         gresp
}

// cstart begins Google sign-in on host. extra cookies (e.g. a device session) are sent along.
func cstart(t *testing.T, f *fakeGoogle, base, host, query string, extra map[string]string) gstart {
	t.Helper()
	res := greq(t, base+"/auth/google/start?"+query, host, extra)
	if res.code != http.StatusFound {
		t.Fatalf("start on %s → %d", host, res.code)
	}
	loc, _ := url.Parse(res.loc)
	if !strings.HasPrefix(res.loc, "https://accounts.example/auth?") {
		t.Fatalf("start on %s → %s", host, res.loc)
	}
	q := loc.Query()
	f.challenge, f.nonce = q.Get("code_challenge"), q.Get("nonce")
	b := res.cookie(googleBindCookie)
	if b == nil || b.Value == "" {
		t.Fatalf("start on %s set no %s cookie", host, googleBindCookie)
	}
	if !b.HttpOnly || b.SameSite != http.SameSiteLaxMode || !b.Secure || b.Path != "/auth/google" || b.MaxAge != 600 {
		t.Fatalf("bind cookie attrs: %+v", b)
	}
	if res.cache != "no-store" {
		t.Fatalf("start Cache-Control %q", res.cache)
	}
	return gstart{state: q.Get("state"), bind: b.Value, loc: loc, res: res}
}

// callback hits the central callback host as Google would (no cookies of the other domain).
func callback(t *testing.T, base, state string, cookies map[string]string) gresp {
	return greq(t, base+"/auth/google/callback?code=good-code&state="+url.QueryEscape(state), cCentral, cookies)
}

func finishURL(loc string) (host, path string) {
	u, _ := url.Parse(loc)
	return u.Host, u.RequestURI()
}

func TestCentralGoogleCrossDomainSignIn(t *testing.T) {
	srv, base, f := centralSrv(t)
	st := cstart(t, f, base, cOther, "lang=it", nil)
	if got := st.loc.Query().Get("redirect_uri"); got != "https://talktosanta.tv/auth/google/callback" {
		t.Fatalf("redirect_uri %q", got)
	}
	if strings.Contains(st.state, ".") {
		t.Fatal("state should be opaque")
	}
	cb := callback(t, base, st.state, nil)
	if cb.code != http.StatusFound || !strings.HasPrefix(cb.loc, "https://babbonatale.chat/auth/google/finish?h=") {
		t.Fatalf("callback → %d %s", cb.code, cb.loc)
	}
	if cb.cache != "no-store" {
		t.Fatalf("callback Cache-Control %q", cb.cache)
	}
	if cb.has("jv_session") {
		t.Fatal("central host set a session")
	}
	if f.form.Get("redirect_uri") != "https://talktosanta.tv/auth/google/callback" {
		t.Fatalf("token redirect_uri %q", f.form.Get("redirect_uri"))
	}
	host, path := finishURL(cb.loc)
	fin := greq(t, base+path, host, map[string]string{googleBindCookie: st.bind})
	if fin.code != http.StatusFound || fin.loc != "/it/parents" {
		t.Fatalf("finish → %d %s", fin.code, fin.loc)
	}
	if fin.cache != "no-store" {
		t.Fatalf("finish Cache-Control %q", fin.cache)
	}
	if !fin.has("jv_session") || !fin.has("jv_unlock") {
		t.Fatalf("finish did not sign in on %s: %v", host, fin.cookies)
	}
	if c := fin.cookie(googleBindCookie); c == nil || c.MaxAge >= 0 {
		t.Fatal("bind cookie not cleared")
	}
	if _, err := srv.Store.ParentByIdentity("google", "g-1"); err != nil {
		t.Fatal("google account not created")
	}
	sess := fin.cookie("jv_session").Value
	if p := greq(t, base+"/it/parents/calls", cOther, map[string]string{"jv_session": sess, "jv_unlock": fin.cookie("jv_unlock").Value}); p.code != http.StatusOK {
		t.Fatalf("parent area after Google → %d", p.code)
	}

	// replaying the handoff fails
	again := greq(t, base+path, host, map[string]string{googleBindCookie: st.bind})
	if again.has("jv_session") || !strings.Contains(again.loc, "/account/login") {
		t.Fatalf("replayed handoff → %d %s", again.code, again.loc)
	}
	// replaying the state fails
	if rp := callback(t, base, st.state, nil); strings.Contains(rp.loc, "/finish") || rp.has("jv_session") {
		t.Fatalf("replayed state → %d %s", rp.code, rp.loc)
	}
}

func TestCentralGoogleSameOrigin(t *testing.T) {
	srv, base, f := centralSrv(t)
	st := cstart(t, f, base, cCentral, "lang=en", nil)
	if got := st.loc.Query().Get("redirect_uri"); got != "https://talktosanta.tv/auth/google/callback" {
		t.Fatalf("redirect_uri %q", got)
	}
	cb := callback(t, base, st.state, map[string]string{googleBindCookie: st.bind})
	if cb.code != http.StatusFound || cb.loc != "/en/parents" || !cb.has("jv_session") {
		t.Fatalf("same-origin callback → %d %s %v", cb.code, cb.loc, cb.cookies)
	}
	if _, err := srv.Store.ParentByIdentity("google", "g-1"); err != nil {
		t.Fatal("account missing")
	}
	// same-origin without the binding cookie is refused
	st = cstart(t, f, base, cCentral, "lang=en", nil)
	if cb := callback(t, base, st.state, nil); cb.has("jv_session") {
		t.Fatal("same-origin callback without bind cookie signed in")
	}
}

func TestCentralGoogleCrossDomainUnlockAndLink(t *testing.T) {
	srv, base, f := centralSrv(t)
	p, err := srv.Store.CreateParent("mum@example.com", "", "it")
	if err != nil {
		t.Fatal(err)
	}
	sess, err := srv.Store.CreateSession(p.ID, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	// link: the device is signed in but Google is not linked yet
	st := cstart(t, f, base, cOther, "mode=link&lang=it", map[string]string{"jv_session": sess})
	cb := callback(t, base, st.state, nil)
	host, path := finishURL(cb.loc)
	if host != cOther {
		t.Fatalf("link handoff to %q (%s)", host, cb.loc)
	}
	fin := greq(t, base+path, host, map[string]string{googleBindCookie: st.bind, "jv_session": sess})
	if fin.code != http.StatusFound || fin.loc != "/it/parents/settings" {
		t.Fatalf("link finish → %d %s", fin.code, fin.loc)
	}
	if got, err := srv.Store.ParentByIdentity("google", "g-1"); err != nil || got.ID != p.ID {
		t.Fatalf("link did not attach Google to the device account: %v", err)
	}
	if !fin.has("jv_unlock") {
		t.Fatal("link did not unlock parent mode")
	}

	// unlock: same device, same Google account
	st = cstart(t, f, base, cOther, "mode=unlock&lang=it", map[string]string{"jv_session": sess})
	cb = callback(t, base, st.state, nil)
	host, path = finishURL(cb.loc)
	fin = greq(t, base+path, host, map[string]string{googleBindCookie: st.bind, "jv_session": sess})
	if fin.code != http.StatusFound || fin.loc != "/it/parents" || !fin.has("jv_unlock") {
		t.Fatalf("unlock finish → %d %s", fin.code, fin.loc)
	}

	// unlock with a different Google account is refused
	f.claims = map[string]any{"sub": "g-other", "email": "other@example.com"}
	st = cstart(t, f, base, cOther, "mode=unlock&lang=it", map[string]string{"jv_session": sess})
	cb = callback(t, base, st.state, nil)
	host, path = finishURL(cb.loc)
	fin = greq(t, base+path, host, map[string]string{googleBindCookie: st.bind, "jv_session": sess})
	if fin.has("jv_unlock") {
		t.Fatalf("unlock with other Google account → %d %s", fin.code, fin.loc)
	}
	f.claims = nil

	// unlock without a device session never reaches Google
	res := greq(t, base+"/auth/google/start?mode=unlock", cOther, nil)
	if res.code != http.StatusFound || strings.Contains(res.loc, "accounts.example") {
		t.Fatalf("unlock without session → %d %s", res.code, res.loc)
	}
}

func TestCentralGoogleCrossDomainAdmin(t *testing.T) {
	_, base, f := centralSrv(t)
	f.claims = map[string]any{"sub": "g-admin", "email": adminMail}
	st := cstart(t, f, base, cOther, "mode=admin", nil)
	if st.loc.Query().Get("prompt") != "login" {
		t.Fatal("admin prompt")
	}
	cb := callback(t, base, st.state, nil)
	host, path := finishURL(cb.loc)
	if host != cOther || !strings.HasPrefix(path, "/auth/google/finish?h=") {
		t.Fatalf("admin callback → %s", cb.loc)
	}
	if cb.has(adminCookie) {
		t.Fatal("admin cookie set on central host")
	}
	fin := greq(t, base+path, host, map[string]string{googleBindCookie: st.bind})
	if fin.code != http.StatusFound || fin.loc != "/admin" || !fin.has(adminCookie) {
		t.Fatalf("admin finish → %d %s %v", fin.code, fin.loc, fin.cookies)
	}
	adm := fin.cookie(adminCookie).Value
	if p := greq(t, base+"/admin", cOther, map[string]string{adminCookie: adm}); p.code != http.StatusOK {
		t.Fatalf("/admin on %s → %d", cOther, p.code)
	}

	// a Google account that is not an admin is refused on the return domain
	f.claims = map[string]any{"sub": "g-1", "email": "mum@gmail.com"}
	st = cstart(t, f, base, cOther, "mode=admin", nil)
	cb = callback(t, base, st.state, nil)
	host, path = finishURL(cb.loc)
	fin = greq(t, base+path, host, map[string]string{googleBindCookie: st.bind})
	if fin.code != http.StatusForbidden || fin.has(adminCookie) {
		t.Fatalf("non-admin finish → %d %s", fin.code, fin.loc)
	}
}

func TestCentralGoogleRejectsUntrustedReturnHost(t *testing.T) {
	srv, base, f := centralSrv(t)
	res := greq(t, base+"/auth/google/start?lang=en", cEvil, nil)
	if res.code != http.StatusBadRequest || res.cookie(googleBindCookie) != nil {
		t.Fatalf("untrusted start → %d %s", res.code, res.loc)
	}

	// a stored state whose return origin is no longer public is not handed off
	state, _, _ := newTok(t)
	if err := srv.Store.CreateGoogleState(state, googleStateFor(f, "https://"+cEvil, "bindhash"), 10*time.Minute); err != nil {
		t.Fatal(err)
	}
	cb := callback(t, base, state, nil)
	if strings.Contains(cb.loc, cEvil) || strings.Contains(cb.loc, "/finish") {
		t.Fatalf("handoff to untrusted origin: %s", cb.loc)
	}

	// finish on a host other than the return origin is refused
	st := cstart(t, f, base, cOther, "lang=it", nil)
	cb = callback(t, base, st.state, nil)
	_, path := finishURL(cb.loc)
	fin := greq(t, base+path, "www."+cOther, map[string]string{googleBindCookie: st.bind})
	if fin.has("jv_session") {
		t.Fatal("handoff accepted on a different host")
	}
}

func TestCentralGoogleBindCookieRequired(t *testing.T) {
	_, base, f := centralSrv(t)
	for _, tc := range []struct {
		name    string
		cookies func(bind string) map[string]string
	}{
		{"missing", func(string) map[string]string { return nil }},
		{"wrong", func(string) map[string]string { return map[string]string{googleBindCookie: "not-the-bind"} }},
	} {
		st := cstart(t, f, base, cOther, "lang=it", nil)
		cb := callback(t, base, st.state, nil)
		host, path := finishURL(cb.loc)
		fin := greq(t, base+path, host, tc.cookies(st.bind))
		if fin.has("jv_session") || !strings.Contains(fin.loc, "/account/login") {
			t.Fatalf("%s bind cookie: finish → %d %s", tc.name, fin.code, fin.loc)
		}
		// the handoff was consumed even though it was refused
		if again := greq(t, base+path, host, map[string]string{googleBindCookie: st.bind}); again.has("jv_session") {
			t.Fatalf("%s bind cookie: refused handoff could be reused", tc.name)
		}
	}

	// another browser's binding cookie from its own flow does not match either
	a := cstart(t, f, base, cOther, "lang=it", nil)
	b := cstart(t, f, base, cOther, "lang=it", nil)
	cb := callback(t, base, a.state, nil)
	host, path := finishURL(cb.loc)
	if fin := greq(t, base+path, host, map[string]string{googleBindCookie: b.bind}); fin.has("jv_session") {
		t.Fatal("handoff accepted with a different flow's bind cookie")
	}
}

func TestCentralGoogleExpiredTokens(t *testing.T) {
	srv, base, f := centralSrv(t)
	st := cstart(t, f, base, cOther, "lang=it", nil)
	srv.Store.ExpireGoogleTokensForTest()
	if cb := callback(t, base, st.state, nil); strings.Contains(cb.loc, "/finish") {
		t.Fatalf("expired state accepted: %s", cb.loc)
	}

	st = cstart(t, f, base, cOther, "lang=it", nil)
	cb := callback(t, base, st.state, nil)
	host, path := finishURL(cb.loc)
	srv.Store.ExpireGoogleTokensForTest()
	if fin := greq(t, base+path, host, map[string]string{googleBindCookie: st.bind}); fin.has("jv_session") {
		t.Fatal("expired handoff accepted")
	}

	// unknown state and handoff
	if cb := callback(t, base, "nope", nil); strings.Contains(cb.loc, "/finish") || cb.has("jv_session") {
		t.Fatalf("unknown state → %s", cb.loc)
	}
	if fin := greq(t, base+"/auth/google/finish?h=nope", cOther, nil); fin.has("jv_session") {
		t.Fatal("unknown handoff signed in")
	}
}

func TestCentralGoogleUnsetKeepsPerHostCallback(t *testing.T) {
	srv, base, f := centralSrv(t)
	srv.Cfg.GoogleCallbackBase = ""
	res := greq(t, base+"/auth/google/start?lang=it", cOther, nil)
	loc, _ := url.Parse(res.loc)
	if got := loc.Query().Get("redirect_uri"); got != "https://babbonatale.chat/auth/google/callback" {
		t.Fatalf("legacy redirect_uri %q", got)
	}
	if res.cookie(googleCookie) == nil || res.cookie(googleBindCookie) != nil {
		t.Fatal("legacy flow should use the jv_gauth cookie only")
	}
	if fin := greq(t, base+"/auth/google/finish?h=x", cOther, nil); fin.code != http.StatusNotFound {
		t.Fatalf("finish without central callback → %d", fin.code)
	}
	_ = f
}

func newTok(t *testing.T) (string, string, error) {
	t.Helper()
	raw, sum, err := auth.NewToken()
	return raw, sum, err
}

func googleStateFor(f *fakeGoogle, origin, bindHash string) store.GoogleState {
	verifier := "test-verifier"
	sum := sha256.Sum256([]byte(verifier))
	f.challenge, f.nonce = base64.RawURLEncoding.EncodeToString(sum[:]), "n-1"
	return store.GoogleState{Nonce: "n-1", Verifier: verifier, Lang: "en", Mode: "signin", ReturnOrigin: origin, BindHash: bindHash}
}
