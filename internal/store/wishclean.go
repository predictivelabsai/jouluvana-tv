package store

import "strings"

// CleanWishes rewrites stored wishes to short item names using clean(lang, body).
// Gift ideas generated from the old text are updated too. If cleaning makes two
// wishes of the same child identical, the later duplicate (and its gifts) is removed.
// It is idempotent. Returns the number of wishes rewritten and removed.
func (s *Store) CleanWishes(clean func(lang, body string) string) (changed, removed int, err error) {
	rows, err := s.AllWishes()
	if err != nil {
		return 0, 0, err
	}
	seen := map[string]bool{}
	for _, w := range rows {
		nb := strings.TrimSpace(clean(w.Lang, w.Body))
		if nb == "" {
			nb = w.Body
		}
		key := w.ChildID + "\x00" + wishKey(nb)
		if seen[key] {
			if err := s.DeleteWish(w.ID); err != nil {
				return changed, removed, err
			}
			removed++
			continue
		}
		seen[key] = true
		if nb != w.Body {
			if err := s.RewriteWish(w.ID, w.Body, nb); err != nil {
				return changed, removed, err
			}
			changed++
		}
	}
	return changed, removed, nil
}
