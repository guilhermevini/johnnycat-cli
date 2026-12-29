package i18n

import (
	"errors"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]Lang{
		"pt": PT, "PT": PT, "pt-BR": PT, "pt_BR": PT, "pt_BR.UTF-8": PT, "pt_PT@euro": PT, " pt-br ": PT,
		"Portuguese_Brazil.1252": PT,
		"en":                     EN, "en-US": EN, "en_US.UTF-8": EN, "fr": EN, "fr_FR.UTF-8": EN, "es": EN,
		"C": EN, "C.UTF-8": EN, "POSIX": EN, "": EN, "ptx": EN, "xpt": EN,
	} {
		if got := Parse(in); got != want {
			t.Errorf("Parse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetect(t *testing.T) {
	none := func() string { return "" }
	cases := []struct {
		name   string
		env    map[string]string
		system func() string
		want   Lang
	}{
		{"JOHNNYCAT_LANG in Portuguese", map[string]string{"JOHNNYCAT_LANG": "pt-BR", "LANG": "en_US.UTF-8"}, none, PT},
		{"JOHNNYCAT_LANG in English", map[string]string{"JOHNNYCAT_LANG": "en", "LC_ALL": "pt_BR.UTF-8"}, none, EN},
		{"JOHNNYCAT_LANG in another language", map[string]string{"JOHNNYCAT_LANG": "fr", "LANG": "pt_BR.UTF-8"}, none, EN},
		{"empty JOHNNYCAT_LANG does not count", map[string]string{"JOHNNYCAT_LANG": " ", "LANG": "pt_BR.UTF-8"}, none, PT},
		{"LANG", map[string]string{"LANG": "pt_BR.UTF-8"}, none, PT},
		{"LC_MESSAGES before LANG", map[string]string{"LC_MESSAGES": "pt_PT.UTF-8", "LANG": "en_US.UTF-8"}, none, PT},
		{"LC_ALL before LC_MESSAGES", map[string]string{"LC_ALL": "en_US.UTF-8", "LC_MESSAGES": "pt_BR.UTF-8"}, none, EN},
		{"LC_ALL=C", map[string]string{"LC_ALL": "C", "LANG": "pt_BR.UTF-8"}, none, EN},
		{"system in French", map[string]string{"LANG": "fr_FR.UTF-8"}, none, EN},
		{"POSIX", map[string]string{"LANG": "POSIX"}, none, EN},
		{"nothing set", nil, none, EN},
		{"no variables, system in Portuguese", nil, func() string { return "pt" }, PT},
		{"variable wins over the system", map[string]string{"LANG": "en_US.UTF-8"}, func() string { return "pt" }, EN},
	}
	for _, c := range cases {
		if got := detect(func(k string) string { return c.env[k] }, c.system); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestDetectReadsEnvironment(t *testing.T) {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(k, "")
	}
	t.Setenv("JOHNNYCAT_LANG", "pt_BR.UTF-8")
	if Detect() != PT {
		t.Fatal("JOHNNYCAT_LANG should apply")
	}
	t.Setenv("JOHNNYCAT_LANG", "")
	t.Setenv("LANG", "fr_FR.UTF-8")
	if Detect() != EN {
		t.Fatal("French should become English")
	}
}

func TestSet(t *testing.T) {
	t.Cleanup(func() { Set(EN) })
	m := Msg{PT: "olá %s: %w", EN: "hello %s: %w"}
	Set(PT)
	if Current().Tag() != "pt-BR" || m.String() != m.PT {
		t.Fatal(Current(), m)
	}
	Set("fr")
	if Current() != EN || Current().Tag() != "en" || m.String() != m.EN {
		t.Fatal(Current(), m)
	}
	cause := errors.New("x")
	if err := m.Errorf("a", cause); err.Error() != "hello a: x" || !errors.Is(err, cause) {
		t.Fatal(err)
	}
	if got := (Msg{EN: "100%"}).Errorf().Error(); got != "100%" {
		t.Fatal(got)
	}
}

var verbRe = regexp.MustCompile(`%(\[\d+\])?[-+# 0]*[\d.*]*[a-zA-Z%]`)

func verbs(s string) []string {
	return slices.DeleteFunc(verbRe.FindAllString(s, -1), func(v string) bool { return v == "%%" })
}

func edges(s string) (string, string) {
	body := strings.TrimSpace(s)
	i := strings.Index(s, body)
	return s[:i], s[i+len(body):]
}

// The catalog is walked by reflection: a new text is checked without anyone
// having to remember to add it here.
func TestCatalogComplete(t *testing.T) {
	v := reflect.ValueOf(T)
	if v.NumField() == 0 {
		t.Fatal("empty catalog")
	}
	for i := range v.NumField() {
		name := v.Type().Field(i).Name
		m, ok := v.Field(i).Interface().(Msg)
		if !ok {
			t.Errorf("%s is not a Msg", name)
			continue
		}
		if strings.TrimSpace(m.PT) == "" {
			t.Errorf("%s: the Portuguese text is missing", name)
		}
		if strings.TrimSpace(m.EN) == "" {
			t.Errorf("%s: the English text is missing", name)
		}
		if pt, en := verbs(m.PT), verbs(m.EN); !slices.Equal(pt, en) {
			t.Errorf("%s: different formatting verbs: pt %v, en %v", name, pt, en)
		}
		ptHead, ptTail := edges(m.PT)
		enHead, enTail := edges(m.EN)
		if ptHead != enHead || ptTail != enTail {
			t.Errorf("%s: different spaces or line breaks at the start or at the end", name)
		}
		if strings.ContainsAny(m.EN, "—–") {
			t.Errorf("%s: the English does not use dashes", name)
		}
	}
}

func TestVerbs(t *testing.T) {
	if got := verbs("%d of 100%% in %-5s and %[1]q: %w"); !slices.Equal(got, []string{"%d", "%-5s", "%[1]q", "%w"}) {
		t.Fatal(got)
	}
}
