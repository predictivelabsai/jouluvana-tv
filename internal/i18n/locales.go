package i18n

import (
	"embed"
	"encoding/json"
	"sync"

	"github.com/predictivelabsai/jouluvana-tv/internal/langs"
)

// The added languages (fi, fr, sv, da, lt, lv) keep their whole Dict in one JSON file each.
// They have one copy for both brand profiles: the international copy, written natively.
//
//go:embed locales/*.json
var localeFS embed.FS

var (
	localeMu    sync.Mutex
	localeCache = map[string]Dict{}
)

// extraLangNotice is the parent notice for a FULL-mode call in an added language.
var extraLangNotice = map[string]string{
	"et": "See keel kasutab LiveAvatari enda häält ja kõnetuvastust. Jõuluvana sõnad tulevad ikka Mistral AI-lt.",
	"ru": "Этот язык использует собственный голос и распознавание речи LiveAvatar. Слова Санты по-прежнему пишет Mistral AI.",
	"en": "This language uses LiveAvatar's own voice and speech recognition. Santa's words still come from Mistral AI.",
}

func localeDict(lang string) (Dict, bool) {
	if !langs.Extra(lang) {
		return Dict{}, false
	}
	localeMu.Lock()
	defer localeMu.Unlock()
	if d, ok := localeCache[lang]; ok {
		return clone(d), true
	}
	raw, err := localeFS.ReadFile("locales/" + lang + ".json")
	if err != nil {
		return Dict{}, false
	}
	base := Get("intl", "en")
	d := base
	if err := json.Unmarshal(raw, &d); err != nil {
		return Dict{}, false
	}
	localeCache[lang] = d
	return clone(d), true
}

// clone copies the maps so a caller cannot change the cached Dict.
func clone(d Dict) Dict {
	n := map[string]string{}
	for k, v := range d.Notices {
		n[k] = v
	}
	d.Notices = n
	return d
}
