package web

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

const adminMail = "kaljuvee@gmail.com"

func adminTestSrv(t *testing.T) (*Server, string, *fakeGoogle) {
	t.Helper()
	srv, ts := newTestSrv(t)
	t.Cleanup(ts.Close)
	srv.Cfg.SessionSecret = "test-secret"
	srv.Cfg.AdminEmails = []string{adminMail}
	f := newFakeGoogle(t)
	srv.Cfg.GoogleClientID, srv.Cfg.GoogleClientSecret = "client-1", "shh"
	srv.google.AuthURL, srv.google.TokenURL = "https://accounts.example/auth", f.srv.URL
	return srv, ts.URL, f
}

// adminGoogle runs the admin Google flow with the given claims and returns the callback status.
func adminGoogle(t *testing.T, f *fakeGoogle, base string, jar http.CookieJar, claims map[string]any) (int, string) {
	t.Helper()
	state, loc := startGoogle(t, f, base, jar, "mode=admin")
	if !strings.HasSuffix(loc.Query().Get("redirect_uri"), "/auth/google/callback") {
		t.Fatalf("redirect_uri %q", loc.Query().Get("redirect_uri"))
	}
	f.claims = claims
	defer func() { f.claims = nil }()
	return rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state="+state, "jouluvana.tv", jar, nil)
}

func adminCookieIn(jar http.CookieJar, base string) bool {
	u, _ := url.Parse(base + "/admin")
	for _, c := range jar.Cookies(u) {
		if c.Name == adminCookie && c.Value != "" {
			return true
		}
	}
	return false
}

func TestAdminAllowlistGoogleOnly(t *testing.T) {
	srv, base, f := adminTestSrv(t)
	h := "jouluvana.tv"

	// logged out: pages go to Google admin sign-in, APIs are 401
	if code, loc := rawStatus(t, http.MethodGet, base+"/admin", h, nil, nil); code != http.StatusFound || loc != "/auth/google/start?mode=admin" {
		t.Fatalf("logged-out /admin → %d %s", code, loc)
	}
	for _, p := range []string{"/admin/api/stats", "/admin/api/calls", "/admin/api/calls/x", "/admin/api/topics", "/admin/api/nope"} {
		if code, _ := rawStatus(t, http.MethodGet, base+p, h, nil, nil); code != http.StatusUnauthorized {
			t.Fatalf("logged-out %s → %d", p, code)
		}
	}
	if code, _ := rawStatus(t, http.MethodPost, base+"/admin/api/classify", h, nil, url.Values{}); code != http.StatusUnauthorized {
		t.Fatalf("logged-out classify → %d", code)
	}

	// the allowlisted, verified Google address gets in
	jar, _ := cookiejar.New(nil)
	if code, loc := adminGoogle(t, f, base, jar, map[string]any{"email": "Kaljuvee@Gmail.com", "sub": "admin-1"}); code != http.StatusFound || loc != "/admin" {
		t.Fatalf("admin callback → %d %s", code, loc)
	}
	for _, p := range []string{"/admin", "/admin/calls", "/admin/topics", "/admin/api/stats", "/admin/api/topics", "/admin/api/calls"} {
		if code, _ := rawStatus(t, http.MethodGet, base+p, h, jar, nil); code != http.StatusOK {
			t.Fatalf("admin %s → %d", p, code)
		}
	}
	// admin sign-in creates no parent account
	if _, err := srv.Store.ParentByEmail(adminMail); err == nil {
		t.Fatal("admin sign-in created a parent account")
	}

	// a different Google address is refused and gets no cookie
	jar2, _ := cookiejar.New(nil)
	if code, _ := adminGoogle(t, f, base, jar2, map[string]any{"email": "someone@gmail.com", "sub": "g-2"}); code != http.StatusForbidden {
		t.Fatalf("other email callback → %d", code)
	}
	if adminCookieIn(jar2, base) {
		t.Fatal("other email got an admin cookie")
	}
	// the allowlisted address with email_verified=false is refused
	jar3, _ := cookiejar.New(nil)
	if code, _ := adminGoogle(t, f, base, jar3, map[string]any{"email": adminMail, "email_verified": false, "sub": "admin-1"}); code != http.StatusForbidden {
		t.Fatalf("unverified callback → %d", code)
	}
	if adminCookieIn(jar3, base) {
		t.Fatal("unverified email got an admin cookie")
	}
	if code, _ := rawStatus(t, http.MethodGet, base+"/admin/api/stats", h, jar3, nil); code != http.StatusUnauthorized {
		t.Fatalf("unverified stats → %d", code)
	}

	// a parent password session, even for the admin's own address, never grants admin
	pjar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: pjar}
	csrf := csrfOfPage(t, client, base+"/et/account/register", h)
	post(t, client, base+"/et/account/register", h, url.Values{"csrf": {csrf}, "email": {adminMail}, "password": {"correcthorsebattery"}, "password2": {"correcthorsebattery"}})
	if code, _ := rawStatus(t, http.MethodGet, base+"/et/parents", h, pjar, nil); code != http.StatusOK {
		t.Fatalf("parent area → %d", code)
	}
	if code, _ := rawStatus(t, http.MethodGet, base+"/admin", h, pjar, nil); code != http.StatusForbidden {
		t.Fatalf("parent session /admin → %d", code)
	}
	if code, _ := rawStatus(t, http.MethodGet, base+"/admin/api/calls", h, pjar, nil); code != http.StatusUnauthorized {
		t.Fatalf("parent session API → %d", code)
	}

	// a parent Google sign-in (mode signin) for the admin address does not grant admin either
	gjar, _ := cookiejar.New(nil)
	state, _ := startGoogle(t, f, base, gjar, "lang=et")
	f.claims = map[string]any{"email": "other-parent@gmail.com", "sub": "g-9"}
	rawStatus(t, http.MethodGet, base+"/auth/google/callback?code=good-code&state="+state, h, gjar, nil)
	f.claims = nil
	if code, _ := rawStatus(t, http.MethodGet, base+"/admin/api/stats", h, gjar, nil); code != http.StatusUnauthorized {
		t.Fatalf("parent google session API → %d", code)
	}
}

func cookieReq(t *testing.T, base, path, value string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+path, nil)
	req.Host = "jouluvana.tv"
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: value})
	res, err := redirectStop().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, res.Body)
	res.Body.Close()
	return res.StatusCode
}

func TestAdminCookieForgeryAndAllowlist(t *testing.T) {
	srv, base, _ := adminTestSrv(t)
	exp := time.Now().Add(time.Hour)
	good := srv.adminToken(adminMail, exp)
	if code := cookieReq(t, base, "/admin/api/stats", good); code != http.StatusOK {
		t.Fatalf("valid admin cookie → %d", code)
	}
	// signed for a non-allowlisted address: 403
	if code := cookieReq(t, base, "/admin/api/stats", srv.adminToken("someone@gmail.com", exp)); code != http.StatusForbidden {
		t.Fatalf("non-allowlisted cookie → %d", code)
	}
	if code := cookieReq(t, base, "/admin", srv.adminToken("someone@gmail.com", exp)); code != http.StatusForbidden {
		t.Fatalf("non-allowlisted page → %d", code)
	}
	// tampered signature, expired, and signed with another secret: 401
	if code := cookieReq(t, base, "/admin/api/stats", good[:len(good)-2]+"00"); code != http.StatusUnauthorized {
		t.Fatalf("tampered → %d", code)
	}
	if code := cookieReq(t, base, "/admin/api/stats", srv.adminToken(adminMail, time.Now().Add(-time.Minute))); code != http.StatusUnauthorized {
		t.Fatalf("expired → %d", code)
	}
	other := *srv
	other.Cfg.SessionSecret = "other"
	if code := cookieReq(t, base, "/admin/api/stats", other.adminToken(adminMail, exp)); code != http.StatusUnauthorized {
		t.Fatalf("wrong secret → %d", code)
	}
	// removing the address from the allowlist revokes an existing cookie
	srv.Cfg.AdminEmails = nil
	if code := cookieReq(t, base, "/admin/api/stats", good); code != http.StatusForbidden {
		t.Fatalf("revoked → %d", code)
	}
	// no session secret: admin is off entirely
	srv.Cfg.AdminEmails = []string{adminMail}
	srv.Cfg.SessionSecret = ""
	if code := cookieReq(t, base, "/admin/api/stats", good); code != http.StatusUnauthorized {
		t.Fatalf("no secret → %d", code)
	}
}

func TestAdminInsightsStoredAndExposed(t *testing.T) {
	srv, base, _ := adminTestSrv(t)
	srv.classifier.LLM = nil // keyword rules: no network in tests
	st := srv.Store
	p, _ := st.CreateParent("demo-parent@example.com", "", "en")
	kid, err := st.CreateChild(p.ID, "Demo", "en", 7)
	if err != nil {
		t.Fatal(err)
	}
	c, err := st.CreateCall(store.Call{ChildID: kid.ID, ParentID: p.ID, Language: "en", Mode: "mock", MaxSeconds: 60, Day: tallinnNow().Format("2006-01-02")})
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range [][2]string{{"santa", "Ho ho ho! Hello!"}, {"child", "I want a lego castle and a puppy"}, {"santa", "Wonderful!"}, {"child", "I am sad, my phone number is 5551 2345"}} {
		if err := st.AddLine(c.ID, l[0], l[1]); err != nil {
			t.Fatal(err)
		}
	}
	// an open call is not classified
	if n, _ := srv.ClassifyPending(context.Background(), 10); n != 0 {
		t.Fatalf("classified an open call: %d", n)
	}
	_ = st.EndCall(c.ID, 42)
	if n, err := srv.ClassifyPending(context.Background(), 10); err != nil || n != 1 {
		t.Fatalf("classify → %d %v", n, err)
	}
	in, err := st.InsightFor(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !in.PersonalInfo || !in.Distress || in.Unsafe || in.Method != "keywords" {
		t.Fatalf("flags %+v", in)
	}
	if !contains(in.WishCategories, "lego_building") || !contains(in.Topics, "wishes_gifts") {
		t.Fatalf("labels %+v", in)
	}
	// classified once only
	if n, _ := srv.ClassifyPending(context.Background(), 10); n != 0 {
		t.Fatalf("re-classified: %d", n)
	}
	// the API exposes the stored flags and the timestamped transcript
	req, _ := http.NewRequest(http.MethodGet, base+"/admin/api/calls/"+c.ID, nil)
	req.Host = "jouluvana.tv"
	req.AddCookie(&http.Cookie{Name: adminCookie, Value: srv.adminToken(adminMail, time.Now().Add(time.Hour))})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var got struct {
		Insight map[string]any      `json:"insight"`
		Lines   []map[string]string `json:"lines"`
	}
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Insight["flag_personal_info"] != true || got.Insight["flag_distress"] != true || got.Insight["flag_unsafe"] != false {
		t.Fatalf("api insight %+v", got.Insight)
	}
	if len(got.Lines) != 4 || got.Lines[1]["role"] != "child" || got.Lines[0]["at"] == "" {
		t.Fatalf("api lines %+v", got.Lines)
	}
	// search across transcripts finds the call; flagged filter includes it
	calls, _ := st.AdminCalls(store.CallFilter{Query: "castle"})
	if len(calls) != 1 || calls[0].Snippet == "" {
		t.Fatalf("search %+v", calls)
	}
	if calls, _ := st.AdminCalls(store.CallFilter{Flagged: true}); len(calls) != 1 {
		t.Fatal("flagged filter")
	}
	// deleting the child removes its insights too
	if err := st.DeleteParent(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.InsightFor(c.ID); err == nil {
		t.Fatal("insight survived account deletion")
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
