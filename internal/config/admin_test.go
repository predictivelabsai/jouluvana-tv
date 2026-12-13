package config

import "testing"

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
