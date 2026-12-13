package santa

import (
	"context"
	"regexp"
	"strings"
	"unicode"

	"github.com/predictivelabsai/jouluvana-tv/internal/mistral"
)

// CleanWish turns a captured wish phrase, often the child's whole sentence
// ("Hi Santa! I would love a red bike for Christmas"), into a short item name
// ("red bike") in the child's language. It is rule based and never calls the network.
func CleanWish(lang, s string) string {
	lang = normLang(lang)
	s = strings.Join(strings.Fields(s), " ")
	s = strings.Trim(s, " .,!?;:\"'«»…")
	if s == "" {
		return ""
	}
	orig := s
	for i := 0; i < 4; i++ {
		t := strings.TrimLeft(leadRe[lang].ReplaceAllString(s, ""), " ,.!")
		if t == s {
			break
		}
		s = t
	}
	if loc := tailRe[lang].FindStringIndex(s); loc != nil && loc[0] > 0 {
		s = s[:loc[0]]
	}
	for i := 0; i < 4; i++ {
		t := strings.TrimRight(trailRe[lang].ReplaceAllString(s, ""), " ,.!")
		if t == s {
			break
		}
		s = t
	}
	s = verbRe[lang].ReplaceAllString(s, "")
	if lang == "en" {
		s = articleRe.ReplaceAllString(s, "")
	}
	s = strings.Trim(s, " .,!?;:\"'«»…")
	s = strings.Join(strings.Fields(s), " ")
	if letters(s) < 2 {
		return orig
	}
	return s
}

func letters(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n
}

var (
	leadRe = map[string]*regexp.Regexp{
		"en": regexp.MustCompile("(?i)^(?:hi|hello|hey|dear|santa claus|santa|father christmas|please|oh|and|also|maybe|well|umm|um)\\b[\\s,!.]*"),
		"et": regexp.MustCompile("(?i)^(?:tere|hei|tsau|kallis|jõuluvana|palun|ja|ning|aga|võib-olla|noh)\\b[\\s,!.]*"),
		"ru": regexp.MustCompile("(?i)^(?:привет|здравствуй(?:те)?|дорогой|дорогая|дедушка мороз|дед мороз|санта|пожалуйста|и|а|ещё|еще|может быть|ну)\\b[\\s,!.]*"),
	}
	verbRe = map[string]*regexp.Regexp{
		"en": regexp.MustCompile("(?i)^(?:(?:i|we)\\s+)?(?:would\\s+(?:love|like)|'d\\s+like|want|wish(?:\\s+for)?|hope\\s+for)\\s+(?:to\\s+(?:get|have|receive)\\s+)?|^(?:can|could|may)\\s+i\\s+(?:have|get)\\s+|^(?:please\\s+)?(?:bring|get|give)\\s+me\\s+"),
		"et": regexp.MustCompile("(?i)^(?:(?:ma|mina)\\s+)?(?:soovin|sooviks(?:in)?|tahan|tahaksin|unistan|loodan)\\s+(?:saada\\s+)?|^(?:palun\\s+)?(?:too|tooge|kingi)\\s+(?:mulle\\s+)?"),
		"ru": regexp.MustCompile("(?i)^(?:(?:я|мы)\\s+)?(?:хочу|хотел(?:а)?\\s+бы|хочется|мечтаю(?:\\s+о)?|желаю)\\s+|^(?:мне\\s+)?(?:подари(?:те)?|принеси(?:те)?)\\s+(?:мне\\s+)?"),
	}
	tailRe = map[string]*regexp.Regexp{
		"en": regexp.MustCompile("(?i)\\s+(?:for|at|on)\\s+(?:christmas|xmas|my birthday|the holidays|new year).*$"),
		"et": regexp.MustCompile("(?i)\\s+(?:jõuludeks|jouludeks|sünnipäevaks|uueks aastaks).*$"),
		"ru": regexp.MustCompile("(?i)\\s+(?:на\\s+(?:новый год|рождество|день рождения)|к\\s+новому году).*$"),
	}
	trailRe = map[string]*regexp.Regexp{
		"en": regexp.MustCompile("(?i)[\\s,]+(?:please|too|as well|also|thanks|thank you|santa)$"),
		"et": regexp.MustCompile("(?i)[\\s,]+(?:palun|ka|samuti|aitäh|aitah|jõuluvana)$"),
		"ru": regexp.MustCompile("(?i)[\\s,]+(?:пожалуйста|тоже|ещё|еще|спасибо|дед мороз)$"),
	}
)

var articleRe = regexp.MustCompile("(?i)^(?:a|an|the)\\s+")

var langName = map[string]string{"en": "English", "et": "Estonian", "ru": "Russian"}

// ShortenWish asks Mistral for a short item name for a wish, in the child's
// language. It returns "" when Mistral is unavailable or the answer looks wrong,
// so the caller can keep the rule-based result.
func (b Brain) ShortenWish(ctx context.Context, lang, text string) string {
	if b.Mistral == nil || strings.TrimSpace(b.Mistral.Key) == "" || strings.TrimSpace(text) == "" {
		return ""
	}
	lang = normLang(lang)
	sys := "You clean up a child's Christmas wish for the parents' gift list. " +
		"Return ONLY the wished-for item as a short noun phrase (1 to 5 words) in " + langName[lang] + ", " +
		"keeping the child's own words and grammatical form where possible. " +
		"Remove greetings, 'please', 'I want', 'for Christmas' and similar filler. " +
		"Do not translate, explain, quote or add punctuation. If there is no wish, return the input shortened."
	out, err := b.Mistral.Chat(ctx, []mistral.Message{
		{Role: "system", Content: sys},
		{Role: "user", Content: text},
	})
	if err != nil {
		return ""
	}
	out = strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
	out = strings.Trim(out, " .,!?;:\"'«»…*")
	out = strings.Join(strings.Fields(out), " ")
	if out == "" || len([]rune(out)) > 40 || len(strings.Fields(out)) > 6 || letters(out) < 2 {
		return ""
	}
	if strings.ContainsAny(out, ":/{}<>") {
		return ""
	}
	return out
}
