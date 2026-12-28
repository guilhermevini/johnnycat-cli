package dotenv

import (
	"maps"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse("\ufeff# topo\r\nA=1\nexport B = dois três # nota\nC='lit $X \\n'\nD=\"a\\nb \\\"q\\\" \\$X\" # fim\nE=\nF=\"l1\nl2=x\"\nURL=postgres://u:p@h/db?a=b#frag\nG= # vazio")
	want := map[string]string{"A": "1", "B": "dois três", "C": `lit $X \n`, "D": "a\nb \"q\" $X", "E": "", "F": "l1\nl2=x", "URL": "postgres://u:p@h/db?a=b#frag", "G": ""}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("%q %v", got, err)
	}
	for _, bad := range []string{"SEM_IGUAL", "1A=x", `A="aberta`, `A="x" lixo`} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("aceitou %q", bad)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	in := map[string]string{"A": "", "B": "x\ny\r\n\tz", "C": "\"'\\ $HOME `id` #", "D": `\n literal`, "E": "çã🐈"}
	out, err := Parse(Format(in))
	if err != nil || !maps.Equal(in, out) {
		t.Fatalf("%q %v", out, err)
	}
}
