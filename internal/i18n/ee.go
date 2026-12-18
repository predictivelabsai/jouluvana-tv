package i18n

func applyEE(d *Dict, lang string) {
	switch lang {
	case "ru":
		d.MetaDescription = "Йыулувана.tv — короткий видеозвонок эстонского Йыулувана из Корватунтури. Аккаунт у родителя."
		d.NavHome, d.NavStory, d.NavPlace = "Начало", "История", "Корватунтури"
		d.NavHelpers, d.NavLetter, d.NavTraditions = "Помощники", "Письмо", "Эстонское Рождество"
		d.NavFAQ, d.NavPrivacy, d.NavAccount = "Вопросы", "Конфиденциальность", "Аккаунт родителя"
		d.NavAbout, d.NavEvals, d.NavMethodology = "О проекте", "Оценки", "Методология"
		d.HeroKicker = "Из Корватунтури"
		d.HeroTitle = "Позвони Йыулувана"
		d.HeroLead = "Короткий живой разговор для ребёнка. Аккаунт, согласие и список желаний остаются у родителя."
		d.HeroPrimary, d.HeroSecondary = "Аккаунт родителя", "Читать историю"
		d.StepsTitle = "Как это устроено"
		d.SantaName = "Йыулувана"
		d.SandboxNote = "Песочница LiveAvatar: на экране тестовый аватар, не Йыулувана. Для настоящего лица выключи песочницу."
		d.LoginTitle, d.LoginLead = "Вход для родителя", "Ребёнок аккаунт не заводит."
		d.RegisterTitle, d.RegisterLead = "Аккаунт родителя", "Почта и пароль. Можно и одноразовая ссылка, если почта настроена."
		d.MagicTitle, d.MagicLead = "Ссылка для входа", "Мы пришлём одну ссылку. Она живёт двадцать минут."
		d.MagicSent, d.NoSMTP = "Если почта настроена, ссылка уже в пути.", "Почта не настроена. Войди паролем."
		d.DashTitle, d.DashLead = "Кабинет родителя", "Профили детей, тексты разговоров и желания. Аудио мы не храним."
		d.ConsentText = "Я родитель и разрешаю этот звонок. Запись звука не хранится. Текст остаётся в моём аккаунте, и я могу его удалить."
		d.NoConsent = "Перед звонком нужно согласие."
		d.CallTitle, d.CallLead = "Звонок Йыулувана", "Говорите по очереди. Йыулувана не спрашивает адрес, школу и фамилию."
	case "en":
		d.MetaDescription = "Jõuluvana.tv is a short live call with Estonia's Jõuluvana from Korvatunturi. The parent holds the account."
		d.NavHome, d.NavStory, d.NavPlace = "Home", "His story", "Korvatunturi"
		d.NavHelpers, d.NavLetter, d.NavTraditions = "Elves and reindeer", "A letter", "Estonian Christmas"
		d.NavFAQ, d.NavPrivacy, d.NavAccount = "FAQ", "Privacy", "Parent account"
		d.NavAbout, d.NavEvals, d.NavMethodology = "About", "Evals", "Methodology"
		d.HeroKicker = "From Korvatunturi"
		d.HeroTitle = "Call Jõuluvana"
		d.HeroLead = "A short live conversation for a child. The account, the consent and the wish list stay with the parent."
		d.HeroPrimary, d.HeroSecondary = "Parent account", "Read the story"
		d.StepsTitle = "How it works"
		d.SantaName = "Jõuluvana"
		d.SandboxNote = "LiveAvatar sandbox: the face on screen is the test avatar, not Jõuluvana. Turn the sandbox off for the real one."
		d.LoginTitle, d.LoginLead = "Parent log in", "Children do not get accounts."
		d.RegisterTitle, d.RegisterLead = "Parent account", "Email and a password. A one-time link works too, once email is configured."
		d.MagicTitle, d.MagicLead = "A link to log in", "We send one link. It lasts twenty minutes."
		d.MagicSent, d.NoSMTP = "If email is configured, the link is on its way.", "Email is not configured. Use a password."
		d.DashTitle, d.DashLead = "Parent desk", "Child profiles, transcripts and wishes. We do not keep the audio."
		d.ConsentText = "I am the parent and I allow this call. The sound is not stored. The text stays in my account, and I can delete it."
		d.NoConsent = "The call needs consent first."
		d.CallTitle, d.CallLead = "A call with Jõuluvana", "Take turns. He does not ask for an address, a school or a surname."
	default:
		d.MetaDescription = "Jõuluvana.tv on lühike otsekõne Eesti jõuluvanaga Korvatunturilt. Konto on vanema oma."
		d.NavHome, d.NavStory, d.NavPlace = "Avaleht", "Jõuluvana lugu", "Korvatunturi"
		d.NavHelpers, d.NavLetter, d.NavTraditions = "Päkapikud ja põhjapõdrad", "Kiri", "Eesti jõulud"
		d.NavFAQ, d.NavPrivacy, d.NavAccount = "KKK", "Privaatsus", "Vanema konto"
		d.NavAbout, d.NavEvals, d.NavMethodology = "Meist", "Hindamised", "Metoodika"
		d.HeroKicker = "Korvatunturilt"
		d.HeroTitle = "Helista jõuluvanale"
		d.HeroLead = "Lühike otsekõne lapsele. Konto, nõusolek ja soovide nimekiri jäävad vanemale."
		d.HeroPrimary, d.HeroSecondary = "Vanema konto", "Loe lugu"
		d.StepsTitle = "Kuidas see käib"
		d.SantaName = "Jõuluvana"
		d.SandboxNote = "LiveAvatari liivakast: ekraanil on testavatar, mitte jõuluvana. Päris näo jaoks lülita liivakast välja."
		d.LoginTitle, d.LoginLead = "Vanema sisenemine", "Lapsel ei ole kontot."
		d.RegisterTitle, d.RegisterLead = "Vanema konto", "E-post ja parool. Kui e-post on seadistatud, sobib ka ühekordne link."
		d.MagicTitle, d.MagicLead = "Sisenemislink", "Saadame ühe lingi. See kestab kakskümmend minutit."
		d.MagicSent, d.NoSMTP = "Kui e-post on seadistatud, on link teel.", "E-posti saatmine pole seadistatud. Kasuta parooli."
		d.DashTitle, d.DashLead = "Vanema laud", "Laste profiilid, kõnede tekstid ja soovid. Heli me ei hoia."
		d.ConsentText = "Olen vanem ja luban selle kõne. Heli ei salvestata. Tekst jääb minu kontole ja ma saan selle kustutada."
		d.NoConsent = "Enne kõnet on vaja nõusolekut."
		d.CallTitle, d.CallLead = "Kõne jõuluvanaga", "Rääkige kordamööda. Ta ei küsi aadressi, kooli ega perekonnanime."
	}
	d.Steps = eeSteps(lang)
	d.Trust = eeTrust(lang)
	d.Pages = eePages(lang)
	d.FAQTitle, d.FAQLead, d.FAQ = eeFAQ(lang)
	d.LetterTitle, d.LetterLead, d.LetterBody = eeLetter(lang)
}

func eeSteps(lang string) []Block {
	switch lang {
	case "ru":
		return []Block{
			{"Родитель", "Создаёт аккаунт на свою почту. Ребёнок сам никуда не регистрируется."},
			{"Профиль", "Имя, возраст и язык. Перед звонком родитель отмечает согласие."},
			{"Короткий звонок", "Несколько минут с Йыулувана. Текст остаётся родителю, звук — нет."},
		}
	case "en":
		return []Block{
			{"The parent", "Opens an account with their own email. The child does not register."},
			{"A profile", "First name, age and language. The parent consents before any call."},
			{"A short call", "A few minutes with Jõuluvana. The parent keeps the text. The audio is not kept."},
		}
	default:
		return []Block{
			{"Vanem", "Teeb konto oma e-postiga. Laps ennast ise kirja ei pane."},
			{"Profiil", "Eesnimi, vanus ja keel. Enne kõnet annab vanem nõusoleku."},
			{"Lühike kõne", "Mõni minut jõuluvanaga. Tekst jääb vanemale, heli ei jää."},
		}
	}
}

func eeTrust(lang string) []Block {
	switch lang {
	case "ru":
		return []Block{
			{"Без звукозаписи", "Сырой звук не пишется на диск. Родителю остаётся текст."},
			{"Коротко", "Звонок сам заканчивается. Минуты видео стоят денег, поэтому есть потолок."},
			{"Желания взрослым", "Список и идеи подарков видит только родитель. Ребёнок ссылок не видит."},
		}
	case "en":
		return []Block{
			{"No audio file", "Raw sound is not written to disk. The parent keeps the transcript."},
			{"Kept short", "The call ends itself. Video minutes cost money, so there is a cap."},
			{"Wishes for adults", "Only the parent sees the list and the gift ideas. The child does not see the links."},
		}
	default:
		return []Block{
			{"Heli ei jää", "Toorheli kettale ei kirjutata. Vanemale jääb tekst."},
			{"Lühike", "Kõne lõpeb ise. Video minut maksab, seepärast on lagi."},
			{"Soovid täiskasvanule", "Nimekirja ja kingiideid näeb ainult vanem. Laps linke ei näe."},
		}
	}
}

func eeLetter(lang string) (string, string, []string) {
	switch lang {
	case "ru":
		return "Письмо Йыулувана",
			"Письмо можно написать на бумаге или оставить здесь. Домашний адрес мы не спрашиваем.",
			[]string{
				"В Эстонии Рождество встречают вечером 24 декабря. Письмо часто кладут на подоконник или отдают родителям.",
				"Почта, которая много лет отвечает детям, находится в Рованиеми: Santa Claus’ Main Post Office, FI-96930 Napapiiri, Finland. Это почта, а не наш сбор адресов.",
				"На этом сайте письмо хранится в аккаунте родителя. Поля для улицы и телефона здесь нет.",
			}
	case "en":
		return "A letter to Jõuluvana",
			"Write it on paper, or keep it here. We do not ask for a home address.",
			[]string{
				"In Estonia the heart of Christmas is the evening of 24 December. A letter often sits on the windowsill or is handed to a parent.",
				"The post office that has answered children for years is in Rovaniemi: Santa Claus’ Main Post Office, FI-96930 Napapiiri, Finland. That is a post office, not an address we collect.",
				"On this site the letter stays in the parent account. There is no field for a street or a phone number.",
			}
	default:
		return "Kiri jõuluvanale",
			"Kirjuta paberile või jäta kiri siia. Koduadressi me ei küsi.",
			[]string{
				"Eestis on jõulude süda 24. detsembri õhtu. Kiri jääb sageli aknalauale või antakse vanemale.",
				"Postkontor, mis on lastele aastaid vastanud, on Rovaniemis: Santa Claus’ Main Post Office, FI-96930 Napapiiri, Finland. See on post, mitte aadress, mida meie kogume.",
				"Sellel lehel jääb kiri vanema kontole. Tänava ja telefoni välja siin ei ole.",
			}
	}
}

func eeFAQ(lang string) (string, string, []QA) {
	switch lang {
	case "ru":
		return "Вопросы родителей", "Коротко и прямо.", []QA{
			{"Кто клиент?", "Родитель. У ребёнка нет аккаунта и нет своей почты на этом сайте."},
			{"Звонок записывается?", "Звук не хранится. Текст разговора видит родитель и может его удалить."},
			{"Сколько длится звонок?", "По умолчанию до пяти минут, и не больше дневного потолка. Так встреча остаётся особенной, а минуты видео не утекают."},
			{"На каких языках он говорит?", "Эстонский, русский и английский. Эстонский и английский голос делает Jutusta, потому что у LiveAvatar нет эстонского. Русский идёт через полный режим LiveAvatar: синтез Jutusta русский не отдаёт."},
			{"Это настоящий Йыулувана?", "Для ребёнка это встреча. Родителю говорим прямо: на экране аватар, мысли пишет Mistral AI, эстонский и английский голос — Jutusta, лицо — LiveAvatar."},
			{"Он спросит адрес?", "Нет. Фамилию, адрес, телефон и школу спрашивать ему нельзя. Если ребёнок сам скажет номер, мы вырезаем его из текста."},
			{"Сколько это стоит?", "Эта версия — кабинет и демо-звонок. Дальше, как у других звонков Санте: родитель платит за один звонок или за сезон на всю семью. Ребёнок цен не видит."},
			{"Как удалить данные?", "В кабинете есть кнопка. Она снимает детей, тексты, желания и сам аккаунт."},
		}
	case "en":
		return "Questions parents ask", "Short and plain.", []QA{
			{"Who is the customer?", "The parent. The child has no account and no email of their own on this site."},
			{"Is the call recorded?", "The sound is not stored. The parent can read the transcript and can delete it."},
			{"How long is a call?", "Five minutes by default, and never past the daily cap. The visit stays special, and the video minutes stay bounded."},
			{"Which languages does he speak?", "Estonian, Russian and English. Jutusta speaks the Estonian and English, because LiveAvatar has no Estonian. Russian uses LiveAvatar full mode: Jutusta's speech synthesis does not offer Russian."},
			{"Is this the real Jõuluvana?", "For the child it is a visit. For the parent we say it plainly: the face is an avatar, the lines come from Mistral AI, the Estonian and English voice is Jutusta, and the picture is LiveAvatar."},
			{"Will he ask for our address?", "No. He is not to ask for a surname, address, phone or school. If a child says a phone number, we cut it out of the text."},
			{"What does it cost?", "This version is the desk and a demo call. Later, as with other Santa calls, a parent pays for one call or for a season for the whole family. The child never sees a price."},
			{"How do I delete the data?", "There is a button on the desk. It removes the children, the texts, the wishes and the account."},
		}
	default:
		return "Vanemate küsimused", "Lühidalt ja otse.", []QA{
			{"Kes on klient?", "Vanem. Lapsel ei ole kontot ega oma e-posti sellel lehel."},
			{"Kas kõnet salvestatakse?", "Heli ei hoita. Vanem loeb teksti ja saab selle kustutada."},
			{"Kui pikk on kõne?", "Vaikimisi kuni viis minutit ja mitte üle päevase lae. Kohtumine jääb eriliseks ja videominutid ei jookse üle."},
			{"Mis keeltes ta räägib?", "Eesti, vene ja inglise. Eesti ja inglise hääle teeb Jutusta, sest LiveAvataril ei ole eesti keelt. Vene keel läheb LiveAvatari täisrežiimi: Jutusta kõnesüntees vene keelt ei paku."},
			{"Kas see on päris jõuluvana?", "Lapse jaoks on see kohtumine. Vanemale ütleme otse: nägu on avatar, laused tulevad Mistral AI-lt, eesti ja inglise hääl on Jutusta, pilt on LiveAvatar."},
			{"Kas ta küsib aadressi?", "Ei. Perekonnanime, aadressi, telefoni ega kooli ta küsima ei pea. Kui laps ütleb telefoninumbri, lõikame selle tekstist välja."},
			{"Mis see maksab?", "See versioon on laud ja demokõne. Edaspidi, nagu teistel jõuluvana kõnedel, maksab vanem ühe kõne või terve pere hooaja eest. Laps hinda ei näe."},
			{"Kuidas andmed kustutada?", "Laual on nupp. See võtab ära lapsed, tekstid, soovid ja konto."},
		}
	}
}
