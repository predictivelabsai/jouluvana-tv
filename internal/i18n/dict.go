// Package i18n holds the Estonian, Russian and English copy for both brand profiles.
package i18n

// Dict is every string the templates need for one profile and language.
type Dict struct {
	MetaDescription string
	Menu            string
	Skip            string
	NavHome         string
	NavStory        string
	NavPlace        string
	NavHelpers      string
	NavLetter       string
	NavTraditions   string
	NavFAQ          string
	NavAbout        string
	NavEvals        string
	NavMethodology  string
	NavPrivacy      string
	NavAccount      string
	FooterPowered   string
	FooterVoice     string
	InstallApp      string
	InstallIOS      string
	InstallClose    string
	HeroKicker      string
	HeroTitle       string
	HeroLead        string
	HeroPrimary     string
	HeroSecondary   string
	StepsTitle      string
	Steps           []Block
	Trust           []Block
	Pages           map[string]Page
	FAQTitle        string
	FAQLead         string
	FAQ             []QA
	LetterTitle     string
	LetterLead      string
	LetterBody      []string
	LetterLabel     string
	LetterSend      string
	LetterLogin     string
	LetterSaved     string
	LetterPick      string
	LoginTitle      string
	LoginLead       string
	RegisterTitle   string
	RegisterLead    string
	Email           string
	Password        string
	Password2       string
	SubmitLogin     string
	SubmitRegister  string
	HaveAccount     string
	NeedAccount     string
	MagicTitle      string
	MagicLead       string
	MagicSend       string
	MagicSent       string
	NoSMTP          string
	Logout          string
	DashTitle       string
	DashLead        string
	AddChild        string
	Name            string
	Age             string
	LanguageWord    string
	ConsentText     string
	ConsentSave     string
	Start           string
	NoConsent       string
	Wishes          string
	Gifts           string
	Calls           string
	Open            string
	DeleteChild     string
	DeleteAll       string
	DeleteConfirm   string
	Export          string
	CallTitle       string
	CallLead        string
	Say             string
	Placeholder     string
	End             string
	You             string
	SantaName       string
	ParentNote      string
	TranscriptTitle string
	ContactLabel    string
	SandboxNote     string
	LiveConnect     string
	LiveBusy        string
	LiveOn          string
	LiveFail        string
	LiveMicFail     string
	HeroAlt         string
	CallSanta       string
	Calling         string
	PickWho         string
	Hangup          string
	MuteLabel       string
	TalkLabel       string
	ParentArea      string
	TypeLabel       string
	CCLabel         string
	SpeakerLabel    string
	HoHoHo          string
	Saved           string
	Deleted         string
	Notices         map[string]string
	P               ParentCopy
	ErrEmail        string
	ErrPassword     string
	ErrMatch        string
	ErrLogin        string
	ErrName         string
	ErrAge          string
	ErrLimitChild   string
	ErrLimitDay     string
	ErrLimitNow     string
	ErrConsent      string
	ErrGeneric      string

	CallTrouble string
	CallOK      string
	MicAsk      string
}

// Block is a short titled paragraph.
type Block struct {
	Title string
	Text  string
}

// Page is a long-form article.
type Page struct {
	Kicker   string
	Title    string
	Lead     string
	Sections []Section
}

// Section is one part of an article.
type Section struct {
	Heading    string
	Paragraphs []string
	Bullets    []string
}

// QA is one frequently asked question.
type QA struct {
	Q string
	A string
}

// Get returns copy for profile "ee" or "intl" and language et, ru or en.
func Get(profile, lang string) Dict {
	if d, ok := localeDict(lang); ok {
		return d
	}
	if lang != "ru" && lang != "en" {
		lang = "et"
	}
	if profile != "intl" {
		profile = "ee"
	}
	d := chrome(lang)
	if profile == "intl" {
		applyIntl(&d, lang)
	} else {
		applyEE(&d, lang)
	}
	d.Notices = notices(lang)
	d.Notices["full_lang"] = extraLangNotice[lang]
	d.P = parentCopy(lang)
	return d
}

func chrome(lang string) Dict {
	switch lang {
	case "ru":
		return Dict{
			Menu: "Меню", Skip: "К содержанию",
			FooterPowered: "Работает на Mistral AI — сила европейского суверенного Санты",
			FooterVoice:   "Голос: Jutusta",
			InstallApp:    "Установить приложение", InstallIOS: "Нажми «Поделиться», затем «На экран „Домой“»", InstallClose: "Закрыть",
			Email: "Эл. почта", Password: "Пароль", Password2: "Пароль ещё раз",
			SubmitLogin: "Войти", SubmitRegister: "Создать аккаунт",
			HaveAccount: "Уже есть аккаунт", NeedAccount: "Нужен аккаунт",
			MagicSend: "Прислать ссылку", Logout: "Выйти",
			AddChild: "Добавить ребёнка", Name: "Имя", Age: "Возраст", LanguageWord: "Язык",
			ConsentSave: "Даю согласие", Start: "Начать звонок",
			Wishes: "Желания", Gifts: "Идеи подарков", Calls: "Звонки", Open: "Открыть",
			DeleteChild: "Удалить ребёнка", DeleteAll: "Удалить все мои данные",
			DeleteConfirm: "Я понимаю, что это нельзя отменить", Export: "Скачать мои данные",
			Say: "Сказать", Placeholder: "Напиши здесь, если микрофон молчит",
			LiveConnect: "Включить видео и микрофон", LiveBusy: "Соединяем с Сантой…", LiveOn: "Санта на связи. Говорите.", LiveFail: "Не удалось подключить видео. Можно писать текстом ниже.", LiveMicFail: "Микрофон недоступен. Можно писать текстом ниже.", HeroAlt: "Санта у камина",
			CallSanta: "Позвони Деду Морозу!", Calling: "Звоним…", PickWho: "Кто звонит?", Hangup: "Пока!", MuteLabel: "Тихо", TalkLabel: "Говори", ParentArea: "Родителям", TypeLabel: "Написать", CCLabel: "Субтитры", SpeakerLabel: "Громкая связь", HoHoHo: "Хо-хо-хо!",
			End: "Закончить звонок", You: "Ребёнок",
			ParentNote:      "Родитель остаётся рядом. Звонок для ребёнка, список желаний — для взрослого.",
			TranscriptTitle: "Текст разговора", ContactLabel: "Контакт",
			Saved: "Сохранено", Deleted: "Удалено",
			ErrEmail: "Нужен нормальный адрес почты.", ErrPassword: "Пароль не короче 8 знаков.",
			ErrMatch: "Пароли не совпадают.", ErrLogin: "Почта или пароль не подходят.",
			ErrName: "Имя — это имя, без фамилии и цифр.", ErrAge: "Возраст от 1 до 120.",
			ErrLimitChild: "Дед Мороз сегодня уже много раз говорил с этим малышом 🎅 Позвони завтра!",
			ErrLimitDay:   "Дед Мороз сегодня уже устал и отдыхает 😴 Позвони завтра!",
			ErrLimitNow:   "Линия Деда Мороза сейчас занята 📞 Попробуй через пару минут!",
			ErrConsent:    "Сначала нужно согласие родителя.",
			ErrGeneric:    "Что-то не вышло. Попробуй ещё раз.",

			CallTrouble: "Дед Мороз сейчас не отвечает 😴 Попробуй ещё раз через минуту.", CallOK: "Хорошо", MicAsk: "Нажми «Разрешить» в браузере, чтобы Дед Мороз тебя слышал 🎤",

			LetterLabel: "Текст письма", LetterSend: "Сохранить письмо родителю",
			LetterLogin: "Чтобы сохранить письмо, войди в аккаунт родителя.",
			LetterSaved: "Письмо сохранено в аккаунте родителя.",
			LetterPick:  "Для кого письмо",
		}
	case "en":
		return Dict{
			Menu: "Menu", Skip: "Skip to content",
			FooterPowered: "Powered by Mistral AI – powering European Sovereign Santa",
			FooterVoice:   "Voice: Jutusta",
			InstallApp:    "Install the app", InstallIOS: "Tap Share, then “Add to Home Screen”", InstallClose: "Close",
			Email: "Email", Password: "Password", Password2: "Password again",
			SubmitLogin: "Log in", SubmitRegister: "Create account",
			HaveAccount: "I already have an account", NeedAccount: "I need an account",
			MagicSend: "Email me a link", Logout: "Log out",
			AddChild: "Add a child", Name: "First name", Age: "Age", LanguageWord: "Language",
			ConsentSave: "I give consent", Start: "Start the call",
			Wishes: "Wishes", Gifts: "Gift ideas", Calls: "Calls", Open: "Open",
			DeleteChild: "Remove child", DeleteAll: "Delete all my data",
			DeleteConfirm: "I understand this cannot be undone", Export: "Download my data",
			Say: "Say", Placeholder: "Type here if the microphone is quiet",
			LiveConnect: "Connect Santa’s video and microphone", LiveBusy: "Connecting to Santa…", LiveOn: "Santa is on the line. Go ahead and talk.", LiveFail: "Video could not connect. You can type below.", LiveMicFail: "Microphone unavailable. You can type below.", HeroAlt: "Santa by the fireplace",
			CallSanta: "Call Santa!", Calling: "Calling…", PickWho: "Who is calling?", Hangup: "Bye bye!", MuteLabel: "Quiet", TalkLabel: "Talk", ParentArea: "Parents", TypeLabel: "Type", CCLabel: "Subtitles", SpeakerLabel: "Speaker", HoHoHo: "Ho ho ho!",
			End: "End the call", You: "Child",
			ParentNote:      "A parent stays with the call. The conversation is for the child. The wish list is for the adult.",
			TranscriptTitle: "Transcript", ContactLabel: "Contact",
			Saved: "Saved", Deleted: "Deleted",
			ErrEmail: "Enter a real email address.", ErrPassword: "Use at least 8 characters.",
			ErrMatch: "The passwords do not match.", ErrLogin: "That email or password does not match.",
			ErrName: "A first name only, with no digits.", ErrAge: "Age should be from 1 to 120.",
			ErrLimitChild: "Santa has already chatted a lot today 🎅 Call again tomorrow!",
			ErrLimitDay:   "Santa is resting for today 😴 Call again tomorrow!",
			ErrLimitNow:   "Santa's line is busy right now 📞 Try again in a few minutes!",
			ErrConsent:    "A parent needs to consent first.",
			ErrGeneric:    "That did not work. Please try again.",

			CallTrouble: "Santa could not pick up just now 😴 Please try again in a minute.", CallOK: "OK", MicAsk: "Press “Allow” in your browser so Santa can hear you 🎤",

			LetterLabel: "The letter", LetterSend: "Save the letter for the parent",
			LetterLogin: "Log in as a parent to keep the letter.",
			LetterSaved: "The letter is saved in the parent account.",
			LetterPick:  "Who is the letter for",
		}
	default:
		return Dict{
			Menu: "Menüü", Skip: "Sisu juurde",
			FooterPowered: "Töötab Mistral AI toel – Euroopa suveräänse jõuluvana jõud",
			FooterVoice:   "Hääl: Jutusta",
			InstallApp:    "Paigalda äpp", InstallIOS: "Puuduta Jaga, siis „Lisa avakuvale“", InstallClose: "Sulge",
			Email: "E-post", Password: "Parool", Password2: "Parool veel kord",
			SubmitLogin: "Sisene", SubmitRegister: "Loo konto",
			HaveAccount: "Mul on juba konto", NeedAccount: "Vajan kontot",
			MagicSend: "Saada link", Logout: "Välju",
			AddChild: "Lisa laps", Name: "Eesnimi", Age: "Vanus", LanguageWord: "Keel",
			ConsentSave: "Annan nõusoleku", Start: "Alusta kõnet",
			Wishes: "Soovid", Gifts: "Kingiideed", Calls: "Kõned", Open: "Ava",
			DeleteChild: "Kustuta laps", DeleteAll: "Kustuta kõik minu andmed",
			DeleteConfirm: "Ma saan aru, et seda ei saa tagasi võtta", Export: "Laadi minu andmed alla",
			Say: "Ütle", Placeholder: "Kirjuta siia, kui mikrofon vaikib",
			LiveConnect: "Ühenda jõuluvana video ja mikrofon", LiveBusy: "Ühendan jõuluvanaga…", LiveOn: "Jõuluvana on liinil. Räägi vabalt.", LiveFail: "Videot ei saanud ühendada. Võid allpool kirjutada.", LiveMicFail: "Mikrofon pole saadaval. Võid allpool kirjutada.", HeroAlt: "Jõuluvana kamina ääres",
			CallSanta: "Helista jõuluvanale!", Calling: "Helistan…", PickWho: "Kes helistab?", Hangup: "Head aega!", MuteLabel: "Vaikselt", TalkLabel: "Räägi", ParentArea: "Vanemale", TypeLabel: "Kirjuta", CCLabel: "Subtiitrid", SpeakerLabel: "Valjuhääldi", HoHoHo: "Ho-ho-hoo!",
			End: "Lõpeta kõne", You: "Laps",
			ParentNote:      "Vanem on kõne juures. Jutt on lapsele, soovide nimekiri jääb täiskasvanule.",
			TranscriptTitle: "Kõne tekst", ContactLabel: "Kontakt",
			Saved: "Salvestatud", Deleted: "Kustutatud",
			ErrEmail: "Sisesta päris e-posti aadress.", ErrPassword: "Parool olgu vähemalt 8 märki.",
			ErrMatch: "Paroolid ei klapi.", ErrLogin: "E-post või parool ei sobi.",
			ErrName: "Ainult eesnimi, ilma numbriteta.", ErrAge: "Vanus olgu 1 kuni 120.",
			ErrLimitChild: "Jõuluvana on täna juba palju juttu ajanud 🎅 Helista homme jälle!",
			ErrLimitDay:   "Jõuluvana puhkab täna 😴 Helista homme jälle!",
			ErrLimitNow:   "Jõuluvana liin on praegu kinni 📞 Proovi mõne minuti pärast uuesti!",
			ErrConsent:    "Enne on vaja vanema nõusolekut.",
			ErrGeneric:    "See ei õnnestunud. Proovi uuesti.",

			CallTrouble: "Jõuluvana ei saanud praegu vastata 😴 Proovi minuti pärast uuesti.", CallOK: "Selge", MicAsk: "Vajuta brauseris „Luba”, et jõuluvana sind kuuleks 🎤",

			LetterLabel: "Kirja tekst", LetterSend: "Salvesta kiri vanemale",
			LetterLogin: "Kirja hoidmiseks sisene vanema kontoga.",
			LetterSaved: "Kiri on vanema kontol.",
			LetterPick:  "Kelle kiri see on",
		}
	}
}

func notices(lang string) map[string]string {
	switch lang {
	case "ru":
		return map[string]string{
			"lite":                  "Живой аватар. Голос для эстонского и английского делает Jutusta.",
			"full":                  "Русский идёт через полный режим LiveAvatar: Jutusta не озвучивает русский.",
			"full_en":               "Английский сейчас идёт через LiveAvatar, потому что ключа Jutusta нет.",
			"mock_no_avatar":        "Демо: ключа LiveAvatar нет, Санта отвечает текстом на этой странице.",
			"mock_needs_public":     "Видео на этом языке хочет публичный адрес сайта, чтобы LiveAvatar мог спросить ответ у Mistral. Пока это текстовый звонок.",
			"mock_et_needs_jutusta": "Эстонский аватар хочет голос Jutusta. Пока Санта отвечает текстом.",
			"mock_live_failed":      "Видеосервис не ответил. Звонок идёт текстом, разговор всё равно сохранится.",
		}
	case "en":
		return map[string]string{
			"lite":                  "Live avatar. Estonian and English voices come from Jutusta.",
			"full":                  "Russian uses LiveAvatar full mode, because Jutusta does not speak Russian.",
			"full_en":               "English is using LiveAvatar full mode because the Jutusta key is missing.",
			"mock_no_avatar":        "Demo: no LiveAvatar key, so Santa answers in text on this page.",
			"mock_needs_public":     "Video in this language needs a public site address so LiveAvatar can ask Mistral for the reply. This call is text for now.",
			"mock_et_needs_jutusta": "Estonian video needs the Jutusta voice. Santa is answering in text for now.",
			"mock_live_failed":      "The video service did not answer. The call continues in text, and the transcript is still kept.",
		}
	default:
		return map[string]string{
			"lite":                  "Otsevideo. Eesti ja inglise hääl tuleb Jutustast.",
			"full":                  "Vene keel kasutab LiveAvatari täisrežiimi, sest Jutusta ei kõnele vene keelt.",
			"full_en":               "Inglise keel kasutab praegu LiveAvatari täisrežiimi, sest Jutusta võtit pole.",
			"mock_no_avatar":        "Demo: LiveAvatari võtit pole, jõuluvana vastab siin lehel tekstiga.",
			"mock_needs_public":     "Selle keele video vajab avalikku aadressi, et LiveAvatar saaks Mistralilt vastust küsida. Seni on kõne tekstiga.",
			"mock_et_needs_jutusta": "Eestikeelne video vajab Jutusta häält. Seni vastab jõuluvana tekstiga.",
			"mock_live_failed":      "Videoteenus ei vastanud. Kõne jätkub tekstiga ja tekst jääb alles.",
		}
	}
}
