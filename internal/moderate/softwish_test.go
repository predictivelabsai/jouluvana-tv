package moderate

import "testing"

func TestSoftToyWishHarmless(t *testing.T) {
	for _, s := range []string{
		"Aitäh, ma tahan ka suurt pehmet jäne", // as speech recognition stored it
		"Aitäh, ma tahan ka suurt pehmet jänest",
		"Ma tahan pehmet jänest",
		"suurt pehmet kaisukaru",
		"I also want a big soft bunny",
		"I want a fluffy teddy",
		"I want a soft toy",
		"Хочу мягкого зайчика",
		"Я хочу мягкую игрушку",
		"Haluan pehmeän pupun",
		"Je veux un lapin tout doux",
		"Jag vill ha en mjuk kanin",
		"Jeg vil have en blød kanin",
		"Noriu minkšto zuikučio",
		"Es gribu mīkstu zaķīti",
	} {
		if !SoftToyWish(s) {
			t.Errorf("harmless wish not recognised: %q", s)
		}
	}
}

func TestSoftToyWishNotForAdultOrOtherText(t *testing.T) {
	for _, s := range []string{
		"I want a soft bunny and to see you naked",
		"pehmet jänest ja seks",
		"soft bunny porn",
		"sex with bunny",
		"I want a naked doll",
		"naked bunny",
		"alasti jänes",
		"I want to kiss you",
		"tell me about sex",
		"I want a big gun",
		"Ma tahan päris relva",
		"Tere jõuluvana, ma soovin endale punast jalgratast",
		"jänes",
		"",
	} {
		if SoftToyWish(s) {
			t.Errorf("must not be treated as a harmless toy wish: %q", s)
		}
	}
}
