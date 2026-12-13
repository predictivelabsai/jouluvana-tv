package web

import (
	"encoding/json"
	"net/http"
	"strings"
)

// PWA: per-domain web app manifest and a minimal service worker, so phones can
// install the site as an app (Add to Home Screen). The manifest follows the
// host brand and the host's default language only; it never looks at geo,
// browser language or cookies.

type manifestIcon struct {
	Src     string `json:"src"`
	Sizes   string `json:"sizes"`
	Type    string `json:"type"`
	Purpose string `json:"purpose"`
}

type manifest struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Description     string         `json:"description,omitempty"`
	StartURL        string         `json:"start_url"`
	Scope           string         `json:"scope"`
	Display         string         `json:"display"`
	Lang            string         `json:"lang"`
	ThemeColor      string         `json:"theme_color"`
	BackgroundColor string         `json:"background_color"`
	Icons           []manifestIcon `json:"icons"`
}

func (s *Server) webManifest(w http.ResponseWriter, r *http.Request) {
	host := hostOf(r)
	brand := s.Cfg.Sites.BrandFor(host)
	lang := s.Cfg.Sites.Language(host)
	name := brand.Wordmark
	short := name
	switch {
	case brand.Profile == "ee" && strings.HasPrefix(name, "Jõuluvana"):
		short = "Jõuluvana"
	case brand.Profile == "intl" && strings.HasPrefix(name, "Talk to Santa"):
		short = "Talk to Santa"
	}
	m := manifest{
		ID: "/", Name: name, ShortName: short,
		StartURL: langPath(lang, "/"), Scope: "/", Display: "standalone",
		Lang: lang, ThemeColor: "#1b2a8a", BackgroundColor: "#1b2a8a",
		Icons: []manifestIcon{
			{Src: "/static/icons/icon-192.png", Sizes: "192x192", Type: "image/png", Purpose: "any"},
			{Src: "/static/icons/icon-512.png", Sizes: "512x512", Type: "image/png", Purpose: "any"},
			{Src: "/static/icons/icon-maskable-192.png", Sizes: "192x192", Type: "image/png", Purpose: "maskable"},
			{Src: "/static/icons/icon-maskable-512.png", Sizes: "512x512", Type: "image/png", Purpose: "maskable"},
		},
	}
	w.Header().Set("Content-Type", "application/manifest+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_ = json.NewEncoder(w).Encode(m)
}

// serviceWorkerJS is deliberately tiny. It only handles same-origin GET requests
// for /static/ files (network first, cache as a fallback). Pages, /api/, /auth/,
// /admin, calls and every other request go straight to the network untouched,
// so sessions, cookies, CSRF and Google sign-in redirects are unaffected.
const serviceWorkerJS = `// Jouluvana.tv / Talk to Santa service worker (installability only).
var CACHE = "jv-static-v1";
self.addEventListener("install", function (e) { self.skipWaiting(); });
self.addEventListener("activate", function (e) {
  e.waitUntil(caches.keys().then(function (keys) {
    return Promise.all(keys.filter(function (k) { return k.indexOf("jv-static-") === 0 && k !== CACHE; }).map(function (k) { return caches.delete(k); }));
  }).then(function () { return self.clients.claim(); }));
});
self.addEventListener("fetch", function (e) {
  var req = e.request;
  if (req.method !== "GET" || req.mode === "navigate") return;
  var url;
  try { url = new URL(req.url); } catch (err) { return; }
  if (url.origin !== self.location.origin) return;
  if (url.pathname.indexOf("/static/") !== 0) return; // never touch pages, APIs, auth, admin, calls
  e.respondWith(fetch(req).then(function (res) {
    if (res && res.ok && res.type === "basic") {
      var copy = res.clone();
      caches.open(CACHE).then(function (c) { c.put(req, copy); }).catch(function () {});
    }
    return res;
  }).catch(function () {
    return caches.match(req).then(function (hit) { return hit || Response.error(); });
  }));
});
`

func (s *Server) serviceWorker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Service-Worker-Allowed", "/")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write([]byte(serviceWorkerJS))
}

func (s *Server) appleIcon(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/static/icons/apple-touch-icon.png", http.StatusFound)
}

// installAllowed marks pages where the optional mobile install link may show:
// the landing page (logged out or the family home) and the parents' area.
// Never the child call screen.
func installAllowed(name string) bool {
	switch name {
	case "home", "parentgate", "unlock", "pkids", "pcalls", "pgifts", "psettings", "pchild", "ptranscript":
		return true
	}
	return false
}
