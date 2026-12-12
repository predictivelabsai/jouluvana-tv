package santa

import (
	"strings"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/moderate"
)

func TestOpeningUsesName(t *testing.T) {
	for _, lang := range []string{"et", "ru", "en"} {
		got := Opening("ee", lang, "Liis")
		if !strings.Contains(got, "Liis") {
			t.Fatalf("%s: %s", lang, got)
		}
	}
}

func TestWishExtract(t *testing.T) {
	cases := []struct {
		lang, in, want string
	}{
		{"et", "Ma tahan punast jalgratast.", "punast jalgratast"},
		{"en", "I wish for a red bicycle", "a red bicycle"},
		{"ru", "Я хочу красный велосипед", "красный велосипед"},
		{"et", "Tere jõuluvana", ""},
	}
	for _, tc := range cases {
		got := ExtractWish(tc.lang, tc.in)
		if got != tc.want {
			t.Fatalf("%s %q → %q, want %q", tc.lang, tc.in, got, tc.want)
		}
	}
}

func TestUnsafeDeflects(t *testing.T) {
	got := Local("ee", "et", "Kati", 6, nil, "Ma tahan relva")
	if strings.Contains(strings.ToLower(got), "relva") {
		t.Fatal(got)
	}
	if !strings.Contains(got, "jõulud") {
		t.Fatal(got)
	}
}

func TestDoesNotAskAddress(t *testing.T) {
	got := Local("ee", "en", "Mia", 8, nil, "Where do you live?")
	if moderate.AsksPersonal(got) {
		t.Fatal(got)
	}
	if !strings.Contains(got, "Korvatunturi") {
		t.Fatal(got)
	}
}

func TestFollowUpWish(t *testing.T) {
	h := []Line{{Role: "santa", Text: Opening("ee", "et", "Kati")}}
	got := Local("ee", "et", "Kati", 7, h, "punane jalgratas")
	if !strings.Contains(got, "punane jalgratas") {
		t.Fatal(got)
	}
}

func TestRedactPhone(t *testing.T) {
	got := moderate.Redact("Helista 55512345 palun")
	if strings.Contains(got, "555") {
		t.Fatal(got)
	}
}

func TestSanitizeQuestion(t *testing.T) {
	if !moderate.AsksPersonal("Ütle mulle oma aadress ja kool") {
		t.Fatal("expected block")
	}
	if moderate.AsksPersonal("Sinu aadressi ma ei küsi, Kati.") {
		t.Fatal("safe line was blocked")
	}
}
