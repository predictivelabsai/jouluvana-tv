package web

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestLegalPages(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	wantTitle := map[string]map[string]string{
		"terms":   {"et": "Kasutustingimused", "en": "Terms and conditions", "ru": "Условия использования"},
		"privacy": {"et": "Privaatsuspoliitika", "en": "Privacy policy", "ru": "Политика конфиденциальности"},
		"cookies": {"et": "Küpsiste poliitika", "en": "Cookie policy", "ru": "Политика cookie"},
	}
	for _, host := range []string{"jouluvana.tv", "santa.example"} {
		for slug, titles := range wantTitle {
			for lang, title := range titles {
				req, _ := http.NewRequest(http.MethodGet, ts.URL+"/"+lang+"/"+slug, nil)
				req.Host = host
				res, err := http.DefaultClient.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				b, _ := io.ReadAll(res.Body)
				res.Body.Close()
				page := string(b)
				if res.StatusCode != 200 {
					t.Fatalf("%s /%s/%s → %d", host, lang, slug, res.StatusCode)
				}
				if !strings.Contains(page, "<h1>"+title+"</h1>") {
					t.Fatalf("%s /%s/%s: title %q missing", host, lang, slug, title)
				}
				if !strings.Contains(page, "12061679") {
					t.Fatalf("%s /%s/%s: controller registry code missing", host, lang, slug)
				}
				if i := strings.Index(page, "<footer"); i < 0 || strings.Contains(strings.ToLower(page[:i]), "tehisaru.tv") {
					t.Fatalf("%s /%s/%s: Tehisaru must appear only in the footer", host, lang, slug)
				}
				// Menu and footer link to all three pages in this language.
				for other := range wantTitle {
					href := "/" + lang + "/" + other
					if strings.Count(page, "href=\""+href+"\"") < 2 {
						t.Fatalf("%s /%s/%s: link %s should be in menu and footer", host, lang, slug, href)
					}
				}
			}
		}
	}
}

func TestLegalCookiesListed(t *testing.T) {
	for _, lang := range []string{"et", "en", "ru"} {
		body, ok := renderLegal("cookies", lang)
		if !ok {
			t.Fatal(lang)
		}
		for _, name := range []string{"jv_session", "jv_unlock", "jv_csrf", "jv_lang", "jv_flash", "jv_gauth"} {
			if !strings.Contains(string(body), name) {
				t.Fatalf("%s: cookie %s not documented", lang, name)
			}
		}
	}
}

func TestLegalMissingPage(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	res, err := http.Get(ts.URL + "/en/terms/x")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
}
