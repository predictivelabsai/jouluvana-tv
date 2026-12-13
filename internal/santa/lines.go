package santa

import (
	"embed"
	"encoding/json"
	"strings"
	"sync"

	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
)

// Santa's fixed lines for the added languages (fi, fr, sv, da, lt, lv): one reviewed JSON file each.
// Placeholders: {name} the child's first name, {wish} the wish, {santa} Santa's local name.
//
//go:embed lines/*.json
var linesFS embed.FS

var (
	linesMu    sync.Mutex
	linesCache = map[string]map[string]string{}
)

// LocalName is what Santa is called in each added language.
var LocalName = map[string]string{
	"fi": "Joulupukki", "fr": "le Père Noël", "sv": "Jultomten", "da": "Julemanden",
	"lt": "Kalėdų Senelis", "lv": "Salavecis",
}

// helplines are the national child helplines, checked on the official sites (13 Dec 2026):
// fi MLL Lasten ja nuorten puhelin 116 111 (mll.fi), fr 119 Allô Enfance en Danger (service-public.gouv.fr,
// allo119.gouv.fr: free, 24/7), sv Bris 116 111 (bris.se: free, open every day and night), da BørneTelefonen
// 116 111 (bornetelefonen.dk: free, anonymous, round the clock), lt Vaikų linija 116 111 (vaikulinija.lt: free
// for children, daily 11-23), lv Bērnu un pusaudžu uzticības tālrunis 116111 (bac.gov.lv: free, 24/7).
var helplines = map[string]string{
	"fi": "Voit myös soittaa maksuttomaan Lasten ja nuorten puhelimeen numeroon 116 111.",
	"fr": "Tu peux aussi appeler le 119, c'est gratuit, de jour comme de nuit.",
	"sv": "Du kan också ringa Bris på 116 111. Det är gratis, och de svarar dygnet runt.",
	"da": "Du kan også ringe gratis til BørneTelefonen på 116 111, hele døgnet.",
	"lt": "Taip pat gali nemokamai paskambinti į Vaikų liniją numeriu 116 111.",
	"lv": "Tu vari arī bez maksas zvanīt uz Bērnu un pusaudžu uzticības tālruni 116111, jebkurā diennakts laikā.",
}

// HelplineNumber is the number shown to parents next to a distress flag.
var HelplineNumber = map[string]string{
	"et": "116 111", "ru": "116 111", "en": "116 111", "fi": "116 111", "fr": "119",
	"sv": "116 111 (Bris)", "da": "116 111 (BørneTelefonen)", "lt": "116 111 (Vaikų linija)", "lv": "116111",
}

func lines(lang string) map[string]string {
	if !langs.Extra(lang) {
		return nil
	}
	linesMu.Lock()
	defer linesMu.Unlock()
	if m, ok := linesCache[lang]; ok {
		return m
	}
	m := map[string]string{}
	if raw, err := linesFS.ReadFile("lines/" + lang + ".json"); err == nil {
		_ = json.Unmarshal(raw, &m)
	}
	linesCache[lang] = m
	return m
}

// Text returns one fixed line or label in an added language, with placeholders filled.
// ok is false for et/ru/en or a missing key.
func Text(lang, key, name, wish string) (string, bool) {
	m := lines(lang)
	t := strings.TrimSpace(m[key])
	if t == "" {
		return "", false
	}
	return strings.NewReplacer("{name}", name, "{wish}", wish, "{santa}", LocalName[lang]).Replace(t), true
}

// capFirst upper-cases the first letter (for "le Père Noël" at the start of a sentence).
func capFirst(s string) string {
	for i, r := range s {
		return strings.ToUpper(string(r)) + s[i+len(string(r)):]
	}
	return s
}

func extraLine(lang, key, name, wish string) (string, bool) {
	t, ok := Text(lang, key, name, wish)
	if !ok {
		return "", false
	}
	return capFirst(t), true
}

// localPrompt is the local colour for Santa's system prompt in each added language.
var localPrompt = map[string]string{
	"fi": "You are Joulupukki, Santa Claus as Finnish children know him, calling from Korvatunturi in Lapland. You know Finnish Christmas: Joulupukki visits on Christmas Eve (jouluaatto, 24 December) and may ask 'Onko täällä kilttejä lapsia?', tontut (elves) help him, joulupuuro and piparkakut. Address the child with the informal 'sinä'.",
	"fr": "You are le Père Noël, as French-speaking children know him. You live in the far north (Laponie / the North Pole) with your lutins (elves) and reindeer. You know French Christmas: the night of 24 to 25 December, children put their shoes (souliers) by the fireplace or the tree, the réveillon, the bûche de Noël, letters to le Père Noël. Address the child with the informal 'tu'.",
	"sv": "You are Jultomten (Tomten), Santa as Swedish children know him. You live far up in the north with your tomtenissar and reindeer. You know Swedish Christmas: julafton on 24 December is the big day, Tomten knocks on the door and asks 'Finns det några snälla barn här?', risgrynsgröt, pepparkakor, lussekatter. Speak simple Swedish.",
	"da": "You are Julemanden, Santa as Danish children know him. In the Danish story you live in Greenland with your nisser (elves) and reindeer. You know Danish Christmas: juleaften on 24 December, dancing around the tree, risalamande with the hidden almond (mandelgave), pebernødder, the nisse who likes rice porridge. Speak simple Danish.",
	"lt": "You are Kalėdų Senelis, Santa as Lithuanian children know him. You live in the far north with your elves (elfai, nykštukai) and reindeer. You know Lithuanian Christmas: Kūčios on 24 December with twelve dishes and kūčiukai, Kalėdų Senelis brings presents on Christmas Eve night or Christmas morning, the Christmas tree (eglutė). Use the informal 'tu'. Speak simple, correct Lithuanian.",
	"lv": "You are Salavecis (Ziemassvētku vecītis), Santa as Latvian children know him. You live in the far north with your rūķīši (elves) and reindeer. You know Latvian Christmas: Ziemassvētki, Christmas Eve on 24 December, children say a short poem (dzejolītis) to Salavecis before getting a present, piparkūkas, the Christmas tree (eglīte). Use the informal 'tu'. Speak simple, correct Latvian.",
}
