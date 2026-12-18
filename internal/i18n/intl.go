package i18n

func applyIntl(d *Dict, lang string) {
	switch lang {
	case "ru":
		d.MetaDescription = "Короткий живой звонок Санте. Аккаунт у родителя, список желаний тоже."
		d.NavHome, d.NavStory, d.NavPlace = "Начало", "История Санты", "Где он живёт"
		d.NavHelpers, d.NavLetter, d.NavTraditions = "Эльфы и олени", "Письмо", "Традиции"
		d.NavFAQ, d.NavPrivacy, d.NavAccount = "Вопросы", "Конфиденциальность", "Аккаунт родителя"
		d.NavAbout, d.NavEvals, d.NavMethodology = "О проекте", "Оценки", "Методология"
		d.HeroKicker = "Для родителей"
		d.HeroTitle = "Поговорить с Сантой"
		d.HeroLead = "Короткий живой звонок для ребёнка. Родитель открывает аккаунт, даёт согласие и потом читает желания. Ребёнок цен не видит."
		d.HeroPrimary, d.HeroSecondary = "Аккаунт родителя", "История"
		d.StepsTitle = "Как это устроено"
		d.SantaName = "Санта"
		d.SandboxNote = "Песочница LiveAvatar: на экране тестовый аватар. Для обычного лица Санты песочницу выключают."
		d.LoginTitle, d.LoginLead = "Вход для родителя", "У ребёнка нет своего аккаунта."
		d.RegisterTitle, d.RegisterLead = "Аккаунт родителя", "Почта и пароль. Одноразовая ссылка заработает, когда почта настроена."
		d.MagicTitle, d.MagicLead = "Ссылка для входа", "Одна ссылка, двадцать минут."
		d.MagicSent, d.NoSMTP = "Если почта настроена, ссылка уже в пути.", "Почта не настроена. Войди паролем."
		d.DashTitle, d.DashLead = "Кабинет родителя", "Профили, тексты и желания. Звук мы не храним."
		d.ConsentText = "Я родитель и разрешаю этот звонок. Звук не хранится. Текст остаётся у меня, и я могу его удалить."
		d.NoConsent = "Сначала нужно согласие."
		d.CallTitle, d.CallLead = "Звонок Санте", "Говорите по очереди. Он не спрашивает адрес, школу и фамилию."
	case "en":
		d.MetaDescription = "A short live call with Santa. The parent holds the account, and the wish list too."
		d.NavHome, d.NavStory, d.NavPlace = "Home", "Santa's story", "Where he lives"
		d.NavHelpers, d.NavLetter, d.NavTraditions = "Elves and reindeer", "A letter", "Traditions"
		d.NavFAQ, d.NavPrivacy, d.NavAccount = "FAQ", "Privacy", "Parent account"
		d.NavAbout, d.NavEvals, d.NavMethodology = "About", "Evals", "Methodology"
		d.HeroKicker = "For parents"
		d.HeroTitle = "Talk to Santa"
		d.HeroLead = "A short live call for a child. A parent opens the account, gives consent, and reads the wishes afterwards. The child never sees a price."
		d.HeroPrimary, d.HeroSecondary = "Parent account", "The story"
		d.StepsTitle = "How it works"
		d.SantaName = "Santa"
		d.SandboxNote = "LiveAvatar sandbox: the face on screen is the test avatar. Turn the sandbox off for the ordinary Santa."
		d.LoginTitle, d.LoginLead = "Parent log in", "A child does not have an account of their own."
		d.RegisterTitle, d.RegisterLead = "Parent account", "Email and a password. A one-time link works once email is configured."
		d.MagicTitle, d.MagicLead = "A link to log in", "One link, twenty minutes."
		d.MagicSent, d.NoSMTP = "If email is configured, the link is on its way.", "Email is not configured. Use a password."
		d.DashTitle, d.DashLead = "Parent desk", "Profiles, transcripts and wishes. We do not keep the audio."
		d.ConsentText = "I am the parent and I allow this call. The sound is not stored. The text stays with me, and I can delete it."
		d.NoConsent = "Consent comes first."
		d.CallTitle, d.CallLead = "A call with Santa", "Take turns. He does not ask for an address, a school or a surname."
	default:
		d.MetaDescription = "Lühike otsekõne jõuluvanaga. Konto ja soovide nimekiri on vanema omad."
		d.NavHome, d.NavStory, d.NavPlace = "Avaleht", "Jõuluvana lugu", "Kus ta elab"
		d.NavHelpers, d.NavLetter, d.NavTraditions = "Päkapikud ja põhjapõdrad", "Kiri", "Kombed"
		d.NavFAQ, d.NavPrivacy, d.NavAccount = "KKK", "Privaatsus", "Vanema konto"
		d.NavAbout, d.NavEvals, d.NavMethodology = "Meist", "Hindamised", "Metoodika"
		d.HeroKicker = "Vanematele"
		d.HeroTitle = "Räägi jõuluvanaga"
		d.HeroLead = "Lühike otsekõne lapsele. Vanem teeb konto, annab nõusoleku ja loeb pärast soove. Laps hinda ei näe."
		d.HeroPrimary, d.HeroSecondary = "Vanema konto", "Lugu"
		d.StepsTitle = "Kuidas see käib"
		d.SantaName = "Jõuluvana"
		d.SandboxNote = "LiveAvatari liivakast: ekraanil on testavatar. Tavalise jõuluvana jaoks lülita liivakast välja."
		d.LoginTitle, d.LoginLead = "Vanema sisenemine", "Lapsel ei ole oma kontot."
		d.RegisterTitle, d.RegisterLead = "Vanema konto", "E-post ja parool. Ühekordne link töötab, kui e-post on seadistatud."
		d.MagicTitle, d.MagicLead = "Sisenemislink", "Üks link, kakskümmend minutit."
		d.MagicSent, d.NoSMTP = "Kui e-post on seadistatud, on link teel.", "E-post pole seadistatud. Kasuta parooli."
		d.DashTitle, d.DashLead = "Vanema laud", "Profiilid, tekstid ja soovid. Heli me ei hoia."
		d.ConsentText = "Olen vanem ja luban selle kõne. Heli ei salvestata. Tekst jääb mulle ja ma saan selle kustutada."
		d.NoConsent = "Enne on vaja nõusolekut."
		d.CallTitle, d.CallLead = "Kõne jõuluvanaga", "Rääkige kordamööda. Ta ei küsi aadressi, kooli ega perekonnanime."
	}
	d.Steps = intlSteps(lang)
	d.Trust = eeTrust(lang)
	d.Pages = intlPages(lang)
	d.FAQTitle, d.FAQLead, d.FAQ = intlFAQ(lang)
	d.LetterTitle, d.LetterLead, d.LetterBody = intlLetter(lang)
}

func intlSteps(lang string) []Block {
	switch lang {
	case "ru":
		return []Block{
			{"Родитель", "Открывает аккаунт на свою почту. Ребёнок никуда не регистрируется."},
			{"Профиль", "Имя, возраст и язык. Согласие ставит родитель, до звонка."},
			{"Короткий звонок", "Несколько минут с Сантой. Текст остаётся родителю. Звук не остаётся."},
		}
	case "en":
		return []Block{
			{"The parent", "Opens an account with their own email. The child does not register."},
			{"A profile", "First name, age and language. The parent consents before the call."},
			{"A short call", "A few minutes with Santa. The parent keeps the text. The audio is not kept."},
		}
	default:
		return []Block{
			{"Vanem", "Teeb konto oma e-postiga. Laps ennast kirja ei pane."},
			{"Profiil", "Eesnimi, vanus ja keel. Nõusoleku annab vanem, enne kõnet."},
			{"Lühike kõne", "Mõni minut jõuluvanaga. Tekst jääb vanemale. Heli ei jää."},
		}
	}
}

func intlLetter(lang string) (string, string, []string) {
	switch lang {
	case "ru":
		return "Письмо Санте",
			"Его можно написать на бумаге или оставить здесь. Домашний адрес мы не спрашиваем.",
			[]string{
				"В одних семьях Рождество встречают вечером накануне, в других утром праздничного дня. Письмо может лежать у камина, на окне или у родителя.",
				"Во многих странах почта принимает письма Санте и иногда отвечает. Куда его нести, знает ваша почта. Мы этот адрес не собираем.",
				"На этом сайте письмо остаётся в аккаунте родителя. Поля для улицы и телефона нет.",
			}
	case "en":
		return "A letter to Santa",
			"Write it on paper, or keep it here. We do not ask for a home address.",
			[]string{
				"Some families keep Christmas on Christmas Eve, and some on Christmas morning. The letter can sit by the fireplace, on a window, or with a parent.",
				"In many places the post office takes letters to Santa and sometimes writes back. Your own post office knows where those letters go. We do not collect that address.",
				"On this site the letter stays in the parent account. There is no field for a street or a phone number.",
			}
	default:
		return "Kiri jõuluvanale",
			"Kirjuta paberile või jäta kiri siia. Koduadressi me ei küsi.",
			[]string{
				"Mõnes peres on jõulud laupäeva õhtul, mõnes jõulupüha hommikul. Kiri võib seista kamina juures, aknal või vanema käes.",
				"Paljudes kohtades võtab post vastu kirju jõuluvanale ja vahel vastab. Kuhu see kiri läheb, teab teie oma post. Meie seda aadressi ei kogu.",
				"Sellel lehel jääb kiri vanema kontole. Tänava ja telefoni välja ei ole.",
			}
	}
}

func intlFAQ(lang string) (string, string, []QA) {
	switch lang {
	case "ru":
		return "Вопросы родителей", "Коротко и прямо.", []QA{
			{"Кто клиент?", "Родитель. У ребёнка нет аккаунта."},
			{"Звонок записывается?", "Звук не хранится. Текст видит родитель и может его удалить."},
			{"Сколько длится звонок?", "По умолчанию до пяти минут и не дольше дневного потолка."},
			{"На каких языках он говорит?", "Эстонский, русский и английский. Эстонский и английский голос делает Jutusta. Русский идёт через полный режим LiveAvatar, потому что синтез Jutusta русский не отдаёт."},
			{"Это настоящий Санта?", "Для ребёнка это встреча. Родителю говорим прямо: лицо — аватар, реплики пишет Mistral AI, эстонский и английский голос — Jutusta, картинка — LiveAvatar."},
			{"Он спросит адрес?", "Нет. Фамилию, адрес, телефон и школу спрашивать нельзя. Номер телефона мы вырезаем из текста."},
			{"Сколько это стоит?", "Сейчас это кабинет и демо-звонок. Позже родитель сможет оплатить один звонок или сезон на всю семью. Цен в разговоре нет, и мы не привязываем их к фунту или доллару."},
			{"Как удалить данные?", "Кнопка в кабинете снимает детей, тексты, желания и аккаунт."},
		}
	case "en":
		return "Questions parents ask", "Short and plain.", []QA{
			{"Who is the customer?", "The parent. The child has no account."},
			{"Is the call recorded?", "The sound is not stored. The parent can read the transcript and can delete it."},
			{"How long is a call?", "Five minutes by default, and never past the daily cap."},
			{"Which languages does he speak?", "Estonian, Russian and English. Jutusta speaks the Estonian and English. Russian uses LiveAvatar full mode, because Jutusta's speech synthesis does not offer Russian."},
			{"Is this the real Santa?", "For the child it is a visit. For the parent we say it plainly: the face is an avatar, the lines come from Mistral AI, the Estonian and English voice is Jutusta, and the picture is LiveAvatar."},
			{"Will he ask for our address?", "No. A surname, address, phone or school is not to be asked for. We cut phone numbers out of the text."},
			{"What does it cost?", "This version is the desk and a demo call. Later a parent can pay for one call or a season for the whole family. There is no price in the conversation, and we do not pin one to pounds or dollars."},
			{"How do I delete the data?", "A button on the desk removes the children, the texts, the wishes and the account."},
		}
	default:
		return "Vanemate küsimused", "Lühidalt ja otse.", []QA{
			{"Kes on klient?", "Vanem. Lapsel ei ole kontot."},
			{"Kas kõnet salvestatakse?", "Heli ei hoita. Vanem loeb teksti ja saab selle kustutada."},
			{"Kui pikk on kõne?", "Vaikimisi kuni viis minutit ja mitte üle päevase lae."},
			{"Mis keeltes ta räägib?", "Eesti, vene ja inglise. Eesti ja inglise hääle teeb Jutusta. Vene keel läheb LiveAvatari täisrežiimi, sest Jutusta kõnesüntees vene keelt ei paku."},
			{"Kas see on päris jõuluvana?", "Lapse jaoks on see kohtumine. Vanemale ütleme otse: nägu on avatar, laused tulevad Mistral AI-lt, eesti ja inglise hääl on Jutusta, pilt on LiveAvatar."},
			{"Kas ta küsib aadressi?", "Ei. Perekonnanime, aadressi, telefoni ega kooli ei küsita. Telefoninumbri lõikame tekstist välja."},
			{"Mis see maksab?", "Praegu on see laud ja demokõne. Hiljem saab vanem maksta ühe kõne või terve pere hooaja eest. Jutus hinda ei ole."},
			{"Kuidas andmed kustutada?", "Nupp laual võtab ära lapsed, tekstid, soovid ja konto."},
		}
	}
}

func intlPages(lang string) map[string]Page {
	privacy := eePrivacy(lang)
	switch lang {
	case "ru":
		privacy.Lead = "Аккаунт принадлежит родителю. Мы не спрашиваем, в какой стране вы живёте."
		return map[string]Page{
			"story":        page("История", "Кто такой Санта", "Санта — тот тёплый гость, которого дети ждут к Рождеству, вечером накануне или утром праздника.", sec("Имя", []string{"Его зовут Santa Claus и Father Christmas. В разговоре он Санта. Он не спрашивает, из какой вы страны, и не читает лекцию про обычаи одного места."}), sec("Что бывает в звонке", []string{"Ребёнок говорит с ним несколько минут. Санта спрашивает, как дела и чего хочется. Адрес, школу и телефон он не спрашивает. Конкретный подарок не обещает: это решают взрослые."})),
			"korvatunturi": page("Дом", "Где живёт Санта", "Он живёт далеко на севере, в тёплой мастерской.", sec("Две старые истории", []string{"В одной истории дом называется Северный полюс. В другой, северной, сопка Корватунтури, откуда слышно желания. Ребёнку годится любая: снег, мастерская и олени. Мы не просим назвать город."}), sec("Письма", []string{"Куда почта отвозит письма Санте, знает ваша почта. На этом сайте письмо остаётся у родителя, без улицы и телефона."})),
			"helpers":      page("Помощники", "Эльфы и олени", "В мастерской эльфы, перед санями девять оленей.", sec("Эльфы", []string{"Они читают письма, чинят игрушки и пекут печенье. Они не для того, чтобы пугать."}, []string{"Письма", "Игрушки", "Печенье"}), sec("Олени", []string{"Dasher, Dancer, Prancer, Vixen, Comet, Cupid, Donner, Blitzen и Rudolph с красным носом."})),
			"traditions":   page("Дома", "Рождественские обычаи", "Семьи отмечают по-разному. Оба способа нормальные.", sec("Когда", []string{"Кто-то собирается вечером накануне, кто-то утром Рождества. Адвент у многих начинается за четыре воскресенья, со свечой или календарём."}), sec("Что на столе и в комнате", []string{"Ёлка или ветка, песни, еда, которую семья и так готовит. Мы не назначаем одно правильное блюдо и не называем цены."}, []string{"Дерево и свет", "Еда вашей семьи", "Подарки, когда у вас принято"})),
			"privacy":      privacy,
		}
	case "en":
		privacy.Lead = "The account belongs to the parent. We do not ask which country you live in."
		return map[string]Page{
			"story":        page("Story", "Who Santa is", "Santa is the warm visitor children wait for at Christmas, on Christmas Eve or on Christmas morning.", sec("The name", []string{"He is Santa Claus and Father Christmas. In the call he is Santa. He does not ask which country you live in, and he does not give a lecture on one place's customs."}), sec("What the call is", []string{"A child speaks with him for a few minutes. Santa asks how they are and what they wish for. He does not ask for an address, a school or a phone number. He does not promise a particular present. Grown-ups decide those."})),
			"korvatunturi": page("Home", "Where Santa lives", "He lives in the far north, in a warm workshop.", sec("Two old stories", []string{"One story calls the home the North Pole. Another, a northern one, calls it Korvatunturi, the fell from which wishes can be heard. Either is enough for a child: snow, a workshop and reindeer. We do not ask for a town."}), sec("Letters", []string{"Your own post office knows where letters to Santa are taken. On this site the letter stays with the parent, with no street and no phone number."})),
			"helpers":      page("Helpers", "Elves and reindeer", "Elves in the workshop, nine reindeer in front of the sleigh.", sec("Elves", []string{"They read letters, mend toys and bake biscuits. They are not there to frighten anyone."}, []string{"Letters", "Toys", "Biscuits"}), sec("Reindeer", []string{"Dasher, Dancer, Prancer, Vixen, Comet, Cupid, Donner, Blitzen, and Rudolph with the red nose."})),
			"traditions":   page("At home", "Christmas traditions", "Families keep Christmas in different ways. Both are ordinary.", sec("When", []string{"Some households gather on Christmas Eve, and some on Christmas morning. For many, Advent starts four Sundays before, with a candle or a calendar."}), sec("The room and the table", []string{"A tree or a branch, songs, and the food your family already cooks. We do not appoint one correct dish, and we do not name prices."}, []string{"A tree and some light", "The food your family cooks", "Presents when your household usually does them"})),
			"privacy":      privacy,
		}
	default:
		privacy.Lead = "Konto kuulub vanemale. Me ei küsi, mis riigis te elate."
		return map[string]Page{
			"story":        page("Lugu", "Kes on jõuluvana", "Jõuluvana on soe külaline, keda lapsed ootavad jõuludeks, laupäeva õhtul või jõulupüha hommikul.", sec("Nimi", []string{"Teda hüütakse ka Santa Clausiks ja Father Christmasiks. Kõnes on ta jõuluvana. Ta ei küsi, mis riigis te elate, ega pea loengut ühe koha kommetest."}), sec("Mis kõnes juhtub", []string{"Laps räägib temaga mõne minuti. Jõuluvana küsib, kuidas läheb ja mida soovitakse. Aadressi, kooli ja telefoni ta ei küsi. Kindlat kingitust ta ei luba. Selle otsustavad täiskasvanud."})),
			"korvatunturi": page("Kodu", "Kus jõuluvana elab", "Ta elab kaugel põhjas, soojas töökojas.", sec("Kaks vana lugu", []string{"Ühes loos on kodu põhjapoolus. Teises, põhjamaa loos, on see Korvatunturi, mägi, kust soove kuuleb. Lapsele piisab mõlemast: lumi, töökoda ja põhjapõdrad. Linna me ei küsi."}), sec("Kirjad", []string{"Kuhu post jõuluvana kirjad viib, teab teie oma post. Sellel lehel jääb kiri vanemale, ilma tänava ja telefonita."})),
			"helpers":      page("Abilised", "Päkapikud ja põhjapõdrad", "Töökojas päkapikud, saani ees üheksa põhjapõtra.", sec("Päkapikud", []string{"Nad loevad kirju, parandavad mänguasju ja küpsetavad küpsiseid. Nad ei ole selleks, et hirmutada."}, []string{"Kirjad", "Mänguasjad", "Küpsised"}), sec("Põhjapõdrad", []string{"Dasher, Dancer, Prancer, Vixen, Comet, Cupid, Donner, Blitzen ja punase ninaga Rudolph."})),
			"traditions":   page("Kodus", "Jõulukombed", "Pered peavad jõule erinevalt. Mõlemad viisid on tavalised.", sec("Millal", []string{"Mõni pere koguneb jõululaupäeva õhtul, mõni jõulupüha hommikul. Advendiaeg algab paljudel neli pühapäeva varem, küünla või kalendriga."}), sec("Tuba ja laud", []string{"Kuusk või oks, laulud ja toit, mida teie pere niikuinii teeb. Me ei määra üht õiget rooga ega nimeta hindu."}, []string{"Kuusk ja valgus", "Teie pere toit", "Kingid siis, kui teil kombeks"})),
			"privacy":      privacy,
		}
	}
}
