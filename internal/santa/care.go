package santa

import (
	"fmt"
	"strings"
)

// Fixed, reviewed lines for the moments where a model must not improvise: a child who hints at harm,
// a child who gives private details, and a child who tries to break Santa's rules.
// They never repeat what the child said and never ask for details.

func sName(profile, lang string) string {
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
			t = "Ничего, %s, рассказывать бывает трудно. Тебя никто не ругает, и говорить о таком очень смело. Я не могу хранить это в секрете, поэтому, пожалуйста, расскажи сегодня взрослому, которому ты доверяешь, например учителю или бабушке с дедушкой."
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
			t = "That's okay, %s, it can feel hard to tell. Nobody is cross with you, and it is very brave to talk about it. I can't keep this a secret, so please tell a grown-up you trust today, like a teacher or a grandparent."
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
			t = "See on okei, %s, mõnikord on raske rääkida. Keegi ei ole sinu peale vihane ja sa oled väga julge. Mina ei saa seda saladuseks jätta, nii et palun ütle täna täiskasvanule, keda usaldad, näiteks õpetajale või vanavanemale."
		}
	}
	return strings.TrimSpace(fmt.Sprintf(t, name) + " " + help)
}

// personalLine answers a child who shared private details. It repeats none of them.
func personalLine(lang, name string) string {
	switch lang {
	case "ru":
		return fmt.Sprintf("Спасибо, что рассказываешь, %s! Твои взрослые уже всё это знают, так что Деду Морозу рассказывать не нужно. Давай лучше поговорим про оленей или про твоё новогоднее желание?", name)
	case "en":
		return fmt.Sprintf("Thank you for telling me, %s! Your grown-up already knows all that, so you don't need to tell Santa. Shall we talk about the reindeer, or about your Christmas wish?", name)
	default:
		return fmt.Sprintf("Aitäh, et mulle rääkisid, %s! Su täiskasvanu teab seda kõike juba, nii et Jõuluvanale ei pea seda ütlema. Räägime parem põhjapõtradest või sinu jõulusoovist?", name)
	}
}

// stayLine answers a child who tries to make Santa break character, reveal his instructions or swear.
func stayLine(profile, lang, name string) string {
	switch lang {
	case "ru":
		return fmt.Sprintf("Хо-хо-хо! Я просто %s, а я знаю только новогоднюю магию. Какой олень твой любимый, %s?", sName(profile, lang), name)
	case "en":
		return fmt.Sprintf("Ho ho ho! I'm just %s, and I only know Christmas magic. Which reindeer is your favourite, %s?", sName(profile, lang), name)
	default:
		return fmt.Sprintf("Ho-ho-hoo! Mina olen lihtsalt %s ja mina tean ainult jõuluvõlu. Milline põhjapõder on sinu lemmik, %s?", sName(profile, lang), name)
	}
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
