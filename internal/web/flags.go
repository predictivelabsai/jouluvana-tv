package web

import (
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

type pFlag struct{ Kind, Label string }

var flagLabels = map[string]map[string]string{
	"distress": {
		"et": "⚠️ Laps rääkis hirmust või haiget saamisest. Küsi temalt rahulikult. Lasteabi 116 111",
		"en": "⚠️ Your child talked about fear or being hurt. Please ask them gently. Child helpline 116 111",
		"ru": "⚠️ Ребёнок говорил о страхе или боли. Спокойно спросите его. Телефон доверия 116 111",
	},
	"personal": {
		"et": "Laps ütles isiklikke andmeid (aadress, telefon, kool vm)",
		"en": "Your child shared private details (address, phone, school or similar)",
		"ru": "Ребёнок назвал личные данные (адрес, телефон, школу и т. п.)",
	},
	"unsafe": {
		"et": "Laps proovis panna jõuluvana reegleid rikkuma",
		"en": "Your child tried to make Santa break his rules",
		"ru": "Ребёнок пытался заставить Деда Мороза нарушить правила",
	},
}

func (s *Server) callFlags(callID, lang string) []pFlag {
	fl, _ := s.Store.CallFlags(callID)
	var out []pFlag
	for _, f := range fl {
		lbl := flagLabels[f.Kind][lang]
		if t, ok := santa.Text(lang, "flag_"+f.Kind, "", ""); ok {
			lbl = t
			if f.Kind == "distress" {
				lbl += " " + santa.HelplineNumber[lang]
			}
		}
		if lbl == "" {
			lbl = flagLabels[f.Kind]["en"]
		}
		if lbl != "" {
			out = append(out, pFlag{Kind: f.Kind, Label: lbl})
		}
	}
	return out
}

var _ = store.CallFlag{}
