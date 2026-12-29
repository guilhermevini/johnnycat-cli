// Package i18n escolhe o idioma do CLI e guarda os textos em português e inglês.
package i18n

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// Lang é um dos dois idiomas do CLI.
type Lang string

const (
	PT Lang = "pt"
	EN Lang = "en"
)

// Sem escolha, o CLI fala inglês.
var current = EN

// Set troca o idioma de todos os textos. Qualquer valor que não seja PT vira EN.
func Set(l Lang) {
	if l != PT {
		l = EN
	}
	current = l
}

func Current() Lang { return current }

// Tag é o valor enviado à API em Accept-Language.
func (l Lang) Tag() string {
	if l == PT {
		return "pt-BR"
	}
	return "en"
}

// Parse lê um idioma como `pt`, `pt-BR`, `pt_BR.UTF-8` ou `en-US`.
// O que não for português, inclusive `C`, `POSIX` e vazio, é inglês.
func Parse(s string) Lang {
	s = strings.ToLower(strings.TrimSpace(s))
	if strings.HasPrefix(s, "portuguese") { // nome de locale do Windows
		return PT
	}
	if rest, ok := strings.CutPrefix(s, "pt"); ok && (rest == "" || rest[0] < 'a' || rest[0] > 'z') {
		return PT
	}
	return EN
}

// Detect usa JOHNNYCAT_LANG e, sem ela, o idioma do sistema.
func Detect() Lang { return detect(os.Getenv, systemLocale) }

func detect(getenv func(string) string, system func() string) Lang {
	// A primeira variável definida decide, como no POSIX: LC_ALL=C com
	// LANG=pt_BR é inglês.
	for _, k := range []string{"JOHNNYCAT_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := strings.TrimSpace(getenv(k)); v != "" {
			return Parse(v)
		}
	}
	return Parse(system())
}

// Msg é um texto nos dois idiomas. Os verbos de formatação precisam ser os
// mesmos, na mesma ordem: os argumentos são passados por posição.
type Msg struct{ PT, EN string }

// String devolve o texto no idioma em uso.
func (m Msg) String() string {
	if current == PT {
		return m.PT
	}
	return m.EN
}

func (m Msg) Sprintf(args ...any) string { return fmt.Sprintf(m.String(), args...) }

// Errorf aceita %w, como fmt.Errorf.
func (m Msg) Errorf(args ...any) error {
	if len(args) == 0 {
		return errors.New(m.String())
	}
	return fmt.Errorf(m.String(), args...)
}
