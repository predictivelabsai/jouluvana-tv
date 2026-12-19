package web

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/i18n"
	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
)

func TestInfoPagesAllLanguagesAndRedirects(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()

	// Root redirects resolve to host default language.
	for _, slug := range []string{"/about", "/evals", "/methodology"} {
		code, loc := rawStatus(t, http.MethodGet, ts.URL+slug, "jouluvana.tv", nil, nil)
		if code != http.StatusFound || loc != "/et"+slug {
			t.Errorf("GET %s on jouluvana.tv -> %d %q, want 302 /et%s", slug, code, loc, slug)
		}
		code, loc = rawStatus(t, http.MethodGet, ts.URL+slug, "talktosanta.tv", nil, nil)
		if code != http.StatusFound || loc != "/en"+slug {
			t.Errorf("GET %s on talktosanta.tv -> %d %q, want 302 /en%s", slug, code, loc, slug)
		}
	}

	// All 13 languages return 200 OK with localized hamburger menu links and expected content.
	for _, lang := range langs.All {
		d := i18n.Get("intl", lang)
		if d.NavAbout == "" || d.NavEvals == "" || d.NavMethodology == "" {
			t.Fatalf("%s missing localized NavAbout/NavEvals/NavMethodology", lang)
		}

		about := get(t, ts, "talktosanta.tv", "/"+lang+"/about")
		for _, want := range []string{
			"https://mistral.ai",
			"https://predictivelabs.ee",
			"https://github.com/predictivelabsai/jouluvana-tv",
			"href=\"/" + lang + "/evals\"",
			"href=\"/" + lang + "/methodology\"",
			"mistral-large-2512",
			"Large 3",
			"mistral-moderation-2603",
			d.NavAbout, d.NavEvals, d.NavMethodology,
		} {
			if !strings.Contains(about, want) {
				t.Errorf("/%s/about missing %q", lang, want)
			}
		}

		evals := get(t, ts, "talktosanta.tv", "/"+lang+"/evals")
		for _, want := range []string{
			"mistral-small-latest",
			"mistral-small-2603",
			"mistral-large-2512",
			"/static/vendor/plotly-basic.min.js",
			"/static/evals-charts.js",
			"id=\"eval-data\"",
			"id=\"chart-lang-accuracy\"",
			"id=\"chart-et-models\"",
			"Estonian",
		} {
			if !strings.Contains(evals, want) {
				t.Errorf("/%s/evals missing %q", lang, want)
			}
		}

		meth := get(t, ts, "talktosanta.tv", "/"+lang+"/methodology")
		for _, want := range []string{
			"/static/vendor/mermaid.min.js",
			"/static/methodology-mermaid.js",
			"<pre class=\"mermaid\">",
			"Jutusta",
			"HeyGen LiveAvatar",
			"Mistral AI",
			"mistral-large-2512",
			"Large 3",
			"mistral-moderation-2603",
			"https://github.com/predictivelabsai/jouluvana-tv",
			"Safety, always:",
		} {
			if !strings.Contains(meth, want) {
				t.Errorf("/%s/methodology missing %q", lang, want)
			}
		}
	}
}

func TestChildCallScreenExcludesInfoNav(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	base, h, pw := ts.URL, "jouluvana.tv", "correcthorsebattery"

	// Logged-out landing page shows About/Evals/Methodology in hamburger menu.
	landing := get(t, ts, h, "/et/")
	for _, slug := range []string{"/et/about", "/et/evals", "/et/methodology"} {
		if !strings.Contains(landing, "href=\""+slug+"\"") {
			t.Errorf("logged-out landing missing %s in hamburger menu", slug)
		}
	}

	// Register parent and add child.
	csrf := csrfOfPage(t, client, base+"/et/account/register", h)
	post(t, client, base+"/et/account/register", h, url.Values{
		"csrf": {csrf}, "email": {"kid-nav-check@example.com"}, "password": {pw}, "password2": {pw},
	})
	post(t, client, base+"/et/parents/child", h, url.Values{
		"csrf": {csrfOfPage(t, client, base+"/et/parents", h)},
		"name": {"Mia"}, "age": {"7"}, "language": {"et"}, "consent": {"yes"},
	})
	kids := getFollow(t, client, base+"/et/parents", h)
	id := between(kids, "/et/parents/child/", "\"")

	// Logged-in child home and child call screen must NOT expose About/Evals/Methodology links.
	for _, p := range []string{"/et/", "/et/call/" + id} {
		page := getFollow(t, client, base+p, h)
		for _, bad := range []string{"href=\"/et/about\"", "href=\"/et/evals\"", "href=\"/et/methodology\""} {
			if strings.Contains(page, bad) {
				t.Errorf("child screen %s must not contain %s", p, bad)
			}
		}
	}
}
