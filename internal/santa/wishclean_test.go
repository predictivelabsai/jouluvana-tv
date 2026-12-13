package santa

import "testing"

func TestCleanWish(t *testing.T) {
	cases := []struct{ lang, in, want string }{
		{"en", "Hi Santa! I would love a red bike for Christmas", "red bike"},
		{"en", "And some colourful pencils for drawing, please", "some colourful pencils for drawing"},
		{"en", "And a teddy bear too, please", "teddy bear"},
		{"en", "a big jigsaw puzzle", "big jigsaw puzzle"},
		{"en", "Can I have a big jigsaw puzzle?", "big jigsaw puzzle"},
		{"et", "Ja värvilisi pliiatseid ka, palun", "värvilisi pliiatseid"},
		{"et", "suurt pusle", "suurt pusle"},
		{"et", "Tere Jõuluvana! Ma tahaksin suurt pusle.", "suurt pusle"},
		{"ru", "Я хочу красный велосипед на Новый год", "красный велосипед"},
		{"en", "please", "please"},
	}
	for _, c := range cases {
		if got := CleanWish(c.lang, c.in); got != c.want {
			t.Errorf("CleanWish(%s, %q) = %q, want %q", c.lang, c.in, got, c.want)
		}
	}
}

