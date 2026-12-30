package cli

import (
	"encoding/json"
	"maps"
	"reflect"
	"strings"
	"testing"
)

func TestNested(t *testing.T) {
	f := setup(t, "dev")
	f.secrets = map[string]string{
		"JWT__KEY": "abc", "LOGGING__LOGLEVEL__DEFAULT": "Warning",
		"PORT": "8080", "DEBUG": "true", "HOSTS__0": "a", "HOSTS__1": "b",
		"DATABASE_URL": "postgres://x?a=1&b=2", "__INTERNAL": "i", "A____B": "odd",
	}
	want := map[string]any{
		"JWT":          map[string]any{"KEY": "abc"},
		"LOGGING":      map[string]any{"LOGLEVEL": map[string]any{"DEFAULT": "Warning"}},
		"PORT":         "8080",
		"DEBUG":        "true",
		"HOSTS":        map[string]any{"0": "a", "1": "b"},
		"DATABASE_URL": "postgres://x?a=1&b=2",
		"__INTERNAL":   "i",
		"A____B":       "odd",
	}
	out, err := run(t, "", "secrets", "download", "-f", "json", "--nested")
	var got map[string]any
	if err != nil || json.Unmarshal([]byte(out), &got) != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(out, err)
	}
	if out, err = run(t, "", "secrets", "download", "-f", "yaml", "--nested"); err != nil || !strings.Contains(out, "JWT:\n    KEY: abc\n") {
		t.Fatal(out, err)
	}
	// Without the flag the output stays flat.
	if out, err = run(t, "", "secrets", "download", "-f", "json"); err != nil || !strings.Contains(out, `"JWT__KEY": "abc"`) {
		t.Fatal(out, err)
	}

	// A format without structure is refused before anything is read.
	n := len(f.calls)
	for _, args := range [][]string{
		{"secrets", "download", "--nested"},
		{"secrets", "download", "-f", "docker", "--nested"},
		{"run", "--nested", "--", "true"},
	} {
		if _, err := run(t, "", args...); err == nil || !strings.Contains(err.Error(), "--nested") || len(f.calls) != n {
			t.Fatal(args, err, f.calls[n:])
		}
	}

	// A name that is a value and also the start of another has no place.
	for _, extra := range []map[string]string{{"JWT": "x"}, {"LOGGING__LOGLEVEL": "x"}, {"PORT__HTTP": "x"}} {
		before := maps.Clone(f.secrets)
		maps.Copy(f.secrets, extra)
		for name := range extra {
			if _, err := run(t, "", "secrets", "download", "-f", "json", "--nested"); err == nil || !strings.Contains(err.Error(), name+" e ") && !strings.Contains(err.Error(), " e "+name+" ") {
				t.Fatal(name, err)
			}
		}
		f.secrets = before
	}
}
