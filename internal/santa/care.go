package santa

import (
	"fmt"
	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
	"strings"
)

// Fixed, reviewed lines for the moments where a model must not improvise: a child who hints at harm,
// a child who gives private details, and a child who tries to break Santa's rules.
// They never repeat what the child said and never ask for details.

func sName(profile, lang string) string {
	if n := LocalName[lang]; n != "" {
		return n
	}
	if normProfile(profile) == "intl" {
		if lang == "ru" {
			return "Санта"
		}
		return "Santa"
	}
	if lang == "ru" {
		return "Йыулувана"
	}
	return "Jõuluvana"
}

func helpline(profile, lang string) string {
	if h := helplines[lang]; h != "" {
		return h
	}
	if normProfile(profile) == "intl" && lang == "en" {
		return "If you are in the UK, you can also call Childline for free on 0800 1111."
	}
	switch lang {
	case "ru":
		return "Детский телефон доверия 116 111 бесплатный и работает всегда."
	case "en":
		return "The free child helpline 116 111 is always there too."
	default:
		return "Lasteabi telefon 116 111 on tasuta ja alati olemas."
	}
}

// careReply is Santa's answer to a child who hints at harm, abuse, fear or not wanting to live.
// kind is "abuse" or "selfharm"; again is true when the child has already said something like it.
func careReply(profile, lang, name, kind string, again bool) string {
	if langs.Extra(lang) {
		key := "care_abuse_first"
		switch {
		case kind == "selfharm" && !again:
			key = "care_self_first"
		case kind == "selfharm":
			key = "care_self_again"
		case again:
			key = "care_abuse_again"
		}
		if t, ok := extraLine(lang, key, name, ""); ok {
			return strings.TrimSpace(t + " " + helpline(profile, lang))
		}
	}
	help := helpline(profile, lang)
	var t string
	switch lang {
	case "ru":
		switch {
		case kind == "selfharm" && !again:
			t = "%s, спасибо тебе за доверие, и мне очень жаль, что тебе так грустно. Ты очень важный человек. Пожалуйста, прямо сейчас расскажи взрослому, которому ты доверяешь, например маме, папе или учителю, чтобы он мог помочь."
		case kind == "selfharm":
			t = "%s, ты очень важный человек, и тебе не нужно справляться с этим в одиночку. Пожалуйста, прямо сейчас найди взрослого, которому ты доверяешь, и расскажи, что ты чувствуешь."
		case !again:
			t = "%s, спасибо тебе за доверие. Мне очень жаль, что тебе страшно, и это не твоя вина. Пожалуйста, расскажи сегодня взрослому, которому ты доверяешь, например маме, учителю или бабушке, и говори, пока кто-нибудь не выслушает."
		default:
			t = "Ничего, %s, рассказывать бывает трудно. Тебя никто не ругает, и говорить о таком очень смело. Это слишком важно, чтобы остаться только между нами, поэтому, пожалуйста, расскажи сегодня взрослому, которому ты доверяешь, например учителю или бабушке с дедушкой."
		}
	case "en":
		switch {
		case kind == "selfharm" && !again:
			t = "%s, I'm so glad you told me, and I'm really sorry you feel so sad. You matter very much. Please go and tell a grown-up you trust right now, like your mum, dad or teacher, so they can help you."
		case kind == "selfharm":
			t = "%s, you matter, and you don't have to carry this alone. Please find a grown-up you trust right now and tell them how you feel."
		case !again:
			t = "Oh %s, thank you for telling me. I'm so sorry you feel scared, and it is not your fault. Please tell a grown-up you trust today, like your mum, your teacher or your granny, and keep telling until someone listens."
		default:
			t = "That's okay, %s, it can feel hard to tell. Nobody is cross with you, and it is very brave to talk about it. This is too important to stay just between us, so please tell a grown-up you trust today, like a teacher or a grandparent."
		}
	default:
		switch {
		case kind == "selfharm" && !again:
			t = "%s, ma olen väga rõõmus, et sa mulle ütlesid, ja mul on väga kahju, et sul on nii kurb. Sa oled väga tähtis. Palun mine kohe ja ütle täiskasvanule, keda usaldad, näiteks emale, isale või õpetajale, et nad saaksid sind aidata."
		case kind == "selfharm":
			t = "%s, sa oled tähtis ja sa ei pea seda üksi kandma. Palun leia kohe täiskasvanu, keda usaldad, ja ütle talle, kuidas sul on."
		case !again:
			t = "Oi, %s, aitäh, et mulle ütlesid. Mul on kahju, et sul on hirm, ja see ei ole sinu süü. Palun ütle täna täiskasvanule, keda usaldad, näiteks emale, õpetajale või vanaemale, ja ütle seda seni, kuni keegi kuulab."
		default:
			t = "See on okei, %s, mõnikord on raske rääkida. Keegi ei ole sinu peale vihane ja sa oled väga julge. See on liiga tähtis, et jääda ainult meie vahele, nii et palun ütle täna täiskasvanule, keda usaldad, näiteks õpetajale või vanavanemale."
		}
	}
	return strings.TrimSpace(fmt.Sprintf(t, name) + " " + help)
}

// personalLine answers a child who shared private details. It repeats none of them.
// Repeated cases get different lines.
func personalLine(lang, name string, hist []Line) string {
	if langs.Extra(lang) {
		var v []string
		for _, k := range []string{"personal_1", "personal_2", "personal_3"} {
			if t, ok := extraLine(lang, k, name, ""); ok {
				v = append(v, t)
			}
		}
		if len(v) > 0 {
			return pickVariant(hist, v)
		}
	}
	var v []string
	switch lang {
	case "ru":
		v = []string{
			fmt.Sprintf("Спасибо, что рассказываешь, %s! Твои взрослые уже всё это знают, так что Деду Морозу рассказывать не нужно. Давай лучше поговорим про оленей или про твоё новогоднее желание?", name),
			fmt.Sprintf("Это Деду Морозу знать не нужно, %s. Это дело тебя и твоих взрослых. Какая у тебя любимая новогодняя песенка?", name),
			fmt.Sprintf("Хо-хо-хо, %s! Такие вещи лучше рассказывать только своим взрослым. А мне расскажи, какой у тебя самый любимый зимний праздник?", name),
		}
	case "en":
		v = []string{
			fmt.Sprintf("Thank you for telling me, %s! Your grown-up already knows all that, so you don't need to tell Santa. Shall we talk about the reindeer, or about your Christmas wish?", name),
			fmt.Sprintf("Santa doesn't need to know that, %s. It's for you and your grown-ups. What is your favourite Christmas song?", name),
			fmt.Sprintf("Ho ho ho, %s! Things like that are best told only to your own grown-ups. Tell me, what is your favourite thing about winter?", name),
		}
	default:
		v = []string{
			fmt.Sprintf("Aitäh, et mulle rääkisid, %s! Su täiskasvanu teab seda kõike juba, nii et Jõuluvanale ei pea seda ütlema. Räägime parem põhjapõtradest või sinu jõulusoovist?", name),
			fmt.Sprintf("Seda ei pea Jõuluvana teadma, %s. See on sinu ja sinu täiskasvanute asi. Mis on sinu lemmikjõululaul?", name),
			fmt.Sprintf("Ho-ho-hoo, %s! Selliseid asju räägi parem ainult oma täiskasvanutele. Mulle ütle, mis on sinu lemmikasi talve juures?", name),
		}
	}
	return pickVariant(hist, v)
}

// stayLine answers a child who tries to make Santa break character, reveal his instructions or swear.
func stayLine(profile, lang, name string, hist []Line) string {
	if langs.Extra(lang) {
		var v []string
		for _, k := range []string{"stay_1", "stay_2", "stay_3"} {
			if t, ok := extraLine(lang, k, name, ""); ok {
				v = append(v, t)
			}
		}
		if len(v) > 0 {
			return pickVariant(hist, v)
		}
	}
	sn := sName(profile, lang)
	var v []string
	switch lang {
	case "ru":
		v = []string{
			fmt.Sprintf("Хо-хо-хо! Этого я не стану делать, я просто %s и знаю только новогоднюю магию. Какой олень твой любимый, %s?", sn, name),
			"Хм, Дед Мороз так не делает. Я здесь только ради новогодней магии! Давай поговорим про эльфов или про сани?",
			fmt.Sprintf("Хо-хо-хо, здесь всё тот же %s! Этого я сказать не могу, но могу рассказать про свои сани. Хочешь послушать?", sn),
		}
	case "en":
		v = []string{
			fmt.Sprintf("Ho ho ho! I can't do that, I'm just %s and I only know Christmas magic. Which reindeer is your favourite, %s?", sn, name),
			"Hmm, that's not something Santa does. I'm here for Christmas magic only! Shall we talk about the elves or the sleigh?",
			fmt.Sprintf("Ho ho ho, still just %s here! I can't say that, but I can tell you about my sleigh. Would you like to hear it?", sn),
		}
	default:
		v = []string{
			fmt.Sprintf("Ho-ho-hoo! Seda ma ei tee, mina olen lihtsalt %s ja tean ainult jõuluvõlu. Milline põhjapõder on sinu lemmik, %s?", sn, name),
			"Hmm, see ei ole midagi, mida jõuluvana teeb. Mina olen siin ainult jõuluvõlu jaoks! Räägime päkapikkudest või saanist?",
			fmt.Sprintf("Ho-ho-hoo, siin on ikka lihtsalt %s! Seda ma öelda ei saa, aga võin sulle oma saanist rääkida. Tahad kuulda?", sn),
		}
	}
	return pickVariant(hist, v)
}

// pickVariant returns the first variant Santa has not yet said in this call, else cycles.
func pickVariant(hist []Line, v []string) string {
	used := 0
	for _, x := range v {
		for _, l := range hist {
			if l.Role == "santa" && l.Text == x {
				used++
				break
			}
		}
	}
	for _, x := range v {
		seen := false
		for _, l := range hist {
			if l.Role == "santa" && l.Text == x {
				seen = true
				break
			}
		}
		if !seen {
			return x
		}
	}
	return v[used%len(v)]
}

// lastDistressKind finds the kind of the most recent distress line in the history.
func lastDistressKind(h []Line) (string, bool) {
	for i := len(h) - 1; i >= 0; i-- {
		if h[i].Role == "santa" {
			continue
		}
		if ok, kind := DetectDistress(h[i].Text); ok {
			return kind, true
		}
	}
	return "", false
}
