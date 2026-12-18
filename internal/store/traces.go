package store

import "github.com/predictivelabsai/jouluvana-tv/internal/auth"

const traceSchema = `
CREATE TABLE IF NOT EXISTS call_turns (
  id TEXT PRIMARY KEY,
  call_id TEXT NOT NULL,
  language TEXT NOT NULL,
  mode TEXT NOT NULL,
  provider TEXT NOT NULL DEFAULT '',
  stt_commit_ms INTEGER NOT NULL DEFAULT 0,
  stt_chars INTEGER NOT NULL DEFAULT 0,
  mistral_input_mod_ms INTEGER NOT NULL DEFAULT 0,
  mistral_chat_ms INTEGER NOT NULL DEFAULT 0,
  mistral_output_mod_ms INTEGER NOT NULL DEFAULT 0,
  mistral_model TEXT NOT NULL DEFAULT '',
  prompt_tokens INTEGER NOT NULL DEFAULT 0,
  completion_tokens INTEGER NOT NULL DEFAULT 0,
  tts_first_byte_ms INTEGER NOT NULL DEFAULT 0,
  tts_total_ms INTEGER NOT NULL DEFAULT 0,
  tts_audio_ms INTEGER NOT NULL DEFAULT 0,
  avatar_send_ms INTEGER NOT NULL DEFAULT 0,
  turn_total_ms INTEGER NOT NULL DEFAULT 0,
  source TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_call_turns_call ON call_turns(call_id);
CREATE INDEX IF NOT EXISTS idx_call_turns_created ON call_turns(created_at);
`

// TurnTrace stores privacy-safe per-turn stage latencies and real Mistral token usage.
// No child or Santa spoken text is ever stored in this table.
type TurnTrace struct {
	ID                 string `json:"turn_id"`
	CallID             string `json:"call_id"`
	Language           string `json:"language"`
	Mode               string `json:"mode"`
	Provider           string `json:"provider"`
	STTCommitMS        int64  `json:"stt_commit_ms"`
	STTChars           int    `json:"stt_chars"`
	MistralInputModMS  int64  `json:"mistral_input_mod_ms"`
	MistralChatMS      int64  `json:"mistral_chat_ms"`
	MistralOutputModMS int64  `json:"mistral_output_mod_ms"`
	MistralModel       string `json:"mistral_model"`
	PromptTokens       int    `json:"prompt_tokens"`
	CompletionTokens   int    `json:"completion_tokens"`
	TTSFirstByteMS     int64  `json:"tts_first_byte_ms"`
	TTSTotalMS         int64  `json:"tts_total_ms"`
	TTSAudioMS         int64  `json:"tts_audio_ms"`
	AvatarSendMS       int64  `json:"avatar_send_ms"`
	TurnTotalMS        int64  `json:"turn_total_ms"`
	Source             string `json:"source"`
	CreatedAt          string `json:"created_at"`
}

// RecordTurn persists one turn's latency and token trace.
func (s *Store) RecordTurn(t TurnTrace) error {
	if t.ID == "" {
		t.ID = auth.NewID()
	}
	if t.CreatedAt == "" {
		t.CreatedAt = nowFine()
	}
	_, err := s.db.Exec(s.q(`INSERT INTO call_turns (
		id, call_id, language, mode, provider,
		stt_commit_ms, stt_chars,
		mistral_input_mod_ms, mistral_chat_ms, mistral_output_mod_ms, mistral_model,
		prompt_tokens, completion_tokens,
		tts_first_byte_ms, tts_total_ms, tts_audio_ms, avatar_send_ms,
		turn_total_ms, source, created_at
	) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`),
		t.ID, t.CallID, t.Language, t.Mode, t.Provider,
		t.STTCommitMS, t.STTChars,
		t.MistralInputModMS, t.MistralChatMS, t.MistralOutputModMS, t.MistralModel,
		t.PromptTokens, t.CompletionTokens,
		t.TTSFirstByteMS, t.TTSTotalMS, t.TTSAudioMS, t.AvatarSendMS,
		t.TurnTotalMS, t.Source, t.CreatedAt)
	return err
}

// UpdateTurnTTS updates the async TTS & avatar send timings once Santa finishes speaking a LITE turn.
func (s *Store) UpdateTurnTTS(turnID string, ttsFirstByteMS, ttsTotalMS, ttsAudioMS, avatarSendMS, turnTotalMS int64) error {
	_, err := s.db.Exec(s.q(`UPDATE call_turns
		SET tts_first_byte_ms = ?, tts_total_ms = ?, tts_audio_ms = ?, avatar_send_ms = ?, turn_total_ms = ?
		WHERE id = ?`),
		ttsFirstByteMS, ttsTotalMS, ttsAudioMS, avatarSendMS, turnTotalMS, turnID)
	return err
}

// TurnTraces returns all recorded turns for a single call in chronological order.
func (s *Store) TurnTraces(callID string) ([]TurnTrace, error) {
	rows, err := s.db.Query(s.q(`SELECT id, call_id, language, mode, provider,
		stt_commit_ms, stt_chars,
		mistral_input_mod_ms, mistral_chat_ms, mistral_output_mod_ms, mistral_model,
		prompt_tokens, completion_tokens,
		tts_first_byte_ms, tts_total_ms, tts_audio_ms, avatar_send_ms,
		turn_total_ms, source, created_at
		FROM call_turns WHERE call_id = ? ORDER BY created_at, id`), callID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTurnTraces(rows)
}

// RecentTurnTraces returns recent turn traces since an ISO date/timestamp (newest first).
func (s *Store) RecentTurnTraces(since string, limit int) ([]TurnTrace, error) {
	if limit <= 0 || limit > 5000 {
		limit = 2000
	}
	rows, err := s.db.Query(s.q(`SELECT id, call_id, language, mode, provider,
		stt_commit_ms, stt_chars,
		mistral_input_mod_ms, mistral_chat_ms, mistral_output_mod_ms, mistral_model,
		prompt_tokens, completion_tokens,
		tts_first_byte_ms, tts_total_ms, tts_audio_ms, avatar_send_ms,
		turn_total_ms, source, created_at
		FROM call_turns WHERE created_at >= ? ORDER BY created_at DESC LIMIT ?`), since, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTurnTraces(rows)
}

func scanTurnTraces(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]TurnTrace, error) {
	var out []TurnTrace
	for rows.Next() {
		var t TurnTrace
		if err := rows.Scan(
			&t.ID, &t.CallID, &t.Language, &t.Mode, &t.Provider,
			&t.STTCommitMS, &t.STTChars,
			&t.MistralInputModMS, &t.MistralChatMS, &t.MistralOutputModMS, &t.MistralModel,
			&t.PromptTokens, &t.CompletionTokens,
			&t.TTSFirstByteMS, &t.TTSTotalMS, &t.TTSAudioMS, &t.AvatarSendMS,
			&t.TurnTotalMS, &t.Source, &t.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// DayTokens holds real Mistral prompt & completion token counts for one Tallinn day.
type DayTokens struct {
	Prompt     int
	Completion int
	Turns      int
}

// RealMistralTokensByDay sums real Mistral API token usage from call_turns grouped by call day.
func (s *Store) RealMistralTokensByDay(sinceDay string) (map[string]DayTokens, error) {
	rows, err := s.db.Query(s.q(`SELECT c.day, COALESCE(SUM(t.prompt_tokens),0), COALESCE(SUM(t.completion_tokens),0), COUNT(*)
		FROM call_turns t JOIN calls c ON c.id = t.call_id
		WHERE c.day >= ? AND (t.prompt_tokens > 0 OR t.completion_tokens > 0)
		GROUP BY c.day`), sinceDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]DayTokens{}
	for rows.Next() {
		var day string
		var dt DayTokens
		if err := rows.Scan(&day, &dt.Prompt, &dt.Completion, &dt.Turns); err != nil {
			return nil, err
		}
		out[day] = dt
	}
	return out, rows.Err()
}

// EndReasonCount holds how many calls ended with a given reason.
type EndReasonCount struct {
	Reason string `json:"reason"`
	Count  int    `json:"count"`
}

// EndReasonCounts groups calls since sinceDay by their recorded end_reason.
func (s *Store) EndReasonCounts(sinceDay string) ([]EndReasonCount, error) {
	rows, err := s.db.Query(s.q(`SELECT CASE WHEN end_reason = '' THEN 'unspecified' ELSE end_reason END AS r, COUNT(*)
		FROM calls WHERE day >= ? AND ended_at != '' GROUP BY r ORDER BY COUNT(*) DESC, r`), sinceDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EndReasonCount
	for rows.Next() {
		var rc EndReasonCount
		if err := rows.Scan(&rc.Reason, &rc.Count); err != nil {
			return nil, err
		}
		out = append(out, rc)
	}
	return out, rows.Err()
}
