package web

import (
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

var tagRe = regexp.MustCompile(`<[^>]*>`)

func footerOf(page string) string {
	i := strings.Index(page, "<footer")
	if i < 0 {
		return ""
	}
	j := strings.Index(page[i:], "</footer>")
	return page[i : i+j]
}

func TestLoggedOutLandingHasFullFooter(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	want := map[string][]string{
		"et": {"Töötab Mistral AI toel – Euroopa suveräänse jõuluvana jõud", "Hääl: Jutusta", "Kasutustingimused", "Privaatsuspoliitika", "Küpsiste poliitika", "Sõsarkanal: Tehisaru.tv"},
		"en": {"Powered by Mistral AI – powering European Sovereign Santa", "Voice: Jutusta", "Sister channel: Tehisaru.tv"},
		"ru": {"Работает на Mistral AI", "Голос: Jutusta", "Сестринский канал: Tehisaru.tv"},
	}
	for _, host := range []string{"jouluvana.tv", "santa.example"} {
		for _, lang := range []string{"et", "en", "ru"} {
			page := get(t, ts, host, "/"+lang+"/")
			f := footerOf(page)
			if f == "" {
				t.Fatalf("%s /%s/: no footer", host, lang)
			}
			for _, a := range []string{
				`<a href="https://mistral.ai" target="_blank" rel="noopener">Mistral AI</a>`,
				`<a href="https://predictivelabs.ee" target="_blank" rel="noopener">Predictive Labs OÜ</a>`,
			} {
				if !strings.Contains(f, a) {
					t.Errorf("%s /%s/: footer lacks link %s", host, lang, a)
				}
			}
			text := tagRe.ReplaceAllString(f, "")
			for _, w := range want[lang] {
				if !strings.Contains(text, w) {
					t.Errorf("%s /%s/: footer lacks %q", host, lang, w)
				}
			}
			for _, s := range []string{"terms", "privacy", "cookies"} {
				if !strings.Contains(f, "href=\"/"+lang+"/"+s+"\"") {
					t.Errorf("%s /%s/: footer lacks /%s/%s", host, lang, lang, s)
				}
			}
			if !strings.Contains(f, "Predictive Labs OÜ") || !strings.Contains(f, "jutusta.ee") {
				t.Errorf("%s /%s/: footer lacks company or Jutusta link", host, lang)
			}
			if strings.Contains(strings.ToLower(page[:strings.Index(page, "<footer")]), "tehisaru.tv") {
				t.Errorf("%s /%s/: Tehisaru outside the footer", host, lang)
			}
		}
	}
}

func TestAdultCallerAgeAccepted(t *testing.T) {
	ts := newTest(t)
	defer ts.Close()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	base, h, pw := ts.URL, "jouluvana.tv", "correcthorsebattery"
	csrf := csrfOfPage(t, client, base+"/et/account/register", h)
	post(t, client, base+"/et/account/register", h, url.Values{"csrf": {csrf}, "email": {"demo-adult@example.com"}, "password": {pw}, "password2": {pw}})
	dash := getFollow(t, client, base+"/et/parents", h)
	for _, l := range []string{"et", "en", "ru"} {
		form := getFollow(t, client, base+"/"+l+"/parents", h)
		if !strings.Contains(form, "max=\"120\"") || strings.Contains(form, "max=\"14\"") {
			t.Errorf("%s add form: age max is not 120", l)
		}
	}
	// adding a caller aged 40 succeeds
	post(t, client, base+"/et/parents/child", h, url.Values{"csrf": {csrfOf(t, dash)}, "name": {"Demo"}, "age": {"40"}, "language": {"et"}, "consent": {"yes"}})
	kids := getFollow(t, client, base+"/et/parents", h)
	if !strings.Contains(kids, "40 · et") {
		t.Fatal("caller aged 40 was not saved")
	}
	id := between(kids, "/et/parents/child/", "\"")
	edit := getFollow(t, client, base+"/et/parents/child/"+id, h)
	if !strings.Contains(edit, "max=\"120\"") || strings.Contains(edit, "max=\"14\"") {
		t.Error("edit form: age max is not 120")
	}
	// editing to 75 succeeds
	post(t, client, base+"/et/parents/child/"+id+"/edit", h, url.Values{"csrf": {csrfOf(t, edit)}, "name": {"Demo"}, "age": {"75"}, "language": {"et"}})
	if kids = getFollow(t, client, base+"/et/parents", h); !strings.Contains(kids, "75 · et") {
		t.Fatal("edit to age 75 was not saved")
	}
	// out-of-range ages are still refused
	for _, bad := range []string{"0", "121", "abc"} {
		code, _ := rawStatus(t, http.MethodPost, base+"/et/parents/child", h, jar, url.Values{"csrf": {csrfOf(t, kids)}, "name": {"Demo"}, "age": {bad}, "language": {"et"}, "consent": {"yes"}})
		if code < 300 {
			t.Errorf("add with age %q → %d, want refusal", bad, code)
		}
	}
	if code, _ := rawStatus(t, http.MethodPost, base+"/et/parents/child/"+id+"/edit", h, jar, url.Values{"csrf": {csrfOf(t, kids)}, "name": {"Demo"}, "age": {"121"}, "language": {"et"}}); code != http.StatusBadRequest {
		t.Errorf("edit with age 121 → %d, want 400", code)
	}
	if kids = getFollow(t, client, base+"/et/parents", h); strings.Count(kids, "/et/parents/child/") != 1 || !strings.Contains(kids, "75 · et") {
		t.Fatal("refused ages changed the saved callers")
	}
	// logged-in child home and call screen still have no sister link
	if home := getFollow(t, client, base+"/et/", h); strings.Contains(home, "tehisaru.tv") {
		t.Fatal("sister-channel link on the logged-in child home")
	}
	if cp := getFollow(t, client, base+"/et/call/"+id, h); strings.Contains(cp, "tehisaru.tv") {
		t.Fatal("sister-channel link on the call screen")
	}
}
