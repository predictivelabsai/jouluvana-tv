package web

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/call"
	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/gifts"
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func newTest(t *testing.T) *httptest.Server {
	t.Helper()
	_, ts := newTestSrv(t)
	return ts
}

func newTestSrv(t *testing.T) (*Server, *httptest.Server) {
	t.Helper()
	t.Setenv("DOMAIN_DEFAULT_LANG", "jouluvana.tv:et,santa.example:en")
	t.Setenv("DOMAIN_BRANDS", "jouluvana.tv:ee:Jõuluvana.tv,santa.example:intl:Talk to Santa")
	t.Setenv("PUBLIC_HOSTS", "jouluvana.tv,www.jouluvana.tv,santa.example,www.santa.example")
	t.Setenv("LIVEAVATAR_SANDBOX", "1")
	cfg := config.Load()
	cfg.DataDir = t.TempDir()
	cfg.BaseURL = "http://127.0.0.1"
	cfg.AppEnv = "development"
	st, err := store.Open("", cfg.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	calls := call.New(st, cfg, santa.Brain{}, gifts.New(cfg.GiftProvider, cfg.GiftTemplate), nil, nil)
	srv, err := New(st, cfg, calls)
	if err != nil {
		t.Fatal(err)
	}
	return srv, httptest.NewServer(srv.Handler())
}

func TestHostDefaults(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	cases := []struct{ host, loc string }{
		{"jouluvana.tv", "/et/"},
		{"www.jouluvana.tv", "/et/"},
		{"santa.example", "/en/"},
		{"localhost", "/et/"},
		{"unknown.example", "/en/"},
	}
	for _, tc := range cases {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/", nil)
		req.Host = tc.host
		res, err := redirectStop().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusFound || res.Header.Get("Location") != tc.loc {
			t.Fatalf("%s → %d %s", tc.host, res.StatusCode, res.Header.Get("Location"))
		}
	}
}

func TestLangOverridesHost(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/?lang=ru", nil)
	req.Host = "jouluvana.tv"
	res, err := redirectStop().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.Header.Get("Location") != "/ru/" {
		t.Fatal(res.Header.Get("Location"))
	}
	if !strings.Contains(res.Header.Get("Set-Cookie"), "jv_lang=ru") {
		t.Fatal(res.Header.Get("Set-Cookie"))
	}
	req, _ = http.NewRequest(http.MethodGet, ts.URL+"/", nil)
	req.Host = "santa.example"
	req.AddCookie(&http.Cookie{Name: "jv_lang", Value: "et"})
	res, err = redirectStop().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	// A saved cookie must not move the root away from the host default.
	if res.Header.Get("Location") != "/en/" {
		t.Fatal(res.Header.Get("Location"))
	}
}

func TestRootIgnoresCookieAndAcceptLanguage(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	for _, host := range []string{"jouluvana.tv", "santa.example"} {
		want := "/et/"
		if host == "santa.example" {
			want = "/en/"
		}
		for _, cookie := range []string{"", "et", "ru", "en"} {
			for _, al := range []string{"", "ru", "ru-RU,ru;q=0.9", "en-GB", "et"} {
				req, _ := http.NewRequest(http.MethodGet, ts.URL+"/", nil)
				req.Host = host
				if cookie != "" {
					req.AddCookie(&http.Cookie{Name: "jv_lang", Value: cookie})
				}
				if al != "" {
					req.Header.Set("Accept-Language", al)
				}
				res, err := redirectStop().Do(req)
				if err != nil {
					t.Fatal(err)
				}
				res.Body.Close()
				if res.StatusCode != http.StatusFound || res.Header.Get("Location") != want {
					t.Fatalf("%s cookie=%q al=%q → %d %s", host, cookie, al, res.StatusCode, res.Header.Get("Location"))
				}
				if res.Header.Get("Cache-Control") != "no-store" {
					t.Fatalf("%s root redirect Cache-Control=%q", host, res.Header.Get("Cache-Control"))
				}
				if cookie != "" && !strings.Contains(res.Header.Get("Set-Cookie"), "jv_lang=; ") {
					t.Fatalf("%s root did not clear jv_lang: %q", host, res.Header.Get("Set-Cookie"))
				}
			}
		}
	}
	// An explicit /ru/ path is Russian even with an Estonian cookie.
	for _, host := range []string{"jouluvana.tv", "santa.example"} {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/ru/", nil)
		req.Host = host
		req.AddCookie(&http.Cookie{Name: "jv_lang", Value: "et"})
		res, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || !strings.Contains(string(body), `<html lang="ru">`) {
			t.Fatalf("%s /ru/ → %d", host, res.StatusCode)
		}
	}
}

func TestBothBrandsAndMenu(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	ee := get(t, ts, "jouluvana.tv", "/et/")
	if !strings.Contains(ee, "Jõuluvana.tv") || !strings.Contains(ee, "verivorst") && !strings.Contains(ee, "Korvatunturi") {
		t.Fatal("ee home")
	}
	if !strings.Contains(ee, "id=\"site-menu\"") || !strings.Contains(ee, ">Eesti<") || !strings.Contains(ee, ">Русский<") || !strings.Contains(ee, ">English<") {
		t.Fatal("menu")
	}
	if !strings.Contains(ee, "Mistral") || !strings.Contains(ee, "jutusta.ee") {
		t.Fatal("credits")
	}
	if !strings.Contains(ee, `hreflang="en"`) || !strings.Contains(ee, "https://jouluvana.tv/et/") {
		t.Fatal("seo", ee[:400])
	}
	intl := get(t, ts, "santa.example", "/en/")
	if !strings.Contains(intl, "Talk to Santa") {
		t.Fatal("intl brand")
	}
	if strings.Contains(intl, "verivorst") || strings.Contains(intl, "hapukapsas") {
		t.Fatal("intl should not carry Estonian table")
	}
	robots := get(t, ts, "jouluvana.tv", "/robots.txt")
	if !strings.Contains(robots, "https://jouluvana.tv/sitemap.xml") {
		t.Fatal(robots)
	}
}

func TestParentMockCall(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	base := ts.URL
	h := "jouluvana.tv"
	page := getFollow(t, client, base+"/et/account/register", h)
	csrf := csrfOf(t, page)
	post(t, client, base+"/et/account/register", h, url.Values{"csrf": {csrf}, "email": {"parent@example.com"}, "password": {"correcthorsebattery"}, "password2": {"correcthorsebattery"}})
	dash := getFollow(t, client, base+"/et/parents", h)
	if !strings.Contains(dash, "parent@example.com") || !strings.Contains(dash, "Vanemad ja eestkostjad") {
		t.Fatal("dashboard after sign-up")
	}
	csrf = csrfOf(t, dash)
	post(t, client, base+"/et/parents/child", h, url.Values{"csrf": {csrf}, "name": {"Liis"}, "age": {"7"}, "language": {"et"}, "consent": {"yes"}})
	dash = getFollow(t, client, base+"/et/parents", h)
	if !strings.Contains(dash, "Liis") || !strings.Contains(dash, "Nõusolek antud") {
		t.Fatal("child missing")
	}
	id := between(dash, "/et/parents/child/", "\"")
	if id == "" {
		t.Fatal("no child id")
	}
	// edit
	child := getFollow(t, client, base+"/et/parents/child/"+id, h)
	post(t, client, base+"/et/parents/child/"+id+"/edit", h, url.Values{"csrf": {csrfOf(t, child)}, "name": {"Liisu"}, "age": {"8"}, "language": {"et"}})
	if !strings.Contains(getFollow(t, client, base+"/et/parents/child/"+id, h), "Liisu") {
		t.Fatal("edit did not save")
	}
	callCSRF := csrfOfPage(t, client, base+"/et/call/"+id, h)
	callPage := getFollow(t, client, base+"/et/call/"+id, h)
	if !strings.Contains(callPage, "Liisu") || !strings.Contains(callPage, "id=\"call-screen\"") || !strings.Contains(callPage, "id=\"call-btn\"") || !strings.Contains(callPage, "id=\"cc-btn\"") || !strings.Contains(callPage, "Subtiitrid") {
		t.Fatal("call screen")
	}
	post(t, client, base+"/et/call/"+id+"/start", h, url.Values{"csrf": {callCSRF}})
	post(t, client, base+"/et/call/"+id+"/turn", h, url.Values{"csrf": {callCSRF}, "text": {"Ma tahan punast jalgratast"}})
	post(t, client, base+"/et/call/"+id+"/end", h, url.Values{"csrf": {callCSRF}})
	// the call page locked parent mode, so open it again with the password
	unlockTo(t, client, base, h, "/et/parents/gifts", "correcthorsebattery")
	gifts := getFollow(t, client, base+"/et/parents/gifts", h)
	if !strings.Contains(gifts, "punast jalgratast") || !strings.Contains(gifts, "https://") || !strings.Contains(gifts, "Osta") {
		t.Fatal("wish or buy link missing", gifts)
	}
	calls := getFollow(t, client, base+"/et/parents/calls", h)
	cid := between(calls, "/et/parents/call/", "\"")
	if cid == "" || !strings.Contains(calls, "Liisu") {
		t.Fatal("call history missing")
	}
	if !strings.Contains(getFollow(t, client, base+"/et/parents/call/"+cid, h), "punast jalgratast") {
		t.Fatal("transcript missing")
	}
}

func unlockTo(t *testing.T, c *http.Client, base, host, next, pw string) {
	t.Helper()
	page := getFollow(t, c, base+next, host)
	if strings.Contains(page, "name=\"password\"") {
		post(t, c, base+"/et/parents/unlock", host, url.Values{"csrf": {csrfOf(t, page)}, "next": {next}, "password": {pw}})
	}
}

func rawStatus(t *testing.T, method, raw, host string, jar http.CookieJar, form url.Values) (int, string) {
	t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, _ := http.NewRequest(method, raw, body)
	req.Host = host
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	cl := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode, res.Header.Get("Location")
}

func TestParentRoutesAreGuarded(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	h := "jouluvana.tv"
	for _, p := range []string{"/et/parents/calls", "/et/parents/gifts", "/et/parents/settings", "/et/parents/export", "/et/parents/child/abc", "/et/parents/call/abc", "/en/parents/calls", "/ru/parents/gifts"} {
		code, loc := rawStatus(t, http.MethodGet, ts.URL+p, h, nil, nil)
		if code != http.StatusFound || !strings.Contains(loc, "/parents") || strings.HasPrefix(loc, p) && !strings.Contains(loc, "?") {
			t.Fatalf("GET %s → %d %s", p, code, loc)
		}
	}
	for _, p := range []string{"/et/parents/child", "/et/parents/child/abc/edit", "/et/parents/child/abc/delete", "/et/parents/child/abc/consent", "/et/parents/delete", "/et/parents/lock"} {
		code, _ := rawStatus(t, http.MethodPost, ts.URL+p, h, nil, url.Values{"name": {"x"}})
		if code != http.StatusUnauthorized {
			t.Fatalf("POST %s → %d", p, code)
		}
	}
	for _, p := range []string{"/api/calls/abc/live"} {
		if code, _ := rawStatus(t, http.MethodGet, ts.URL+p, h, nil, nil); code != http.StatusUnauthorized {
			t.Fatalf("GET %s → %d", p, code)
		}
	}
	for _, p := range []string{"/api/calls/abc/turn", "/api/calls/abc/end"} {
		if code, _ := rawStatus(t, http.MethodPost, ts.URL+p, h, nil, url.Values{"text": {"hi"}}); code != http.StatusUnauthorized {
			t.Fatalf("POST %s → %d", p, code)
		}
	}
	if code, loc := rawStatus(t, http.MethodGet, ts.URL+"/et/call/abc", h, nil, nil); code != http.StatusFound || !strings.Contains(loc, "/account/login") {
		t.Fatalf("call page open: %d %s", code, loc)
	}
	if code, loc := rawStatus(t, http.MethodGet, ts.URL+"/et/account", h, nil, nil); code != http.StatusFound || loc != "/et/parents" {
		t.Fatalf("/account → %d %s", code, loc)
	}
	// the entry page is public but shows only the sign-in gate
	gate := get(t, ts, h, "/et/parents")
	if !strings.Contains(gate, "Vanemad ja eestkostjad") || strings.Contains(gate, "Tere,") || strings.Contains(gate, "ptabs") {
		t.Fatal("gate leaked or missing")
	}
	// a made-up session or unlock cookie opens nothing
	jar, _ := cookiejar.New(nil)
	u, _ := url.Parse(ts.URL)
	jar.SetCookies(u, []*http.Cookie{{Name: "jv_session", Value: "deadbeef"}, {Name: "jv_unlock", Value: "deadbeef"}})
	if code, _ := rawStatus(t, http.MethodGet, ts.URL+"/et/parents/calls", h, jar, nil); code != http.StatusFound {
		t.Fatalf("forged cookies → %d", code)
	}
}

func TestDeviceSessionIsNotParentMode(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	base, h, pw := ts.URL, "jouluvana.tv", "correcthorsebattery"
	csrf := csrfOfPage(t, client, base+"/et/account/register", h)
	post(t, client, base+"/et/account/register", h, url.Values{"csrf": {csrf}, "email": {"mum@example.com"}, "password": {pw}, "password2": {pw}})
	dash := getFollow(t, client, base+"/et/parents", h)
	post(t, client, base+"/et/parents/child", h, url.Values{"csrf": {csrfOf(t, dash)}, "name": {"Mari"}, "age": {"5"}, "language": {"et"}, "consent": {"yes"}})
	kids := getFollow(t, client, base+"/et/parents", h)
	// the child's home screen: Santa and the child, nothing from the parent area
	home := getFollow(t, client, base+"/et/", h)
	for _, bad := range []string{"mum@example.com", "class=\"below\"", "parentchip", "ptabs", "Kõneajalugu", "/parents/calls"} {
		if strings.Contains(home, bad) {
			t.Fatalf("child view shows %q", bad)
		}
	}
	if !strings.Contains(home, "santa-card") || !strings.Contains(home, "callbtn") {
		t.Fatal("child view lost Santa")
	}
	if strings.Contains(home, "tehisaru.tv") {
		t.Fatal("sister-channel link on the child view")
	}
	gateHTML := get(t, ts, h, "/et/parents")
	if !strings.Contains(gateHTML, "https://tehisaru.tv/uudised") || !strings.Contains(gateHTML, "Sõsarkanal: Tehisaru.tv – AI-uudiste TV (beeta)") || !strings.Contains(gateHTML, "noopener") {
		t.Fatal("sister-channel link missing from the footer")
	}
	// the home visit locked parent mode: the device still calls, but cannot read
	if code, loc := rawStatus(t, http.MethodGet, base+"/et/parents/calls", h, jar, nil); code != http.StatusFound || !strings.Contains(loc, "/et/parents") {
		t.Fatalf("locked calls → %d %s", code, loc)
	}
	locked := getFollow(t, client, base+"/et/parents", h)
	if !strings.Contains(locked, "name=\"password\"") || strings.Contains(locked, "ptabs") || strings.Contains(locked, "Mari") {
		t.Fatal("locked entry should be the password prompt only")
	}
	if code, _ := rawStatus(t, http.MethodPost, base+"/et/parents/delete", h, jar, url.Values{"confirm": {"yes"}, "csrf": {csrfOf(t, locked)}}); code != http.StatusUnauthorized {
		t.Fatalf("locked delete → %d", code)
	}
	id := between(kids, "/et/parents/child/", "\"")
	if cp := getFollow(t, client, base+"/et/call/"+id, h); strings.Contains(cp, "tehisaru.tv") {
		t.Fatal("sister-channel link on the call screen")
	}
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/call/"+id, h, jar, nil); code != http.StatusOK {
		t.Fatalf("child call page while locked → %d", code)
	}
	// wrong password stays locked, right password opens
	req, _ := http.NewRequest(http.MethodPost, base+"/et/parents/unlock", strings.NewReader(url.Values{"csrf": {csrfOf(t, locked)}, "password": {"nope-nope-nope"}}.Encode()))
	req.Host = h
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("wrong password → %d", res.StatusCode)
	}
	post(t, client, base+"/et/parents/unlock", h, url.Values{"csrf": {csrfOf(t, locked)}, "password": {pw}, "next": {"/et/parents/calls"}})
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/parents/calls", h, jar, nil); code != http.StatusOK {
		t.Fatalf("unlocked calls → %d", code)
	}
	// lock button
	post(t, client, base+"/et/parents/lock", h, url.Values{"csrf": {csrf}})
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/parents/calls", h, jar, nil); code != http.StatusFound {
		t.Fatalf("after lock → %d", code)
	}
	// children cannot sign in: no child credentials exist, and a child id is no session
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/parents/child/"+id, h, nil, nil); code != http.StatusFound {
		t.Fatalf("child id as visitor → %d", code)
	}
}

func csrfOfPage(t *testing.T, c *http.Client, raw, host string) string {
	t.Helper()
	return csrfOf(t, getFollow(t, c, raw, host))
}

func csrfOf(t *testing.T, body string) string {
	t.Helper()
	const key = `name="csrf" value="`
	i := strings.Index(body, key)
	if i < 0 {
		t.Fatal("no csrf")
	}
	rest := body[i+len(key):]
	j := strings.Index(rest, `"`)
	return rest[:j]
}

func between(s, a, b string) string {
	i := strings.Index(s, a)
	if i < 0 {
		return ""
	}
	rest := s[i+len(a):]
	j := strings.Index(rest, b)
	if j < 0 {
		return ""
	}
	return rest[:j]
}

func get(t *testing.T, ts *httptest.Server, host, path string) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, ts.URL+path, nil)
	req.Host = host
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	buf, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		t.Fatalf("%s %s → %d", host, path, res.StatusCode)
	}
	return string(buf)
}

func getFollow(t *testing.T, c *http.Client, raw, host string) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, raw, nil)
	req.Host = host
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	buf, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 {
		t.Fatalf("GET %s → %d %s", raw, res.StatusCode, buf[:min(200, len(buf))])
	}
	return string(buf)
}

func post(t *testing.T, c *http.Client, raw, host string, form url.Values) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, raw, strings.NewReader(form.Encode()))
	req.Host = host
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	buf, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		t.Fatalf("POST %s → %d %s", raw, res.StatusCode, buf[:min(300, len(buf))])
	}
}

func redirectStop() *http.Client {
	return &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
