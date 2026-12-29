package dotenv

import (
	"maps"
	"testing"
)

func TestParse(t *testing.T) {
	got, err := Parse("\ufeff# top\r\nA=1\nexport B = two cafés # note\nC='lit $X \\n'\nD=\"a\\nb \\\"q\\\" \\$X\" # end\nE=\nF=\"l1\nl2=x\"\nURL=postgres://u:p@h/db?a=b#frag\nG= # empty")
	want := map[string]string{"A": "1", "B": "two cafés", "C": `lit $X \n`, "D": "a\nb \"q\" $X", "E": "", "F": "l1\nl2=x", "URL": "postgres://u:p@h/db?a=b#frag", "G": ""}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("%q %v", got, err)
	}
	for _, bad := range []string{"NO_EQUALS", "1A=x", `A="open`, `A="x" junk`} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("accepted %q", bad)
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
