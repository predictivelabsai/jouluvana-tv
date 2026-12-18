package store

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
)

// CreateParent inserts an account.
func (s *Store) CreateParent(email, hash, locale string) (Parent, error) {
	p := Parent{ID: auth.NewID(), Email: email, PasswordHash: hash, Locale: locale, CreatedAt: now()}
	_, err := s.db.Exec(s.q(`INSERT INTO parents (id, email, password_hash, locale, created_at) VALUES (?,?,?,?,?)`),
		p.ID, p.Email, p.PasswordHash, p.Locale, p.CreatedAt)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return Parent{}, ErrEmailTaken
		}
		return Parent{}, err
	}
	return p, nil
}

// ParentByEmail looks up an account.
func (s *Store) ParentByEmail(email string) (Parent, error) {
	return scanParent(s.db.QueryRow(s.q(`SELECT id, email, password_hash, locale, created_at FROM parents WHERE email = ?`), email))
}

// ParentByID looks up an account.
func (s *Store) ParentByID(id string) (Parent, error) {
	return scanParent(s.db.QueryRow(s.q(`SELECT id, email, password_hash, locale, created_at FROM parents WHERE id = ?`), id))
}

func scanParent(row *sql.Row) (Parent, error) {
	var p Parent
	err := row.Scan(&p.ID, &p.Email, &p.PasswordHash, &p.Locale, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Parent{}, ErrNotFound
	}
	return p, err
}

// CreateSession stores a hashed token and returns the raw cookie value.
func (s *Store) CreateSession(parentID string, ttl time.Duration) (string, error) {
	raw, sum, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	exp := time.Now().UTC().Add(ttl).Format(time.RFC3339)
	_, err = s.db.Exec(s.q(`INSERT INTO sessions (token_hash, parent_id, expires_at) VALUES (?,?,?)`), sum, parentID, exp)
	return raw, err
}

// ParentBySession returns the parent for a raw session cookie.
func (s *Store) ParentBySession(raw string) (Parent, error) {
	if raw == "" {
		return Parent{}, ErrNotFound
	}
	var id, exp string
	err := s.db.QueryRow(s.q(`SELECT parent_id, expires_at FROM sessions WHERE token_hash = ?`), auth.HashToken(raw)).Scan(&id, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return Parent{}, ErrNotFound
	}
	if err != nil {
		return Parent{}, err
	}
	t, err := time.Parse(time.RFC3339, exp)
	if err != nil || time.Now().After(t) {
		_, _ = s.db.Exec(s.q(`DELETE FROM sessions WHERE token_hash = ?`), auth.HashToken(raw))
		return Parent{}, ErrNotFound
	}
	return s.ParentByID(id)
}

// RenewSession pushes a live session's expiry out to now+ttl, but only when
// the stored expiry has slipped more than slack behind that, so a busy device
// costs one write per slack period. It reports whether it renewed.
func (s *Store) RenewSession(raw string, ttl, slack time.Duration) (bool, error) {
	if raw == "" {
		return false, nil
	}
	now := time.Now().UTC()
	res, err := s.db.Exec(s.q(`UPDATE sessions SET expires_at = ? WHERE token_hash = ? AND expires_at > ? AND expires_at < ?`),
		now.Add(ttl).Format(time.RFC3339), auth.HashToken(raw), now.Format(time.RFC3339), now.Add(ttl-slack).Format(time.RFC3339))
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// SessionExpiry returns a session's stored expiry (used by tests and checks).
func (s *Store) SessionExpiry(raw string) (time.Time, error) {
	var exp string
	if err := s.db.QueryRow(s.q(`SELECT expires_at FROM sessions WHERE token_hash = ?`), auth.HashToken(raw)).Scan(&exp); err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, exp)
}

// AgeForTest moves every session expiry to sessionExp and every parent-mode
// unlock into the past, as if the device had sat idle. Tests only.
func (s *Store) AgeForTest(sessionExp time.Time) error {
	if _, err := s.db.Exec(s.q(`UPDATE sessions SET expires_at = ?`), sessionExp.UTC().Format(time.RFC3339)); err != nil {
		return err
	}
	_, err := s.db.Exec(s.q(`UPDATE unlocks SET expires_at = ?`), time.Now().UTC().Add(-time.Hour).Format(time.RFC3339))
	return err
}

// DeleteSession removes a cookie token.
func (s *Store) DeleteSession(raw string) error {
	_, err := s.db.Exec(s.q(`DELETE FROM sessions WHERE token_hash = ?`), auth.HashToken(raw))
	return err
}

// CreateMagicLink stores a one-time link and returns the raw token.
func (s *Store) CreateMagicLink(email string, ttl time.Duration) (string, error) {
	raw, sum, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	exp := time.Now().UTC().Add(ttl).Format(time.RFC3339)
	_, err = s.db.Exec(s.q(`INSERT INTO magic_links (token_hash, email, expires_at, used) VALUES (?,?,?,0)`), sum, email, exp)
	return raw, err
}

// ConsumeMagicLink marks a token used and returns the e-mail.
func (s *Store) ConsumeMagicLink(raw string) (string, error) {
	var email, exp string
	var used int
	sum := auth.HashToken(raw)
	err := s.db.QueryRow(s.q(`SELECT email, expires_at, used FROM magic_links WHERE token_hash = ?`), sum).Scan(&email, &exp, &used)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && used != 0) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	t, err := time.Parse(time.RFC3339, exp)
	if err != nil || time.Now().After(t) {
		return "", ErrNotFound
	}
	_, err = s.db.Exec(s.q(`UPDATE magic_links SET used = 1 WHERE token_hash = ?`), sum)
	return email, err
}

// CreateChild inserts a profile.
func (s *Store) CreateChild(parentID, name, lang string, age int) (Child, error) {
	c := Child{ID: auth.NewID(), ParentID: parentID, FirstName: name, Age: age, Language: lang, CreatedAt: now()}
	_, err := s.db.Exec(s.q(`INSERT INTO children (id, parent_id, first_name, age, language, consent_at, created_at) VALUES (?,?,?,?,?,'',?)`),
		c.ID, c.ParentID, c.FirstName, c.Age, c.Language, c.CreatedAt)
	return c, err
}

// Child returns a profile owned by the parent.
func (s *Store) Child(id, parentID string) (Child, error) {
	var c Child
	err := s.db.QueryRow(s.q(`SELECT id, parent_id, first_name, age, language, consent_at, created_at FROM children WHERE id = ? AND parent_id = ?`), id, parentID).
		Scan(&c.ID, &c.ParentID, &c.FirstName, &c.Age, &c.Language, &c.ConsentAt, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Child{}, ErrNotFound
	}
	return c, err
}

// Children lists profiles.
func (s *Store) Children(parentID string) ([]Child, error) {
	rows, err := s.db.Query(s.q(`SELECT id, parent_id, first_name, age, language, consent_at, created_at FROM children WHERE parent_id = ? ORDER BY created_at`), parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Child
	for rows.Next() {
		var c Child
		if err := rows.Scan(&c.ID, &c.ParentID, &c.FirstName, &c.Age, &c.Language, &c.ConsentAt, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SetConsent records parental consent.
func (s *Store) SetConsent(id, parentID string) error {
	res, err := s.db.Exec(s.q(`UPDATE children SET consent_at = ? WHERE id = ? AND parent_id = ?`), now(), id, parentID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteChild removes one child and their calls, letters, wishes and gifts.
func (s *Store) DeleteChild(id, parentID string) error {
	if _, err := s.Child(id, parentID); err != nil {
		return err
	}
	return s.deleteChildRows(id)
}

func (s *Store) deleteChildRows(id string) error {
	if _, err := s.db.Exec(s.q(`DELETE FROM gifts WHERE wish_id IN (SELECT id FROM wishes WHERE child_id = ?)`), id); err != nil {
		return err
	}
	for _, q := range []string{
		`DELETE FROM wishes WHERE child_id = ?`,
		`DELETE FROM call_turns WHERE call_id IN (SELECT id FROM calls WHERE child_id = ?)`,
		`DELETE FROM lines WHERE call_id IN (SELECT id FROM calls WHERE child_id = ?)`,
		`DELETE FROM call_flags WHERE call_id IN (SELECT id FROM calls WHERE child_id = ?)`,
		`DELETE FROM call_insights WHERE call_id IN (SELECT id FROM calls WHERE child_id = ?)`,
		`DELETE FROM calls WHERE child_id = ?`,
		`DELETE FROM letters WHERE child_id = ?`,
		`DELETE FROM children WHERE id = ?`,
	} {
		if _, err := s.db.Exec(s.q(q), id); err != nil {
			return err
		}
	}
	return nil
}
