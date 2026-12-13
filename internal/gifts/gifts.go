// Package gifts turns a child's wish into parent-only gift ideas.
// The URL is always built from GIFT_AFFILIATE_URL_TEMPLATE, so a shop can be
// plugged in later without changing the call flow.
package gifts

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// Idea is one thing a parent might buy. The child never sees it.
type Idea struct {
	Title    string
	Reason   string
	Query    string
	URL      string
	Provider string
}

// Query is the wish plus who it is for.
type Query struct {
	Wish string
	Age  int
	Lang string
}

// Provider is the hook a future shop integration implements.
type Provider interface {
	Name() string
	Ideas(ctx context.Context, q Query) ([]Idea, error)
}

// Template is the default provider. It searches via a URL template.
type Template struct {
	Template string
	Label    string
}

// New returns the configured provider. Unknown names still use the template,
// so a half-configured deploy cannot invent links.
func New(name, template string) Provider {
	if strings.TrimSpace(template) == "" {
		template = "https://www.google.com/search?q={query}&hl={lang}"
	}
	if strings.TrimSpace(name) == "" {
		name = "template"
	}
	return Template{Template: template, Label: name}
}

// Name is the provider id stored on each gift row.
func (t Template) Name() string { return t.Label }

// Ideas returns two or three parent-facing suggestions for a wish.
func (t Template) Ideas(_ context.Context, q Query) ([]Idea, error) {
	wish := strings.TrimSpace(q.Wish)
	if wish == "" {
		return nil, nil
	}
	lang := q.Lang
	if lang != "ru" && lang != "en" && lang != "et" {
		// Added languages: parent-facing gift notes in English for now; the search link keeps hl=<lang>.
		lang = "en"
	}
	primary := Idea{
		Title:    title(lang, wish),
		Reason:   reasonPrimary(lang, q.Age),
		Query:    wish,
		Provider: t.Label,
	}
	companion := Idea{
		Title:    companionTitle(lang, q.Age),
		Reason:   companionReason(lang),
		Query:    companionQuery(lang, wish, q.Age),
		Provider: t.Label,
	}
	together := Idea{
		Title:    togetherTitle(lang),
		Reason:   togetherReason(lang),
		Query:    togetherQuery(lang, wish),
		Provider: t.Label,
	}
	out := []Idea{primary, companion, together}
	for i := range out {
		hl := q.Lang
		if hl == "" {
			hl = lang
		}
		out[i].URL = Apply(t.Template, out[i].Query, hl, q.Age)
	}
	return out, nil
}

// Apply fills {query}, {lang} and {age}. The result must be https.
func Apply(template, query, lang string, age int) string {
	if strings.TrimSpace(template) == "" {
		template = "https://www.google.com/search?q={query}&hl={lang}"
	}
	replacer := strings.NewReplacer(
		"{query}", url.QueryEscape(query),
		"{lang}", url.QueryEscape(lang),
		"{age}", strconv.Itoa(age),
	)
	raw := replacer.Replace(template)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return "https://www.google.com/search?q=" + url.QueryEscape(query) + "&hl=" + url.QueryEscape(lang)
	}
	return u.String()
}

func title(lang, wish string) string {
	switch lang {
	case "ru":
		return "Найти: " + wish
	case "en":
		return "Find: " + wish
	default:
		return "Otsi: " + wish
	}
}

func reasonPrimary(lang string, age int) string {
	small := ""
	if age > 0 && age < 6 {
		switch lang {
		case "ru":
			small = " Проверь возраст на упаковке: мелкие детали не подходят малышам."
		case "en":
			small = " Check the age on the box: small parts are a poor fit for little children."
		default:
			small = " Vaata vanusesoovitust: väikesed osad ei sobi päris väikestele."
		}
	}
	switch lang {
	case "ru":
		return "Прямо по желанию ребёнка." + small
	case "en":
		return "Straight from what the child asked for." + small
	default:
		return "Otse lapse soovist." + small
	}
}

func companionTitle(lang string, age int) string {
	if age > 0 && age < 7 {
		switch lang {
		case "ru":
			return "Книжка с картинками рядом с желанием"
		case "en":
			return "A picture book next to the wish"
		default:
			return "Pildiraamat soovi kõrvale"
		}
	}
	switch lang {
	case "ru":
		return "Книга или настольная игра по теме"
	case "en":
		return "A book or board game on the same theme"
	default:
		return "Raamat või lauamäng samal teemal"
	}
}

func companionReason(lang string) string {
	switch lang {
	case "ru":
		return "Чтобы подарок не был только вещью: его можно читать или играть вместе."
	case "en":
		return "So the present is something you can share, not only an object."
	default:
		return "Et kingitus ei oleks ainult asi, vaid midagi, mida koos teha."
	}
}

func companionQuery(lang, wish string, age int) string {
	if age > 0 && age < 7 {
		switch lang {
		case "ru":
			return "детская книга " + wish
		case "en":
			return "children's picture book " + wish
		default:
			return "laste pildiraamat " + wish
		}
	}
	switch lang {
	case "ru":
		return "настольная игра " + wish
	case "en":
		return "board game " + wish
	default:
		return "lauamäng " + wish
	}
}

func togetherTitle(lang string) string {
	switch lang {
	case "ru":
		return "Сделать вместе"
	case "en":
		return "Make it together"
	default:
		return "Tehke koos"
	}
}

func togetherReason(lang string) string {
	switch lang {
	case "ru":
		return "Набор для рукоделия по теме желания. Часто важнее самой вещи."
	case "en":
		return "A small kit related to the wish. Often better than the thing itself."
	default:
		return "Väike meisterdamiskomplekt soovi teemal. Sageli parem kui asi ise."
	}
}

func togetherQuery(lang, wish string) string {
	switch lang {
	case "ru":
		return "набор для творчества " + wish
	case "en":
		return "craft kit " + wish
	default:
		return "meisterdamiskomplekt " + wish
	}
}
