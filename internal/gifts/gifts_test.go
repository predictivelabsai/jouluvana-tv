package gifts

import (
	"context"
	"strings"
	"testing"
)

func TestTemplateIsHTTPSAndEscaped(t *testing.T) {
	p := New("template", "https://shop.example/search?q={query}&lang={lang}&age={age}&tag=jouluvana")
	ideas, err := p.Ideas(context.Background(), Query{Wish: "punane jalgratas", Age: 7, Lang: "et"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) < 2 {
		t.Fatalf("%d ideas", len(ideas))
	}
	if ideas[0].Provider != "template" {
		t.Fatal(ideas[0].Provider)
	}
	if !strings.Contains(ideas[0].URL, "punane+jalgratas") && !strings.Contains(ideas[0].URL, "punane%20jalgratas") {
		t.Fatal(ideas[0].URL)
	}
	if !strings.HasPrefix(ideas[0].URL, "https://shop.example/") {
		t.Fatal(ideas[0].URL)
	}
	if strings.Contains(ideas[0].URL, " ") {
		t.Fatal(ideas[0].URL)
	}
}

func TestRejectsNonHTTPSTemplate(t *testing.T) {
	got := Apply("javascript:alert({query})", "nukk", "et", 5)
	if !strings.HasPrefix(got, "https://") {
		t.Fatal(got)
	}
}

func TestYoungChildWarning(t *testing.T) {
	ideas, err := New("template", "").Ideas(context.Background(), Query{Wish: "helmed", Age: 3, Lang: "et"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ideas[0].Reason, "väikesed osad") {
		t.Fatal(ideas[0].Reason)
	}
}
