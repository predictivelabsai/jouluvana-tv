package web

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
	"github.com/predictivelabsai/jouluvana-tv/internal/call"
	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/i18n"
	"github.com/predictivelabsai/jouluvana-tv/internal/insights"
	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
	"github.com/predictivelabsai/jouluvana-tv/internal/mistral"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

//go:embed templates static
var assets embed.FS

// Server is the public site and the parent desk.
type Server struct {
	Store  *store.Store
	Cfg    config.Config
	Calls  *call.Service
	tmpl   *template.Template
	google googleEndpoints

	classifier insights.Classifier
}

// langLink is one language in the menu. Href is absolute when the language has its own domain.
type langLink struct {
	Code, Label, Href string
	Current, Away     bool
}

type navLink struct {
	Href    string
	Label   string
	Current bool
}

type view struct {
	Lang, Profile, Wordmark, Rest string
	Canonical, XDefault           string
	OGTitle, OGLocale             string
	D                             i18n.Dict
	Nav                           []navLink
	HrefET, HrefRU, HrefEN        string
	LangLinks                     []langLink
	Alts                          []navLink
	CSRF, Email, Flash            string
	FormError, DevLink, Contact   string
	LoggedIn                      bool
	Year                          int
	Page                          i18n.Page
	HasPage                       bool
	LegalHTML                     template.HTML
	LegalTitle, LegalKicker       string
	Legal                         []navLink
	Dash                          dashView
	Call                          callView
	Transcript                    transcriptView
	Kid                           bool
	LandingFooter                 bool
	InstallLink                   bool
	NavMode                       string
	GoogleOn                      bool
	Par                           parView
	AuthMode                      string
	BodyClass                     string
	Info                          infoView
	PageScripts                   []string
	Kids                          []kidCard
	SantaHref                     string
}

type kidCard struct {
	ID, Name, Emoji, Href string
	Hue                   int
}

type dashView struct {
	Children []childCard
	Letters  []store.Letter
}

type childCard struct {
	Child  store.Child
	Wishes []wishCard
	Calls  []store.Call
}

type wishCard struct {
	Wish  store.Wish
	Gifts []store.Gift
}

type callView struct {
	Child   store.Child
	Active  bool
	Call    store.Call
	Lines   []store.Line
	Notice  string
	Sandbox bool
	Minutes int
}

type transcriptView struct {
	ChildName string
	When      string
	Lines     []store.Line
}

// footerPowered turns the "Mistral AI" in the footer line into a link to mistral.ai (new tab, rel noopener).
func footerPowered(s string) template.HTML {
	const name = "Mistral AI"
	i := strings.Index(s, name)
	if i < 0 {
		return template.HTML(template.HTMLEscapeString(s))
	}
	return template.HTML(template.HTMLEscapeString(s[:i]) +
		`<a href="https://mistral.ai" target="_blank" rel="noopener">` + name + "</a>" +
		template.HTMLEscapeString(s[i+len(name):]))
}

// companyLink is the footer company name, linked to predictivelabs.ee (new tab, rel noopener).
func companyLink() template.HTML {
	return template.HTML(`<a href="https://predictivelabs.ee" target="_blank" rel="noopener">Predictive Labs OÜ</a>`)
}

// New parses templates from the binary.
func New(st *store.Store, cfg config.Config, calls *call.Service) (*Server, error) {
	tmpl, err := template.New("site").Funcs(template.FuncMap{
		"footerPowered": footerPowered,
		"companyLink":   companyLink,
		"langs":         langs.Links,
		"gbtnArgs": func(lang, mode, label string) map[string]string {
			return map[string]string{"Lang": lang, "Mode": mode, "Label": label}
		},
	}).ParseFS(assets, "templates/*.html")
	if err != nil {
		return nil, err
	}
	srv := &Server{Store: st, Cfg: cfg, Calls: calls, tmpl: tmpl, google: defaultGoogle()}
	srv.classifier = insights.Classifier{Model: cfg.MistralModel}
	if strings.TrimSpace(cfg.MistralKey) != "" {
		srv.classifier.LLM = &mistral.Client{Key: cfg.MistralKey, Base: cfg.MistralURL, Model: cfg.MistralModel}
	}
	return srv, nil
}

// Handler is the HTTP router.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /robots.txt", s.robots)
	mux.HandleFunc("GET /manifest.webmanifest", s.webManifest)
	mux.HandleFunc("GET /sw.js", s.serviceWorker)
	mux.HandleFunc("GET /apple-touch-icon.png", s.appleIcon)
	mux.HandleFunc("GET /apple-touch-icon-precomposed.png", s.appleIcon)
	mux.HandleFunc("GET /sitemap.xml", s.sitemap)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/static/favicon.svg", http.StatusFound)
	})
	sub, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("GET /auth/google/start", s.googleStart)
	mux.HandleFunc("GET /auth/google/callback", s.googleCallback)
	mux.HandleFunc("GET /auth/google/finish", s.googleFinish)
	mux.HandleFunc("POST /api/llm/chat/completions", s.llm)
	mux.HandleFunc("POST /api/calls/{id}/turn", s.apiTurn)
	mux.HandleFunc("POST /api/calls/{id}/end", s.apiEnd)
	mux.HandleFunc("GET /api/calls/{id}/ws", s.callWS)
	mux.HandleFunc("GET /api/calls/{id}/live", s.apiLive)
	mux.HandleFunc("/admin", s.adminRoute)
	mux.HandleFunc("/admin/", s.adminRoute)
	mux.HandleFunc("/", s.route)
	return s.keepSignedIn(mux)
}

func (s *Server) route(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if lang, rest, ok := cutLang(path); ok {
		if q := r.URL.Query().Get("lang"); validLang(q) && q != lang {
			s.setLangCookie(w, q)
			http.Redirect(w, r, langPath(q, rest), http.StatusFound)
			return
		}
		s.setLangCookie(w, lang)
		s.dispatch(w, r, lang, rest)
		return
	}
	if q := r.URL.Query().Get("lang"); validLang(q) {
		s.setLangCookie(w, q)
		http.Redirect(w, r, langPath(q, path), http.StatusFound)
		return
	}
	// No language in the path: always the host default (jouluvana.tv -> et,
	// talktosanta.tv -> en). A saved jv_lang cookie must not move the root.
	def := s.Cfg.Sites.Language(hostOf(r))
	// Never cache the root redirect, so no browser keeps an old target.
	w.Header().Set("Cache-Control", "no-store")
	// Drop a saved language cookie left over from older versions.
	if _, err := r.Cookie("jv_lang"); err == nil {
		http.SetCookie(w, &http.Cookie{Name: "jv_lang", Value: "", Path: "/", MaxAge: -1,
			SameSite: http.SameSiteLaxMode, Secure: s.secure()})
	}
	http.Redirect(w, r, langPath(def, path), http.StatusFound)
}

func (s *Server) dispatch(w http.ResponseWriter, r *http.Request, lang, rest string) {
	v := s.prepare(w, r, lang, rest)
	switch {
	case rest == "" || rest == "/":
		s.home(w, r, v)
	case rest == "/story":
		s.article(w, r, v, "story")
	case rest == "/korvatunturi":
		s.article(w, r, v, "korvatunturi")
	case rest == "/helpers":
		s.article(w, r, v, "helpers")
	case rest == "/traditions":
		s.article(w, r, v, "traditions")
	case rest == "/privacy" || rest == "/terms" || rest == "/cookies":
		s.legal(w, r, v, strings.TrimPrefix(rest, "/"))
	case rest == "/faq":
		s.faq(w, r, v)
	case rest == "/about":
		s.about(w, r, v)
	case rest == "/evals":
		s.evals(w, r, v)
	case rest == "/methodology":
		s.methodology(w, r, v)
	case rest == "/letter":
		s.letter(w, r, v)
	case rest == "/account" && r.Method == http.MethodGet:
		http.Redirect(w, r, langPath(lang, "/parents"), http.StatusFound)
	case rest == "/parents" || strings.HasPrefix(rest, "/parents/"):
		s.parentsRoute(w, r, v, strings.TrimPrefix(rest, "/parents"))
	case rest == "/account/login":
		s.login(w, r, v)
	case rest == "/account/register":
		s.register(w, r, v)
	case rest == "/account/magic" && r.Method == http.MethodPost:
		s.magicSend(w, r, v)
	case strings.HasPrefix(rest, "/account/magic/") && r.Method == http.MethodGet:
		s.magicOpen(w, r, v, strings.TrimPrefix(rest, "/account/magic/"))
	case rest == "/account/logout" && r.Method == http.MethodPost:
		s.logout(w, r, v)
	case strings.HasPrefix(rest, "/call/"):
		s.callRoute(w, r, v, strings.TrimPrefix(rest, "/call/"))
	default:
		w.WriteHeader(http.StatusNotFound)
		s.render(w, r, "missing", v)
	}
}

func (s *Server) prepare(w http.ResponseWriter, r *http.Request, lang, rest string) *view {
	host := hostOf(r)
	brand := s.Cfg.Sites.BrandFor(host)
	d := i18n.Get(brand.Profile, lang)
	v := &view{
		Lang: lang, Profile: brand.Profile, Wordmark: brand.Wordmark, Rest: rest,
		D: d, Contact: s.Cfg.ContactEmail, Year: time.Now().Year(),
		CSRF: s.csrf(w, r),
	}
	if p := s.parent(r); p != nil {
		v.LoggedIn = true
		v.Email = p.Email
	}
	v.GoogleOn = s.Cfg.GoogleEnabled()
	v.Flash = s.takeFlash(w, r, d)
	v.HrefET = langPath("et", rest)
	v.HrefRU = langPath("ru", rest)
	v.HrefEN = langPath("en", rest)
	v.Canonical = s.langURL(r, lang, rest)
	v.XDefault = s.canonical(r, langPath(s.Cfg.Sites.Language(host), rest))
	for _, code := range langs.All {
		v.Alts = append(v.Alts, navLink{Href: s.langURL(r, code, rest), Label: code})
	}
	for _, l := range langs.Links() {
		href, away := s.switchHref(r, l.Code, rest)
		v.LangLinks = append(v.LangLinks, langLink{Code: l.Code, Label: l.Label, Href: href, Current: l.Code == lang, Away: away})
	}
	v.OGTitle = brand.Wordmark
	v.OGLocale = ogLocale(brand.Profile, lang)
	items := []struct{ path, label string }{
		{"", d.NavHome},
		{"/story", d.NavStory},
		{"/korvatunturi", d.NavPlace},
		{"/helpers", d.NavHelpers},
		{"/letter", d.NavLetter},
		{"/traditions", d.NavTraditions},
		{"/faq", d.NavFAQ},
		{"/about", d.NavAbout},
		{"/evals", d.NavEvals},
		{"/methodology", d.NavMethodology},
		{"/parents", d.P.Area},
	}
	for _, it := range items {
		v.Nav = append(v.Nav, navLink{
			Href: langPath(lang, it.path), Label: it.label, Current: rest == it.path || (it.path == "" && (rest == "" || rest == "/")),
		})
	}
	v.Legal = legalLinks(lang, rest)
	return v
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, name string, v *view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	v.InstallLink = installAllowed(name)
	if v.InstallLink && v.D.InstallApp == "" {
		v.D.InstallApp, v.D.InstallIOS, v.D.InstallClose = installCopy(v.Lang)
	}
	if err := s.tmpl.ExecuteTemplate(w, name, v); err != nil {
		log.Printf("template %s: %v", name, err)
	}
}

func (s *Server) parent(r *http.Request) *store.Parent {
	c, err := r.Cookie("jv_session")
	if err != nil || c.Value == "" {
		return nil
	}
	p, err := s.Store.ParentBySession(c.Value)
	if err != nil {
		return nil
	}
	return &p
}

// loginParent is a fresh sign-in: it links this device to the family for a year
// and opens parent mode for half an hour.
func (s *Server) loginParent(w http.ResponseWriter, id string) error {
	raw, err := s.Store.CreateSession(id, sessionTTL)
	if err != nil {
		return err
	}
	if err := s.unlockParent(w, id); err != nil {
		return err
	}
	s.setSessionCookie(w, raw)
	return nil
}

// sessionTTL is how long a device stays signed in after its last visit. The
// cookie carries both Max-Age and Expires so it is never a browser-session cookie.
const sessionTTL = 365 * 24 * time.Hour

func (s *Server) setSessionCookie(w http.ResponseWriter, raw string) {
	http.SetCookie(w, &http.Cookie{
		Name: "jv_session", Value: raw, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secure(),
		MaxAge: int(sessionTTL.Seconds()), Expires: time.Now().Add(sessionTTL).UTC(),
	})
}

// keepSignedIn renews a live device session on use: the stored expiry and the
// cookie both move out to a full year again (at most about once a day per
// device). It never signs anyone out; the parent-mode re-lock is separate.
func (s *Server) keepSignedIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("jv_session"); err == nil && c.Value != "" &&
			!strings.HasPrefix(r.URL.Path, "/static/") && r.URL.Path != "/healthz" {
			if ok, err := s.Store.RenewSession(c.Value, sessionTTL, 24*time.Hour); err == nil && ok {
				s.setSessionCookie(w, c.Value)
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) csrf(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie("jv_csrf"); err == nil && len(c.Value) >= 32 {
		return c.Value
	}
	raw, _, err := auth.NewToken()
	if err != nil {
		raw = "csrf"
	}
	http.SetCookie(w, &http.Cookie{
		Name: "jv_csrf", Value: raw, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: 365 * 24 * 3600,
	})
	return raw
}

func (s *Server) checkCSRF(r *http.Request) bool {
	c, err := r.Cookie("jv_csrf")
	if err != nil {
		return false
	}
	form := r.FormValue("csrf")
	if form == "" {
		form = r.Header.Get("X-CSRF")
	}
	return auth.Equal(c.Value, form)
}

func (s *Server) setLangCookie(w http.ResponseWriter, lang string) {
	http.SetCookie(w, &http.Cookie{
		Name: "jv_lang", Value: lang, Path: "/", HttpOnly: false,
		SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: 365 * 24 * 3600,
	})
}

func (s *Server) flash(w http.ResponseWriter, code string) {
	http.SetCookie(w, &http.Cookie{
		Name: "jv_flash", Value: code, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secure(), MaxAge: 120,
	})
}

func (s *Server) takeFlash(w http.ResponseWriter, r *http.Request, d i18n.Dict) string {
	c, err := r.Cookie("jv_flash")
	if err != nil || c.Value == "" {
		return ""
	}
	http.SetCookie(w, &http.Cookie{Name: "jv_flash", Value: "", Path: "/", MaxAge: -1})
	switch c.Value {
	case "saved":
		return d.Saved
	case "deleted":
		return d.Deleted
	case "letter":
		return d.LetterSaved
	case "gfail":
		return d.P.GoogleFail
	case "gexists":
		return d.P.GoogleExists
	case "gtaken":
		return d.P.GoogleTaken
	default:
		return c.Value
	}
}

func (s *Server) secure() bool { return strings.HasPrefix(s.Cfg.BaseURL, "https://") }

func (s *Server) requireParent(w http.ResponseWriter, r *http.Request, v *view) *store.Parent {
	p := s.parent(r)
	if p != nil {
		return p
	}
	http.Redirect(w, r, langPath(v.Lang, "/account/login"), http.StatusFound)
	return nil
}

func ogLocale(profile, lang string) string {
	if l := langs.OGLocale(lang); l != "" {
		return l
	}
	switch lang {
	case "ru":
		return "ru_RU"
	case "en":
		if profile == "intl" {
			return "en_GB"
		}
		return "en_EE"
	default:
		return "et_EE"
	}
}

func validLang(lang string) bool { return langs.Valid(lang) }

// switchHref is where the language menu sends a visitor. On a public host, a language with its
// own domain (LANG_HOME) goes to that domain: et -> jouluvana.tv, en -> talktosanta.tv,
// fi -> joulupukki.app and so on, keeping the /xx/ path. ru has no domain and stays a path.
// Staging, previews and localhost always switch by path on the same host. away is true when
// the link leaves the current domain (a parent's sign-in is per domain).
func (s *Server) switchHref(r *http.Request, lang, rest string) (string, bool) {
	path := langPath(lang, rest)
	host := hostOf(r)
	home := s.Cfg.Sites.HomeHost(lang)
	if home == "" || !s.Cfg.Sites.IsPublic(host) {
		return path, false
	}
	if s.Cfg.Sites.CanonicalHost(host) == s.Cfg.Sites.CanonicalHost(home) {
		return path, false
	}
	return s.scheme(r, home) + "://" + home + path, true
}

// langURL is the canonical address of a page in a language: its own domain when it has one.
func (s *Server) langURL(r *http.Request, lang, rest string) string {
	if home := s.Cfg.Sites.HomeHost(lang); home != "" && s.Cfg.Sites.IsPublic(hostOf(r)) {
		return s.scheme(r, home) + "://" + home + langPath(lang, rest)
	}
	return s.canonical(r, langPath(lang, rest))
}

func cutLang(path string) (string, string, bool) {
	for _, lang := range langs.All {
		if path == "/"+lang || path == "/"+lang+"/" {
			return lang, "", true
		}
		prefix := "/" + lang + "/"
		if strings.HasPrefix(path, prefix) {
			return lang, "/" + strings.TrimPrefix(path, prefix), true
		}
	}
	return "", "", false
}

func langPath(lang, rest string) string {
	if rest == "" || rest == "/" {
		return "/" + lang + "/"
	}
	if !strings.HasPrefix(rest, "/") {
		rest = "/" + rest
	}
	return "/" + lang + rest
}

func hostOf(r *http.Request) string {
	h := r.Header.Get("X-Forwarded-Host")
	if h == "" {
		h = r.Host
	}
	h = strings.TrimSpace(strings.Split(h, ",")[0])
	return configHost(h)
}

func configHost(host string) string {
	return strings.ToLower(trimPort(strings.TrimSpace(host)))
}

func trimPort(host string) string {
	if strings.HasPrefix(host, "[") {
		if i := strings.LastIndex(host, "]"); i >= 0 {
			return strings.Trim(host[:i+1], "[]")
		}
	}
	if i := strings.LastIndex(host, ":"); i > 0 && !strings.Contains(host, "::") {
		return host[:i]
	}
	return host
}
