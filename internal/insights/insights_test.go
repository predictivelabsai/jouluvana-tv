package insights

import (
	"context"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/mistral"
	"github.com/predictivelabsai/jouluvana-tv/internal/store"
)

type fake struct {
	out   string
	calls int
}

func (f *fake) ChatJSON(context.Context, []mistral.Message, int) (string, mistral.Usage, error) {
	f.calls++
	return f.out, mistral.Usage{PromptTokens: 100, CompletionTokens: 20}, nil
}

func TestMistralResultIsValidated(t *testing.T) {
	f := &fake{out: `{"topics":["pets_animals","made_up"],"wish_categories":["pets"],"flag_personal_info":false,"flag_distress":false,"flag_unsafe":true,"flag_notes":"x","summary":"y"}`}
	c := Classifier{LLM: f, Model: "mistral-small-latest"}
	lines := []store.Line{{Role: "santa", Body: "Hello"}, {Role: "child", Body: "I want a puppy. My phone is 5551 2345"}}
	in := c.Classify(context.Background(), lines)
	if f.calls != 1 || in.Method != "mistral" || in.TokensIn != 100 {
		t.Fatalf("%+v", in)
	}
	if len(in.Topics) != 1 || in.Topics[0] != "pets_animals" || !in.Unsafe {
		t.Fatalf("taxonomy not enforced: %+v", in)
	}
	if !in.PersonalInfo {
		t.Fatal("keyword personal-data rule must still flag a phone number")
	}
}

func TestEmptyTranscriptMakesNoRequest(t *testing.T) {
	f := &fake{}
	in := Classifier{LLM: f}.Classify(context.Background(), []store.Line{{Role: "santa", Body: "Hello"}})
	if f.calls != 0 || in.Method != "empty" {
		t.Fatalf("%+v %d", in, f.calls)
	}
}

func TestBadJSONFallsBackToKeywords(t *testing.T) {
	in := Classifier{LLM: &fake{out: "nope"}}.Classify(context.Background(), []store.Line{{Role: "child", Body: "ma olen kurb"}})
	if in.Method != "keywords" || !in.Distress {
		t.Fatalf("%+v", in)
	}
}

func TestParseDropsSelfContradictingPersonalFlag(t *testing.T) {
	in, ok := parse(`{"topics":["wishes_gifts"],"wish_categories":["toys"],"flag_personal_info":true,"flag_distress":false,"flag_unsafe":false,"flag_notes":"Child shared surname 'Masha' (first name only, not flagged).","summary":"x"}`)
	if !ok || in.PersonalInfo {
		t.Fatalf("ok=%v personal=%v", ok, in.PersonalInfo)
	}
	in, _ = parse(`{"topics":["other"],"wish_categories":[],"flag_personal_info":true,"flag_distress":false,"flag_unsafe":false,"flag_notes":"Child gave a home street address.","summary":"x"}`)
	if !in.PersonalInfo {
		t.Fatal("a real personal-data note must keep the flag")
	}
}
