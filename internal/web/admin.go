package web

import (
	"context"
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/insights"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// The admin area is separate from the parents' area. The only way in is a
// Google sign-in with a verified e-mail on the ADMIN_EMAILS allowlist. A parent
// session (password or Google) never grants admin. Every /admin path, pages
// and JSON alike, goes through adminGuard before anything else runs.

const adminCookie = "jv_admin"
const adminTTL = 8 * time.Hour

var classifyMu sync.Mutex

func (s *Server) adminSign(email string, exp int64) string {
	return auth.Sign(s.Cfg.SessionSecret, "admin|"+email+"|"+strconv.FormatInt(exp, 10))
}

// adminToken builds the signed admin cookie value for a verified, allowlisted address.
func (s *Server) adminToken(email string, exp time.Time) string {
	e := strings.ToLower(strings.TrimSpace(email))
	return base64.RawURLEncoding.EncodeToString([]byte(e)) + "." + strconv.FormatInt(exp.Unix(), 10) + "." + s.adminSign(e, exp.Unix())
}

// adminEmail returns the e-mail in a valid, unexpired admin cookie. It does not
// check the allowlist; adminGuard does that on every request.
func (s *Server) adminEmail(r *http.Request) (string, bool) {
	if strings.TrimSpace(s.Cfg.SessionSecret) == "" {
		return "", false
	}
	c, err := r.Cookie(adminCookie)
	if err != nil || c.Value == "" {
		return "", false
	}
	f := strings.Split(c.Value, ".")
	if len(f) != 3 {
		return "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(f[0])
	if err != nil {
		return "", false
	}
	exp, err := strconv.ParseInt(f[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return "", false
	}
	email := string(raw)
	if !auth.Equal(f[2], s.adminSign(email, exp)) {
		return "", false
	}
	return email, true
}

func (s *Server) setAdminCookie(w http.ResponseWriter, email string) {
	exp := time.Now().Add(adminTTL)
	http.SetCookie(w, &http.Cookie{
		Name: adminCookie, Value: s.adminToken(email, exp), Path: "/admin", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: int(adminTTL.Seconds()), Expires: exp.UTC(),
	})
}

func adminHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

func isAdminAPI(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, "/admin/api/") }

// adminGuard returns the admin's e-mail, or writes a refusal and returns "".
// No admin cookie: APIs get 401, pages go to Google sign-in (403 when a parent
// is signed in or Google is not configured). A valid cookie whose address is
// not on the allowlist gets 403.
func (s *Server) adminGuard(w http.ResponseWriter, r *http.Request) string {
	adminHeaders(w)
	email, ok := s.adminEmail(r)
	if !ok {
		if isAdminAPI(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "admin sign-in required"})
			return ""
		}
		if s.Cfg.GoogleEnabled() && s.parent(r) == nil && r.Method == http.MethodGet {
			http.Redirect(w, r, "/auth/google/start?mode=admin", http.StatusFound)
			return ""
		}
		s.adminRefuse(w, r, "Admin access needs a Google sign-in with an allowed account. A parent account does not open the admin area.")
		return ""
	}
	if !s.Cfg.IsAdmin(email) {
		if isAdminAPI(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
			return ""
		}
		s.adminRefuse(w, r, "This Google account is not an admin.")
		return ""
	}
	return email
}

func (s *Server) adminRefuse(w http.ResponseWriter, r *http.Request, msg string) {
	adminHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusForbidden)
	av := adminView{Page: "refused", Message: msg, GoogleOn: s.Cfg.GoogleEnabled()}
	if err := s.tmpl.ExecuteTemplate(w, "admin", av); err != nil {
		log.Printf("admin template: %v", err)
	}
}

// adminGoogleDone finishes a Google sign-in started with mode=admin.
func (s *Server) adminGoogleDone(w http.ResponseWriter, r *http.Request, c googleClaims, err error) {
	if err != nil || !c.verified() {
		s.adminRefuse(w, r, "Google sign-in failed or the e-mail is not verified.")
		return
	}
	if !s.Cfg.IsAdmin(c.Email) {
		log.Printf("admin: refused a Google sign-in that is not on the allowlist")
		s.adminRefuse(w, r, "This Google account is not an admin.")
		return
	}
	if strings.TrimSpace(s.Cfg.SessionSecret) == "" {
		s.adminRefuse(w, r, "Admin is disabled: SESSION_SECRET is not set.")
		return
	}
	s.setAdminCookie(w, c.Email)
	http.Redirect(w, r, "/admin", http.StatusFound)
}

type adminNav struct {
	Href, Label string
	Current     bool
}

type kpi struct{ Label, Value, Note string }

type limitRow struct {
	Label, Used, Cap, Note string
	Pct                    int
	Warn                   bool
}

type adminView struct {
	Page, Message, Email, CSRF string
	GoogleOn                   bool
	Nav                        []adminNav
	KPIs                       []kpi
	Charts                     []template.HTML
	Limits                     []limitRow
	Assumptions                []string
	Calls                      []store.AdminCall
	Query                      string
	FlaggedOnly                bool
	Call                       *store.AdminCall
	Lines                      []store.Line
	Pending                    int
	FlagCounts                 []kpi
	Notice                     string
	Traces                     []store.TurnTrace
	Latency                    *latencyReport
}

func (s *Server) adminRoute(w http.ResponseWriter, r *http.Request) {
	email := s.adminGuard(w, r)
	if email == "" {
		return
	}
	path := strings.TrimSuffix(r.URL.Path, "/")
	switch {
	case path == "/admin" && r.Method == http.MethodGet:
		s.adminDashboard(w, r, email)
	case path == "/admin/calls" && r.Method == http.MethodGet:
		s.adminCalls(w, r, email)
	case strings.HasPrefix(path, "/admin/calls/") && r.Method == http.MethodGet:
		s.adminCall(w, r, email, strings.TrimPrefix(path, "/admin/calls/"))
	case path == "/admin/topics" && r.Method == http.MethodGet:
		s.adminTopics(w, r, email)
	case path == "/admin/latency" && r.Method == http.MethodGet:
		s.adminLatency(w, r, email)
	case (path == "/admin/classify" || path == "/admin/api/classify") && r.Method == http.MethodPost:
		if !s.checkCSRF(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		n, err := s.ClassifyPending(r.Context(), 25)
		if path == "/admin/api/classify" {
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "classify failed"})
				return
			}
			writeJSON(w, http.StatusOK, map[string]int{"classified": n})
			return
		}
		http.Redirect(w, r, "/admin/topics", http.StatusSeeOther)
	case path == "/admin/logout" && r.Method == http.MethodPost:
		if !s.checkCSRF(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: adminCookie, Value: "", Path: "/admin", MaxAge: -1, HttpOnly: true, Secure: s.secure()})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	case path == "/admin/api/stats" && r.Method == http.MethodGet:
		st, err := s.adminStats()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "stats failed"})
			return
		}
		writeJSON(w, http.StatusOK, st)
	case path == "/admin/api/calls" && r.Method == http.MethodGet:
		calls, err := s.Store.AdminCalls(store.CallFilter{Query: r.URL.Query().Get("q"), Flagged: r.URL.Query().Get("flagged") == "1", Limit: 200})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "calls failed"})
			return
		}
		out := make([]map[string]any, 0, len(calls))
		for _, c := range calls {
			out = append(out, apiCall(c))
		}
		writeJSON(w, http.StatusOK, map[string]any{"calls": out})
	case strings.HasPrefix(path, "/admin/api/calls/") && r.Method == http.MethodGet:
		id := strings.TrimPrefix(path, "/admin/api/calls/")
		calls, err := s.Store.AdminCalls(store.CallFilter{ID: id, Limit: 1})
		if err != nil || len(calls) == 0 {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		lines, _ := s.Store.Lines(id)
		m := apiCall(calls[0])
		ls := make([]map[string]string, 0, len(lines))
		for _, l := range lines {
			ls = append(ls, map[string]string{"role": l.Role, "text": l.Body, "at": l.CreatedAt})
		}
		traces, _ := s.Store.TurnTraces(id)
		m["lines"] = ls
		m["traces"] = traces
		writeJSON(w, http.StatusOK, m)
	case path == "/admin/api/topics" && r.Method == http.MethodGet:
		agg, err := s.topicAggregate()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "topics failed"})
			return
		}
		writeJSON(w, http.StatusOK, agg)
	case path == "/admin/api/latency" && r.Method == http.MethodGet:
		rep, err := s.latencyAggregate()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "latency failed"})
			return
		}
		writeJSON(w, http.StatusOK, rep)
	default:
		if isAdminAPI(r) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		http.NotFound(w, r)
	}
}

func apiCall(c store.AdminCall) map[string]any {
	m := map[string]any{
		"id": c.ID, "day": c.Day, "started_at": c.StartedAt, "ended_at": c.EndedAt, "duration_sec": c.DurationSec,
		"language": c.Language, "mode": c.Mode, "sandbox": c.Sandbox, "profile": c.Profile,
		"child_name": c.ChildName, "child_age": c.ChildAge, "parent_email": c.Email, "line_count": c.LineCount,
		"classified": c.Classified, "end_reason": c.EndReason, "client_telemetry": c.ClientTelemetry,
	}
	if c.Classified {
		m["insight"] = map[string]any{
			"topics": c.Insight.Topics, "wish_categories": c.Insight.WishCategories,
			"flag_personal_info": c.Insight.PersonalInfo, "flag_distress": c.Insight.Distress, "flag_unsafe": c.Insight.Unsafe,
			"flag_notes": c.Insight.Notes, "summary": c.Insight.Summary, "method": c.Insight.Method,
		}
	}
	return m
}

func (s *Server) adminBase(w http.ResponseWriter, r *http.Request, email, page string) adminView {
	av := adminView{Page: page, Email: email, CSRF: s.csrf(w, r)}
	for _, n := range []adminNav{{"/admin", "Dashboard", false}, {"/admin/calls", "Calls & transcripts", false}, {"/admin/latency", "Latency & traces", false}, {"/admin/topics", "Topics & safety", false}} {
		n.Current = (page == "dashboard" && n.Href == "/admin") || (page == "calls" && n.Href == "/admin/calls") || (page == "call" && n.Href == "/admin/calls") || (page == "latency" && n.Href == "/admin/latency") || (page == "topics" && n.Href == "/admin/topics")
		av.Nav = append(av.Nav, n)
	}
	return av
}

func (s *Server) adminRender(w http.ResponseWriter, av adminView) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, "admin", av); err != nil {
		log.Printf("admin template: %v", err)
	}
}

// ---- dashboard -------------------------------------------------------------

type statDay struct {
	Day        string  `json:"day"`
	Signups    int     `json:"signups"`
	Children   int     `json:"children"`
	Calls      int     `json:"calls"`
	Minutes    float64 `json:"minutes"`
	Credits    float64 `json:"liveavatar_credits_est"`
	MistralIn  int     `json:"mistral_tokens_in_est"`
	MistralOut int     `json:"mistral_tokens_out_est"`
	CostUSD    float64 `json:"cost_usd_est"`
}

type adminStatsOut struct {
	Totals      store.Totals `json:"totals"`
	Days        []statDay    `json:"days"`
	Limits      []limitRow   `json:"limits"`
	Assumptions []string     `json:"assumptions"`
	Cost30USD   float64      `json:"cost_30d_usd_est"`
}

func tallinnNow() time.Time {
	loc, err := time.LoadLocation("Europe/Tallinn")
	if err != nil {
		loc = time.FixedZone("EET", 2*3600)
	}
	return time.Now().In(loc)
}

// tokens per Santa reply: persona prompt plus up to 12 lines of history.
const estPromptTokens = 900

func (s *Server) adminStats() (adminStatsOut, error) {
	var out adminStatsOut
	now := tallinnNow()
	day := func(d int) string { return now.AddDate(0, 0, -d).Format("2006-01-02") }
	since := day(29)
	t, err := s.Store.AdminTotals(day(6), since)
	if err != nil {
		return out, err
	}
	out.Totals = t
	sign, err := s.Store.SignupsByDay(since)
	if err != nil {
		return out, err
	}
	kids, err := s.Store.ChildrenByDay(since)
	if err != nil {
		return out, err
	}
	cds, err := s.Store.CallDays(since)
	if err != nil {
		return out, err
	}
	realTok, _ := s.Store.RealMistralTokensByDay(since)
	sm, km, cm := map[string]int{}, map[string]int{}, map[string]store.CallDay{}
	for _, d := range sign {
		sm[d.Day] = d.N
	}
	for _, d := range kids {
		km[d.Day] = d.N
	}
	for _, d := range cds {
		cm[d.Day] = d
	}
	for i := 29; i >= 0; i-- {
		d := day(i)
		c := cm[d]
		sd := statDay{Day: d, Signups: sm[d], Children: km[d], Calls: c.Calls, Minutes: round1(float64(c.Seconds) / 60)}
		sd.Credits = round1(float64(c.FullSeconds)/60*2 + float64(c.LiteSeconds)/60)
		if rt, ok := realTok[d]; ok && (rt.Prompt > 0 || rt.Completion > 0) {
			sd.MistralIn = rt.Prompt
			sd.MistralOut = rt.Completion
		} else {
			sd.MistralIn = c.SantaTurns*estPromptTokens + c.ChildChars/4
			sd.MistralOut = c.SantaChars / 4
		}
		sd.CostUSD = round2(sd.Credits*s.Cfg.CostCreditUSD + float64(sd.MistralIn)/1e6*s.Cfg.CostMistralInUSD + float64(sd.MistralOut)/1e6*s.Cfg.CostMistralOutUSD)
		out.Cost30USD += sd.CostUSD
		out.Days = append(out.Days, sd)
	}
	out.Cost30USD = round2(out.Cost30USD + float64(t.ClassifierIn)/1e6*s.Cfg.CostMistralInUSD + float64(t.ClassifierOut)/1e6*s.Cfg.CostMistralOutUSD)
	today := cm[day(0)]
	active, _ := s.Store.ActiveCalls()
	usedMin := float64(today.Seconds) / 60
	out.Limits = []limitRow{
		limit("Call minutes today (GLOBAL_DAILY_MINUTES)", usedMin, float64(s.Cfg.GlobalDailyMinutes), "%.1f", "completed calls, Tallinn day"),
		limit("Calls running now (MAX_CONCURRENT_CALLS)", float64(len(active)), float64(s.Cfg.MaxConcurrent), "%.0f", ""),
		{Label: "Longest call (MAX_CALL_SECONDS)", Used: "-", Cap: strconv.Itoa(s.Cfg.MaxCallSeconds) + " s", Note: "per call; sandbox caps at 60 s"},
		{Label: "Calls per child per day (MAX_CALLS_PER_CHILD_PER_DAY)", Used: "-", Cap: strconv.Itoa(s.Cfg.CallsPerChildDay), Note: "per child"},
		{Label: "LiveAvatar sandbox (LIVEAVATAR_SANDBOX)", Used: strconv.FormatBool(s.Cfg.LiveAvatarSandbox), Cap: "-", Note: "sandbox calls cost no credits"},
	}
	out.Assumptions = []string{
		fmt.Sprintf("LiveAvatar: FULL mode 2 credits/min, LITE 1 credit/min, $%.3f per credit (COST_LIVEAVATAR_USD_PER_CREDIT). Sandbox and mock calls count as 0.", s.Cfg.CostCreditUSD),
		fmt.Sprintf("Mistral (%s): real prompt & completion token counts from Mistral API usage on traced turns (fallback to ~%d in + 4 chars/tok for legacy untraced calls); $%.2f / $%.2f per million in/out.", s.Cfg.MistralModel, estPromptTokens, s.Cfg.CostMistralInUSD, s.Cfg.CostMistralOutUSD),
		"The after-call classifier uses the token counts Mistral returns (one request per call). Jutusta speech, moderation calls and hosting are not included.",
		"All costs are estimates from call minutes and transcript size, not invoices.",
	}
	return out, nil
}

func limit(label string, used, capv float64, f, note string) limitRow {
	l := limitRow{Label: label, Used: fmt.Sprintf(f, used), Cap: fmt.Sprintf(f, capv), Note: note}
	if capv > 0 {
		l.Pct = int(math.Min(100, used/capv*100))
	}
	l.Warn = l.Pct >= 80
	return l
}

func round1(f float64) float64 { return math.Round(f*10) / 10 }
func round2(f float64) float64 { return math.Round(f*100) / 100 }

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request, email string) {
	st, err := s.adminStats()
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	av := s.adminBase(w, r, email, "dashboard")
	t := st.Totals
	var sign30, calls30 int
	var min30 float64
	for _, d := range st.Days {
		sign30 += d.Signups
		calls30 += d.Calls
		min30 += d.Minutes
	}
	av.KPIs = []kpi{
		{"Parents", strconv.Itoa(t.Parents), fmt.Sprintf("+%d in 30 days", sign30)},
		{"Children", strconv.Itoa(t.Children), ""},
		{"Active parents", strconv.Itoa(t.ActiveParents7), fmt.Sprintf("7 days · %d in 30", t.ActiveParents30)},
		{"Active children", strconv.Itoa(t.ActiveChildren7), fmt.Sprintf("7 days · %d in 30", t.ActiveChildren30)},
		{"Calls (30 days)", strconv.Itoa(calls30), fmt.Sprintf("%d all time", t.Calls)},
		{"Minutes (30 days)", fmt.Sprintf("%.0f", min30), fmt.Sprintf("%.0f all time", float64(t.Seconds)/60)},
		{"Est. cost (30 days)", fmt.Sprintf("$%.2f", st.Cost30USD), "estimate"},
		{"Flagged calls", strconv.Itoa(t.Flagged), fmt.Sprintf("of %d classified", t.Insights)},
		{"Mistral tokens (real)", fmt.Sprintf("%d / %d", t.RealMistralIn, t.RealMistralOut), fmt.Sprintf("in / out · %d traced turns", t.RecordedTurns)},
	}
	labels := make([]string, len(st.Days))
	sv, cv, mv, kv := make([]float64, len(st.Days)), make([]float64, len(st.Days)), make([]float64, len(st.Days)), make([]float64, len(st.Days))
	for i, d := range st.Days {
		labels[i] = d.Day[5:]
		sv[i], cv[i], mv[i], kv[i] = float64(d.Signups), float64(d.Calls), d.Minutes, d.CostUSD
	}
	av.Charts = []template.HTML{
		barChart("Sign-ups per day", labels, sv, "#2563eb", ""),
		barChart("Calls per day", labels, cv, "#16a34a", ""),
		barChart("Call minutes per day", labels, mv, "#c2410c", " min"),
		barChart("Estimated cost per day (USD, estimate)", labels, kv, "#7c3aed", "$"),
	}
	av.Limits = st.Limits
	av.Assumptions = st.Assumptions
	s.adminRender(w, av)
}

// barChart draws a small SVG column chart with the max value labelled.
func barChart(title string, labels []string, vals []float64, color, unit string) template.HTML {
	const W, H, pad, top = 640, 180, 28, 22
	maxv := 0.0
	for _, v := range vals {
		maxv = math.Max(maxv, v)
	}
	scale := maxv
	if scale == 0 {
		scale = 1
	}
	n := len(vals)
	bw := float64(W-2*pad) / float64(maxInt(n, 1))
	var b strings.Builder
	fmt.Fprintf(&b, `<figure class="chart"><figcaption>%s</figcaption><svg viewBox="0 0 %d %d" role="img" aria-label="%s">`, template.HTMLEscapeString(title), W, H+20, template.HTMLEscapeString(title))
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d4d4d8"/>`, pad, H, W-pad, H)
	for i, v := range vals {
		h := v / scale * float64(H-top)
		x := float64(pad) + float64(i)*bw
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="%s"><title>%s: %s</title></rect>`, x+1, float64(H)-h, math.Max(bw-2, 1), h, color, template.HTMLEscapeString(labels[i]), fmtVal(v, unit))
		if i%5 == 0 || i == n-1 {
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" font-size="10" text-anchor="middle" fill="#71717a">%s</text>`, x+bw/2, H+14, template.HTMLEscapeString(labels[i]))
		}
	}
	fmt.Fprintf(&b, `<text x="%d" y="14" font-size="11" fill="#52525b">max %s</text>`, pad, fmtVal(maxv, unit))
	b.WriteString(`</svg></figure>`)
	return template.HTML(b.String())
}

// hBars draws a horizontal bar list for category counts.
func hBars(title string, items []kv, color string) template.HTML {
	maxv := 1
	for _, it := range items {
		if it.N > maxv {
			maxv = it.N
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<figure class="chart hbars"><figcaption>%s</figcaption>`, template.HTMLEscapeString(title))
	if len(items) == 0 {
		b.WriteString(`<p class="muted">No classified calls yet.</p>`)
	}
	for _, it := range items {
		fmt.Fprintf(&b, `<div class="hb"><span class="hbl">%s</span><span class="hbt"><span style="width:%d%%;background:%s"></span></span><span class="hbn">%d</span></div>`,
			template.HTMLEscapeString(strings.ReplaceAll(it.K, "_", " ")), it.N*100/maxv, color, it.N)
	}
	b.WriteString(`</figure>`)
	return template.HTML(b.String())
}

func fmtVal(v float64, unit string) string {
	if unit == "$" {
		return fmt.Sprintf("$%.2f", v)
	}
	if v == math.Trunc(v) {
		return fmt.Sprintf("%.0f%s", v, unit)
	}
	return fmt.Sprintf("%.1f%s", v, unit)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ---- calls and transcripts -------------------------------------------------

func (s *Server) adminCalls(w http.ResponseWriter, r *http.Request, email string) {
	av := s.adminBase(w, r, email, "calls")
	av.Query = strings.TrimSpace(r.URL.Query().Get("q"))
	av.FlaggedOnly = r.URL.Query().Get("flagged") == "1"
	calls, err := s.Store.AdminCalls(store.CallFilter{Query: av.Query, Flagged: av.FlaggedOnly, Limit: 200})
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	av.Calls = calls
	s.adminRender(w, av)
}

func (s *Server) adminCall(w http.ResponseWriter, r *http.Request, email, id string) {
	calls, err := s.Store.AdminCalls(store.CallFilter{ID: id, Limit: 1})
	if err != nil || len(calls) == 0 {
		http.NotFound(w, r)
		return
	}
	av := s.adminBase(w, r, email, "call")
	av.Call = &calls[0]
	av.Query = strings.TrimSpace(r.URL.Query().Get("q"))
	av.Lines, _ = s.Store.Lines(id)
	av.Traces, _ = s.Store.TurnTraces(id)
	s.adminRender(w, av)
}

// ---- topics ----------------------------------------------------------------

type kv struct {
	K string `json:"key"`
	N int    `json:"count"`
}

type topicAgg struct {
	Classified     int  `json:"classified"`
	Pending        int  `json:"pending"`
	Topics         []kv `json:"topics"`
	WishCategories []kv `json:"wish_categories"`
	Flags          []kv `json:"flags"`
	Methods        []kv `json:"methods"`
}

func sorted(m map[string]int) []kv {
	out := make([]kv, 0, len(m))
	for k, n := range m {
		out = append(out, kv{k, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].N != out[j].N {
			return out[i].N > out[j].N
		}
		return out[i].K < out[j].K
	})
	return out
}

func (s *Server) topicAggregate() (topicAgg, error) {
	var a topicAgg
	all, err := s.Store.Insights("0000-00-00")
	if err != nil {
		return a, err
	}
	tm, wm, fm, mm := map[string]int{}, map[string]int{}, map[string]int{"personal_info": 0, "distress": 0, "unsafe": 0}, map[string]int{}
	for _, in := range all {
		if in.Method == "empty" {
			mm["empty"]++
			continue
		}
		a.Classified++
		mm[in.Method]++
		for _, t := range in.Topics {
			tm[t]++
		}
		for _, c := range in.WishCategories {
			wm[c]++
		}
		if in.PersonalInfo {
			fm["personal_info"]++
		}
		if in.Distress {
			fm["distress"]++
		}
		if in.Unsafe {
			fm["unsafe"]++
		}
	}
	pending, _ := s.Store.CallsToClassify(1000)
	a.Pending = len(pending)
	a.Topics, a.WishCategories, a.Flags, a.Methods = sorted(tm), sorted(wm), sorted(fm), sorted(mm)
	return a, nil
}

func (s *Server) adminTopics(w http.ResponseWriter, r *http.Request, email string) {
	agg, err := s.topicAggregate()
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	av := s.adminBase(w, r, email, "topics")
	av.Pending = agg.Pending
	av.Charts = []template.HTML{
		hBars("What children talk about (calls per topic)", agg.Topics, "#2563eb"),
		hBars("Wish categories (calls per category)", agg.WishCategories, "#16a34a"),
		hBars("Safety flags (calls)", agg.Flags, "#dc2626"),
	}
	methods := []string{}
	for _, m := range agg.Methods {
		methods = append(methods, fmt.Sprintf("%s: %d", m.K, m.N))
	}
	av.Notice = fmt.Sprintf("%d calls classified, %d waiting. Methods: %s.", agg.Classified, agg.Pending, strings.Join(methods, ", "))
	flagged, err := s.Store.AdminCalls(store.CallFilter{Flagged: true, Limit: 100})
	if err == nil {
		av.Calls = flagged
	}
	s.adminRender(w, av)
}

// ---- classifier ------------------------------------------------------------

// ClassifyPending labels up to n ended calls that have no insight yet.
func (s *Server) ClassifyPending(ctx context.Context, n int) (int, error) {
	classifyMu.Lock()
	defer classifyMu.Unlock()
	ids, err := s.Store.CallsToClassify(n)
	if err != nil {
		return 0, err
	}
	done := 0
	for _, id := range ids {
		lines, err := s.Store.Lines(id)
		if err != nil {
			return done, err
		}
		c, cancel := context.WithTimeout(ctx, 60*time.Second)
		in := s.classifier.Classify(c, lines)
		cancel()
		in.CallID = id
		if err := s.Store.SaveInsight(in); err != nil {
			return done, err
		}
		done++
	}
	return done, nil
}

// RunClassifier labels finished calls every two minutes until ctx ends.
func (s *Server) RunClassifier(ctx context.Context) {
	t := time.NewTicker(2 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if n, err := s.ClassifyPending(ctx, 20); err != nil {
				log.Printf("classifier: %v", err)
			} else if n > 0 {
				log.Printf("classifier: labelled %d calls", n)
			}
		}
	}
}

var _ = insights.Topics
