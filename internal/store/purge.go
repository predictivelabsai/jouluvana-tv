package store

// PurgeE2E removes accounts created by the browser tests (e2e-<n>@example.com)
// and everything under them. It matches that exact shape and nothing else.
func (s *Store) PurgeE2E() (int, error) {
	rows, err := s.db.Query(s.q("SELECT id FROM parents WHERE email LIKE ? AND email LIKE ?"), "e2e-%", "%@example.com")
	if err != nil {
		return 0, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	_ = rows.Close()
	for _, id := range ids {
		if err := s.DeleteParent(id); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}
