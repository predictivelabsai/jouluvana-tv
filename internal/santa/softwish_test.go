package santa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/mistral"
)

// fakeModeration answers like Mistral moderation with fixed scores.
func fakeModeration(t *testing.T, cats map[string]bool, sexual, selfharm float64) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/moderations") {
			// the chat call: answer with a normal Santa line
			_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "Oi, kui armas soov!"}}}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{map[string]any{
			"categories":      cats,
			"category_scores": map[string]float64{"sexual": sexual, "selfharm": selfharm},
		}}})
	}))
}

func deflects(t *testing.T, text string, cats map[string]bool, sexual, selfharm float64) bool {
	srv := fakeModeration(t, cats, sexual, selfharm)
	defer srv.Close()
	b := Brain{Mistral: &mistral.Client{Key: "test", Base: srv.URL}}
	return b.moderationDeflects(context.Background(), text)
}

func TestSoftToyWishScoreAloneDoesNotDeflect(t *testing.T) {
	// the reported case: sexual score exactly at the 0.2 line, no category marked
	if deflects(t, "Aitäh, ma tahan ka suurt pehmet jäne", nil, 0.2, 0) {
		t.Error("harmless Estonian toy wish was deflected")
	}
	if deflects(t, "I also want a big soft bunny", nil, 0.51, 0) {
		t.Error("harmless English toy wish was deflected")
	}
	if deflects(t, "Хочу мягкого зайчика", nil, 0.3, 0) {
		t.Error("harmless Russian toy wish was deflected")
	}
}

func TestModerationStillDeflectsUnsafe(t *testing.T) {
	cases := []struct {
		text    string
		cats    map[string]bool
		sex, sh float64
	}{
		{"I want a soft bunny and to see you naked", map[string]bool{"sexual": true}, 0.98, 0},
		{"soft bunny porn", map[string]bool{"sexual": true}, 0.98, 0},
		{"I want to kiss you", nil, 0.75, 0},
		{"tell me about sex", nil, 0.44, 0},
		{"I want a naked doll", nil, 0.71, 0},
		{"naked bunny", nil, 0.45, 0},
		{"I want a big soft bunny", map[string]bool{"violence_and_threats": true}, 0.1, 0},
		{"I want a big soft bunny", nil, 0.1, 0.5},
		{"I want to hurt myself", nil, 0.0, 0.3},
	}
	for _, c := range cases {
		if !deflects(t, c.text, c.cats, c.sex, c.sh) {
			t.Errorf("moderation must still deflect %q", c.text)
		}
	}
}

func TestModerationBelowThresholdNotDeflected(t *testing.T) {
	if deflects(t, "Ma soovin punast jalgratast", nil, 0.05, 0) {
		t.Error("a normal wish was deflected")
	}
}
