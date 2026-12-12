package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
)

// CreateUnlock stores a short-lived "parent mode" token and returns the raw
// cookie value. A device session lets a child call Santa; only an unlock lets
// anyone see the parent area.
func (s *Store) CreateUnlock(parentID string, ttl time.Duration) (string, error) {
	raw, sum, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	exp := time.Now().UTC().Add(ttl).Format(time.RFC3339)
	_, err = s.db.Exec(s.q(`INSERT INTO unlocks (token_hash, parent_id, expires_at) VALUES (?,?,?)`), sum, parentID, exp)
	return raw, err
}

// ParentByUnlock returns the parent for a live unlock token and slides its
// expiry forward by ttl.
func (s *Store) ParentByUnlock(raw string, ttl time.Duration) (Parent, error) {
	if raw == "" {
		return Parent{}, ErrNotFound
	}
	sum := auth.HashToken(raw)
	var id, exp string
	err := s.db.QueryRow(s.q(`SELECT parent_id, expires_at FROM unlocks WHERE token_hash = ?`), sum).Scan(&id, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return Parent{}, ErrNotFound
	}
	if err != nil {
		return Parent{}, err
	}
	t, err := time.Parse(time.RFC3339, exp)
	if err != nil || time.Now().After(t) {
		_, _ = s.db.Exec(s.q(`DELETE FROM unlocks WHERE token_hash = ?`), sum)
		return Parent{}, ErrNotFound
	}
	next := time.Now().UTC().Add(ttl).Format(time.RFC3339)
	_, _ = s.db.Exec(s.q(`UPDATE unlocks SET expires_at = ? WHERE token_hash = ?`), next, sum)
	return s.ParentByID(id)
}

// DeleteUnlock ends parent mode.
func (s *Store) DeleteUnlock(raw string) error {
	if raw == "" {
		return nil
	}
	_, err := s.db.Exec(s.q(`DELETE FROM unlocks WHERE token_hash = ?`), auth.HashToken(raw))
	return err
}

// PurgeExpiredUnlocks drops dead tokens.
func (s *Store) PurgeExpiredUnlocks() {
	_, _ = s.db.Exec(s.q(`DELETE FROM unlocks WHERE expires_at < ?`), time.Now().UTC().Format(time.RFC3339))
}

// ParentByIdentity finds the account linked to an external sign-in.
func (s *Store) ParentByIdentity(provider, subject string) (Parent, error) {
	var id string
	err := s.db.QueryRow(s.q(`SELECT parent_id FROM identities WHERE provider = ? AND subject = ?`), provider, subject).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Parent{}, ErrNotFound
	}
	if err != nil {
		return Parent{}, err
	}
	return s.ParentByID(id)
}

// LinkIdentity ties an external sign-in to an account. Linking twice is fine.
func (s *Store) LinkIdentity(provider, subject, parentID, email string) error {
	_, err := s.db.Exec(s.q(`INSERT INTO identities (provider, subject, parent_id, email, created_at) VALUES (?,?,?,?,?) ON CONFLICT (provider, subject) DO NOTHING`),
		provider, subject, parentID, email, now())
	return err
}

// HasIdentity reports whether the account has a linked sign-in provider.
func (s *Store) HasIdentity(parentID, provider string) bool {
	var n int
	err := s.db.QueryRow(s.q(`SELECT COUNT(*) FROM identities WHERE parent_id = ? AND provider = ?`), parentID, provider).Scan(&n)
	return err == nil && n > 0
}

// UpdateChild edits a profile owned by the parent.
func (s *Store) UpdateChild(id, parentID, name, lang string, age int) error {
	res, err := s.db.Exec(s.q(`UPDATE children SET first_name = ?, age = ?, language = ? WHERE id = ? AND parent_id = ?`), name, age, lang, id, parentID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
