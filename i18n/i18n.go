// Package i18n holds the interface language. English is the default; French
// is available. Messages are keyed by their English text, so code reads
// naturally and a missing translation falls back to English.
package i18n

import (
	"fmt"
	"strings"
)

// Lang is an interface language.
type Lang string

const (
	EN Lang = "en"
	FR Lang = "fr"
)

var current = EN

// Set changes the interface language.
func Set(l Lang) { current = l }

// Current returns the interface language.
func Current() Lang { return current }

// Parse reads a language name such as "fr", "FR", "french" or "fr_FR.UTF-8".
func Parse(s string) (Lang, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "":
		return EN, false
	case strings.HasPrefix(s, "fr"):
		return FR, true
	case strings.HasPrefix(s, "en"):
		return EN, true
	}
	return EN, false
}

// T translates an English message into the current language.
func T(msg string) string {
	if current == FR {
		if fr, ok := french[msg]; ok {
			return fr
		}
	}
	return msg
}

// Tf translates an English format string, then formats it.
func Tf(format string, args ...any) string {
	return fmt.Sprintf(T(format), args...)
}
