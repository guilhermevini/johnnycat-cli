// Package i18n chooses the CLI language and holds the texts in Portuguese and English.
package i18n

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Lang is one of the two CLI languages.
type Lang string

const (
	PT Lang = "pt"
	EN Lang = "en"
)

// With no choice made, the CLI speaks English.
var current = EN

// Set changes the language of all texts. Any value other than PT becomes EN.
func Set(l Lang) {
	if l != PT {
		l = EN
	}
	current = l
}

func Current() Lang { return current }

// Tag is the value sent to the API in Accept-Language.
func (l Lang) Tag() string {
	if l == PT {
		return "pt-BR"
	}
	return "en"
}

// Parse reads a language such as `pt`, `pt-BR`, `pt_BR.UTF-8` or `en-US`.
// Anything that is not Portuguese, including `C`, `POSIX` and empty, is English.
func Parse(s string) Lang {
	s = strings.ToLower(strings.TrimSpace(s))
	if strings.HasPrefix(s, "portuguese") { // Windows locale name
		return PT
	}
	if rest, ok := strings.CutPrefix(s, "pt"); ok && (rest == "" || rest[0] < 'a' || rest[0] > 'z') {
		return PT
	}
	return EN
}

// Detect uses JOHNNYCAT_LANG and, without it, the system language.
func Detect() Lang { return detect(os.Getenv, systemLocale) }

func detect(getenv func(string) string, system func() string) Lang {
	// The first variable that is set decides, as in POSIX: LC_ALL=C with
	// LANG=pt_BR is English.
	for _, k := range []string{"JOHNNYCAT_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(getenv(k)); v != "" {
			return Parse(v)
		}
	}
	return Parse(system())
}

// Msg is a text in both languages. The formatting verbs must be the same, in
// the same order: the arguments are passed by position.
type Msg struct{ PT, EN string }

// String returns the text in the language in use.
func (m Msg) String() string {
	if current == PT {
		return m.PT
	}
	return m.EN
}

func (m Msg) Sprintf(args ...any) string { return fmt.Sprintf(m.String(), args...) }

// Errorf accepts %w, like fmt.Errorf.
func (m Msg) Errorf(args ...any) error {
	if len(args) == 0 {
		return errors.New(m.String())
	}
	return fmt.Errorf(m.String(), args...)
}
