package config

import "testing"

func TestHostLanguageAndBrand(t *testing.T) {
	t.Setenv("DOMAIN_DEFAULT_LANG", "jouluvana.tv:et,santa.example:en")
	t.Setenv("DOMAIN_BRANDS", "jouluvana.tv:ee:Jõuluvana.tv,santa.example:intl:Talk to Santa")
	t.Setenv("PUBLIC_HOSTS", "jouluvana.tv,santa.example")
	c := Load()
	if c.Sites.Language("jouluvana.tv") != "et" || c.Sites.Language("www.jouluvana.tv") != "et" {
		t.Fatalf("ee langs %#v", c.Sites.Lang)
	}
	if c.Sites.Language("santa.example") != "en" || c.Sites.Language("WWW.santa.example") != "en" {
		t.Fatalf("intl langs %#v", c.Sites.Lang)
	}
	if c.Sites.Language("localhost") != "et" || c.Sites.Language("127.0.0.1:5032") != "et" {
		t.Fatal("localhost")
	}
	if c.Sites.Language("unknown.example") != "en" {
		t.Fatal("fallback")
	}
	b := c.Sites.BrandFor("santa.example")
	if b.Profile != "intl" || b.Wordmark != "Talk to Santa" {
		t.Fatalf("%+v", b)
	}
	if c.Sites.BrandFor("localhost").Wordmark != "Jõuluvana.tv" {
		t.Fatal(c.Sites.BrandFor("localhost"))
	}
	if c.Sites.CanonicalHost("www.jouluvana.tv") != "jouluvana.tv" {
		t.Fatal(c.Sites.CanonicalHost("www.jouluvana.tv"))
	}
	if !c.Sites.Trusted("jouluvana.tv") || c.Sites.Trusted("evil.example") {
		t.Fatal("trust")
	}
}

func TestCookieWinsOverHostIsHTTP(t *testing.T) {
	// Language override lives in the HTTP layer. This only checks the host default stays put.
	t.Setenv("DOMAIN_DEFAULT_LANG", "jouluvana.tv:et")
	t.Setenv("LANG_FALLBACK", "en")
	c := Load()
	if c.Sites.Language("jouluvana.tv") != "et" {
		t.Fatal(c.Sites.Language("jouluvana.tv"))
	}
}
