package store

import (
	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
)

// CallFlag marks a call the parent (and staff) should look at: distress, private details shared,
// or a child trying to break Santa's rules.
type CallFlag struct {
	ID        string
	CallID    string
	Kind      string
	CreatedAt string
}

// FlagCall records a concern on a call once per kind.
func (s *Store) FlagCall(callID, kind string) error {
	var n int
	if err := s.db.QueryRow(s.q(`SELECT COUNT(*) FROM call_flags WHERE call_id = ? AND kind = ?`), callID, kind).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err := s.db.Exec(s.q(`INSERT INTO call_flags (id, call_id, kind, created_at) VALUES (?,?,?,?)`), auth.NewID(), callID, kind, nowFine())
	return err
}

// CallFlags lists the concerns recorded on a call.
func (s *Store) CallFlags(callID string) ([]CallFlag, error) {
	rows, err := s.db.Query(s.q(`SELECT id, call_id, kind, created_at FROM call_flags WHERE call_id = ? ORDER BY created_at, id`), callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CallFlag
	for rows.Next() {
		var f CallFlag
		if err := rows.Scan(&f.ID, &f.CallID, &f.Kind, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}
