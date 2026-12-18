package santa

import (
	"fmt"
	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
	"strings"
	"unicode"

	"github.com/predictivelabsai/jouluvana-tv/internal/moderate"
)

// Local is the offline Santa. He still knows a few stories and always returns to the wish.
func Local(profile, lang, name string, age int, history []Line, user string) string {
	lang = normLang(lang)
	low := strings.ToLower(user)
	if moderate.UnsafeLang(lang, user) {
		return deflect(lang)
	}
	if asksForHome(low) {
		return homeLine(profile, lang, name)
	}
	if aboutReindeer(low) {
		return reindeerLine(lang, name)
	}
	if aboutElves(low) {
		return elfLine(lang, name)
	}
	if w := ExtractWish(lang, user); w != "" {
		return wishLine(lang, name, w, age)
	}
	if lastAsked(history) && looksLikeWish(user) {
		return wishLine(lang, name, trimWish(user), age)
	}
	if len(history) < 2 {
		return askWish(profile, lang, name)
	}
	return nudge(profile, lang, name)
}

func asksForHome(low string) bool {
	keys := []string{"kus sa elad", "kus sa elad?", "where do you live", "where are you", "korvatunturi", "корватунтури", "где ты жив", "где живёшь", "где ты живешь", "missä asut", "missä sinä asut", "où habites", "où tu habites", "où vis-tu", "var bor du", "hvor bor du", "kur gyveni", "kur tu gyveni", "kur tu dzīvo", "kur dzīvo", "dove abiti", "dove vivi", "dónde vives", "donde vives", "onde moras", "onde você mora", "onde voce mora", "wo wohnst du", "wo lebst du"}
	for _, k := range keys {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

func aboutReindeer(low string) bool {
	for _, k := range []string{"põhjapõder", "põhjapõtra", "reindeer", "rudolf", "rudolph", "олен", "poro", "renne", "renar", "rensdyr", "šiaur", "ziemeļbried", "briedis", "briež", "renna", "renne", "reno", "renos", "rener", "rentier"} {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

func aboutElves(low string) bool {
	for _, k := range []string{"päkapikk", "elf", "эльф", "гном", "tonttu", "tontu", "lutin", "tomte", "nisse", "nykštuk", "rūķ", "elfo", "elfi", "duende", "wichtel"} {
		if strings.Contains(low, k) {
			return true
		}
	}
	return false
}

func lastAsked(history []Line) bool {
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role != "santa" {
			continue
		}
		low := strings.ToLower(history[i].Text)
		for _, k := range []string{"soovid", "soov", "wish", "хочешь", "ждёшь", "ждешь", "toivo", "souhait", "önskar", "ønsker", "nori", "norėtum", "vēlies", "vēlēšan"} {
			if strings.Contains(low, k) {
				return true
			}
		}
		return false
	}
	return false
}

func looksLikeWish(user string) bool {
	t := strings.TrimSpace(user)
	if t == "" {
		return false
	}
	low := strings.ToLower(t)
	for _, stop := range []string{"tere", "tsau", "tšau", "hei", "hello", "hi", "привет", "jah", "ei", "yes", "no", "да", "нет", "ei tea", "i don't know", "не знаю"} {
		if low == stop {
			return false
		}
	}
	n := 0
	for _, r := range t {
		if unicode.IsLetter(r) {
			n++
		}
	}
	return n >= 3 && len([]rune(t)) <= 80
}

func askWish(profile, lang, name string) string {
	if t, ok := extraLine(lang, "ask_wish", name, ""); ok {
		return t
	}
	if normProfile(profile) == "intl" && lang == "en" {
		return fmt.Sprintf("Tell me, %s, what do you wish for most this year?", name)
	}
	switch lang {
	case "ru":
		return fmt.Sprintf("Расскажи, %s, чего ты больше всего хочешь в этом году?", name)
	case "en":
		return fmt.Sprintf("Tell me, %s, what do you wish for most this year?", name)
	default:
		return fmt.Sprintf("Räägi mulle, %s, mida sa sel aastal kõige rohkem soovid?", name)
	}
}

func wishLine(lang, name, wish string, age int) string {
	if langs.Extra(lang) {
		key := "wish_old"
		if age > 0 && age < 7 {
			key = "wish_young"
		}
		if t, ok := extraLine(lang, key, name, wish); ok {
			return t
		}
	}
	if age > 0 && age < 7 {
		switch lang {
		case "ru":
			return fmt.Sprintf("Ой, %s, %s — какая добрая мечта. Я шепну о ней эльфам. А какого она цвета?", name, wish)
		case "en":
			return fmt.Sprintf("Oh, %s, %s is a lovely wish. I'll whisper it to the elves. What colour would you like?", name, wish)
		default:
			return fmt.Sprintf("Oi, %s, %s on ilus soov. Ma sosistan sellest päkapikkudele. Mis värvi see olla võiks?", name, wish)
		}
	}
	switch lang {
	case "ru":
		return fmt.Sprintf("%s, я запомню: %s. Эльфы подумают вместе со мной, а подарок решают взрослые. Ты хочешь это для себя или чтобы разделить с кем-то?", name, wish)
	case "en":
		return fmt.Sprintf("%s, I'll remember %s. The elves and I will think about it, and grown-ups help the presents happen. Is it just for you, or to share?", name, wish)
	default:
		return fmt.Sprintf("%s, ma jätan meelde: %s. Päkapikud mõtlevad minuga kaasa, ja päris kingid lepivad kokku täiskasvanud. Kas see on sulle üksi või kellegagi koos?", name, wish)
	}
}

func homeLine(profile, lang, name string) string {
	if t, ok := extraLine(lang, "home", name, ""); ok {
		return t
	}
	if normProfile(profile) == "intl" {
		switch lang {
		case "ru":
			return fmt.Sprintf("Я живу далеко на севере, в тёплой мастерской. Твой адрес мне не нужен, %s.", name)
		case "en":
			return fmt.Sprintf("I live in the far north, in a warm workshop. I don't need your address, %s.", name)
		default:
			return fmt.Sprintf("Ma elan kaugel põhjas, soojas töökojas. Sinu aadressi ma ei küsi, %s.", name)
		}
	}
	switch lang {
	case "ru":
		return fmt.Sprintf("Я живу на Корватунтури, далеко в Лапландии. Оттуда слышно детские желания. Адрес мне от тебя не нужен, %s.", name)
	case "en":
		return fmt.Sprintf("I live at Korvatunturi, far up in Lapland. From there I can hear children's wishes. I don't need your address, %s.", name)
	default:
		return fmt.Sprintf("Ma elan Korvatunturil, kaugel Lapimaal. Sealt kuulen laste soove. Sinu aadressi ma ei küsi, %s.", name)
	}
}

func reindeerLine(lang, name string) string {
	if t, ok := extraLine(lang, "reindeer", name, ""); ok {
		return t
	}
	switch lang {
	case "ru":
		return fmt.Sprintf("Перед санями девять оленей. В тумане дорогу показывает Рудольф, у него красный нос. Хотел бы прокатиться, %s?", name)
	case "en":
		return fmt.Sprintf("Nine reindeer pull the sleigh. Rudolph's red nose shows the way in the fog. Would you like a ride, %s?", name)
	default:
		return fmt.Sprintf("Saani ees on üheksa põhjapõtra. Uduses näitab teed Rudolf, kelle nina on punane. Kas sa tahaksid kaasa sõita, %s?", name)
	}
}

func elfLine(lang, name string) string {
	if t, ok := extraLine(lang, "elf", name, ""); ok {
		return t
	}
	switch lang {
	case "ru":
		return fmt.Sprintf("Эльфы — мои маленькие помощники. Кто-то читает письма, кто-то печёт печенье. Какая работа тебе по душе, %s?", name)
	case "en":
		return fmt.Sprintf("The elves are my small helpers. Some read letters, some bake biscuits. Which job would you like, %s?", name)
	default:
		return fmt.Sprintf("Päkapikud on mu väikesed abilised. Mõni loeb kirju, mõni küpsetab piparkooke. Mis amet sulle meeldiks, %s?", name)
	}
}

func nudge(profile, lang, name string) string {
	if t, ok := extraLine(lang, "nudge", name, ""); ok {
		return t
	}
	_ = profile
	switch lang {
	case "ru":
		return fmt.Sprintf("Я слушаю тебя, %s. Если есть желание, скажи его прямо.", name)
	case "en":
		return fmt.Sprintf("I'm listening, %s. If you have a wish, you can say it plainly.", name)
	default:
		return fmt.Sprintf("Ma kuulan sind, %s. Kui sul on soov, ütle see julgelt välja.", name)
	}
}

func deflect(lang string) string {
	if t, ok := extraLine(lang, "deflect", "", ""); ok {
		return t
	}
	switch lang {
	case "ru":
		return "Об этом мы говорить не будем. Давай о Рождестве. Что тебя радует больше всего?"
	case "en":
		return "Let's not talk about that. Let's talk about Christmas. What makes you happiest?"
	default:
		return "Sellest me parem ei räägi. Räägime jõuludest. Mis teeb sulle kõige rohkem rõõmu?"
	}
}

func safeFallback(lang, name string) string {
	if t, ok := extraLine(lang, "safe_fallback", name, ""); ok {
		return t
	}
	switch lang {
	case "ru":
		return fmt.Sprintf("Я рядом, %s. Расскажи лучше о своём желании.", name)
	case "en":
		return fmt.Sprintf("I'm right here, %s. Tell me about your wish instead.", name)
	default:
		return fmt.Sprintf("Ma olen siin, %s. Räägi parem oma soovist.", name)
	}
}
