// Package langs is the one list of site languages.
package langs

// All is every site language, in menu order. et, ru and en are the original three;
// fi, fr, sv, da, lt and lv each have their own native domain (see LANG_HOME).
var All = []string{"et", "en", "fi", "sv", "da", "fr", "lt", "lv", "it", "es", "pt", "de", "ru"}

var native = map[string]string{
	"et": "Eesti", "ru": "Русский", "en": "English", "fi": "Suomi", "fr": "Français",
	"sv": "Svenska", "da": "Dansk", "lt": "Lietuvių", "lv": "Latviešu",
	"it": "Italiano", "es": "Español", "pt": "Português", "de": "Deutsch",
}

var english = map[string]string{
	"et": "Estonian", "ru": "Russian", "en": "English", "fi": "Finnish", "fr": "French",
	"sv": "Swedish", "da": "Danish", "lt": "Lithuanian", "lv": "Latvian",
	"it": "Italian", "es": "Spanish", "pt": "Portuguese", "de": "German",
}

var ogLocale = map[string]string{
	"ru": "ru_RU", "fi": "fi_FI", "fr": "fr_FR", "sv": "sv_SE", "da": "da_DK", "lt": "lt_LT", "lv": "lv_LV", "it": "it_IT", "es": "es_ES", "pt": "pt_PT", "de": "de_DE",
}

// Valid reports whether code is a site language.
func Valid(code string) bool { _, ok := native[code]; return ok }

// Extra reports whether code is one of the languages added after et/ru/en.
// Their copy comes from embedded locale files and their calls use LiveAvatar FULL mode.
func Extra(code string) bool {
	switch code {
	case "fi", "fr", "sv", "da", "lt", "lv", "it", "es", "pt", "de":
		return true
	}
	return false
}

// Native is the language's own name for the menu.
func Native(code string) string { return native[code] }

// English is the language's English name (for model prompts).
func English(code string) string { return english[code] }

// OGLocale is the Open Graph locale for the extra languages and ru ("" for et/en, decided by profile).
func OGLocale(code string) string { return ogLocale[code] }

// LiveAvatarCode is the FULL-mode language code. LiveAvatar has no Lithuanian or Latvian
// (GET /v1/languages, 13 Dec 2026), so those two use its "multi" (auto-detect) mode.
func LiveAvatarCode(code string) string {
	switch code {
	case "lt", "lv":
		return "multi"
	}
	return code
}

// Link is one entry of the language menu.
type Link struct {
	Code, Label string
}

// Links is the language menu order with native labels.
func Links() []Link {
	out := make([]Link, 0, len(All))
	for _, c := range All {
		out = append(out, Link{Code: c, Label: native[c]})
	}
	return out
}
