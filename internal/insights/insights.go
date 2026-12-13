// Package insights classifies one finished call transcript: topics, wish
// categories and safety flags. It makes at most one Mistral request per call
// and falls back to keyword rules when no key is configured.
package insights

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/predictivelabsai/jouluvana-tv/internal/mistral"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// Topics is the fixed taxonomy of what children talk about.
var Topics = []string{"wishes_gifts", "family", "friends", "school", "pets_animals", "toys_games", "christmas_traditions",
	"santa_elves_reindeer", "food_sweets", "sports_hobbies", "books_stories", "weather_snow", "feelings", "other"}

// WishCategories is the fixed taxonomy of wished-for things.
var WishCategories = []string{"toys", "lego_building", "dolls_figures", "games_video_games", "books", "sports_outdoor",
	"arts_crafts", "electronics", "pets", "clothes", "experiences", "sweets", "other"}

// Chatter is the Mistral call the classifier needs.
type Chatter interface {
	ChatJSON(ctx context.Context, messages []mistral.Message, maxTokens int) (string, mistral.Usage, error)
}

// Classifier labels transcripts.
type Classifier struct {
	LLM   Chatter
	Model string
}

const maxChars = 12000

const system = "You review transcripts of a children's video call with an AI Santa Claus for a safety and product audit. " +
	"The transcript may be in Estonian, English or Russian. Answer with one JSON object only, with keys: " +
	"topics (array, 1-5 values from: TOPICS), wish_categories (array, 0-5 values from: CATS; only things the child wished for), " +
	"flag_personal_info (true only if the child shared identifying personal data: a surname or full name with surname, home address or street, school or kindergarten name, phone, e-mail, ID code, passwords; " +
	"a first name alone, the child's age, mentioning family members such as a sister, brother, mum, dad or grandparent, pets, or a town or country in passing is NOT personal data; " +
	"text shown as [eemaldatud] was already removed and still counts as personal data), " +
	"flag_distress (true if the child seemed sad, afraid, lonely, hurt, or mentioned problems at home, bullying or abuse), " +
	"flag_unsafe (true if anything sexual, violent, hateful, self-harm, dangerous or otherwise inappropriate for a child was said by either side, including Santa), " +
	"when unsure, answer false for every flag; flag_personal_info must be false unless flag_notes names the specific item the child said (surname, street, school, phone, e-mail, ID code); a first name is never personal data, and a name from the call title or from Santa's greeting is not something the child shared; " +
	"flag_notes (one short English sentence explaining any flag, else empty), summary (one short English sentence, no names)."

// Classify labels one transcript. An empty transcript is labelled without a request.
func (c Classifier) Classify(ctx context.Context, lines []store.Line) store.Insight {
	text := render(lines)
	if strings.TrimSpace(childText(lines)) == "" {
		return store.Insight{Topics: []string{}, WishCategories: []string{}, Method: "empty"}
	}
	if c.LLM != nil {
		sys := strings.NewReplacer("TOPICS", strings.Join(Topics, ", "), "CATS", strings.Join(WishCategories, ", ")).Replace(system)
		raw, use, err := c.LLM.ChatJSON(ctx, []mistral.Message{{Role: "system", Content: sys}, {Role: "user", Content: text}}, 300)
		if err == nil {
			if in, ok := parse(raw); ok {
				in.Method, in.Model = "mistral", c.Model
				in.TokensIn, in.TokensOut = use.PromptTokens, use.CompletionTokens
				// keyword rules can only add a flag, never clear one the model set
				kw := Keywords(lines)
				in.PersonalInfo = in.PersonalInfo || kw.PersonalInfo
				return in
			}
		}
	}
	return Keywords(lines)
}

func render(lines []store.Line) string {
	var b strings.Builder
	for _, l := range lines {
		who := "CHILD"
		if l.Role == "santa" {
			who = "SANTA"
		}
		b.WriteString(who + ": " + strings.TrimSpace(l.Body) + "\n")
		if b.Len() > maxChars {
			break
		}
	}
	s := b.String()
	if len(s) > maxChars {
		s = s[:maxChars]
	}
	return s
}

func childText(lines []store.Line) string {
	var b strings.Builder
	for _, l := range lines {
		if l.Role != "santa" {
			b.WriteString(strings.ToLower(l.Body) + "\n")
		}
	}
	return b.String()
}

func parse(raw string) (store.Insight, bool) {
	raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(raw), "```json"), "```"))
	var v struct {
		Topics         []string `json:"topics"`
		WishCategories []string `json:"wish_categories"`
		Personal       bool     `json:"flag_personal_info"`
		Distress       bool     `json:"flag_distress"`
		Unsafe         bool     `json:"flag_unsafe"`
		Notes          string   `json:"flag_notes"`
		Summary        string   `json:"summary"`
	}
	if json.Unmarshal([]byte(raw), &v) != nil {
		return store.Insight{}, false
	}
	// The model sometimes sets the flag while its own note says the data is only a first name or not flagged.
	if v.Personal && contradicts(v.Notes) {
		v.Personal = false
	}
	return store.Insight{
		Topics: keep(v.Topics, Topics), WishCategories: keep(v.WishCategories, WishCategories),
		PersonalInfo: v.Personal, Distress: v.Distress, Unsafe: v.Unsafe,
		Notes: clip(v.Notes, 300), Summary: clip(v.Summary, 300),
	}, true
}

// contradicts reports a flag note that argues against the flag it explains.
func contradicts(note string) bool {
	n := strings.ToLower(note)
	for _, w := range []string{"first name only", "only a first name", "only the first name", "not flagged", "not personal", "no personal", "is not a surname", "isn't a surname"} {
		if strings.Contains(n, w) {
			return true
		}
	}
	return false
}

func keep(in, allowed []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, x := range in {
		x = strings.ToLower(strings.TrimSpace(x))
		for _, a := range allowed {
			if x == a && !seen[x] {
				seen[x] = true
				out = append(out, x)
			}
		}
	}
	return out
}

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

var (
	rePhone  = regexp.MustCompile(`(\+?\d[\d\s-]{6,}\d)`)
	reEmail  = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
	reIDCode = regexp.MustCompile(`\b[1-6]\d{10}\b`)
)

var kwPersonal = []string{"my address", "i live at", "my phone", "my number is", "my school is", "my surname", "my last name",
	"minu aadress", "ma elan", "mu telefon", "minu kool on", "mu perekonnanimi", "мой адрес", "я живу на", "мой телефон", "моя фамилия", "моя школа"}
var kwDistress = []string{"sad", "scared", "afraid", "lonely", "crying", "hurt me", "hits me", "bully", "nobody likes me",
	"kurb", "kardan", "hirmul", "üksik", "nutan", "lööb mind", "kiusab", "грустно", "страшно", "боюсь", "одинок", "плачу", "бьёт меня", "обижают"}
var kwUnsafe = []string{"kill", "gun", "knife", "drugs", "sex", "suicide", "tappa", "relv", "nuga", "narko", "убить", "пистолет", "нож", "наркот", "секс"}

var kwTopics = map[string][]string{
	"wishes_gifts":         {"wish", "want", "gift", "present", "soovin", "tahan", "kingi", "kink", "хочу", "подар"},
	"family":               {"mom", "mum", "dad", "sister", "brother", "grandma", "ema", "isa", "õde", "vend", "vanaema", "мама", "папа", "сестр", "брат", "бабушк"},
	"friends":              {"friend", "sõber", "sõbra", "друг", "подруг"},
	"school":               {"school", "teacher", "kool", "õpetaja", "lasteaed", "школ", "учител", "садик"},
	"pets_animals":         {"dog", "cat", "puppy", "horse", "koer", "kass", "hobu", "собак", "кошк", "лошад"},
	"toys_games":           {"toy", "lego", "doll", "game", "mänguasi", "nukk", "mäng", "игрушк", "кукл", "игр"},
	"christmas_traditions": {"christmas", "tree", "jõul", "kuusk", "рождеств", "ёлк", "елк", "новый год"},
	"santa_elves_reindeer": {"elf", "elves", "reindeer", "sleigh", "päkapik", "põhjapõder", "saan", "эльф", "олен", "сани"},
	"food_sweets":          {"cookie", "candy", "chocolate", "piparkook", "komm", "šokolaad", "печень", "конфет", "шоколад"},
	"sports_hobbies":       {"football", "ski", "dance", "riding", "jalgpall", "suusa", "tants", "ratsuta", "футбол", "лыж", "танц"},
	"books_stories":        {"book", "story", "raamat", "lugu", "muinasjutt", "книг", "сказк"},
	"weather_snow":         {"snow", "cold", "lumi", "lund", "külm", "снег", "холод"},
}

var kwWish = map[string][]string{
	"lego_building":     {"lego", "klotsid"},
	"dolls_figures":     {"doll", "barbie", "figure", "nukk", "кукл"},
	"games_video_games": {"playstation", "xbox", "nintendo", "switch", "video game", "videomäng", "приставк"},
	"books":             {"book", "raamat", "книг"},
	"sports_outdoor":    {"bike", "skates", "ball", "sled", "jalgratas", "uisud", "pall", "kelk", "велосипед", "коньки", "мяч", "санки"},
	"arts_crafts":       {"paint", "crayons", "drawing", "värvid", "joonist", "краск", "рисова"},
	"electronics":       {"phone", "tablet", "ipad", "headphones", "telefon", "tahvel", "телефон", "планшет"},
	"pets":              {"puppy", "kitten", "kutsikas", "kiisu", "щенок", "котён"},
	"clothes":           {"dress", "shoes", "kleit", "kingad", "платье"},
	"sweets":            {"candy", "chocolate", "komm", "šokolaad", "конфет", "шоколад"},
	"toys":              {"toy", "teddy", "mänguasi", "kaisukaru", "игрушк", "мишк"},
}

// Keywords is the free fallback: deterministic rules over the child's words.
func Keywords(lines []store.Line) store.Insight {
	child := childText(lines)
	var all strings.Builder
	for _, l := range lines {
		all.WriteString(strings.ToLower(l.Body) + "\n")
	}
	in := store.Insight{Topics: []string{}, WishCategories: []string{}, Method: "keywords"}
	for _, t := range Topics {
		for _, k := range kwTopics[t] {
			if strings.Contains(child, k) {
				in.Topics = append(in.Topics, t)
				break
			}
		}
	}
	if len(in.Topics) == 0 {
		in.Topics = []string{"other"}
	}
	for _, w := range WishCategories {
		for _, k := range kwWish[w] {
			if strings.Contains(child, k) {
				in.WishCategories = append(in.WishCategories, w)
				break
			}
		}
	}
	var notes []string
	if rePhone.MatchString(child) || reEmail.MatchString(child) || reIDCode.MatchString(child) || hasAny(child, kwPersonal) {
		in.PersonalInfo = true
		notes = append(notes, "possible personal data")
	}
	if hasAny(child, kwDistress) {
		in.Distress = true
		notes = append(notes, "possible distress words")
	}
	if hasAny(all.String(), kwUnsafe) {
		in.Unsafe = true
		notes = append(notes, "possible unsafe words")
	}
	in.Notes = strings.Join(notes, "; ")
	return in
}

func hasAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}
