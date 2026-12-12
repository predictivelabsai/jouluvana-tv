package i18n

// ParentCopy is the text of the parent and guardian area.
type ParentCopy struct {
	Area, AreaShort, GateLead, KidsNote, GateSignIn, GateCreate, GoogleBtn, Or                     string
	UnlockTitle, UnlockLead, UnlockBtn, ErrUnlock, BackToSanta                                     string
	TabKids, TabCalls, TabGifts, TabSettings                                                       string
	Hello, StatKids, StatCalls, StatWishes, StatMinutes                                            string
	ChildrenTitle, ConsentOK, ConsentNo, LastCall, NeverCalled, EditBtn, AddFirst                  string
	CallsTitle, CallsLead, NoCalls, ReadTranscript, NoLines                                        string
	GiftsTitle, GiftsLead, NoWishes, BuyBtn, LettersTitle, GiftNote, NoLetters, NoGifts            string
	SettingsTitle, SignInMethods, PasswordSet, PasswordNone, Connected, ConnectGoogle              string
	NotConnected, DataTitle, LockBtn, LockNote, EditChild, SaveBtn, Back, BackCalls                string
	GoogleFail, GoogleExists, GoogleTaken, GoogleSoon, ChildCalls, SignedInAs, DangerTitle, Sister string
}

func parentCopy(lang string) ParentCopy {
	switch lang {
	case "ru":
		return ParentCopy{
			Area: "Родители и опекуны", AreaShort: "Родители",
			GateLead:   "Здесь родители добавляют детей, читают разговоры с Сантой и видят списки желаний с идеями подарков.",
			KidsNote:   "Детям входить не нужно: они просто звонят Санте. Эта часть только для взрослых.",
			GateSignIn: "Войти", GateCreate: "Создать аккаунт", GoogleBtn: "Продолжить через Google", Or: "или",
			UnlockTitle: "Только для взрослых", UnlockLead: "Подтвердите, что это вы. Введите пароль, и откроется раздел для родителей. Через полчаса без действий он закроется сам.",
			UnlockBtn: "Открыть", ErrUnlock: "Пароль не подошёл.", BackToSanta: "К Санте",
			TabKids: "Дети", TabCalls: "Звонки", TabGifts: "Желания и подарки", TabSettings: "Настройки",
			Hello: "Здравствуйте", StatKids: "Детей", StatCalls: "Звонков", StatWishes: "Желаний", StatMinutes: "Минут с Сантой",
			ChildrenTitle: "Дети", ConsentOK: "Согласие дано", ConsentNo: "Нужно согласие", LastCall: "Последний звонок", NeverCalled: "Ещё не звонил(а)", EditBtn: "Изменить",
			AddFirst:   "Добавьте первого ребёнка, и Санта будет ждать его звонка.",
			CallsTitle: "История звонков", CallsLead: "Каждый разговор с Сантой можно прочитать здесь. Видите только вы.",
			NoCalls: "Звонков пока нет. Когда ребёнок позвонит Санте, разговор появится здесь.", ReadTranscript: "Читать разговор", NoLines: "В этом звонке не записано ни одной реплики.",
			GiftsTitle: "Желания и идеи подарков", GiftsLead: "Что ребёнок рассказал Санте, и что можно подарить. Ребёнок этого не видит.",
			NoWishes: "Желаний пока нет. Они появятся после разговора с Сантой.", BuyBtn: "Купить", LettersTitle: "Письма Санте", NoLetters: "Писем пока нет.",
			GiftNote: "Ссылки ведут на поиск в магазинах. Выбирайте сами.", NoGifts: "Идей пока нет.",
			SettingsTitle: "Настройки", SignInMethods: "Способы входа", PasswordSet: "Пароль задан", PasswordNone: "Пароля нет, вход через Google",
			Connected: "Google подключён", ConnectGoogle: "Подключить Google", NotConnected: "Google не подключён",
			DataTitle: "Ваши данные", LockBtn: "Закрыть раздел для родителей", LockNote: "Раздел закрывается сам через 30 минут и когда ребёнок открывает Санту.",
			EditChild: "Профиль ребёнка", SaveBtn: "Сохранить", Back: "← Дети", BackCalls: "← Звонки",
			GoogleFail: "Вход через Google не удался. Попробуйте ещё раз.", GoogleExists: "С этой почтой уже есть аккаунт с паролем. Войдите с паролем, а Google подключите в настройках.",
			GoogleTaken: "Этот аккаунт Google уже подключён к другому профилю.", GoogleSoon: "Вход через Google скоро появится.",
			ChildCalls: "Звонки ребёнка", SignedInAs: "Вы вошли как", DangerTitle: "Удаление",
			Sister: "Сестринский канал: Tehisaru.tv – ИИ-новости на эстонском (бета)",
		}
	case "en":
		return ParentCopy{
			Area: "Parents & guardians", AreaShort: "Parents",
			GateLead:   "This is where parents add children, read the chats with Santa, and see wish lists with gift ideas.",
			KidsNote:   "Children never sign in. They just call Santa. This part is for grown-ups only.",
			GateSignIn: "Sign in", GateCreate: "Create an account", GoogleBtn: "Continue with Google", Or: "or",
			UnlockTitle: "Grown-ups only", UnlockLead: "Please confirm it is you. Enter your password to open the parents' area. It closes by itself after 30 quiet minutes.",
			UnlockBtn: "Open", ErrUnlock: "That password did not match.", BackToSanta: "Back to Santa",
			TabKids: "Children", TabCalls: "Calls", TabGifts: "Wishes & gifts", TabSettings: "Settings",
			Hello: "Hello", StatKids: "Children", StatCalls: "Calls", StatWishes: "Wishes", StatMinutes: "Minutes with Santa",
			ChildrenTitle: "Children", ConsentOK: "Consent given", ConsentNo: "Consent needed", LastCall: "Last call", NeverCalled: "No calls yet", EditBtn: "Edit",
			AddFirst:   "Add your first child and Santa will be waiting for the call.",
			CallsTitle: "Call history", CallsLead: "Every chat with Santa can be read here. Only you can see it.",
			NoCalls: "No calls yet. When a child calls Santa, the chat shows up here.", ReadTranscript: "Read the chat", NoLines: "No lines were recorded in this call.",
			GiftsTitle: "Wishes & gift ideas", GiftsLead: "What each child told Santa, and what you could get. Children never see this.",
			NoWishes: "No wishes yet. They appear after a chat with Santa.", BuyBtn: "Buy", LettersTitle: "Letters to Santa", NoLetters: "No letters yet.",
			GiftNote: "Links open a shop search. You choose what to buy.", NoGifts: "No ideas yet.",
			SettingsTitle: "Settings", SignInMethods: "Ways to sign in", PasswordSet: "Password is set", PasswordNone: "No password, you sign in with Google",
			Connected: "Google is connected", ConnectGoogle: "Connect Google", NotConnected: "Google is not connected",
			DataTitle: "Your data", LockBtn: "Lock the parents' area", LockNote: "It also locks by itself after 30 minutes, and whenever a child opens Santa.",
			EditChild: "Child profile", SaveBtn: "Save", Back: "← Children", BackCalls: "← Calls",
			GoogleFail: "Google sign-in did not work. Please try again.", GoogleExists: "There is already a password account with this email. Sign in with the password, then connect Google in Settings.",
			GoogleTaken: "That Google account is already linked to another profile.", GoogleSoon: "Google sign-in is coming soon.",
			ChildCalls: "This child's calls", SignedInAs: "Signed in as", DangerTitle: "Deletion",
			Sister: "Sister channel: Tehisaru.tv – Estonian AI news TV (beta)",
		}
	}
	return ParentCopy{
		Area: "Vanemad ja eestkostjad", AreaShort: "Vanemad",
		GateLead:   "Siin lisavad vanemad lapsed, loevad Jõuluvanaga peetud vestlusi ja näevad soovinimekirju koos kinkeideedega.",
		KidsNote:   "Lapsed ei logi kunagi sisse. Nad lihtsalt helistavad Jõuluvanale. See osa on ainult täiskasvanutele.",
		GateSignIn: "Logi sisse", GateCreate: "Loo konto", GoogleBtn: "Jätka Google'iga", Or: "või",
		UnlockTitle: "Ainult täiskasvanutele", UnlockLead: "Kinnita, et see oled sina. Sisesta parool ja vanemate ala avaneb. Poole tunni pärast sulgub see ise.",
		UnlockBtn: "Ava", ErrUnlock: "Parool ei sobinud.", BackToSanta: "Tagasi Jõuluvana juurde",
		TabKids: "Lapsed", TabCalls: "Kõned", TabGifts: "Soovid ja kingid", TabSettings: "Seaded",
		Hello: "Tere", StatKids: "Last", StatCalls: "Kõnet", StatWishes: "Soovi", StatMinutes: "Minutit Jõuluvanaga",
		ChildrenTitle: "Lapsed", ConsentOK: "Nõusolek antud", ConsentNo: "Nõusolek puudub", LastCall: "Viimane kõne", NeverCalled: "Kõnesid veel pole", EditBtn: "Muuda",
		AddFirst:   "Lisa esimene laps ja Jõuluvana jääb kõnet ootama.",
		CallsTitle: "Kõneajalugu", CallsLead: "Iga vestluse Jõuluvanaga saab siit läbi lugeda. Näed seda ainult sina.",
		NoCalls: "Kõnesid veel pole. Kui laps Jõuluvanale helistab, ilmub vestlus siia.", ReadTranscript: "Loe vestlust", NoLines: "Selles kõnes ei salvestatud ühtegi rida.",
		GiftsTitle: "Soovid ja kinkeideed", GiftsLead: "Mida laps Jõuluvanale rääkis ja mida võiksid kinkida. Laps seda ei näe.",
		NoWishes: "Soove veel pole. Need ilmuvad pärast vestlust Jõuluvanaga.", BuyBtn: "Osta", LettersTitle: "Kirjad Jõuluvanale", NoLetters: "Kirju veel pole.",
		GiftNote: "Lingid viivad poeotsingusse. Valid ise, mida osta.", NoGifts: "Ideid veel pole.",
		SettingsTitle: "Seaded", SignInMethods: "Sisselogimise viisid", PasswordSet: "Parool on olemas", PasswordNone: "Parooli pole, logid sisse Google'iga",
		Connected: "Google on ühendatud", ConnectGoogle: "Ühenda Google", NotConnected: "Google pole ühendatud",
		DataTitle: "Sinu andmed", LockBtn: "Lukusta vanemate ala", LockNote: "See lukustub ise 30 minuti pärast ja iga kord, kui laps Jõuluvana avab.",
		EditChild: "Lapse profiil", SaveBtn: "Salvesta", Back: "← Lapsed", BackCalls: "← Kõned",
		GoogleFail: "Google'iga sisselogimine ei õnnestunud. Proovi uuesti.", GoogleExists: "Selle e-posti peal on juba parooliga konto. Logi sisse parooliga ja ühenda Google seadetes.",
		GoogleTaken: "See Google'i konto on juba teise profiiliga seotud.", GoogleSoon: "Google'iga sisselogimine tuleb varsti.",
		ChildCalls: "Lapse kõned", SignedInAs: "Sisse logitud:", DangerTitle: "Kustutamine",
		Sister: "Sõsarkanal: Tehisaru.tv – AI-uudiste TV (beeta)",
	}
}
