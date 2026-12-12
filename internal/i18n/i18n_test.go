package i18n

import (
	"reflect"
	"strings"
	"testing"
)

func TestCopyComplete(t *testing.T) {
	for _, profile := range []string{"ee", "intl"} {
		for _, lang := range []string{"et", "ru", "en"} {
			d := Get(profile, lang)
			walk(t, profile+"/"+lang, reflect.ValueOf(d))
			for _, slug := range []string{"story", "korvatunturi", "helpers", "traditions", "privacy"} {
				page, ok := d.Pages[slug]
				if !ok || page.Title == "" || page.Lead == "" || len(page.Sections) == 0 {
					t.Fatalf("%s %s missing %s", profile, lang, slug)
				}
			}
			if !strings.Contains(d.FooterPowered, "Mistral") {
				t.Fatalf("footer %s", d.FooterPowered)
			}
		}
	}
	en := Get("intl", "en")
	blob := en.HeroLead + en.Pages["traditions"].Lead + en.Pages["traditions"].Sections[0].Paragraphs[0]
	for _, bad := range []string{"verivorst", "hapukapsas", "Estonian Christmas"} {
		if strings.Contains(blob, bad) {
			t.Fatalf("intl copy contains %s", bad)
		}
	}
	if !strings.Contains(Get("ee", "et").Pages["traditions"].Sections[1].Paragraphs[0], "verivorst") {
		t.Fatal("ee traditions")
	}
}

func walk(t *testing.T, path string, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.String:
		if strings.TrimSpace(v.String()) == "" {
			t.Fatalf("empty %s", path)
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			walk(t, path+"."+v.Type().Field(i).Name, v.Field(i))
		}
	case reflect.Slice:
		if v.Len() == 0 && !strings.HasSuffix(path, "Bullets") {
			t.Fatalf("empty slice %s", path)
		}
		for i := 0; i < v.Len(); i++ {
			walk(t, path, v.Index(i))
		}
	case reflect.Map:
		if v.Len() == 0 {
			t.Fatalf("empty map %s", path)
		}
		for _, k := range v.MapKeys() {
			walk(t, path+"."+k.String(), v.MapIndex(k))
		}
	}
}
