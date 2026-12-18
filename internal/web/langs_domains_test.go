package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/call"
	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/gifts"
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func newMultiDomain(t *testing.T) *Server {
	t.Helper()
	t.Setenv("DOMAIN_DEFAULT_LANG", "jouluvana.tv:et,jouluvana.app:et,talktosanta.tv:en,joulupukki.app:fi,perenoel.app:fr,jultomten.app:sv,julemanden.app:da,kaledusenelis.app:lt,salavecis.app:lv,babbonatale.chat:it,llamapapanoel.chat:es,papainoel.chat:pt,painatal.chat:pt,weihnachtsmann.chat:de,stg.example:et")
	t.Setenv("DOMAIN_BRANDS", "jouluvana.tv:ee:Jõuluvana.tv,jouluvana.app:ee:Jõuluvana.tv,talktosanta.tv:intl:Talk to Santa,joulupukki.app:intl:Joulupukki.app,perenoel.app:intl:PèreNoël.app")
	t.Setenv("PUBLIC_HOSTS", "jouluvana.tv,www.jouluvana.tv,jouluvana.app,talktosanta.tv,joulupukki.app,perenoel.app,jultomten.app,julemanden.app,kaledusenelis.app,salavecis.app,babbonatale.chat,www.babbonatale.chat,llamapapanoel.chat,papainoel.chat,painatal.chat,weihnachtsmann.chat")
	t.Setenv("LANG_HOME", "et:jouluvana.tv,en:talktosanta.tv,fi:joulupukki.app,fr:perenoel.app,sv:jultomten.app,da:julemanden.app,lt:kaledusenelis.app,lv:salavecis.app,it:babbonatale.chat,es:llamapapanoel.chat,pt:papainoel.chat,de:weihnachtsmann.chat")
	t.Setenv("LIVEAVATAR_SANDBOX", "1")
	cfg := config.Load()
	cfg.DataDir = t.TempDir()
	cfg.BaseURL = "http://127.0.0.1"
	st, err := store.Open("", cfg.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	srv, err := New(st, cfg, call.New(st, cfg, santa.Brain{}, gifts.New(cfg.GiftProvider, cfg.GiftTemplate), nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	return srv
}

func TestNativeDomainRoots(t *testing.T) {
	srv := newMultiDomain(t)
	ts := httpTest(srv)
	defer ts.Close()
	for host, loc := range map[string]string{
		"joulupukki.app": "/fi/", "perenoel.app": "/fr/", "jultomten.app": "/sv/", "julemanden.app": "/da/",
		"kaledusenelis.app": "/lt/", "salavecis.app": "/lv/", "jouluvana.app": "/et/", "www.joulupukki.app": "/fi/",
		"jouluvana.tv": "/et/", "talktosanta.tv": "/en/",
		"babbonatale.chat": "/it/", "www.babbonatale.chat": "/it/", "llamapapanoel.chat": "/es/", "papainoel.chat": "/pt/",
		"painatal.chat": "/pt/", "www.painatal.chat": "/pt/", "weihnachtsmann.chat": "/de/",
	} {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/", nil)
		req.Host = host
		req.Header.Set("Accept-Language", "ru")
		req.AddCookie(&http.Cookie{Name: "jv_lang", Value: "ru"})
		res, err := redirectStop().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.Header.Get("Location") != loc {
			t.Errorf("%s / -> %q, want %q", host, res.Header.Get("Location"), loc)
		}
	}
}

func TestMenuSwitchesToNativeDomain(t *testing.T) {
	srv := newMultiDomain(t)
	ts := httpTest(srv)
	defer ts.Close()
	page := get(t, ts, "jouluvana.tv", "/et/faq")
	for _, want := range []string{
		`href="https://joulupukki.app/fi/faq"`, `href="https://perenoel.app/fr/faq"`, `href="https://jultomten.app/sv/faq"`,
		`href="https://julemanden.app/da/faq"`, `href="https://kaledusenelis.app/lt/faq"`, `href="https://salavecis.app/lv/faq"`,
		`href="https://babbonatale.chat/it/faq"`, `href="https://llamapapanoel.chat/es/faq"`, `href="https://papainoel.chat/pt/faq"`, `href="https://weihnachtsmann.chat/de/faq"`,
		`href="https://talktosanta.tv/en/faq"`, `href="/ru/faq"`, `href="/et/faq"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("jouluvana.tv menu lacks %s", want)
		}
	}
	// jouluvana.app is also Estonian: its Estonian link stays on the same host by path? No: the
	// Estonian home is jouluvana.tv, so the menu goes there.
	if p := get(t, ts, "jouluvana.app", "/et/"); !strings.Contains(p, `href="https://jouluvana.tv/et/"`) {
		t.Errorf("jouluvana.app: Estonian link should go to jouluvana.tv")
	}
	// /xx/ paths keep working on every domain as a backup.
	for _, path := range []string{"/fi/", "/fr/", "/sv/", "/da/", "/lt/", "/lv/", "/it/", "/es/", "/pt/", "/de/", "/ru/", "/en/"} {
		p := get(t, ts, "jouluvana.tv", path)
		if !strings.Contains(p, `<html lang="`+strings.Trim(path, "/")+`"`) {
			t.Errorf("jouluvana.tv%s: wrong html lang", path)
		}
	}
	// A host that is not public (staging, preview, localhost) switches by path only.
	if p := get(t, ts, "stg.example", "/et/"); strings.Contains(p, "https://joulupukki.app") || !strings.Contains(p, `href="/fi/"`) {
		t.Errorf("non-public host must switch by path")
	}
	// Canonical points at the language's own domain.
	if p := get(t, ts, "jouluvana.tv", "/fi/"); !strings.Contains(p, `<link rel="canonical" href="https://joulupukki.app/fi/"`) {
		t.Errorf("canonical of /fi/ should be joulupukki.app")
	}
}

func TestExtraLanguagesRender(t *testing.T) {
	srv := newMultiDomain(t)
	ts := httpTest(srv)
	defer ts.Close()
	for _, lang := range []string{"fi", "fr", "sv", "da", "lt", "lv", "it", "es", "pt", "de"} {
		for _, path := range []string{"/", "/faq", "/terms", "/privacy", "/cookies", "/parents", "/account/login"} {
			p := get(t, ts, "joulupukki.app", "/"+lang+path)
			if strings.Contains(p, "Powered by Mistral AI") && lang != "en" {
				t.Errorf("/%s%s: English footer left", lang, path)
			}
			if !strings.Contains(p, `<a href="https://mistral.ai" target="_blank" rel="noopener">Mistral AI</a>`) {
				t.Errorf("/%s%s: footer lacks Mistral AI link", lang, path)
			}
		}
	}
}

func TestExtraSantaLines(t *testing.T) {
	for _, lang := range []string{"fi", "fr", "sv", "da", "lt", "lv", "it", "es", "pt", "de"} {
		for _, k := range []string{"opening", "care_self_first", "care_abuse_first", "personal_1", "stay_1", "flag_distress", "legal_terms"} {
			if _, ok := santa.Text(lang, k, "Aino", ""); !ok {
				t.Errorf("%s: missing line %s", lang, k)
			}
		}
	}
}

func httpTest(s *Server) *httptest.Server { return httptest.NewServer(s.Handler()) }
