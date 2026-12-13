package config

import (
	"strings"

	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
)

// Brand is how one host presents itself. Profile is "ee" or "intl".
type Brand struct {
	Profile  string
	Wordmark string
}

// Sites maps request hosts to a default language and a brand.
// The international hostname is not built in; it comes from the environment.
type Sites struct {
	Fallback string
	Lang     map[string]string
	Brands   map[string]Brand
	Public   map[string]bool
	// Home is each language's own domain (LANG_HOME, e.g. fi:joulupukki.app). The language menu sends a
	// visitor on a public host to that domain. No entry means: switch by path on the same host.
	Home map[string]string
}

func loadSites() Sites {
	fallback := env("LANG_FALLBACK", "en")
	if !langs.Valid(fallback) {
		fallback = "en"
	}
	lang := parseLangSpec(osGetenv("DOMAIN_DEFAULT_LANG"))
	if len(lang) == 0 {
		lang["jouluvana.tv"] = "et"
		lang["www.jouluvana.tv"] = "et"
	}
	brands := parseBrandSpec(osGetenv("DOMAIN_BRANDS"))
	if len(brands) == 0 {
		brands["jouluvana.tv"] = Brand{Profile: "ee", Wordmark: "Jõuluvana.tv"}
		brands["www.jouluvana.tv"] = Brand{Profile: "ee", Wordmark: "Jõuluvana.tv"}
	}
	aliasTwin(lang, brands)
	public := map[string]bool{}
	spec := strings.TrimSpace(osGetenv("PUBLIC_HOSTS"))
	if spec == "" {
		for host := range lang {
			public[host] = true
		}
		for host := range brands {
			public[host] = true
		}
		public["jouluvana.tv"] = true
		public["www.jouluvana.tv"] = true
	} else {
		for _, host := range splitList(spec) {
			public[normalizeHost(host)] = true
		}
	}
	return Sites{Fallback: fallback, Lang: lang, Brands: brands, Public: public, Home: parseHomeSpec(osGetenv("LANG_HOME"))}
}

func osGetenv(k string) string { return env(k, "") }

func parseLangSpec(spec string) map[string]string {
	out := map[string]string{}
	for _, item := range splitList(spec) {
		host, lang, ok := strings.Cut(item, ":")
		if !ok {
			continue
		}
		host = normalizeHost(host)
		lang = strings.TrimSpace(lang)
		if host == "" || !langs.Valid(lang) {
			continue
		}
		out[host] = lang
	}
	return out
}

func parseBrandSpec(spec string) map[string]Brand {
	out := map[string]Brand{}
	for _, item := range splitList(spec) {
		host, rest, ok := strings.Cut(item, ":")
		if !ok {
			continue
		}
		profile, word, ok := strings.Cut(rest, ":")
		if !ok {
			continue
		}
		host = normalizeHost(host)
		profile = strings.TrimSpace(profile)
		word = strings.TrimSpace(word)
		if host == "" || word == "" {
			continue
		}
		if profile != "intl" {
			profile = "ee"
		}
		out[host] = Brand{Profile: profile, Wordmark: word}
	}
	return out
}

func aliasTwin(lang map[string]string, brands map[string]Brand) {
	for host, langCode := range copyLang(lang) {
		twin := twinHost(host)
		if twin != "" && lang[twin] == "" {
			lang[twin] = langCode
		}
	}
	for host, brand := range copyBrands(brands) {
		twin := twinHost(host)
		if twin != "" {
			if _, ok := brands[twin]; !ok {
				brands[twin] = brand
			}
		}
	}
}

func copyLang(in map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

func copyBrands(in map[string]Brand) map[string]Brand {
	out := map[string]Brand{}
	for k, v := range in {
		out[k] = v
	}
	return out
}

func twinHost(host string) string {
	if strings.HasPrefix(host, "www.") {
		return strings.TrimPrefix(host, "www.")
	}
	if host == "" || strings.Contains(host, ":") {
		return ""
	}
	return "www." + host
}

func splitList(spec string) []string {
	if strings.TrimSpace(spec) == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func normalizeHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	host = strings.TrimPrefix(host, "[")
	host = strings.TrimSuffix(host, "]")
	if host == "" {
		return ""
	}
	if h, _, ok := strings.Cut(host, ":"); ok && !strings.Contains(host, "::") {
		return h
	}
	return host
}

// Language is the default language for a host.
// An explicit cookie or ?lang= is applied by the HTTP layer and wins over this.
// localhost uses Estonian unless the env lists it. Any other unknown host uses the fallback (en).
func (s Sites) Language(host string) string {
	host = normalizeHost(host)
	if lang, ok := s.Lang[host]; ok {
		return lang
	}
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return "et"
	}
	if langs.Valid(s.Fallback) {
		return s.Fallback
	}
	return "en"
}

// BrandFor returns the wordmark and copy profile for a host.
func (s Sites) BrandFor(host string) Brand {
	host = normalizeHost(host)
	if b, ok := s.Brands[host]; ok && b.Wordmark != "" {
		return b
	}
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "" {
		return Brand{Profile: "ee", Wordmark: "Jõuluvana.tv"}
	}
	return Brand{Profile: "intl", Wordmark: host}
}

// Trusted reports whether absolute links may use this host.
func (s Sites) Trusted(host string) bool {
	host = normalizeHost(host)
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		return true
	}
	if s.Public[host] {
		return true
	}
	if _, ok := s.Lang[host]; ok {
		return true
	}
	_, ok := s.Brands[host]
	return ok
}

// IsPublic reports whether the host is listed for canonical URLs and the sitemap.
func (s Sites) IsPublic(host string) bool {
	return s.Public[normalizeHost(host)]
}

// CanonicalHost prefers the apex when both apex and www are public.
func (s Sites) CanonicalHost(host string) string {
	host = normalizeHost(host)
	apex := strings.TrimPrefix(host, "www.")
	if s.Public[apex] {
		return apex
	}
	if s.Public[host] {
		return host
	}
	if s.Public["www."+apex] {
		return "www." + apex
	}
	return host
}

// parseHomeSpec reads LANG_HOME: "lang:host,lang:host". Unknown languages are skipped.
func parseHomeSpec(spec string) map[string]string {
	out := map[string]string{}
	for _, item := range splitList(spec) {
		lang, host, ok := strings.Cut(item, ":")
		if !ok {
			continue
		}
		lang = strings.TrimSpace(lang)
		host = normalizeHost(host)
		if host == "" || !langs.Valid(lang) {
			continue
		}
		out[lang] = host
	}
	return out
}

// HomeHost is the language's own domain, or "" when it has none (ru, or not configured yet).
func (s Sites) HomeHost(lang string) string { return s.Home[lang] }
