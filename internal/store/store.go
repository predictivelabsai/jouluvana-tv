// Package store is SQLite by default and Postgres when DATABASE_URL starts with postgres.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when a row is missing or belongs to someone else.
var ErrNotFound = errors.New("not found")

// ErrEmailTaken is returned when the address is already registered.
var ErrEmailTaken = errors.New("email taken")

// Store is the database.
type Store struct {
	db *sql.DB
	pg bool
}

// Parent is an account. PasswordHash is never rendered.
type Parent struct {
	ID           string
	Email        string
	PasswordHash string
	Locale       string
	CreatedAt    string
}

// Child is a profile. Only a first name is kept.
type Child struct {
	ID        string
	ParentID  string
	FirstName string
	Age       int
	Language  string
	ConsentAt string
	CreatedAt string
}

// Call is one conversation.
type Call struct {
	ID              string
	ChildID         string
	ParentID        string
	Language        string
	Mode            string
	Sandbox         bool
	MaxSeconds      int
	StartedAt       string
	EndedAt         string
	DurationSec     int
	ProviderSession string
	Notice          string
	Day             string
	Profile         string
	EndReason       string
	ClientTelemetry string
}

// Line is one transcript row.
type Line struct {
	ID        string
	CallID    string
	Role      string
	Body      string
	CreatedAt string
}

// Wish is something the child asked for.
type Wish struct {
	ID        string
	ChildID   string
	CallID    string
	Body      string
	CreatedAt string
}

// Gift is a parent-only idea.
type Gift struct {
	ID       string
	WishID   string
	Title    string
	Reason   string
	URL      string
	Provider string
}

// Letter is a note the child wrote, stored for the parent, with no address.
type Letter struct {
	ID        string
	ChildID   string
	ParentID  string
	Body      string
	CreatedAt string
	ChildName string
}

// Open opens SQLite or Postgres and creates tables.
func Open(databaseURL, dataDir string) (*Store, error) {
	driver, dsn, pg, err := resolve(databaseURL, dataDir)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}
	if pg {
		db.SetMaxOpenConns(10)
	} else {
		db.SetMaxOpenConns(1)
	}
	s := &Store{db: db, pg: pg}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the pool.
func (s *Store) Close() error { return s.db.Close() }

func resolve(databaseURL, dataDir string) (driver, dsn string, pg bool, err error) {
	u := strings.TrimSpace(databaseURL)
	if strings.HasPrefix(u, "postgres://") || strings.HasPrefix(u, "postgresql://") {
		return "pgx", u, true, nil
	}
	path := strings.TrimSpace(u)
	if path == "" {
		if err = os.MkdirAll(dataDir, 0o755); err != nil {
			return "", "", false, err
		}
		path = filepath.Join(dataDir, "jouluvana.db")
	} else {
		path = strings.TrimPrefix(path, "file:")
		if i := strings.Index(path, "?"); i >= 0 {
			path = path[:i]
		}
		if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", "", false, err
		}
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", "", false, err
	}
	dsn = "file:" + abs + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	return "sqlite", dsn, false, nil
}

func (s *Store) q(query string) string {
	if !s.pg {
		return query
	}
	var b strings.Builder
	n := 1
	for _, r := range query {
		if r == '?' {
			fmt.Fprintf(&b, "$%d", n)
			n++
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (s *Store) migrate() error {
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	if _, err := s.db.Exec(adminSchema); err != nil {
		return err
	}
	if _, err := s.db.Exec(traceSchema); err != nil {
		return err
	}
	if _, err := s.db.Exec(googleSchema); err != nil {
		return err
	}
	// Safe additive column migrations for existing databases (SQLite & Postgres).
	for _, stmt := range []string{
		"ALTER TABLE calls ADD COLUMN end_reason TEXT NOT NULL DEFAULT ''",
		"ALTER TABLE calls ADD COLUMN client_telemetry TEXT NOT NULL DEFAULT ''",
	} {
		_, _ = s.db.Exec(stmt)
	}
	return nil
}

const schema = `
CREATE TABLE IF NOT EXISTS parents (
  id TEXT PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  locale TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
  token_hash TEXT PRIMARY KEY,
  parent_id TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS magic_links (
  token_hash TEXT PRIMARY KEY,
  email TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  used INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS children (
  id TEXT PRIMARY KEY,
  parent_id TEXT NOT NULL,
  first_name TEXT NOT NULL,
  age INTEGER NOT NULL,
  language TEXT NOT NULL,
  consent_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS calls (
  id TEXT PRIMARY KEY,
  child_id TEXT NOT NULL,
  parent_id TEXT NOT NULL,
  language TEXT NOT NULL,
  mode TEXT NOT NULL,
  sandbox INTEGER NOT NULL DEFAULT 0,
  max_seconds INTEGER NOT NULL,
  started_at TEXT NOT NULL,
  ended_at TEXT NOT NULL DEFAULT '',
  duration_sec INTEGER NOT NULL DEFAULT 0,
  provider_session TEXT NOT NULL DEFAULT '',
  notice TEXT NOT NULL DEFAULT '',
  day TEXT NOT NULL,
  profile TEXT NOT NULL DEFAULT 'ee',
  end_reason TEXT NOT NULL DEFAULT '',
  client_telemetry TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS call_flags (
  id TEXT PRIMARY KEY,
  call_id TEXT NOT NULL,
  kind TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS lines (
  id TEXT PRIMARY KEY,
  call_id TEXT NOT NULL,
  role TEXT NOT NULL,
  body TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS wishes (
  id TEXT PRIMARY KEY,
  child_id TEXT NOT NULL,
  call_id TEXT NOT NULL,
  body TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS gifts (
  id TEXT PRIMARY KEY,
  wish_id TEXT NOT NULL,
  title TEXT NOT NULL,
  reason TEXT NOT NULL,
  url TEXT NOT NULL,
  provider TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS letters (
  id TEXT PRIMARY KEY,
  child_id TEXT NOT NULL,
  parent_id TEXT NOT NULL,
  body TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS identities (
  provider TEXT NOT NULL,
  subject TEXT NOT NULL,
  parent_id TEXT NOT NULL,
  email TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY (provider, subject)
);
CREATE TABLE IF NOT EXISTS unlocks (
  token_hash TEXT PRIMARY KEY,
  parent_id TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_identities_parent ON identities(parent_id);
CREATE INDEX IF NOT EXISTS idx_children_parent ON children(parent_id);
CREATE INDEX IF NOT EXISTS idx_calls_child ON calls(child_id, day);
CREATE INDEX IF NOT EXISTS idx_calls_open ON calls(ended_at);
CREATE INDEX IF NOT EXISTS idx_lines_call ON lines(call_id);
CREATE INDEX IF NOT EXISTS idx_wishes_child ON wishes(child_id);
CREATE INDEX IF NOT EXISTS idx_letters_parent ON letters(parent_id);
`

// googleSchema holds the short-lived, single-use Google sign-in state and cross-domain
// handoff records. They live in the shared database so every domain (and every replica)
// sees them. Only hashes of the state, handoff and browser-binding tokens are stored.
const googleSchema = `
CREATE TABLE IF NOT EXISTS google_oauth_states (
  state_hash TEXT PRIMARY KEY,
  nonce TEXT NOT NULL,
  verifier TEXT NOT NULL,
  lang TEXT NOT NULL,
  mode TEXT NOT NULL,
  return_origin TEXT NOT NULL,
  bind_hash TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS google_handoffs (
  handoff_hash TEXT PRIMARY KEY,
  sub TEXT NOT NULL,
  email TEXT NOT NULL,
  lang TEXT NOT NULL,
  mode TEXT NOT NULL,
  return_origin TEXT NOT NULL,
  bind_hash TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
`

func now() string { return time.Now().UTC().Format(time.RFC3339) }

// nowFine is fixed-width to the microsecond so transcript lines sort in the order they were spoken.
func nowFine() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000000Z") }
