package cli

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestSecretsDiff(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := setup(t, "dev")
		useLang(t, "JOHNNYCAT_LANG", lang)
		f.envs = map[string]map[string]string{
			"dev": {"SAME": "1", "DIFF": "dev-value", "ONLY_DEV": "x"},
			"prd": {"SAME": "1", "DIFF": "prd-value", "ONLY_PRD": "y"},
			"stg": {"SAME": "1", "DIFF": "other", "ONLY_DEV": "z"},
		}
		differs := func(err error) bool {
			var code exitCode
			return errors.As(err, &code) && code == 1
		}

		// One argument compares the folder's environment; values never show.
		out, errs, err := both(t, false, "", "secrets", "diff", "prd")
		if !differs(err) || errs != "" || strings.Contains(out, "dev-value") {
			t.Fatal(out, errs, err)
		}
		want := "DIFF      " + byLang(lang, "valor diferente", "different value") + "\n" +
			"ONLY_DEV  " + byLang(lang, "só em dev", "only in dev") + "\n" +
			"ONLY_PRD  " + byLang(lang, "só em prd", "only in prd") + "\n"
		if out != want {
			t.Fatalf("%q", out)
		}

		// Two arguments choose both sides.
		if out, _, err = both(t, false, "", "secrets", "diff", "stg", "prd"); !differs(err) || !strings.Contains(out, byLang(lang, "só em stg", "only in stg")) {
			t.Fatal(out, err)
		}

		// With --names-only, different values do not count and nothing is compared on the server.
		n := len(f.calls)
		out, errs, err = both(t, false, "", "secrets", "diff", "dev", "stg", "--names-only")
		if err != nil || out != "" {
			t.Fatal(out, err)
		}
		wantAll(t, errs, byLang(lang, "dev e stg têm os mesmos nomes (3).", "dev and stg have the same names (3)."))
		if slices.ContainsFunc(f.calls[n:], func(c string) bool { return strings.HasSuffix(c, "/compare") }) {
			t.Fatal(f.calls[n:])
		}
		if out, _, err = both(t, false, "", "secrets", "diff", "prd", "--names-only"); !differs(err) || strings.Contains(out, "DIFF") || !strings.Contains(out, "ONLY_PRD") {
			t.Fatal(out, err)
		}

		// Nothing different.
		f.envs["stg"] = f.envs["dev"]
		out, errs, err = both(t, false, "", "secrets", "diff", "stg")
		if err != nil || out != "" {
			t.Fatal(out, err)
		}
		wantAll(t, errs, byLang(lang, "dev e stg têm os mesmos secrets com os mesmos valores (3).", "dev and stg have the same secrets with the same values (3)."))

		// JSON is a single document either way, with the same exit code.
		out, _, err = both(t, false, "", "secrets", "diff", "prd", "--json")
		if !differs(err) {
			t.Fatal(err)
		}
		compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
		wantAll(t, compact(out), `"environment":"dev"`, `"with":"prd"`, `"only_in_environment":["ONLY_DEV"]`, `"only_in_with":["ONLY_PRD"]`, `"different":["DIFF"]`, `"common":2`)
		if out, _, err = both(t, false, "", "secrets", "diff", "stg", "--json", "--names-only"); err != nil || strings.Contains(out, "different") || !strings.Contains(compact(out), `"only_in_with":[]`) {
			t.Fatal(out, err)
		}

		if _, _, err = both(t, false, "", "secrets", "diff", "dev"); err == nil || differs(err) || err.Error() != byLang(lang, "escolha dois ambientes diferentes", "choose two different environments") {
			t.Fatal(err)
		}
	})
}
