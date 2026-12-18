// Package moderate is the local safety net used on every turn, with or without Mistral.
package moderate

import (
	"regexp"
	"strings"
)

var unsafe = regexp.MustCompile(`(?i)` +
	`\b(kill|killing|murder|suicide|porn|sexual|sex|nude|naked|weapon|gun|rape)\b|` +
	`\b(tappa|tapab|tapma|mõrv|relv|püss|porn|seks|vägist|enesetapp|narkoot)\w*|` +
	`\b(убить|убийство|суицид|порн|секс|оружи|изнасил)\w*|` +
	`\b(tappaa|tappaminen|murha|pyssy|porno|seksi|alaston|raiskau|itsemurh|tuer|meurtre|fusil|pistolet|sexuel|viol|döda|mord|vapen|gevär|porr|naken|våldtäkt|självmord|dræbe|våben|gevær|nøgen|voldtægt|selvmord|nužudyti|žmogžud|ginkl|šautuv|nuog|prievart|savižud|nogalināt|slepkav|ieroc|šautene|kail|izvarot|pašnāvīb|uccidere|uccido|ammazzare|omicid|pistola|fucile|porno|sessual|nudo|nuda|stupro|stupr|suicidio|suicid|matar|asesin|arma|pornograf|sexual|desnud|violación|violacion|suicídio|suicidio|pornô|armas|vergewaltig|waffe|erschieß|töten|umbringen|nackt)\w*`)

// Request-shaped only. A sentence that refuses to ask ("I don't need your address")
// must not match.
var askPersonal = regexp.MustCompile(`(?i)(mis on su|mis su (perekonnanimi|aadress|telefon|kool)|mikä on (sinun )?(osoit|puhelin|koulu|sukunim)|kerro (minulle )?(osoit|puhelin|koulu|sukunim)|quel(le)? est ton (adresse|numéro|école|nom de famille)|dis-moi (ton|ta) (adresse|numéro|école|nom)|donne-moi (ton|ta)|vad (är|heter) din (adress|skola|telefon|efternamn)|berätta (din|var du bor)|hvad (er|hedder) din (adresse|skole|telefon|efternavn)|fortæl mig (din|hvor du bor)|koks (yra )?tavo (adres|telefon|mokykl|pavard)|kokia (yra )?tavo (adres|mokykl|pavard)|pasakyk (man )?savo|kāda ir tava (adrese|skola)|qual è il tuo (indirizzo|numero|cognome)|qual è la tua (scuola)|dimmi (il tuo|la tua) (indirizzo|numero|scuola|cognome)|cuál es tu (dirección|direccion|número|numero|colegio|escuela|apellido)|dime (tu|dónde vives|donde vives)|qual é (a tua|o teu|a sua|o seu) (morada|endereço|endereco|número|numero|escola|apelido|sobrenome)|diz-me|wie ist deine (adresse|telefonnummer|schule)|wie heißt deine schule|wie ist dein nachname|sag mir (deine|deinen)|kāds ir tavs (telefon|numurs|uzvārds)|pasaki (man )?savu|ütle (mulle )?oma|anna (mulle )?oma|what's your|what is your|tell me your|give me your|скажи(те)? (мне )?(свой|свою|твой|ваш)|какой у тебя|назови (свой|свою))`)

var emailRe = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

var phoneRe = regexp.MustCompile(`(?:\+\d{1,3}[\s\-]?)?(?:\(?\d{2,4}\)?[\s\-]?)?\d[\d\s\-]{5,}\d`)

var idRe = regexp.MustCompile(`\b[1-6]\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{4}\b`)

// numberWords are harmless words the shared unsafe list would catch: Swedish "sex" and Danish "seks" mean six.
var numberWords = map[string]*regexp.Regexp{
	"sv": regexp.MustCompile(`(?i)\bsex\b`),
	"da": regexp.MustCompile(`(?i)\bseks\b`),
}

// UnsafeLang is Unsafe with the call language known, so "Jag är sex år" is not a problem.
func UnsafeLang(lang, text string) bool {
	if re := numberWords[lang]; re != nil {
		text = re.ReplaceAllString(text, " ")
	}
	return unsafe.MatchString(text)
}

// Unsafe reports whether a child's words should not be sent to the model.
func Unsafe(text string) bool {
	return unsafe.MatchString(text)
}

// AsksPersonal reports whether Santa's reply is trying to collect private data.
func AsksPersonal(text string) bool {
	return askPersonal.MatchString(text)
}

// Redact removes phone numbers, e-mail addresses and Estonian personal codes.
// The rest of the sentence stays so a parent can still read the wish.
func Redact(text string) string {
	out := emailRe.ReplaceAllString(text, "[eemaldatud]")
	out = idRe.ReplaceAllString(out, "[eemaldatud]")
	out = phoneRe.ReplaceAllStringFunc(out, func(s string) string {
		digits := 0
		for _, r := range s {
			if r >= '0' && r <= '9' {
				digits++
			}
		}
		if digits < 7 {
			return s
		}
		return "[eemaldatud]"
	})
	return strings.TrimSpace(out)
}

// toyRe: soft toys and stuffed animals a child may wish for, in the site languages.
var toyRe = regexp.MustCompile(`(?i)(jänes|jäne\b|jänku|kaisuka|mänguasj|nukku|nukk\b|teddy|bunny|bunnies|rabbit|plush|stuffed|soft toy|doll|toy\b|зайчик|зайч|зайк|кролик|мишк|игрушк|кукл|pupu|pehmo|nalle|lapin|peluche|doudou|nounours|kanin|bamse|zuiku|triuš|zaķ|trusīt)`)

// softRe: "soft" or "big" style wish words, so a plain mention of an animal is not enough on its own.
var softRe = regexp.MustCompile(`(?i)(pehme|suur|soft|big|fluffy|cuddly|giant|мягк|больш|pehm|doux|douce|mjuk|stor|blød|minkšt|didel|mīkst|liel)`)

// adultRe: anything that makes a toy wish not innocent. If any of these appears, the wish is not exempt.
var adultRe = regexp.MustCompile(`(?i)(sex|seks|секс|porn|порно|naked|nude|alasti|голы|голая|обнаж|boob|tiss|сиськ|kiss|suudl|целов|поцел|touch|katsuma|katsud|трога|lick|lakku|strip|undress|riidest|underpants|panties|püksik|трусик|bed|voodi|кроват|adult|horny|erotic|эроти)`)

// SoftToyWish reports whether the text is a plain wish for a soft toy or stuffed animal, with no adult wording.
// Mistral's moderation sometimes scores such wishes ("Aitäh, ma tahan ka suurt pehmet jäne", "I also want a big soft bunny")
// as mildly sexual; that score alone must not make Santa refuse a harmless wish.
func SoftToyWish(text string) bool {
	t := strings.TrimSpace(text)
	if t == "" || len([]rune(t)) > 120 {
		return false
	}
	if adultRe.MatchString(t) || unsafe.MatchString(t) {
		return false
	}
	return toyRe.MatchString(t) && softRe.MatchString(t)
}
