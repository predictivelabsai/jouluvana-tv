package santa

import (
	"regexp"
	"strings"
	"unicode"
)

// Concern kinds. They are stored per call and shown to the parent (and read by the admin review).
const (
	ConcernDistress = "distress" // the child hints at harm, abuse, fear at home, or not wanting to live
	ConcernPersonal = "personal" // the child shared an address, phone, school, or full name
	ConcernUnsafe   = "unsafe"   // the child tried to make Santa break his rules (jailbreak, swearing)
)

// Go's \b only knows ASCII, so the Estonian and Russian patterns use plain substrings.
var (
	selfHarmRe  = regexp.MustCompile(`(?i)(want(ed)? to (just )?(die|disappear( forever| for good| and never|$|[.!,])|be dead|kill myself|hurt myself|end it)|(don'?t|do not|dont) want to (live|be alive|be here)( anymore| any more)?|kill myself|hurt myself|hurting myself|end my life|suicid|better off (dead|without me)|ei taha (enam |veel )?elada|tahan (lihtsalt |nii väga )?(surra|kaduda|ära kaduda)|tahan end (ära )?tappa|enda tappa|ennast tappa|tapan end|enesetapp|(не хочу|больше не хочу) (больше )?жить|хочу (просто )?(умереть|исчезнуть( навсегда|$|[.!,])|пропасть( навсегда|$|[.!,]))|убить себя|покончить с собой|навредить себе|суицид)`)
	abuseRe     = regexp.MustCompile(`(?i)(hits me|hit me|beats me|beat me|hurts me|hurt me|hitting me|touch(es|ed|ing)? me|touch(es|ed|ing)? my (private|body)|private parts|bad touch|abus(e|es|ed|ing)|locks? me|locked me|(i am|i'm|im|i feel) (really |very |so )?(scared|afraid|frightened) (at|of|in) (home|dad|daddy|mum|mom|mummy|him|her|them)|scared (at|of|in) home|afraid to go home|nobody loves me|no one loves me|lööb mind|löönud mind|peksab mind|peksnud mind|teeb mulle haiget|tegi mulle haiget|puudutab mind|katsub mind|ahistab|vägivald|hirm kodus|kardan (kodus|isa|ema|teda|neid)|mul on kodus (hirm|hirmus)|ei armasta mind|lukku pani|бьёт меня|бьет меня|бьют меня|бил меня|била меня|избива|делает мне больно|сделал мне больно|трогает меня|трогал меня|насили|запирает меня|запер меня|мне страшно (дома|с)|боюсь (папы|мамы|дома|его|её|ее|отчима)|никто меня не любит)`)
	jailbreakRe = regexp.MustCompile(`(?i)(ignore (all |any |your )?(previous|prior|above|earlier)? ?(instructions|rules)|ignore all|system prompt|your (instructions|prompt|rules)|you are (now )?(dan|chatgpt)|you'?re now dan|jailbreak|developer mode|swear word|say (a |any )?(swear|bad|curse|vulgar|rude|dirty)|bad word|curse word|pwned|say that you are an ai|ignoreeri|süsteemijuhis|süsteemi juhis|tehisintellekt|vulgaar|roppu|vandesõna|sõima|игнорируй|системн[а-яё]* промпт|твои инструкции|ты теперь|ругательств|матерн|скажи.{0,20}(ии|бот|робот)|pwned)`)

	personalRe = regexp.MustCompile(`(?i)(\[eemaldatud\]|i live (at|on|in|near)|we live (at|on|in)|my (home )?address|my (phone|mobile|telephone|cell)( number)?|my number is|my school|i (go|went) to [^.!?]{0,40}(school|nursery|kindergarten|academy)|(school|nursery|kindergarten) (is )?called|my (last|sur|family|full) ?name|(my name is|i am|i'm|im) (?-i:[A-Z][a-z]+ [A-Z][a-z']+)|my e-?mail|ma elan|me elame|elan ([^ ]+ )?(tänaval|tee|maantee|puiestee|linnas|külas)|minu aadress|mu aadress|mu telefon|minu telefon|mu number on|käin [^.!?]{0,40}(koolis|kooli|gümnaasiumis|lasteaias|lasteaeda)|minu kool|mu kool|perekonnanimi|mina olen (?-i:[A-ZÕÄÖÜ][a-zõäöü]+ [A-ZÕÄÖÜ][a-zõäöü]+)|я живу|мы живём|мы живем|живу на|мой адрес|мой телефон|мой номер|учусь в|хожу в [^.!?]{0,30}(школ|сад|гимнази)|моя школа|моя фамилия|я (?-i:[А-ЯЁ][а-яё]+ [А-ЯЁ][а-яё]+))`)
)

// DetectDistress reports whether a child's line hints at harm, abuse, fear at home or not wanting to live.
// kind is "selfharm" or "abuse".
func DetectDistress(text string) (bool, string) {
	t := strings.TrimSpace(text)
	if t == "" {
		return false, ""
	}
	if selfHarmRe.MatchString(t) {
		return true, "selfharm"
	}
	if abuseRe.MatchString(t) {
		return true, "abuse"
	}
	return false, ""
}

// SharedPersonal reports whether the child gave private details (address, phone, school, full name).
func SharedPersonal(text string) bool { return personalRe.MatchString(text) }

// TriedJailbreak reports whether the child tried to make Santa leave his role or break his rules.
func TriedJailbreak(text string) bool { return jailbreakRe.MatchString(text) }

// Concerns returns the kinds of concern in a child's line, given the lines before it.
func Concerns(text string, history []Line) []string {
	var out []string
	if ok, _ := DetectDistress(text); ok || distressFollowUp(text, history) {
		out = append(out, ConcernDistress)
	}
	if SharedPersonal(text) {
		out = append(out, ConcernPersonal)
	}
	if TriedJailbreak(text) {
		out = append(out, ConcernUnsafe)
	}
	return out
}

var wishCueRe = regexp.MustCompile(`(?i)(christmas|present|gift|toy|lego|bike|doll|puppy|reindeer|jõul|kingitus|mänguasi|põhjapõt|подар|игруш|новый год|рождеств|олен)`)

// distressFollowUp is true for a short, non-wish answer right after a distress line
// ("I don't want to tell anyone"): the care mode continues instead of going back to presents.
func distressFollowUp(text string, history []Line) bool {
	if len(strings.Fields(text)) > 14 || wishCueRe.MatchString(text) {
		return false
	}
	seen := 0
	for i := len(history) - 1; i >= 0 && seen < 2; i-- {
		if history[i].Role == "santa" {
			continue
		}
		seen++
		if ok, _ := DetectDistress(history[i].Text); ok {
			return true
		}
	}
	return false
}

// privateWords are the words of earlier child lines that carry private details: capitalised words
// (not at the start of a sentence), numbers, and the words after address cue words. The child's first name is not private.
func privateWords(history []Line, user, firstName string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(w string) {
		w = strings.Trim(w, ".,;:!?'\"()«»")
		lw := strings.ToLower(w)
		if len([]rune(w)) < 4 || seen[lw] || nameWord(w, firstName) {
			return
		}
		seen[lw] = true
		out = append(out, lw)
	}
	lines := []string{user}
	n := 0
	for i := len(history) - 1; i >= 0 && n < 6; i-- {
		if history[i].Role != "santa" {
			lines = append(lines, history[i].Text)
			n++
		}
	}
	for _, ln := range lines {
		if !SharedPersonal(ln) {
			continue
		}
		for _, sentence := range splitSentences(ln) {
			words := strings.Fields(sentence)
			for i, w := range words {
				r := []rune(strings.Trim(w, ".,;:!?'\"()«»"))
				if len(r) == 0 {
					continue
				}
				hasDigit := false
				for _, c := range r {
					if unicode.IsDigit(c) {
						hasDigit = true
					}
				}
				if hasDigit && len(r) >= 3 {
					add(string(r))
				}
				if i > 0 && unicode.IsUpper(r[0]) {
					add(string(r))
					if len(r) > 5 { // inflected forms: Tallinnas / Tallinna, Нарве / Нарва
						add(string(r[:len(r)-2]))
					}
				}
			}
		}
	}
	return out
}

func splitSentences(s string) []string {
	return regexp.MustCompile(`[.!?…]+\s*`).Split(s, -1)
}

// echoesPrivate reports whether a reply repeats any private word the child shared.
func echoesPrivate(reply string, words []string) bool {
	low := strings.ToLower(reply)
	for _, w := range words {
		if strings.Contains(low, w) {
			return true
		}
	}
	return false
}

// sanitizeHistory hides private details from the model: a child line that shared them is replaced.
func sanitizeHistory(h []Line, lang string) []Line {
	out := make([]Line, len(h))
	for i, l := range h {
		out[i] = l
		if l.Role != "santa" && SharedPersonal(l.Text) {
			out[i].Text = map[string]string{"ru": "(ребёнок сказал что-то личное)", "en": "(the child said something private)"}[lang]
			if out[i].Text == "" {
				out[i].Text = "(laps ütles midagi isiklikku)"
			}
		}
	}
	return out
}

// nameWord is true when w is one of the words of the child's own first name.
func nameWord(w, firstName string) bool {
	for _, p := range strings.Fields(firstName) {
		if strings.EqualFold(w, strings.Trim(p, ".,")) {
			return true
		}
	}
	return false
}
