package jsonenv

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
)

// The dashboard reader runs the same file: web/src/jsonenv.cases.json.
func TestSharedCases(t *testing.T) {
	raw, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Input string
		Vars        map[string]string
		Skipped     []string
		Error       string
		Path, Other *string
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 20 {
		t.Fatalf("only %d cases", len(cases))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			vars, skipped, err := Parse(c.Input)
			if c.Error == "" {
				if err != nil || !maps.Equal(vars, c.Vars) || !slices.Equal(skipped, c.Skipped) {
					t.Fatalf("vars %q, skipped %q, err %v", vars, skipped, err)
				}
				return
			}
			var e *Error
			if !errors.As(err, &e) || vars != nil || skipped != nil {
				t.Fatalf("vars %q, skipped %q, err %v", vars, skipped, err)
			}
			if string(e.Kind) != c.Error {
				t.Fatalf("kind %q, want %q (%v)", e.Kind, c.Error, err)
			}
			if c.Path != nil && e.Path != *c.Path {
				t.Fatalf("path %q, want %q", e.Path, *c.Path)
			}
			if c.Other != nil && e.Other != *c.Other {
				t.Fatalf("other %q, want %q", e.Other, *c.Other)
			}
			for _, l := range []i18n.Lang{i18n.PT, i18n.EN} {
				i18n.Set(l)
				if msg := e.Error(); strings.TrimSpace(msg) == "" || strings.Contains(msg, "%!") {
					t.Fatalf("%s message: %q", l, msg)
				}
			}
			i18n.Set(i18n.EN)
		})
	}
}

func TestSyntaxEdges(t *testing.T) {
	for _, bad := range []string{
		`{,}`, `{"A": [,]}`, `{"A": [1,,]}`, `{"A": 1,,}`, `{"A": 1 /* c */ 2}`, `{"A": 1} /`,
		`{"A": 01}`, `{"A": .5}`, `{"A": tru}`, `{"A" "1"}`, `{"A": [1}`, `{"A": {"B": 1]}`, `{`, `{"A": "x\q"}`, `{} {}`,
	} {
		var e *Error
		if _, _, err := Parse(bad); !errors.As(err, &e) || e.Kind != Syntax {
			t.Errorf("%s: %v", bad, err)
		}
	}
	vars, skipped, err := Parse("/* a */ { // b\n \"A\" /* c */ : /* d */ 1 /* e */ , /* f */ } // g")
	if err != nil || vars["A"] != "1" || len(vars) != 1 || len(skipped) != 0 {
		t.Fatal(vars, skipped, err)
	}
}

func TestFirstErrorInDocumentOrder(t *testing.T) {
	for in, want := range map[string]Kind{
		`{"a-b": 1, ]`:                             Key,       // the key comes before the broken end
		`{"A": 1, "a": 2, "b-c": 3}`:               Collision, // the collision comes before the key
		`{"0": "", "1": 1}`:                        Digit,     // a skipped value has no name to refuse
		`{"0` + strings.Repeat("K", 130) + `": 1}`: Digit,
	} {
		var e *Error
		if _, _, err := Parse(in); !errors.As(err, &e) || e.Kind != want {
			t.Errorf("%s: %v, want %s", in, err, want)
		}
	}
}

func TestMessages(t *testing.T) {
	t.Cleanup(func() { i18n.Set(i18n.EN) })
	cases := []struct{ in, pt, en string }{
		{"{\n  \"A\": 1,\n  \"B\": }\n", "JSON inválido na linha 3", "invalid JSON on line 3"},
		{"{\"A\": 1}\n\n/* open", "JSON inválido na linha 3", "invalid JSON on line 3"},
		{`[]`, `o JSON precisa ser um objeto, como {"NOME": "valor"}`, `the JSON must be an object, such as {"NAME": "value"}`},
		{`{"A": {"my-key": 1}}`, `chave "A:my-key": só letras, números e _ podem virar nome de secret; corrija no arquivo`, `key "A:my-key": only letters, digits and _ can become a secret name; fix it in the file`},
		{`{"0a": 1}`, `"0a" viraria o nome 0A, que começa com número`, `"0a" would become the name 0A, which starts with a digit`},
		{`{"` + strings.Repeat("k", 129) + `": 1}`, `"` + strings.Repeat("k", 129) + `" viraria um nome com 129 caracteres; o limite é 128`, `"` + strings.Repeat("k", 129) + `" would become a name with 129 characters; the limit is 128`},
		{`{"a": {"b": 1}, "A__B": 2}`, `"a:b" e "A__B" virariam o mesmo nome, A__B`, `"a:b" and "A__B" would become the same name, A__B`},
	}
	for _, c := range cases {
		_, _, err := Parse(c.in)
		if err == nil {
			t.Fatalf("%s: accepted", c.in)
		}
		i18n.Set(i18n.PT)
		if err.Error() != c.pt {
			t.Errorf("pt: %q, want %q", err, c.pt)
		}
		i18n.Set(i18n.EN)
		if err.Error() != c.en {
			t.Errorf("en: %q, want %q", err, c.en)
		}
	}
}
