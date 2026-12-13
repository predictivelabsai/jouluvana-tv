package web

import (
	"bytes"
	"embed"
	"html/template"
	"net/http"
	"strings"

	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

// Legal pages: terms, privacy policy and cookie policy of Predictive Labs OÜ,
// one Markdown file per page and language in legal/. The text is ours and
// trusted, so raw HTML (the <code> cookie names) is allowed.
//
//go:embed legal/*.md
var legalFS embed.FS

var legalMD = goldmark.New(
	goldmark.WithExtensions(extension.Table, extension.Linkify),
	goldmark.WithRendererOptions(html.WithUnsafe()),
)

type legalDoc struct {
	Slug  string
	Title map[string]string
}

// legalDocs is the menu and footer order.
var legalDocs = []legalDoc{
	{"terms", map[string]string{"et": "Kasutustingimused", "en": "Terms and conditions", "ru": "Условия использования"}},
	{"privacy", map[string]string{"et": "Privaatsuspoliitika", "en": "Privacy policy", "ru": "Политика конфиденциальности"}},
	{"cookies", map[string]string{"et": "Küpsiste poliitika", "en": "Cookie policy", "ru": "Политика cookie"}},
}

var legalKicker = map[string]string{"et": "Õigusinfo", "en": "Legal", "ru": "Правовая информация"}

func legalTitle(d legalDoc, lang string) string {
	if t, ok := santa.Text(lang, "legal_"+d.Slug, "", ""); ok {
		return t
	}
	if t, ok := d.Title[lang]; ok {
		return t
	}
	return d.Title["en"]
}

// legalLinks are the links in the menu and the footer.
func legalLinks(lang, rest string) []navLink {
	out := make([]navLink, 0, len(legalDocs))
	for _, d := range legalDocs {
		p := "/" + d.Slug
		out = append(out, navLink{Href: langPath(lang, p), Label: legalTitle(d, lang), Current: rest == p})
	}
	return out
}

func renderLegal(slug, lang string) (template.HTML, bool) {
	raw, err := legalFS.ReadFile("legal/" + slug + "." + lang + ".md")
	if err != nil {
		return "", false
	}
	var buf bytes.Buffer
	if err := legalMD.Convert(raw, &buf); err != nil {
		return "", false
	}
	// Wide tables scroll inside their own box on phones.
	out := strings.ReplaceAll(buf.String(), "<table>", "<div class=\"tw\"><table>")
	out = strings.ReplaceAll(out, "</table>", "</table></div>")
	return template.HTML(out), true
}

func (s *Server) legal(w http.ResponseWriter, r *http.Request, v *view, slug string) {
	if r.Method != http.MethodGet {
		http.Error(w, "method", http.StatusMethodNotAllowed)
		return
	}
	var doc legalDoc
	for _, d := range legalDocs {
		if d.Slug == slug {
			doc = d
		}
	}
	body, ok := renderLegal(slug, v.Lang)
	if !ok || doc.Slug == "" {
		w.WriteHeader(http.StatusNotFound)
		s.render(w, r, "missing", v)
		return
	}
	title := legalTitle(doc, v.Lang)
	v.LegalTitle = title
	v.LegalKicker = legalKicker[v.Lang]
	if t, ok := santa.Text(v.Lang, "legal_kicker", "", ""); ok {
		v.LegalKicker = t
	}
	v.LegalHTML = body
	v.OGTitle = v.Wordmark + " — " + title
	s.render(w, r, "legal", v)
}
