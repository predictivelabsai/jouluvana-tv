package web

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"

	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

// latencyRow summarizes p50/p95 stage latencies and real Mistral tokens for one (language, mode, provider) bucket.
type latencyRow struct {
	Language         string `json:"language"`
	Mode             string `json:"mode"`
	Provider         string `json:"provider"`
	Turns            int    `json:"turns"`
	STTP50           int64  `json:"stt_p50_ms"`
	STTP95           int64  `json:"stt_p95_ms"`
	ModP50           int64  `json:"mistral_mod_p50_ms"`
	ModP95           int64  `json:"mistral_mod_p95_ms"`
	MistralP50       int64  `json:"mistral_chat_p50_ms"`
	MistralP95       int64  `json:"mistral_chat_p95_ms"`
	TTS1stP50        int64  `json:"tts_first_byte_p50_ms"`
	TTS1stP95        int64  `json:"tts_first_byte_p95_ms"`
	TTSTotP50        int64  `json:"tts_total_p50_ms"`
	TTSTotP95        int64  `json:"tts_total_p95_ms"`
	TotalP50         int64  `json:"turn_total_p50_ms"`
	TotalP95         int64  `json:"turn_total_p95_ms"`
	PromptTokens     int    `json:"prompt_tokens"`
	CompletionTokens int    `json:"completion_tokens"`
}

type latencyReport struct {
	Since            string                 `json:"since"`
	TotalTurns       int                    `json:"total_turns"`
	PromptTokens     int                    `json:"prompt_tokens"`
	CompletionTokens int                    `json:"completion_tokens"`
	Rows             []latencyRow           `json:"rows"`
	EndReasons       []store.EndReasonCount `json:"end_reasons"`
}

func percentile(vals []int64, p float64) int64 {
	if len(vals) == 0 {
		return 0
	}
	cp := append([]int64(nil), vals...)
	sort.Slice(cp, func(i, j int) bool { return cp[i] < cp[j] })
	idx := int(float64(len(cp)-1)*p + 0.5)
	if idx < 0 {
		idx = 0
	}
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

func (s *Server) latencyAggregate() (latencyReport, error) {
	sinceDay := tallinnNow().AddDate(0, 0, -29).Format("2006-01-02")
	traces, err := s.Store.RecentTurnTraces(sinceDay, 3000)
	if err != nil {
		return latencyReport{}, err
	}
	reasons, err := s.Store.EndReasonCounts(sinceDay)
	if err != nil {
		return latencyReport{}, err
	}
	type key struct{ lang, mode, provider string }
	type bucket struct {
		stt, mod, chat, tts1, ttst, total []int64
		turns, inTok, outTok              int
	}
	buckets := map[key]*bucket{}
	rep := latencyReport{Since: sinceDay, EndReasons: reasons}
	for _, tr := range traces {
		rep.TotalTurns++
		rep.PromptTokens += tr.PromptTokens
		rep.CompletionTokens += tr.CompletionTokens
		k := key{tr.Language, tr.Mode, tr.Provider}
		b := buckets[k]
		if b == nil {
			b = &bucket{}
			buckets[k] = b
		}
		b.turns++
		b.inTok += tr.PromptTokens
		b.outTok += tr.CompletionTokens
		if tr.STTCommitMS > 0 {
			b.stt = append(b.stt, tr.STTCommitMS)
		}
		if modMS := tr.MistralInputModMS + tr.MistralOutputModMS; modMS > 0 {
			b.mod = append(b.mod, modMS)
		}
		if tr.MistralChatMS > 0 {
			b.chat = append(b.chat, tr.MistralChatMS)
		}
		if tr.TTSFirstByteMS > 0 {
			b.tts1 = append(b.tts1, tr.TTSFirstByteMS)
		}
		if tr.TTSTotalMS > 0 {
			b.ttst = append(b.ttst, tr.TTSTotalMS)
		}
		if tr.TurnTotalMS > 0 {
			b.total = append(b.total, tr.TurnTotalMS)
		}
	}
	for k, b := range buckets {
		rep.Rows = append(rep.Rows, latencyRow{
			Language:         k.lang,
			Mode:             k.mode,
			Provider:         k.provider,
			Turns:            b.turns,
			STTP50:           percentile(b.stt, 0.50),
			STTP95:           percentile(b.stt, 0.95),
			ModP50:           percentile(b.mod, 0.50),
			ModP95:           percentile(b.mod, 0.95),
			MistralP50:       percentile(b.chat, 0.50),
			MistralP95:       percentile(b.chat, 0.95),
			TTS1stP50:        percentile(b.tts1, 0.50),
			TTS1stP95:        percentile(b.tts1, 0.95),
			TTSTotP50:        percentile(b.ttst, 0.50),
			TTSTotP95:        percentile(b.ttst, 0.95),
			TotalP50:         percentile(b.total, 0.50),
			TotalP95:         percentile(b.total, 0.95),
			PromptTokens:     b.inTok,
			CompletionTokens: b.outTok,
		})
	}
	sort.Slice(rep.Rows, func(i, j int) bool {
		if rep.Rows[i].Turns != rep.Rows[j].Turns {
			return rep.Rows[i].Turns > rep.Rows[j].Turns
		}
		if rep.Rows[i].Language != rep.Rows[j].Language {
			return rep.Rows[i].Language < rep.Rows[j].Language
		}
		return rep.Rows[i].Mode < rep.Rows[j].Mode
	})
	return rep, nil
}

func (s *Server) adminLatency(w http.ResponseWriter, r *http.Request, email string) {
	rep, err := s.latencyAggregate()
	if err != nil {
		http.Error(w, "error", http.StatusInternalServerError)
		return
	}
	recentCalls, _ := s.Store.AdminCalls(store.CallFilter{Limit: 30})
	av := s.adminBase(w, r, email, "latency")
	av.Latency = &rep
	av.Calls = recentCalls
	av.KPIs = []kpi{
		{"Traced turns (30d)", strconv.Itoa(rep.TotalTurns), "since " + rep.Since},
		{"Mistral prompt tokens", fmt.Sprintf("%d", rep.PromptTokens), "real API usage"},
		{"Mistral completion tokens", fmt.Sprintf("%d", rep.CompletionTokens), "real API usage"},
		{"Language buckets", strconv.Itoa(len(rep.Rows)), "lang × mode"},
	}
	s.adminRender(w, av)
}
