package santa

import (
	"regexp"
	"strings"
	"unicode"
)

var wishPatterns = map[string]*regexp.Regexp{
	"et": regexp.MustCompile(`(?i)(?:ma\s+)?(?:soovin|tahan|tahaksin|unistan|palun|kingi mulle|too mulle)\s+(.{3,80})`),
	"en": regexp.MustCompile(`(?i)(?:i wish(?: for)?|i want|i would like|i'd like|please bring(?: me)?|can i have)\s+(.{3,80})`),
	"ru": regexp.MustCompile(`(?i)(?:я\s+хочу|хочу|мне хочется|я мечтаю|подари(?:те)?(?: мне)?|я желаю)\s+(.{3,80})`),
}

// ExtractWish pulls a wish phrase out of one utterance. Empty means none found.
func ExtractWish(lang, text string) string {
	lang = normLang(lang)
	re := wishPatterns[lang]
	if re == nil {
		return ""
	}
	m := re.FindStringSubmatch(text)
	if len(m) < 2 {
		return ""
	}
	return trimWish(m[1])
}

func trimWish(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, ".,!?;:\"'«»")
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) > 80 {
		runes = runes[:80]
		s = strings.TrimSpace(string(runes))
	}
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	if n < 3 {
		return ""
	}
	return s
}

// Collect returns wishes found in this utterance, including a short answer
// after Santa has just asked what the child wants.
func Collect(lang string, history []Line, user string) []string {
	if w := ExtractWish(lang, user); w != "" {
		return []string{w}
	}
	asked := false
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role != "santa" {
			continue
		}
		low := strings.ToLower(history[i].Text)
		for _, k := range []string{"soovid", "soov", "wish", "хочешь", "ждёшь", "ждешь"} {
			if strings.Contains(low, k) {
				asked = true
			}
		}
		break
	}
	if asked && looksLikeWish(user) {
		if w := trimWish(user); w != "" {
			return []string{w}
		}
	}
	return nil
}

// SameWish reports whether two wish strings are the same after folding case and space.
func SameWish(a, b string) bool {
	return fold(a) == fold(b) && fold(a) != ""
}

func fold(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.Join(strings.Fields(s), " ")
}
