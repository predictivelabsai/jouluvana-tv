package web

import "github.com/predictivelabsai/jouluvana-tv/internal/store"

var kidEmojis = []string{"🦊", "🐻", "🐰", "🐼", "🦁", "🐯", "🐸", "🦄", "🐧", "🐨", "🐙", "🐵"}

// kidFace gives every child a stable animal and colour from their id, so a
// child can find "their" button without a choice stored anywhere.
func kidFace(id string) (string, int) {
	n := 0
	for _, c := range id {
		n = (n*31 + int(c)) & 0xffff
	}
	return kidEmojis[n%len(kidEmojis)], (n / len(kidEmojis) * 47) % 360
}

func (s *Server) loadKids(v *view, parentID string) {
	kids, _ := s.Store.Children(parentID)
	for _, k := range kids {
		e, h := kidFace(k.ID)
		v.Kids = append(v.Kids, kidCard{ID: k.ID, Name: k.FirstName, Emoji: e, Hue: h, Href: langPath(v.Lang, "/call/"+k.ID)})
	}
	_ = store.Child{}
}
