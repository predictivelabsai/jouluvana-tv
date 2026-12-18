package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// adminSchema holds what only the admin area reads. One insight row per call.
const adminSchema = `
CREATE TABLE IF NOT EXISTS call_insights (
  call_id TEXT PRIMARY KEY,
  topics TEXT NOT NULL DEFAULT '[]',
  wish_categories TEXT NOT NULL DEFAULT '[]',
  flag_personal INTEGER NOT NULL DEFAULT 0,
  flag_distress INTEGER NOT NULL DEFAULT 0,
  flag_unsafe INTEGER NOT NULL DEFAULT 0,
  flag_notes TEXT NOT NULL DEFAULT '',
  summary TEXT NOT NULL DEFAULT '',
  method TEXT NOT NULL DEFAULT '',
  model TEXT NOT NULL DEFAULT '',
  tokens_in INTEGER NOT NULL DEFAULT 0,
  tokens_out INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_calls_day ON calls(day);
CREATE INDEX IF NOT EXISTS idx_parents_created ON parents(created_at);
`

// Insight is the after-call classification of one transcript: topics, wish
// categories and three safety flags. Flags are separate integer columns so a
// test or an auditor can query them directly.
type Insight struct {
	CallID         string   `json:"call_id"`
	Topics         []string `json:"topics"`
	WishCategories []string `json:"wish_categories"`
	PersonalInfo   bool     `json:"flag_personal_info"`
	Distress       bool     `json:"flag_distress"`
	Unsafe         bool     `json:"flag_unsafe"`
	Notes          string   `json:"flag_notes"`
	Summary        string   `json:"summary"`
	Method         string   `json:"method"`
	Model          string   `json:"model"`
	TokensIn       int      `json:"tokens_in"`
	TokensOut      int      `json:"tokens_out"`
	CreatedAt      string   `json:"created_at"`
	Day            string   `json:"day,omitempty"`
}

// Flagged reports whether any safety flag is set.
func (i Insight) Flagged() bool { return i.PersonalInfo || i.Distress || i.Unsafe }

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func jsonList(v []string) string {
	if v == nil {
		v = []string{}
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func parseList(s string) []string {
	var out []string
	_ = json.Unmarshal([]byte(s), &out)
	if out == nil {
		out = []string{}
	}
	return out
}

// SaveInsight stores (or replaces) the classification of a call.
func (s *Store) SaveInsight(in Insight) error {
	if in.CreatedAt == "" {
		in.CreatedAt = now()
	}
	_, err := s.db.Exec(s.q(`INSERT INTO call_insights (call_id, topics, wish_categories, flag_personal, flag_distress, flag_unsafe, flag_notes, summary, method, model, tokens_in, tokens_out, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT (call_id) DO UPDATE SET topics = excluded.topics, wish_categories = excluded.wish_categories,
		flag_personal = excluded.flag_personal, flag_distress = excluded.flag_distress, flag_unsafe = excluded.flag_unsafe,
		flag_notes = excluded.flag_notes, summary = excluded.summary, method = excluded.method, model = excluded.model,
		tokens_in = excluded.tokens_in, tokens_out = excluded.tokens_out, created_at = excluded.created_at`),
		in.CallID, jsonList(in.Topics), jsonList(in.WishCategories), b2i(in.PersonalInfo), b2i(in.Distress), b2i(in.Unsafe),
		in.Notes, in.Summary, in.Method, in.Model, in.TokensIn, in.TokensOut, in.CreatedAt)
	return err
}

const insightCols = `i.call_id, i.topics, i.wish_categories, i.flag_personal, i.flag_distress, i.flag_unsafe, i.flag_notes, i.summary, i.method, i.model, i.tokens_in, i.tokens_out, i.created_at, c.day`

type scanner interface{ Scan(...any) error }

func scanInsight(r scanner) (Insight, error) {
	var in Insight
	var topics, cats string
	var fp, fd, fu int
	err := r.Scan(&in.CallID, &topics, &cats, &fp, &fd, &fu, &in.Notes, &in.Summary, &in.Method, &in.Model, &in.TokensIn, &in.TokensOut, &in.CreatedAt, &in.Day)
	in.Topics, in.WishCategories = parseList(topics), parseList(cats)
	in.PersonalInfo, in.Distress, in.Unsafe = fp != 0, fd != 0, fu != 0
	return in, err
}

// InsightFor loads the classification of one call.
func (s *Store) InsightFor(callID string) (Insight, error) {
	in, err := scanInsight(s.db.QueryRow(s.q(`SELECT `+insightCols+` FROM call_insights i JOIN calls c ON c.id = i.call_id WHERE i.call_id = ?`), callID))
	if errors.Is(err, sql.ErrNoRows) {
		return Insight{}, ErrNotFound
	}
	return in, err
}

// Insights lists classifications of calls on or after a Tallinn day (YYYY-MM-DD).
func (s *Store) Insights(sinceDay string) ([]Insight, error) {
	rows, err := s.db.Query(s.q(`SELECT `+insightCols+` FROM call_insights i JOIN calls c ON c.id = i.call_id WHERE c.day >= ? ORDER BY c.started_at DESC`), sinceDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Insight
	for rows.Next() {
		in, err := scanInsight(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

// CallsToClassify returns ended calls that have no insight yet, newest first.
func (s *Store) CallsToClassify(limit int) ([]string, error) {
	rows, err := s.db.Query(s.q(`SELECT c.id FROM calls c WHERE c.ended_at != '' AND NOT EXISTS (SELECT 1 FROM call_insights i WHERE i.call_id = c.id) ORDER BY c.started_at DESC LIMIT ?`), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// DayCount is a count per day.
type DayCount struct {
	Day string
	N   int
}

// SignupsByDay counts new parent accounts per UTC day since the given day.
func (s *Store) SignupsByDay(sinceDay string) ([]DayCount, error) {
	return s.dayCounts(`SELECT substr(created_at, 1, 10) AS d, COUNT(*) FROM parents WHERE created_at >= ? GROUP BY d ORDER BY d`, sinceDay)
}

// ChildrenByDay counts new child profiles per UTC day since the given day.
func (s *Store) ChildrenByDay(sinceDay string) ([]DayCount, error) {
	return s.dayCounts(`SELECT substr(created_at, 1, 10) AS d, COUNT(*) FROM children WHERE created_at >= ? GROUP BY d ORDER BY d`, sinceDay)
}

func (s *Store) dayCounts(query, since string) ([]DayCount, error) {
	rows, err := s.db.Query(s.q(query), since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DayCount
	for rows.Next() {
		var d DayCount
		if err := rows.Scan(&d.Day, &d.N); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// CallDay is one Tallinn day of call usage.
type CallDay struct {
	Day         string
	Calls       int
	Seconds     int
	FullSeconds int // paid LiveAvatar FULL mode (not sandbox)
	LiteSeconds int // paid LiveAvatar LITE mode (not sandbox)
	ChildChars  int
	SantaChars  int
	SantaTurns  int
}

// CallDays sums calls, minutes and transcript size per Tallinn day.
func (s *Store) CallDays(sinceDay string) ([]CallDay, error) {
	rows, err := s.db.Query(s.q(`SELECT day, COUNT(*), COALESCE(SUM(duration_sec),0),
		COALESCE(SUM(CASE WHEN mode = 'full' AND sandbox = 0 THEN duration_sec ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN mode = 'lite' AND sandbox = 0 THEN duration_sec ELSE 0 END),0)
		FROM calls WHERE day >= ? GROUP BY day ORDER BY day`), sinceDay)
	if err != nil {
		return nil, err
	}
	byDay := map[string]*CallDay{}
	var out []CallDay
	for rows.Next() {
		var d CallDay
		if err := rows.Scan(&d.Day, &d.Calls, &d.Seconds, &d.FullSeconds, &d.LiteSeconds); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, d)
	}
	rows.Close()
	for i := range out {
		byDay[out[i].Day] = &out[i]
	}
	rows, err = s.db.Query(s.q(`SELECT c.day, l.role, COALESCE(SUM(LENGTH(l.body)),0), COUNT(*) FROM lines l JOIN calls c ON c.id = l.call_id WHERE c.day >= ? GROUP BY c.day, l.role`), sinceDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var day, role string
		var chars, n int
		if err := rows.Scan(&day, &role, &chars, &n); err != nil {
			return nil, err
		}
		d := byDay[day]
		if d == nil {
			continue
		}
		if role == "santa" {
			d.SantaChars += chars
			d.SantaTurns += n
		} else {
			d.ChildChars += chars
		}
	}
	return out, rows.Err()
}

// Totals are headline numbers for the admin dashboard.
type Totals struct {
	Parents, Children, Calls, Seconds int
	ActiveParents7, ActiveChildren7   int
	ActiveParents30, ActiveChildren30 int
	Insights, Flagged                 int
	ClassifierIn, ClassifierOut       int
	RealMistralIn, RealMistralOut     int
	RecordedTurns                     int
}

// AdminTotals counts everything. day7 and day30 are Tallinn days (YYYY-MM-DD).
func (s *Store) AdminTotals(day7, day30 string) (Totals, error) {
	var t Totals
	qs := []struct {
		q    string
		args []any
		dst  []any
	}{
		{`SELECT COUNT(*) FROM parents`, nil, []any{&t.Parents}},
		{`SELECT COUNT(*) FROM children`, nil, []any{&t.Children}},
		{`SELECT COUNT(*), COALESCE(SUM(duration_sec),0) FROM calls`, nil, []any{&t.Calls, &t.Seconds}},
		{`SELECT COUNT(DISTINCT parent_id), COUNT(DISTINCT child_id) FROM calls WHERE day >= ?`, []any{day7}, []any{&t.ActiveParents7, &t.ActiveChildren7}},
		{`SELECT COUNT(DISTINCT parent_id), COUNT(DISTINCT child_id) FROM calls WHERE day >= ?`, []any{day30}, []any{&t.ActiveParents30, &t.ActiveChildren30}},
		{`SELECT COUNT(*), COALESCE(SUM(CASE WHEN flag_personal = 1 OR flag_distress = 1 OR flag_unsafe = 1 THEN 1 ELSE 0 END),0), COALESCE(SUM(tokens_in),0), COALESCE(SUM(tokens_out),0) FROM call_insights`, nil, []any{&t.Insights, &t.Flagged, &t.ClassifierIn, &t.ClassifierOut}},
		{`SELECT COALESCE(SUM(prompt_tokens),0), COALESCE(SUM(completion_tokens),0), COUNT(*) FROM call_turns`, nil, []any{&t.RealMistralIn, &t.RealMistralOut, &t.RecordedTurns}},
	}
	for _, x := range qs {
		if err := s.db.QueryRow(s.q(x.q), x.args...).Scan(x.dst...); err != nil {
			return t, err
		}
	}
	return t, nil
}

// AdminCall is a call row with who made it and its flags, for the admin list.
type AdminCall struct {
	Call
	ChildName  string
	ChildAge   int
	Email      string
	LineCount  int
	Classified bool
	Insight    Insight
	Snippet    string
}

// CallFilter narrows the admin call list.
type CallFilter struct {
	Query   string
	Flagged bool
	ID      string
	Limit   int
}

// AdminCalls lists calls newest first, optionally searched across transcripts.
func (s *Store) AdminCalls(f CallFilter) ([]AdminCall, error) {
	if f.Limit <= 0 || f.Limit > 500 {
		f.Limit = 100
	}
	q := `SELECT c.id, c.child_id, c.parent_id, c.language, c.mode, c.sandbox, c.max_seconds, c.started_at, c.ended_at, c.duration_sec, c.provider_session, c.notice, c.day, c.profile, c.end_reason, c.client_telemetry,
		COALESCE(ch.first_name,''), COALESCE(ch.age,0), COALESCE(p.email,''), (SELECT COUNT(*) FROM lines l WHERE l.call_id = c.id),
		CASE WHEN i.call_id IS NULL THEN 0 ELSE 1 END, COALESCE(i.topics,'[]'), COALESCE(i.wish_categories,'[]'),
		COALESCE(i.flag_personal,0), COALESCE(i.flag_distress,0), COALESCE(i.flag_unsafe,0), COALESCE(i.flag_notes,''), COALESCE(i.summary,''), COALESCE(i.method,'')
		FROM calls c LEFT JOIN children ch ON ch.id = c.child_id LEFT JOIN parents p ON p.id = c.parent_id LEFT JOIN call_insights i ON i.call_id = c.id WHERE 1 = 1`
	var args []any
	if f.ID != "" {
		q += ` AND c.id = ?`
		args = append(args, f.ID)
	}
	needle := strings.ToLower(strings.TrimSpace(f.Query))
	if needle != "" {
		like := "%" + escapeLike(needle) + "%"
		q += ` AND (lower(ch.first_name) LIKE ? ESCAPE '!' OR lower(p.email) LIKE ? ESCAPE '!' OR c.id = ? OR EXISTS (SELECT 1 FROM lines l WHERE l.call_id = c.id AND lower(l.body) LIKE ? ESCAPE '!'))`
		args = append(args, like, like, needle, like)
	}
	if f.Flagged {
		q += ` AND (i.flag_personal = 1 OR i.flag_distress = 1 OR i.flag_unsafe = 1)`
	}
	q += ` ORDER BY c.started_at DESC LIMIT ?`
	args = append(args, f.Limit)
	rows, err := s.db.Query(s.q(q), args...)
	if err != nil {
		return nil, err
	}
	var out []AdminCall
	for rows.Next() {
		var a AdminCall
		var sb, cl, fp, fd, fu int
		var topics, cats string
		if err := rows.Scan(&a.ID, &a.ChildID, &a.ParentID, &a.Language, &a.Mode, &sb, &a.MaxSeconds, &a.StartedAt, &a.EndedAt, &a.DurationSec, &a.ProviderSession, &a.Notice, &a.Day, &a.Profile, &a.EndReason, &a.ClientTelemetry,
			&a.ChildName, &a.ChildAge, &a.Email, &a.LineCount, &cl, &topics, &cats, &fp, &fd, &fu, &a.Insight.Notes, &a.Insight.Summary, &a.Insight.Method); err != nil {
			rows.Close()
			return nil, err
		}
		a.Sandbox, a.Classified = sb != 0, cl != 0
		a.Insight.CallID = a.ID
		a.Insight.Topics, a.Insight.WishCategories = parseList(topics), parseList(cats)
		a.Insight.PersonalInfo, a.Insight.Distress, a.Insight.Unsafe = fp != 0, fd != 0, fu != 0
		out = append(out, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if needle != "" {
		like := "%" + escapeLike(needle) + "%"
		for i := range out {
			var body string
			if err := s.db.QueryRow(s.q(`SELECT body FROM lines WHERE call_id = ? AND lower(body) LIKE ? ESCAPE '!' ORDER BY created_at LIMIT 1`), out[i].ID, like).Scan(&body); err == nil {
				out[i].Snippet = body
			}
		}
	}
	return out, nil
}

func escapeLike(s string) string {
	r := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	return r.Replace(s)
}
