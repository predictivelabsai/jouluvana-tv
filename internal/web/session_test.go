package web

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"
)

// cookieOf returns the last Set-Cookie with this name on a response.
func cookieOf(res *http.Response, name string) *http.Cookie {
	var found *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == name {
			found = c
		}
	}
	return found
}

func rawGet(t *testing.T, jar http.CookieJar, raw, host string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, raw, nil)
	req.Host = host
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
}

// The device session lasts a year, is a persistent cookie, renews on use, and
// the parent-mode re-lock never signs the device out or blocks the child.
func TestSessionPersistsAndIdleRelockNeverSignsOut(t *testing.T) {
	srv, ts := newTestSrv(t)
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	base, h, pw := ts.URL, "jouluvana.tv", "correcthorsebattery"
	page := getFollow(t, client, base+"/et/account/register", h)
	// sign-up response itself: persistent cookie, about a year out
	req, _ := http.NewRequest(http.MethodPost, base+"/et/account/register", strings.NewReader(url.Values{"csrf": {csrfOf(t, page)}, "email": {"mum@example.com"}, "password": {pw}, "password2": {pw}}.Encode()))
	req.Host = h
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	var sess string
	sess = jarCookie(jar, base, h, "jv_session")
	if sess == "" {
		t.Fatalf("no session cookie after sign-up: status %d jar %v", res.StatusCode, jarCookies(jar, base, h))
	}
	// look at the raw Set-Cookie of a fresh login
	dash := getFollow(t, client, base+"/et/parents", h)
	post(t, client, base+"/et/parents/child", h, url.Values{"csrf": {csrfOf(t, dash)}, "name": {"Mari"}, "age": {"5"}, "language": {"et"}, "consent": {"yes"}})
	id := between(getFollow(t, client, base+"/et/parents", h), "/et/parents/child/", "\"")
	if id == "" {
		t.Fatal("no child")
	}

	// 1. a fresh sign-in sets Max-Age and Expires about 365 days out
	fresh, _ := cookiejar.New(nil)
	fc := &http.Client{Jar: fresh, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	lp := csrfOfPage(t, fc, base+"/et/account/login", h)
	lreq, _ := http.NewRequest(http.MethodPost, base+"/et/account/login", strings.NewReader(url.Values{"csrf": {lp}, "email": {"mum@example.com"}, "password": {pw}}.Encode()))
	lreq.Host = h
	lreq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	lres, err := fc.Do(lreq)
	if err != nil {
		t.Fatal(err)
	}
	lres.Body.Close()
	sc := cookieOf(lres, "jv_session")
	if sc == nil {
		t.Fatalf("login did not set jv_session (status %d)", lres.StatusCode)
	}
	year := 365 * 24 * 3600
	if sc.MaxAge < year-60 || sc.MaxAge > year {
		t.Fatalf("Max-Age %d, want about %d", sc.MaxAge, year)
	}
	if d := time.Until(sc.Expires); sc.Expires.IsZero() || d < 364*24*time.Hour || d > 366*24*time.Hour {
		t.Fatalf("Expires %v is not about a year out", sc.Expires)
	}
	if !sc.HttpOnly {
		t.Fatal("session cookie must be HttpOnly")
	}

	// 2. the device sits idle: parent mode expired, stored session has ~100 days left
	if err := srv.Store.AgeForTest(time.Now().Add(100 * 24 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	// child home still works, signed in, and the session is renewed to a year
	home := rawGet(t, jar, base+"/et/", h)
	if home.StatusCode != http.StatusOK {
		t.Fatalf("child home after idle → %d", home.StatusCode)
	}
	rc := cookieOf(home, "jv_session")
	if rc == nil || rc.MaxAge < year-60 || rc.Expires.IsZero() {
		t.Fatalf("session not renewed on use: %+v", rc)
	}
	exp, err := srv.Store.SessionExpiry(sess)
	if err != nil || time.Until(exp) < 364*24*time.Hour {
		t.Fatalf("stored session not extended: %v %v", exp, err)
	}
	if c := cookieOf(home, "jv_session"); c != nil && c.MaxAge < 0 {
		t.Fatal("session cookie was cleared")
	}
	body := getFollow(t, client, base+"/et/", h)
	if !strings.Contains(body, "callbtn") || strings.Contains(body, "name=\"password\"") || strings.Contains(body, "/account/login\"") && strings.Contains(body, "name=\"email\"") {
		t.Fatal("child home shows a sign-in screen")
	}

	// 3. the child's call screen and call start work with no re-check
	callCSRF := csrfOfPage(t, client, base+"/et/call/"+id, h)
	cp := getFollow(t, client, base+"/et/call/"+id, h)
	if !strings.Contains(cp, "id=\"call-btn\"") || strings.Contains(cp, "name=\"password\"") {
		t.Fatal("call screen blocked or asking for a password")
	}
	if code, loc := rawStatus(t, http.MethodPost, base+"/et/call/"+id+"/start", h, jar, url.Values{"csrf": {callCSRF}}); (code != http.StatusOK && code != http.StatusFound) || strings.Contains(loc, "/login") || strings.Contains(loc, "/parents") {
		t.Fatalf("call start after idle → %d %s", code, loc)
	}

	// 4. idle again: the parents' area asks for the light re-check, not a sign-in, and keeps the session
	if err := srv.Store.AgeForTest(time.Now().Add(200 * 24 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	gate := rawGet(t, jar, base+"/et/parents/calls", h)
	if gate.StatusCode != http.StatusFound || !strings.HasSuffix(gate.Header.Get("Location"), "/et/parents") && !strings.Contains(gate.Header.Get("Location"), "/et/parents") {
		t.Fatalf("locked parents area → %d %s", gate.StatusCode, gate.Header.Get("Location"))
	}
	if c := cookieOf(gate, "jv_session"); c != nil && c.MaxAge < 0 {
		t.Fatal("re-lock cleared the session cookie")
	}
	entry := getFollow(t, client, base+"/et/parents", h)
	if !strings.Contains(entry, "name=\"password\"") || strings.Contains(entry, "name=\"email\"") || strings.Contains(entry, "ptabs") {
		t.Fatal("locked parents area should be the password re-check only")
	}
	if _, err := srv.Store.SessionExpiry(sess); err != nil {
		t.Fatal("session row vanished after the re-lock")
	}
	// the re-check opens it again
	post(t, client, base+"/et/parents/unlock", h, url.Values{"csrf": {csrfOf(t, entry)}, "password": {pw}, "next": {"/et/parents/calls"}})
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/parents/calls", h, jar, nil); code != http.StatusOK {
		t.Fatalf("after re-check → %d", code)
	}
}

// A device whose session really ran out (a year unused) is the only way to see sign-in.
func TestExpiredSessionIsNotRenewed(t *testing.T) {
	srv, ts := newTestSrv(t)
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	base, h, pw := ts.URL, "jouluvana.tv", "correcthorsebattery"
	page := getFollow(t, client, base+"/et/account/register", h)
	post(t, client, base+"/et/account/register", h, url.Values{"csrf": {csrfOf(t, page)}, "email": {"mum@example.com"}, "password": {pw}, "password2": {pw}})
	if err := srv.Store.AgeForTest(time.Now().Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	res := rawGet(t, jar, base+"/et/", h)
	if c := cookieOf(res, "jv_session"); c != nil && c.MaxAge > 0 {
		t.Fatal("an expired session was revived")
	}
}

// The branded button shows on sign-in and sign-up in all three languages once Google is configured.
func TestGoogleButtonLabelsAndLogo(t *testing.T) {
	srv, ts := newTestSrv(t)
	defer ts.Close()
	srv.Cfg.GoogleClientID, srv.Cfg.GoogleClientSecret = "id.apps.googleusercontent.com", "secret"
	for _, c := range []struct{ lang, label string }{{"et", "Jätka Google&#39;iga"}, {"ru", "Продолжить с Google"}, {"en", "Continue with Google"}} {
		for _, path := range []string{"/account/login", "/account/register", "/parents"} {
			html := get(t, ts, "jouluvana.tv", "/"+c.lang+path)
			if !strings.Contains(html, "class=\"gbtn\"") || !strings.Contains(html, c.label) || !strings.Contains(html, "#4285F4") || !strings.Contains(html, "#EA4335") || !strings.Contains(html, "#FBBC05") || !strings.Contains(html, "#34A853") {
				t.Errorf("%s%s: branded button missing (%s)", c.lang, path, c.label)
			}
		}
	}
	srv.Cfg.GoogleClientID = ""
	if strings.Contains(get(t, ts, "jouluvana.tv", "/en/account/login"), "gbtn") {
		t.Fatal("button shown without Google configured")
	}
}

// jarCookies lists the jar's cookies for the test server. Go 1.22 keys the
// cookie jar by the request URL host (127.0.0.1) even when the request sets a
// Host header; newer Go versions key it by that Host header. Look in both.
func jarCookies(jar http.CookieJar, base, host string) []*http.Cookie {
	seen := map[string]bool{}
	var out []*http.Cookie
	for _, raw := range []string{base + "/", "http://" + host + "/"} {
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		for _, c := range jar.Cookies(u) {
			if !seen[c.Name] {
				seen[c.Name] = true
				out = append(out, c)
			}
		}
	}
	return out
}

func jarCookie(jar http.CookieJar, base, host, name string) string {
	for _, c := range jarCookies(jar, base, host) {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

func mustURL(t *testing.T, raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
