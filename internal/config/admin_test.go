package config

import "testing"

func TestDefaultMistralModelIsLarge3(t *testing.T) {
	t.Setenv("MISTRAL_MODEL", "")
	t.Setenv("MISTRAL_MODERATION_MODEL", "")
	c := Load()
	if c.MistralModel != "mistral-large-2512" {
		t.Fatalf("MistralModel=%q, want mistral-large-2512", c.MistralModel)
	}
	if c.ModerationModel != "mistral-moderation-2603" {
		t.Fatalf("ModerationModel=%q, want mistral-moderation-2603", c.ModerationModel)
	}
}

func TestAdminAllowlistDefault(t *testing.T) {
	t.Setenv("ADMIN_EMAILS", "")
	c := Load()
	if !c.IsAdmin("kaljuvee@gmail.com") || !c.IsAdmin(" Kaljuvee@Gmail.com ") {
		t.Fatal("default admin missing")
	}
	for _, e := range []string{"", "someone@gmail.com", "kaljuvee@gmail.com.evil.com", "xkaljuvee@gmail.com"} {
		if c.IsAdmin(e) {
			t.Fatalf("%q is admin", e)
		}
	}
	t.Setenv("ADMIN_EMAILS", "a@x.ee, B@y.com")
	c = Load()
	if !c.IsAdmin("b@y.com") || c.IsAdmin("kaljuvee@gmail.com") {
		t.Fatal("env allowlist")
	}
}
