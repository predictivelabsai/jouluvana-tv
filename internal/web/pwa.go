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

// nativeApps names the native-language domains (see docs/LANGUAGES.md on the
// languages branch). Used only when the host has no configured brand wordmark,
// so a configured DOMAIN_BRANDS entry always wins.
var nativeApps = map[string]string{
	"jouluvana.tv": "Jõuluvana.tv", "jouluvana.app": "Jõuluvana.tv",
	"talktosanta.tv": "Talk to Santa",
	"joulupukki.app": "Joulupukki.app", "perenoel.app": "Père Noël.app",
	"jultomten.app": "Jultomten.app", "julemanden.app": "Julemanden.app",
	"kaledusenelis.app": "Kalėdų Senelis.app", "salavecis.app": "Salavecis.app",
	"babbonatale.chat": "BabboNatale.chat", "llamapapanoel.chat": "LlamaPapaNoel.chat",
	"papainoel.chat": "PapaiNoel.chat", "painatal.chat": "PaiNatal.chat", "weihnachtsmann.chat": "Weihnachtsmann.chat",
}

func (s *Server) webManifest(w http.ResponseWriter, r *http.Request) {
	host := hostOf(r)
	brand := s.Cfg.Sites.BrandFor(host)
	lang := s.Cfg.Sites.Language(host)
	name := brand.Wordmark
	h := strings.TrimPrefix(host, "www.")
	if n, ok := nativeApps[h]; ok && (name == host || name == h || name == "") {
		name = n // host known, but no brand configured for it
	}
	short := name
	if i := strings.Index(short, "."); i > 0 && !strings.Contains(short, " ") {
		short = short[:i] // "Jõuluvana.tv" -> "Jõuluvana", "Jultomten.app" -> "Jultomten"
	}
	if strings.HasPrefix(name, "Talk to Santa") {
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

// installCopy is the install-link text for languages whose copy does not define
// it (the added native languages load their copy from locale files). et/en/ru
// come from the dictionary.
func installCopy(lang string) (app, ios, close string) {
	switch lang {
	case "fi":
		return "Asenna sovellus", "Napauta Jaa ja sitten ”Lisää Koti-valikkoon”", "Sulje"
	case "fr":
		return "Installer l’appli", "Touche Partager, puis « Sur l’écran d’accueil »", "Fermer"
	case "sv":
		return "Installera appen", "Tryck på Dela, sedan ”Lägg till på hemskärmen”", "Stäng"
	case "da":
		return "Installer appen", "Tryk på Del, og derefter ”Føj til hjemmeskærm”", "Luk"
	case "lt":
		return "Įdiegti programėlę", "Paliesk Bendrinti, tada „Į pradžios ekraną“", "Uždaryti"
	case "lv":
		return "Instalēt lietotni", "Pieskaries Kopīgot, tad „Pievienot sākuma ekrānam“", "Aizvērt"
	case "it":
		return "Installa l’app", "Tocca Condividi, poi “Aggiungi alla schermata Home”", "Chiudi"
	case "es":
		return "Instalar la app", "Toca Compartir y luego “Añadir a pantalla de inicio”", "Cerrar"
	case "pt":
		return "Instalar a app", "Toca em Partilhar e depois em “Adicionar ao ecrã principal”", "Fechar"
	case "de":
		return "App installieren", "Tippe auf Teilen, dann auf „Zum Home-Bildschirm“", "Schließen"
	case "ru":
		return "Установить приложение", "Нажми «Поделиться», затем «На экран „Домой“»", "Закрыть"
	case "en":
		return "Install the app", "Tap Share, then “Add to Home Screen”", "Close"
	}
	return "Paigalda äpp", "Puuduta Jaga, siis „Lisa avakuvale“", "Sulge"
}
