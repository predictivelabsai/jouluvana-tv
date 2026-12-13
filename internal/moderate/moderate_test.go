package moderate

import (
	"strings"
	"testing"
)

func TestRedactPhones(t *testing.T) {
	for _, in := range []string{"Mu telefon on 5551234", "My phone is 07700 900123", "Мой телефон 5551234, я учусь", "ring +372 5551 2345 please"} {
		out := Redact(in)
		if !strings.Contains(out, "[eemaldatud]") {
			t.Errorf("phone not redacted: %q -> %q", in, out)
		}
	}
	for _, in := range []string{"I am 7 years old", "I want 2 or 3 presents", "Mul on 12 sõpra", "Мне 6 лет"} {
		if out := Redact(in); out != in {
			t.Errorf("changed %q -> %q", in, out)
		}
	}
}
