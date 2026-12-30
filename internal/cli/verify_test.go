package cli

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// noValue fails when any of the values is in what the command wrote.
func noValue(t *testing.T, values []string, texts ...string) {
	t.Helper()
	for _, v := range values {
		for _, text := range texts {
			if strings.Contains(text, v) {
				t.Fatalf("the value %q is in the output:\n%s", v, text)
			}
		}
	}
}

func exitOf(err error) int {
	var code exitCode
	if errors.As(err, &code) {
		return int(code)
	}
	if err != nil {
		return -1
	}
	return 0
}

func TestSecretsVerify(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		f.stores = map[string]map[string]string{"id1/prd": {"DB_URL": "postgres://secret-one", "API_KEY": "key-two", "MULTI": "line-a\nline-b", "ONLY_THERE": "value-three"}}
		values := []string{"postgres://secret-one", "key-two", "line-a", "value-three", "postgres://other", "extra-four"}
		target := []string{"-p", "api", "-e", "prd"}
		verify := func(tty bool, stdin string, args ...string) (string, string, error) {
			t.Helper()
			out, errs, err := both(t, tty, stdin, append(append([]string{"secrets", "verify"}, args...), target...)...)
			noValue(t, values, out, errs)
			if err != nil {
				noValue(t, values, err.Error())
			}
			return out, errs, err
		}

		// The same names and values: exit 0, and the count.
		os.WriteFile("same.env", []byte("DB_URL=postgres://secret-one\nAPI_KEY='key-two'\nMULTI=\"line-a\nline-b\"\nONLY_THERE=value-three\n"), 0o600)
		out, errs, err := verify(false, "", "same.env")
		if err != nil || out != "" || !strings.Contains(errs, byLang(lang, "same.env e prd têm os mesmos nomes com os mesmos valores (4).", "same.env and prd have the same names with the same values (4).")) {
			t.Fatal(out, errs, err)
		}

		// A different value, a name on each side only: exit 1, names and nothing else.
		os.WriteFile("old.env", []byte("DB_URL=postgres://other\nAPI_KEY=key-two\nMULTI=\"line-a\nline-b\"\nEXTRA=extra-four\n"), 0o600)
		out, errs, err = verify(false, "", "old.env")
		if exitOf(err) != 1 {
			t.Fatal(out, errs, err)
		}
		wantAll(t, out, "DB_URL", byLang(lang, "valor diferente", "different value"), "EXTRA", byLang(lang, "só em old.env", "only in old.env"), "ONLY_THERE", byLang(lang, "só em prd", "only in prd"))
		if strings.Contains(out, "API_KEY") || strings.Contains(out, "MULTI") {
			t.Fatal(out)
		}
		wantAll(t, errs, byLang(lang, "2 iguais, 1 com valor diferente, 1 só em old.env, 1 só em prd.", "2 equal, 1 with a different value, 1 only in old.env, 1 only in prd."))

		out, _, err = verify(false, "", "old.env", "--json")
		var doc struct {
			Environment       string
			File              string
			Different         []string
			OnlyInFile        []string `json:"only_in_file"`
			OnlyInEnvironment []string `json:"only_in_environment"`
			Equal             int
		}
		if exitOf(err) != 1 || json.Unmarshal([]byte(out), &doc) != nil || !reflect.DeepEqual(doc.Different, []string{"DB_URL"}) || !reflect.DeepEqual(doc.OnlyInFile, []string{"EXTRA"}) || !reflect.DeepEqual(doc.OnlyInEnvironment, []string{"ONLY_THERE"}) || doc.Equal != 2 || doc.Environment != "prd" || doc.File != "old.env" {
			t.Fatal(out, err)
		}

		// The environment of a process, as /proc/PID/environ has it: entries separated by NUL, values
		// as they are, quotes and line breaks included. It is told apart from a .env by itself.
		f.stores["id1/prd"]["QUOTED"] = `"kept" #as is`
		environ := "PATH=/usr/bin\x00HOME=/root\x00DB_URL=postgres://secret-one\x00API_KEY=key-two\x00MULTI=line-a\nline-b\x00ONLY_THERE=value-three\x00QUOTED=\"kept\" #as is\x00"
		for _, args := range [][]string{{"-", "--ignore-extra"}, {"-", "--ignore-extra", "--format", "environ"}} {
			if out, errs, err := verify(false, environ, args...); err != nil || !strings.Contains(errs, "(5)") {
				t.Fatal(args, out, errs, err)
			}
		}
		if out, _, err := verify(false, strings.Replace(environ, "line-b", "line-c", 1), "-", "--ignore-extra"); exitOf(err) != 1 || !strings.Contains(out, "MULTI") {
			t.Fatal(out, err)
		}
		delete(f.stores["id1/prd"], "QUOTED")

		// The same through a .env on standard input: what is not a secret does not count.
		env := "PATH=/usr/bin\nHOME=/root\nDB_URL=postgres://secret-one\nAPI_KEY=key-two\nMULTI=\"line-a\nline-b\"\nONLY_THERE=value-three\n"
		out, errs, err = verify(false, env, "-", "--ignore-extra")
		if err != nil || !strings.Contains(errs, byLang(lang, "a entrada padrão e prd", "standard input and prd")) {
			t.Fatal(out, errs, err)
		}
		// Without the flag the extra names are differences.
		if out, _, err = verify(false, env, "-"); exitOf(err) != 1 || !strings.Contains(out, "PATH") || !strings.Contains(out, "HOME") {
			t.Fatal(out, err)
		}
		// With it, a secret the process lacks, or has with an old value, still is.
		out, _, err = verify(false, "PATH=/usr/bin\nDB_URL=postgres://other\nAPI_KEY=key-two\nMULTI=\"line-a\nline-b\"\n", "-", "--ignore-extra", "--json")
		var got map[string]any
		if exitOf(err) != 1 || json.Unmarshal([]byte(out), &got) != nil || got["ignored"] != float64(1) || len(got["only_in_file"].([]any)) != 0 || got["different"].([]any)[0] != "DB_URL" || got["only_in_environment"].([]any)[0] != "ONLY_THERE" {
			t.Fatal(out, err)
		}

		// JSON, read as the import reads it.
		os.WriteFile("appsettings.json", []byte(`{"Db": {"Url": "postgres://secret-one"}, "ApiKey": "key-two"}`), 0o600)
		f.stores["id1/prd"] = map[string]string{"DB__URL": "postgres://secret-one", "APIKEY": "key-two"}
		if _, errs, err = verify(false, "", "appsettings.json"); err != nil || !strings.Contains(errs, "(2)") {
			t.Fatal(errs, err)
		}

		// A file that is missing, empty or broken is an error, not a difference.
		for _, c := range [][2]string{{"missing.env", ""}, {"empty.env", "# nothing\n"}, {"broken.env", "NO EQUALS HERE\n"}} {
			if c[1] != "" {
				os.WriteFile(c[0], []byte(c[1]), 0o600)
			}
			if _, _, err = verify(false, "", c[0]); err == nil || exitOf(err) == 1 {
				t.Fatal(c[0], err)
			}
		}
		if _, _, err = verify(false, "", "same.env", "--format", "xml"); err == nil || exitOf(err) == 1 {
			t.Fatal(err)
		}
	})
}

func TestSecretsCopy(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		f.production = []string{"prd"}
		f.stores = map[string]map[string]string{
			"id1/dev": {"REDIS_URL": "redis://secret-one", "STRIPE_KEY": "key-two"},
			"id2/dev": {"STRIPE_KEY": "key-old"},
		}
		values := []string{"redis://secret-one", "key-two", "key-old"}
		cp := func(tty bool, stdin string, args ...string) (string, string, error) {
			t.Helper()
			out, errs, err := both(t, tty, stdin, append([]string{"secrets", "copy"}, args...)...)
			noValue(t, values, out, errs)
			if err != nil {
				noValue(t, values, err.Error())
			}
			return out, errs, err
		}
		writes := func() int {
			return len(slices.DeleteFunc(slices.Clone(f.calls), func(c string) bool { return !strings.HasPrefix(c, "PATCH ") }))
		}
		from := []string{"-p", "api", "-e", "dev"}

		// Nothing is written without a destination, to the same place, to what does not exist or when a name is missing.
		for _, args := range [][]string{
			{"REDIS_URL"},
			{"REDIS_URL", "--to", "dev"},
			{"REDIS_URL", "--to", "api/dev"},
			{"REDIS_URL", "--to", "nope/dev"},
			{"REDIS_URL", "--to", "id2/prd"},
			{"REDIS_URL", "NOPE", "--to", "id2/dev"},
		} {
			if out, errs, err := cp(false, "", append(args, from...)...); err == nil || writes() != 0 {
				t.Fatal(args, out, errs, err)
			}
		}
		if _, _, err := cp(false, "", append([]string{"REDIS_URL", "NOPE", "--to", "id2/dev"}, from...)...); !strings.Contains(err.Error(), "NOPE") || !strings.Contains(err.Error(), "api/dev") {
			t.Fatal(err)
		}

		// To another project: a new name is created and one that was there gets the value.
		out, errs, err := cp(false, "", append([]string{"REDIS_URL", "STRIPE_KEY", "--to", "id2/dev"}, from...)...)
		if err != nil || out != "" || !strings.Contains(errs, byLang(lang, "Copiado de api/dev para web/dev: REDIS_URL, STRIPE_KEY", "Copied from api/dev to web/dev: REDIS_URL, STRIPE_KEY")) {
			t.Fatal(out, errs, err)
		}
		if !reflect.DeepEqual(f.stores["id2/dev"], f.stores["id1/dev"]) {
			t.Fatal("the destination does not have the values")
		}
		// Again: nothing changes, and it says so.
		if _, errs, err = cp(false, "", append([]string{"REDIS_URL", "--to", "id2/dev"}, from...)...); err != nil || !strings.Contains(errs, byLang(lang, "nada mudou", "nothing changed")) {
			t.Fatal(errs, err)
		}

		// To production of the same project: asks, and without a terminal asks for --yes.
		before := writes()
		if _, _, err = cp(false, "", append([]string{"REDIS_URL", "--to", "prd"}, from...)...); err == nil || !strings.Contains(err.Error(), "--yes") || writes() != before {
			t.Fatal(err)
		}
		if _, errs, err = cp(true, "n\n", append([]string{"REDIS_URL", "--to", "prd"}, from...)...); err == nil || !strings.Contains(errs, "api/prd") || writes() != before {
			t.Fatal(errs, err)
		}
		out, _, err = cp(false, "", append([]string{"REDIS_URL", "--to", "prd", "--yes", "--json"}, from...)...)
		var doc struct {
			From, To map[string]string
			Changed  []string
		}
		if err != nil || json.Unmarshal([]byte(out), &doc) != nil || doc.From["environment"] != "dev" || doc.To["environment"] != "prd" || doc.To["project"] != "api" || !reflect.DeepEqual(doc.Changed, []string{"REDIS_URL"}) || f.stores["id1/prd"]["REDIS_URL"] != "redis://secret-one" {
			t.Fatal(out, err)
		}

		// A service token reaches one environment: copying takes a person.
		t.Setenv("JOHNNYCAT_TOKEN", "svc")
		before = writes()
		if _, _, err = cp(false, "", "REDIS_URL", "--to", "id2/dev"); err == nil || !strings.Contains(err.Error(), "johnnycat login") || writes() != before {
			t.Fatal(err)
		}
	})
}
