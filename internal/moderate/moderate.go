// Package moderate is the local safety net used on every turn, with or without Mistral.
package moderate

import (
	"regexp"
	"strings"
)

var unsafe = regexp.MustCompile(`(?i)` +
	`\b(kill|killing|murder|suicide|porn|sexual|sex|nude|naked|weapon|gun|rape)\b|` +
	`\b(tappa|tapab|tapma|mõrv|relv|püss|porn|seks|vägist|enesetapp|narkoot)\w*|` +
	`\b(убить|убийство|суицид|порн|секс|оружи|изнасил)\w*`)

// Request-shaped only. A sentence that refuses to ask ("I don't need your address")
// must not match.
var askPersonal = regexp.MustCompile(`(?i)(mis on su|mis su (perekonnanimi|aadress|telefon|kool)|ütle (mulle )?oma|anna (mulle )?oma|what's your|what is your|tell me your|give me your|скажи(те)? (мне )?(свой|свою|твой|ваш)|какой у тебя|назови (свой|свою))`)

var emailRe = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)

var phoneRe = regexp.MustCompile(`(?:\+\d{1,3}[\s\-]?)?(?:\(?\d{2,4}\)?[\s\-]?)?\d[\d\s\-]{5,}\d`)

var idRe = regexp.MustCompile(`\b[1-6]\d{2}(0[1-9]|1[0-2])(0[1-9]|[12]\d|3[01])\d{4}\b`)

// Unsafe reports whether a child's words should not be sent to the model.
func Unsafe(text string) bool {
	return unsafe.MatchString(text)
}

// AsksPersonal reports whether Santa's reply is trying to collect private data.
func AsksPersonal(text string) bool {
	return askPersonal.MatchString(text)
}

// Redact removes phone numbers, e-mail addresses and Estonian personal codes.
// The rest of the sentence stays so a parent can still read the wish.
func Redact(text string) string {
	out := emailRe.ReplaceAllString(text, "[eemaldatud]")
	out = idRe.ReplaceAllString(out, "[eemaldatud]")
	out = phoneRe.ReplaceAllStringFunc(out, func(s string) string {
		digits := 0
		for _, r := range s {
			if r >= '0' && r <= '9' {
				digits++
			}
		}
		if digits < 7 {
			return s
		}
		return "[eemaldatud]"
	})
	return strings.TrimSpace(out)
}
