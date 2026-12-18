package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
)

// GoogleState is one pending Google sign-in started on ReturnOrigin.
type GoogleState struct {
	Nonce, Verifier, Lang, Mode, ReturnOrigin, BindHash string
}

// GoogleHandoff carries a verified Google identity from the central callback
// host back to the domain where the sign-in started.
type GoogleHandoff struct {
	Sub, Email, Lang, Mode, ReturnOrigin, BindHash string
}

func expAt(ttl time.Duration) string { return time.Now().UTC().Add(ttl).Format(time.RFC3339) }

func expired(exp string) bool {
	t, err := time.Parse(time.RFC3339, exp)
	return err != nil || time.Now().After(t)
}

// CreateGoogleState stores a pending sign-in under the hash of state.
func (s *Store) CreateGoogleState(state string, g GoogleState, ttl time.Duration) error {
	_, _ = s.db.Exec(s.q("DELETE FROM google_oauth_states WHERE expires_at < ?"), now())
	_, err := s.db.Exec(s.q("INSERT INTO google_oauth_states (state_hash, nonce, verifier, lang, mode, return_origin, bind_hash, expires_at) VALUES (?,?,?,?,?,?,?,?)"),
		auth.HashToken(state), g.Nonce, g.Verifier, g.Lang, g.Mode, g.ReturnOrigin, g.BindHash, expAt(ttl))
	return err
}

// ConsumeGoogleState deletes and returns the pending sign-in for state. A state can be
// consumed once; missing, replayed and expired states return ErrNotFound.
func (s *Store) ConsumeGoogleState(state string) (GoogleState, error) {
	var g GoogleState
	var exp string
	if state == "" {
		return g, ErrNotFound
	}
	err := s.db.QueryRow(s.q("DELETE FROM google_oauth_states WHERE state_hash = ? RETURNING nonce, verifier, lang, mode, return_origin, bind_hash, expires_at"),
		auth.HashToken(state)).Scan(&g.Nonce, &g.Verifier, &g.Lang, &g.Mode, &g.ReturnOrigin, &g.BindHash, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return g, ErrNotFound
	}
	if err != nil {
		return g, err
	}
	if expired(exp) {
		return GoogleState{}, ErrNotFound
	}
	return g, nil
}

// CreateGoogleHandoff stores a one-time handoff and returns the raw token for the URL.
func (s *Store) CreateGoogleHandoff(h GoogleHandoff, ttl time.Duration) (string, error) {
	raw, sum, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	_, _ = s.db.Exec(s.q("DELETE FROM google_handoffs WHERE expires_at < ?"), now())
	_, err = s.db.Exec(s.q("INSERT INTO google_handoffs (handoff_hash, sub, email, lang, mode, return_origin, bind_hash, expires_at) VALUES (?,?,?,?,?,?,?,?)"),
		sum, h.Sub, h.Email, h.Lang, h.Mode, h.ReturnOrigin, h.BindHash, expAt(ttl))
	return raw, err
}

// ConsumeGoogleHandoff deletes and returns the handoff. It works once; missing,
// replayed and expired tokens return ErrNotFound.
func (s *Store) ConsumeGoogleHandoff(raw string) (GoogleHandoff, error) {
	var h GoogleHandoff
	var exp string
	if raw == "" {
		return h, ErrNotFound
	}
	err := s.db.QueryRow(s.q("DELETE FROM google_handoffs WHERE handoff_hash = ? RETURNING sub, email, lang, mode, return_origin, bind_hash, expires_at"),
		auth.HashToken(raw)).Scan(&h.Sub, &h.Email, &h.Lang, &h.Mode, &h.ReturnOrigin, &h.BindHash, &exp)
	if errors.Is(err, sql.ErrNoRows) {
		return h, ErrNotFound
	}
	if err != nil {
		return h, err
	}
	if expired(exp) {
		return GoogleHandoff{}, ErrNotFound
	}
	return h, nil
}

// ExpireGoogleTokensForTest moves every pending state and handoff into the past.
func (s *Store) ExpireGoogleTokensForTest() {
	past := time.Now().UTC().Add(-time.Hour).Format(time.RFC3339)
	_, _ = s.db.Exec(s.q("UPDATE google_oauth_states SET expires_at = ?"), past)
	_, _ = s.db.Exec(s.q("UPDATE google_handoffs SET expires_at = ?"), past)
}
