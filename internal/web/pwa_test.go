package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func pwaGet(t *testing.T, tsURL, host, path string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, tsURL+path, nil)
	req.Host = host
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	buf := make([]byte, 0)
	b := make([]byte, 4096)
	for {
		n, err := res.Body.Read(b)
		buf = append(buf, b[:n]...)
		if err != nil {
			break
		}
	}
	return res, string(buf)
}

func TestManifestPerDomain(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	for _, c := range []struct{ host, name, short, start, lang string }{
		{"jouluvana.tv", "Jõuluvana.tv", "Jõuluvana", "/et/", "et"},
		{"santa.example", "Talk to Santa", "Talk to Santa", "/en/", "en"},
	} {
		res, body := pwaGet(t, ts.URL, c.host, "/manifest.webmanifest")
		if res.StatusCode != 200 || !strings.HasPrefix(res.Header.Get("Content-Type"), "application/manifest+json") {
			t.Fatalf("%s manifest: %d %s", c.host, res.StatusCode, res.Header.Get("Content-Type"))
		}
		var m manifest
		if err := json.Unmarshal([]byte(body), &m); err != nil {
			t.Fatal(err)
		}
		if m.Name != c.name || m.ShortName != c.short || m.StartURL != c.start || m.Lang != c.lang || m.Scope != "/" || m.Display != "standalone" {
			t.Errorf("%s manifest: %+v", c.host, m)
		}
		var has192, has512, mask bool
		for _, ic := range m.Icons {
			if ic.Sizes == "192x192" && ic.Purpose == "any" {
				has192 = true
			}
			if ic.Sizes == "512x512" && ic.Purpose == "any" {
				has512 = true
			}
			if ic.Purpose == "maskable" {
				mask = true
			}
			r2, _ := pwaGet(t, ts.URL, c.host, ic.Src)
			if r2.StatusCode != 200 {
				t.Errorf("icon %s: %d", ic.Src, r2.StatusCode)
			}
		}
		if !has192 || !has512 || !mask {
			t.Errorf("%s icons incomplete: %+v", c.host, m.Icons)
		}
	}
}

func TestServiceWorkerOnlyStatic(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	res, body := pwaGet(t, ts.URL, "jouluvana.tv", "/sw.js")
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Type"), "javascript") {
		t.Fatalf("sw: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if !strings.Contains(body, `url.pathname.indexOf("/static/") !== 0`) || !strings.Contains(body, "addEventListener(\"fetch\"") {
		t.Errorf("service worker does not limit itself to /static/: %s", body)
	}
}

func TestInstallLinkPlacement(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	for _, lang := range []string{"et", "en", "ru"} {
		page := get(t, ts, "jouluvana.tv", "/"+lang+"/")
		if !strings.Contains(page, `id="install"`) || !strings.Contains(page, `rel="manifest"`) || !strings.Contains(page, "apple-mobile-web-app-capable") {
			t.Errorf("/%s/: landing lacks install link or manifest tags", lang)
		}
	}
	if p := get(t, ts, "jouluvana.tv", "/et/parents"); !strings.Contains(p, `id="install"`) {
		t.Errorf("parents gate lacks install link")
	}
}
