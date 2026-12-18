package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func TestSubtitlesDefaultOnAndAdminLatencyEndpoint(t *testing.T) {
	srv, base, f := adminTestSrv(t)
	h := "talktosanta.tv"

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	page := getFollow(t, client, base+"/en/account/register", h)
	post(t, client, base+"/en/account/register", h, url.Values{
		"csrf": {csrfOf(t, page)}, "email": {"cc-demo@example.com"},
		"password": {"correcthorsebattery"}, "password2": {"correcthorsebattery"},
	})
	dash := getFollow(t, client, base+"/en/parents", h)
	post(t, client, base+"/en/parents/child", h, url.Values{
		"csrf": {csrfOf(t, dash)}, "name": {"Mia"}, "age": {"7"}, "language": {"en"}, "consent": {"yes"},
	})
	dash = getFollow(t, client, base+"/en/parents", h)
	kidID := between(dash, "/en/parents/child/", `"`)
	if kidID == "" {
		t.Fatal("child id not found")
	}

	// Verify CC defaults to ON (aria-pressed="true")
	callPage := getFollow(t, client, base+"/en/call/"+kidID, h)
	if !strings.Contains(callPage, `id="cc-btn" aria-pressed="true"`) {
		t.Fatalf("expected #cc-btn to default to aria-pressed=\"true\"")
	}

	// Create a call with a trace and end reason + client telemetry
	par, err := srv.Store.ParentByEmail("cc-demo@example.com")
	if err != nil {
		t.Fatal(err)
	}
	c, err := srv.Store.CreateCall(store.Call{
		ChildID: kidID, ParentID: par.ID, Language: "en", Mode: "full", MaxSeconds: 300, Day: "2026-12-18", Profile: "intl",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.Store.RecordTurn(store.TurnTrace{
		CallID: c.ID, Language: "en", Mode: "full", Provider: "liveavatar+mistral",
		STTCommitMS: 220, STTChars: 24, MistralInputModMS: 45, MistralChatMS: 610, MistralOutputModMS: 40,
		MistralModel: "mistral-small-2503", PromptTokens: 510, CompletionTokens: 35, TurnTotalMS: 700, Source: "mistral",
	}); err != nil {
		t.Fatal(err)
	}
	if err := srv.Store.EndCallWithReason(c.ID, 42, "livekit_disconnected", `{"echo_dropped_chunks":5,"chunks_sent":80,"sample_rate":48000}`); err != nil {
		t.Fatal(err)
	}

	// Logged-out /admin/api/latency must be 401
	if code, _ := rawStatus(t, http.MethodGet, base+"/admin/api/latency", h, nil, nil); code != http.StatusUnauthorized {
		t.Fatalf("logged-out /admin/api/latency → %d", code)
	}

	// Admin sign-in can view /admin/latency and /admin/api/latency
	ajar, _ := cookiejar.New(nil)
	if code, _ := adminGoogle(t, f, base, ajar, map[string]any{"email": adminMail, "sub": "admin-lat", "email_verified": true}); code != http.StatusFound {
		t.Fatalf("admin login → %d", code)
	}
	ac := &http.Client{Jar: ajar}

	req, _ := http.NewRequest(http.MethodGet, base+"/admin/latency", nil)
	req.Host = "jouluvana.tv"
	resp, err := ac.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("/admin/latency status=%v err=%v", resp, err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(body), "livekit_disconnected") || !strings.Contains(string(body), "liveavatar&#43;mistral") {
		t.Fatalf("/admin/latency missing expected rows; main=%s", string(body)[strings.Index(string(body), "<main>"):])
	}

	req2, _ := http.NewRequest(http.MethodGet, base+"/admin/api/latency", nil)
	req2.Host = "jouluvana.tv"
	resp2, err := ac.Do(req2)
	if err != nil || resp2.StatusCode != http.StatusOK {
		t.Fatalf("/admin/api/latency status=%v err=%v", resp2, err)
	}
	var lat latencyReport
	_ = json.NewDecoder(resp2.Body).Decode(&lat)
	resp2.Body.Close()
	if lat.TotalTurns != 1 || lat.PromptTokens != 510 || lat.CompletionTokens != 35 || len(lat.Rows) != 1 {
		t.Fatalf("unexpected latency report: %+v", lat)
	}
	if lat.Rows[0].MistralP50 != 610 || lat.Rows[0].TotalP50 != 700 {
		t.Fatalf("unexpected latency percentiles: %+v", lat.Rows[0])
	}
}
