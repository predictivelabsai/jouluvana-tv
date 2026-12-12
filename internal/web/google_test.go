package web

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// fakeGoogle is a token endpoint that checks the PKCE verifier and returns an ID token.
type fakeGoogle struct {
	srv       *httptest.Server
	challenge string
	nonce     string
	claims    map[string]any
	form      url.Values
}

func newFakeGoogle(t *testing.T) *fakeGoogle {
	f := &fakeGoogle{}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		f.form = r.PostForm
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if r.PostForm.Get("code") != "good-code" || base64.RawURLEncoding.EncodeToString(sum[:]) != f.challenge ||
			r.PostForm.Get("client_secret") != "shh" || r.PostForm.Get("grant_type") != "authorization_code" {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		claims := map[string]any{
			"iss": "https://accounts.google.com", "aud": "client-1", "exp": float64(time.Now().Add(time.Hour).Unix()),
			"nonce": f.nonce, "sub": "g-1", "email": "Mum@Gmail.com", "email_verified": true,
		}
		for k, v := range f.claims {
			claims[k] = v
		}
		raw, _ := json.Marshal(claims)
		tok := "e30." + base64.RawURLEncoding.EncodeToString(raw) + ".sig"
		_ = json.NewEncoder(w).Encode(map[string]string{"id_token": tok, "access_token": "x"})
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func startGoogle(t *testing.T, f *fakeGoogle, base string, jar http.CookieJar, query string) (state string, loc *url.URL) {
	t.Helper()
	code, l := rawStatus(t, http.MethodGet, base+"/auth/google/start?"+query, "jouluvana.tv", jar, nil)
	if code != http.StatusFound {
		t.Fatalf("start → %d", code)
	}
	loc, _ = url.Parse(l)
	q := loc.Query()
	f.challenge, f.nonce = q.Get("code_challenge"), q.Get("nonce")
	return q.Get("state"), loc
}

func TestGoogleSignIn(t *testing.T) {
	srv, ts := newTestSrv(t)
	defer ts.Close()
	base, h := ts.URL, "jouluvana.tv"
	f := newFakeGoogle(t)

	// without credentials the feature is off and the button is hidden
	if code, _ := rawStatus(t, http.MethodGet, base+"/auth/google/start", h, nil, nil); code != http.StatusNotFound {
		t.Fatalf("disabled start → %d", code)
	}
	if strings.Contains(get(t, ts, h, "/et/account/login"), "gbtn") {
		t.Fatal("button shown without credentials")
	}

	srv.Cfg.GoogleClientID, srv.Cfg.GoogleClientSecret = "client-1", "shh"
	srv.google.AuthURL, srv.google.TokenURL = "https://accounts.example/auth", f.srv.URL
	if !strings.Contains(get(t, ts, h, "/et/account/login"), "gbtn") || !strings.Contains(get(t, ts, h, "/et/account/register"), "gbtn") {
		t.Fatal("button missing on sign-in or sign-up")
	}

	jar, _ := cookiejar.New(nil)
	state, loc := startGoogle(t, f, base, jar, "lang=et")
	q := loc.Query()
	if !strings.HasPrefix(loc.String(), "https://accounts.example/auth?") || q.Get("client_id") != "client-1" ||
		!strings.HasSuffix(q.Get("redirect_uri"), "/auth/google/callback") || q.Get("code_challenge_method") != "S256" ||
		q.Get("response_type") != "code" || !strings.Contains(q.Get("scope"), "email") || state == "" {
		t.Fatalf("bad authorize url %s", loc)
	}
	if strings.Contains(loc.String(), "shh") {
		t.Fatal("secret in URL")
	}

	// wrong state is refused and signs nobody in
	if code, l := rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state=wrong", h, jar, nil); code != http.StatusFound || strings.HasSuffix(l, "/parents") {
		t.Fatalf("bad state → %d %s", code, l)
	}
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/parents/calls", h, jar, nil); code != http.StatusFound {
		t.Fatal("bad state opened the parent area")
	}

	// unverified email is refused
	state, _ = startGoogle(t, f, base, jar, "lang=et")
	f.claims = map[string]any{"email_verified": false}
	if _, l := rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state="+state, h, jar, nil); strings.HasSuffix(l, "/parents") {
		t.Fatal("unverified email accepted")
	}
	// wrong audience is refused
	state, _ = startGoogle(t, f, base, jar, "lang=et")
	f.claims = map[string]any{"aud": "someone-else"}
	if _, l := rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state="+state, h, jar, nil); strings.HasSuffix(l, "/parents") {
		t.Fatal("wrong audience accepted")
	}
	f.claims = nil

	// a good sign-in creates the account, a session and an open parent area
	jar2, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar2}
	state, _ = startGoogle(t, f, base, jar2, "lang=et")
	code, l := rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state="+state, h, jar2, nil)
	if code != http.StatusFound || l != "/et/parents" {
		t.Fatalf("callback → %d %s", code, l)
	}
	if f.form.Get("redirect_uri") != srv.googleRedirectURI(&http.Request{Host: h, Header: http.Header{}}) {
		t.Fatal("redirect_uri differs between authorize and token")
	}
	dash := getFollow(t, client, base+"/et/parents", h)
	if !strings.Contains(dash, "mum@gmail.com") || !strings.Contains(dash, "ptabs") {
		t.Fatal("dashboard after Google sign-in")
	}
	p, err := srv.Store.ParentByEmail("mum@gmail.com")
	if err != nil || p.PasswordHash != "" {
		t.Fatal("google account should have no password")
	}
	// a Google-only account cannot sign in with an empty password
	login := getFollow(t, client, base+"/et/account/login", h)
	post2 := url.Values{"csrf": {csrfOf(t, login)}, "email": {"mum@gmail.com"}, "password": {""}}
	req, _ := http.NewRequest(http.MethodPost, base+"/et/account/login", strings.NewReader(post2.Encode()))
	req.Host = h
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	cl := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode == http.StatusFound {
		t.Fatal("empty password signed in")
	}

	// signing in again maps to the same account
	jar3, _ := cookiejar.New(nil)
	state, _ = startGoogle(t, f, base, jar3, "lang=en")
	rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state="+state, h, jar3, nil)
	if _, err := srv.Store.ParentByIdentity("google", "g-1"); err != nil {
		t.Fatal(err)
	}

	// an existing password account is not taken over by a Google sign-in with the same email
	if _, err := srv.Store.CreateParent("dad@gmail.com", "x", "et"); err != nil {
		t.Fatal(err)
	}
	jar4, _ := cookiejar.New(nil)
	f.claims = map[string]any{"sub": "g-2", "email": "dad@gmail.com"}
	state, _ = startGoogle(t, f, base, jar4, "lang=et")
	if _, l := rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state="+state, h, jar4, nil); !strings.Contains(l, "/account/login") {
		t.Fatalf("takeover guard → %s", l)
	}
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/parents/calls", h, jar4, nil); code != http.StatusFound {
		t.Fatal("takeover opened the parent area")
	}
	if _, err := srv.Store.ParentByIdentity("google", "g-2"); err == nil {
		t.Fatal("identity linked without proof of the password account")
	}

	// unlock mode needs a device session and the same Google account
	if code, l := rawStatus(t, http.MethodGet, base+"/auth/google/start?mode=unlock", h, nil, nil); code != http.StatusFound || strings.Contains(l, "accounts.example") {
		t.Fatalf("unlock without session → %d %s", code, l)
	}
}
