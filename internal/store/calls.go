package store

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strings"

	"github.com/predictivelabsai/jouluvana-tv/internal/auth"
)

// CreateCall inserts a call row.
func (s *Store) CreateCall(c Call) (Call, error) {
	if c.ID == "" {
		c.ID = auth.NewID()
	}
	if c.StartedAt == "" {
		c.StartedAt = now()
	}
	sb := 0
	if c.Sandbox {
		sb = 1
	}
	if c.Profile == "" {
		c.Profile = "ee"
	}
	_, err := s.db.Exec(s.q(`INSERT INTO calls (id, child_id, parent_id, language, mode, sandbox, max_seconds, started_at, ended_at, duration_sec, provider_session, notice, day, profile)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`),
		c.ID, c.ChildID, c.ParentID, c.Language, c.Mode, sb, c.MaxSeconds, c.StartedAt, c.EndedAt, c.DurationSec, c.ProviderSession, c.Notice, c.Day, c.Profile)
	return c, err
}

// CallForParent loads a call the parent owns.
func (s *Store) CallForParent(id, parentID string) (Call, error) {
	row := s.db.QueryRow(s.q(`SELECT id, child_id, parent_id, language, mode, sandbox, max_seconds, started_at, ended_at, duration_sec, provider_session, notice, day, profile, end_reason, client_telemetry FROM calls WHERE id = ? AND parent_id = ?`), id, parentID)
	return scanCall(row)
}

// ActiveCallForChild returns the open call, if any.
func (s *Store) ActiveCallForChild(childID, parentID string) (Call, error) {
	row := s.db.QueryRow(s.q(`SELECT id, child_id, parent_id, language, mode, sandbox, max_seconds, started_at, ended_at, duration_sec, provider_session, notice, day, profile, end_reason, client_telemetry FROM calls WHERE child_id = ? AND parent_id = ? AND ended_at = '' ORDER BY started_at DESC LIMIT 1`), childID, parentID)
	return scanCall(row)
}

// CallsByChild lists calls newest first.
func (s *Store) CallsByChild(childID string) ([]Call, error) {
	rows, err := s.db.Query(s.q(`SELECT id, child_id, parent_id, language, mode, sandbox, max_seconds, started_at, ended_at, duration_sec, provider_session, notice, day, profile, end_reason, client_telemetry FROM calls WHERE child_id = ? ORDER BY started_at DESC`), childID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCalls(rows)
}

// ActiveCalls returns open calls.
func (s *Store) ActiveCalls() ([]Call, error) {
	rows, err := s.db.Query(s.q(`SELECT id, child_id, parent_id, language, mode, sandbox, max_seconds, started_at, ended_at, duration_sec, provider_session, notice, day, profile, end_reason, client_telemetry FROM calls WHERE ended_at = ''`))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCalls(rows)
}

// Usage is today's consumption.
type Usage struct {
	ChildCalls       int
	CompletedSeconds int
	ReservedSeconds  int
	ActiveCalls      int
}

// UsageOn sums one Tallinn day.
func (s *Store) UsageOn(childID, day string) (Usage, error) {
	var u Usage
	if err := s.db.QueryRow(s.q(`SELECT COUNT(*) FROM calls WHERE child_id = ? AND day = ?`), childID, day).Scan(&u.ChildCalls); err != nil {
		return u, err
	}
	if err := s.db.QueryRow(s.q(`SELECT COALESCE(SUM(duration_sec),0) FROM calls WHERE day = ? AND ended_at != ''`), day).Scan(&u.CompletedSeconds); err != nil {
		return u, err
	}
	if err := s.db.QueryRow(s.q(`SELECT COALESCE(SUM(max_seconds),0), COUNT(*) FROM calls WHERE ended_at = ''`)).Scan(&u.ReservedSeconds, &u.ActiveCalls); err != nil {
		return u, err
	}
	return u, nil
}

// EndCall closes a call and stores the real duration.
func (s *Store) EndCall(id string, duration int) error {
	return s.EndCallWithReason(id, duration, "", "")
}

// EndCallWithReason closes a call and stores duration, end reason, and optional client telemetry JSON.
func (s *Store) EndCallWithReason(id string, duration int, reason, clientTelemetry string) error {
	_, err := s.db.Exec(s.q(`UPDATE calls SET ended_at = ?, duration_sec = ?, end_reason = ?, client_telemetry = ? WHERE id = ? AND ended_at = ''`), now(), duration, reason, clientTelemetry, id)
	return err
}

// SetProviderSession stores the LiveAvatar session id and the final mode.
func (s *Store) SetProviderSession(id, sessionID, mode, notice string) error {
	_, err := s.db.Exec(s.q(`UPDATE calls SET provider_session = ?, mode = ?, notice = ? WHERE id = ?`), sessionID, mode, notice, id)
	return err
}

func scanCall(row *sql.Row) (Call, error) {
	var c Call
	var sb int
	err := row.Scan(&c.ID, &c.ChildID, &c.ParentID, &c.Language, &c.Mode, &sb, &c.MaxSeconds, &c.StartedAt, &c.EndedAt, &c.DurationSec, &c.ProviderSession, &c.Notice, &c.Day, &c.Profile, &c.EndReason, &c.ClientTelemetry)
	if errors.Is(err, sql.ErrNoRows) {
		return Call{}, ErrNotFound
	}
	c.Sandbox = sb != 0
	return c, err
}

func scanCalls(rows *sql.Rows) ([]Call, error) {
	var out []Call
	for rows.Next() {
		var c Call
		var sb int
		if err := rows.Scan(&c.ID, &c.ChildID, &c.ParentID, &c.Language, &c.Mode, &sb, &c.MaxSeconds, &c.StartedAt, &c.EndedAt, &c.DurationSec, &c.ProviderSession, &c.Notice, &c.Day, &c.Profile, &c.EndReason, &c.ClientTelemetry); err != nil {
			return nil, err
		}
		c.Sandbox = sb != 0
		out = append(out, c)
	}
	return out, rows.Err()
}

// AddLine stores a transcript line unless it repeats the previous one.
func (s *Store) AddLine(callID, role, body string) error {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil
	}
	var prevRole, prev string
	err := s.db.QueryRow(s.q(`SELECT role, body FROM lines WHERE call_id = ? ORDER BY created_at DESC LIMIT 1`), callID).Scan(&prevRole, &prev)
	if err == nil && prevRole == role && prev == body {
		return nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	_, err = s.db.Exec(s.q(`INSERT INTO lines (id, call_id, role, body, created_at) VALUES (?,?,?,?,?)`), auth.NewID(), callID, role, body, nowFine())
	return err
}

// Lines returns the transcript in order.
func (s *Store) Lines(callID string) ([]Line, error) {
	rows, err := s.db.Query(s.q(`SELECT id, call_id, role, body, created_at FROM lines WHERE call_id = ? ORDER BY created_at, id`), callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Line
	for rows.Next() {
		var ln Line
		if err := rows.Scan(&ln.ID, &ln.CallID, &ln.Role, &ln.Body, &ln.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, ln)
	}
	return out, rows.Err()
}

// HasWish reports whether the child already has this wish text.
func (s *Store) HasWish(childID, body string) (bool, error) {
	var n int
	err := s.db.QueryRow(s.q(`SELECT COUNT(*) FROM wishes WHERE child_id = ? AND lower(body) = lower(?)`), childID, body).Scan(&n)
	return n > 0, err
}

// AddWish inserts a wish.
func (s *Store) AddWish(childID, callID, body string) (Wish, error) {
	w := Wish{ID: auth.NewID(), ChildID: childID, CallID: callID, Body: body, CreatedAt: now()}
	_, err := s.db.Exec(s.q(`INSERT INTO wishes (id, child_id, call_id, body, created_at) VALUES (?,?,?,?,?)`), w.ID, w.ChildID, w.CallID, w.Body, w.CreatedAt)
	return w, err
}

// Wishes lists wishes newest first.
func (s *Store) Wishes(childID string) ([]Wish, error) {
	rows, err := s.db.Query(s.q(`SELECT id, child_id, call_id, body, created_at FROM wishes WHERE child_id = ? ORDER BY created_at DESC`), childID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Wish
	for rows.Next() {
		var w Wish
		if err := rows.Scan(&w.ID, &w.ChildID, &w.CallID, &w.Body, &w.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// AddGift stores one idea.
func (s *Store) AddGift(g Gift) error {
	if g.ID == "" {
		g.ID = auth.NewID()
	}
	_, err := s.db.Exec(s.q(`INSERT INTO gifts (id, wish_id, title, reason, url, provider) VALUES (?,?,?,?,?,?)`), g.ID, g.WishID, g.Title, g.Reason, g.URL, g.Provider)
	return err
}

// Gifts lists ideas for a wish.
func (s *Store) Gifts(wishID string) ([]Gift, error) {
	rows, err := s.db.Query(s.q(`SELECT id, wish_id, title, reason, url, provider FROM gifts WHERE wish_id = ?`), wishID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Gift
	for rows.Next() {
		var g Gift
		if err := rows.Scan(&g.ID, &g.WishID, &g.Title, &g.Reason, &g.URL, &g.Provider); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// AddLetter stores a letter.
func (s *Store) AddLetter(parentID, childID, body string) error {
	_, err := s.db.Exec(s.q(`INSERT INTO letters (id, child_id, parent_id, body, created_at) VALUES (?,?,?,?,?)`), auth.NewID(), childID, parentID, body, now())
	return err
}

// Letters lists letters for the parent.
func (s *Store) Letters(parentID string) ([]Letter, error) {
	rows, err := s.db.Query(s.q(`SELECT l.id, l.child_id, l.parent_id, l.body, l.created_at, c.first_name FROM letters l JOIN children c ON c.id = l.child_id WHERE l.parent_id = ? ORDER BY l.created_at DESC`), parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Letter
	for rows.Next() {
		var l Letter
		if err := rows.Scan(&l.ID, &l.ChildID, &l.ParentID, &l.Body, &l.CreatedAt, &l.ChildName); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// DeleteParent removes the account and everything under it.
func (s *Store) DeleteParent(parentID string) error {
	kids, err := s.Children(parentID)
	if err != nil {
		return err
	}
	for _, k := range kids {
		if err := s.deleteChildRows(k.ID); err != nil {
			return err
		}
	}
	for _, q := range []string{
		`DELETE FROM sessions WHERE parent_id = ?`,
		`DELETE FROM unlocks WHERE parent_id = ?`,
		`DELETE FROM identities WHERE parent_id = ?`,
		`DELETE FROM parents WHERE id = ?`,
	} {
		if _, err := s.db.Exec(s.q(q), parentID); err != nil {
			return err
		}
	}
	return nil
}

// Ping checks the database.
func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }

// HasSimilarWish reports whether the child already has a wish that matches body
// after clean-up (case, spacing and a leading English article ignored).
func (s *Store) HasSimilarWish(childID, body string) (bool, error) {
	rows, err := s.db.Query(s.q("SELECT body FROM wishes WHERE child_id = ?"), childID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	want := wishKey(body)
	for rows.Next() {
		var b string
		if err := rows.Scan(&b); err != nil {
			return false, err
		}
		if wishKey(b) == want {
			return true, nil
		}
	}
	return false, rows.Err()
}

func wishKey(s string) string {
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	for _, a := range []string{"a ", "an ", "the "} {
		if strings.HasPrefix(s, a) {
			s = s[len(a):]
		}
	}
	return strings.Trim(s, " .,!?")
}

// WishRow is a wish with the language of the call it came from.
type WishRow struct {
	ID, ChildID, Body, Lang string
}

// AllWishes lists every wish with its call language (for clean-up jobs).
func (s *Store) AllWishes() ([]WishRow, error) {
	rows, err := s.db.Query("SELECT w.id, w.child_id, w.body, COALESCE(c.language, '') FROM wishes w LEFT JOIN calls c ON c.id = w.call_id ORDER BY w.created_at")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WishRow
	for rows.Next() {
		var w WishRow
		if err := rows.Scan(&w.ID, &w.ChildID, &w.Body, &w.Lang); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// RewriteWish changes a wish body and updates gift ideas generated from the old text.
func (s *Store) RewriteWish(id, oldBody, newBody string) error {
	if _, err := s.db.Exec(s.q("UPDATE wishes SET body = ? WHERE id = ?"), newBody, id); err != nil {
		return err
	}
	rows, err := s.db.Query(s.q("SELECT id, title, url FROM gifts WHERE wish_id = ?"), id)
	if err != nil {
		return err
	}
	type g struct{ id, title, url string }
	var gs []g
	for rows.Next() {
		var x g
		if err := rows.Scan(&x.id, &x.title, &x.url); err != nil {
			rows.Close()
			return err
		}
		gs = append(gs, x)
	}
	rows.Close()
	oldQ, newQ := url.QueryEscape(oldBody), url.QueryEscape(newBody)
	for _, x := range gs {
		title := x.title
		if strings.HasSuffix(title, oldBody) {
			title = strings.TrimSuffix(title, oldBody) + newBody
		}
		u := x.url
		if oldQ != "" {
			u = strings.ReplaceAll(u, oldQ, newQ)
			if oldPlus := strings.ReplaceAll(oldQ, "%20", "+"); oldPlus != oldQ {
				u = strings.ReplaceAll(u, oldPlus, strings.ReplaceAll(newQ, "%20", "+"))
			}
		}
		if title != x.title || u != x.url {
			if _, err := s.db.Exec(s.q("UPDATE gifts SET title = ?, url = ? WHERE id = ?"), title, u, x.id); err != nil {
				return err
			}
		}
	}
	return nil
}

// DeleteWish removes a wish and its gift ideas.
func (s *Store) DeleteWish(id string) error {
	if _, err := s.db.Exec(s.q("DELETE FROM gifts WHERE wish_id = ?"), id); err != nil {
		return err
	}
	_, err := s.db.Exec(s.q("DELETE FROM wishes WHERE id = ?"), id)
	return err
}
