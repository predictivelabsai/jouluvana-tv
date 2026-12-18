package call

import (
	"encoding/json"
	"log"
	"strings"
	"time"
)

// logTrace emits one privacy-safe structured JSON telemetry line to stdout.
// Never pass child or Santa spoken text into fields.
func logTrace(event string, fields map[string]any) {
	rec := make(map[string]any, len(fields)+2)
	rec["ts"] = time.Now().UTC().Format(time.RFC3339Nano)
	rec["event"] = event
	for k, v := range fields {
		rec[k] = v
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return
	}
	log.Printf("trace %s", string(b))
}

func providerFor(mode string) string {
	switch mode {
	case "lite":
		return "jutusta+mistral+liveavatar"
	case "full":
		return "liveavatar+mistral"
	default:
		return "mock"
	}
}

func sanitizeEndReason(r string) string {
	r = strings.ToLower(strings.TrimSpace(r))
	switch r {
	case "user_hangup", "livekit_disconnected", "ws_closed_abandoned",
		"never_connected_timeout", "max_duration", "replaced_by_new_call",
		"orphan_cleanup", "connect_timeout", "pagehide", "error", "ended":
		return r
	case "":
		return "ended"
	default:
		if len(r) > 40 {
			r = r[:40]
		}
		return r
	}
}

// ClientTelemetry holds browser-side audio/disconnect counters reported at call end.
type ClientTelemetry struct {
	EchoDroppedChunks int    `json:"echo_dropped_chunks,omitempty"`
	ChunksSent        int    `json:"chunks_sent,omitempty"`
	SampleRate        int    `json:"sample_rate,omitempty"`
	DisconnectReason  string `json:"disconnect_reason,omitempty"`
}

func sanitizeTelemetry(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var ct ClientTelemetry
	if err := json.Unmarshal([]byte(raw), &ct); err != nil {
		return ""
	}
	if ct.EchoDroppedChunks < 0 {
		ct.EchoDroppedChunks = 0
	}
	if ct.ChunksSent < 0 {
		ct.ChunksSent = 0
	}
	if ct.SampleRate < 0 || ct.SampleRate > 192000 {
		ct.SampleRate = 0
	}
	if len(ct.DisconnectReason) > 64 {
		ct.DisconnectReason = ct.DisconnectReason[:64]
	}
	if ct.EchoDroppedChunks == 0 && ct.ChunksSent == 0 && ct.SampleRate == 0 && ct.DisconnectReason == "" {
		return ""
	}
	b, err := json.Marshal(ct)
	if err != nil {
		return ""
	}
	return string(b)
}
