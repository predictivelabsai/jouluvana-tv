package web

import (
	"fmt"
	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
	"net/http"
	"strings"
)

func (s *Server) robots(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /admin\nSitemap: %s\n", s.canonical(r, "/sitemap.xml"))
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	host := hostOf(r)
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`+"\n")
	fmt.Fprint(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`+"\n")
	pages := []string{"", "/story", "/korvatunturi", "/helpers", "/letter", "/traditions", "/faq", "/about", "/evals", "/methodology", "/privacy", "/terms", "/cookies"}
	for _, page := range pages {
		for _, lang := range langs.All {
			fmt.Fprintf(w, "<url><loc>%s</loc></url>\n", xmlEscape(s.canonical(r, langPath(lang, page))))
		}
	}
	fmt.Fprint(w, "</urlset>\n")
	_ = host
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	return strings.ReplaceAll(s, ">", "&gt;")
}

func (s *Server) canonical(r *http.Request, path string) string {
	host := hostOf(r)
	if s.Cfg.Sites.Trusted(host) {
		ch := s.Cfg.Sites.CanonicalHost(host)
		return s.scheme(r, ch) + "://" + ch + path
	}
	return strings.TrimRight(s.Cfg.BaseURL, "/") + path
}

func (s *Server) abs(r *http.Request, path string) string {
	host := hostOf(r)
	if s.Cfg.Sites.Trusted(host) {
		return s.scheme(r, host) + "://" + host + path
	}
	return strings.TrimRight(s.Cfg.BaseURL, "/") + path
}

func (s *Server) scheme(r *http.Request, host string) string {
	if p := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); p == "http" || p == "https" {
		return p
	}
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return "http"
	}
	return "https"
}
