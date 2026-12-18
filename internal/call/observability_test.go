package call

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/mistral"
	"github.com/predictivelabsai/jouluvana-tv/internal/santa"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

func TestChooseModeEnglishUsesFullOnPublicBaseAndEstonianStaysLite(t *testing.T) {
	cfg := config.Config{
		BaseURL:           "https://talktosanta.tv",
		LiveAvatarKey:     "la-key",
		JutustaKey:        "jt-key",
		LiveAvatarVoiceEN: config.DefaultEnglishVoiceID,
	}
	if mode, notice := chooseMode(cfg, "en"); mode != "full" || notice != "full_en" {
		t.Fatalf("en public: got (%q, %q), want (full, full_en)", mode, notice)
	}
	if mode, _ := chooseMode(cfg, "et"); mode != "lite" {
		t.Fatalf("et public: got %q, want lite", mode)
	}
	if v := cfg.VoiceFor("en"); v != config.DefaultEnglishVoiceID {
		t.Fatalf("VoiceFor(en): got %q, want %q", v, config.DefaultEnglishVoiceID)
	}
	if v := cfg.VoiceFor("fr"); v != "" {
		t.Fatalf("VoiceFor(fr): got %q, want empty (stock Santa)", v)
	}

	// Localhost falls back to LITE for English
	cfg.BaseURL = "http://localhost:5032"
	if mode, _ := chooseMode(cfg, "en"); mode != "lite" {
		t.Fatalf("en localhost: got %q, want lite", mode)
	}
}

func TestTurnTraceAndEndReasonPersistence(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"), "")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ms := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/moderations" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"results": []any{map[string]any{"categories": map[string]bool{}, "category_scores": map[string]float64{}}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "mistral-small-2503",
			"choices": []any{
				map[string]any{"message": map[string]string{"content": "What a brilliant red bicycle wish!"}},
			},
			"usage": map[string]int{"prompt_tokens": 420, "completion_tokens": 18},
		})
	}))
	defer ms.Close()

	mc := &mistral.Client{Key: "k", Base: ms.URL, Model: "mistral-small-latest"}
	cfg := config.Load()
	cfg.DataDir = t.TempDir()
	svc := New(st, cfg, santa.Brain{Mistral: mc}, nil, nil, nil)

	par, err := st.CreateParent("demo-obs@example.com", "hash", "en")
	if err != nil {
		t.Fatal(err)
	}
	ch, err := st.CreateChild(par.ID, "Oliver", "en", 6)
	if err == nil {
		_ = st.SetConsent(ch.ID, par.ID)
		ch, err = st.Child(ch.ID, par.ID)
	}
	if err != nil {
		t.Fatal(err)
	}
	c, err := svc.Start(context.Background(), par, ch, "en", "intl")
	if err != nil {
		t.Fatal(err)
	}
	reply, err := svc.TurnWithSTT(context.Background(), par.ID, c.ID, "I would like a red bicycle", 350)
	if err != nil || reply == "" {
		t.Fatalf("TurnWithSTT: reply=%q err=%v", reply, err)
	}
	tel := `{"echo_dropped_chunks":12,"chunks_sent":140,"sample_rate":48000,"disconnect_reason":"user_hangup"}`
	if err := svc.EndWithReason(context.Background(), par.ID, c.ID, "user_hangup", tel); err != nil {
		t.Fatalf("EndWithReason: %v", err)
	}

	got, err := st.CallForParent(c.ID, par.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.EndReason != "user_hangup" {
		t.Fatalf("EndReason = %q, want user_hangup", got.EndReason)
	}
	if got.ClientTelemetry == "" {
		t.Fatalf("ClientTelemetry was empty")
	}

	traces, err := st.TurnTraces(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(traces) != 1 {
		t.Fatalf("expected 1 trace, got %d", len(traces))
	}
	tr := traces[0]
	if tr.STTCommitMS != 350 || tr.PromptTokens != 420 || tr.CompletionTokens != 18 || tr.MistralModel != "mistral-small-2503" {
		t.Fatalf("unexpected trace: %+v", tr)
	}
}
