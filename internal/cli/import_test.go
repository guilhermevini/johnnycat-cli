package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

const appsettings = `{
  // comments and a trailing comma, as .NET accepts
  "Logging": { "LogLevel": { "Default": "Warning" } },
  "Cors": { "Origins": ["https://a.com"] },
  "Proxy": null,
  "Tags": [],
  "Port": 8080,
}`

func TestIsJSON(t *testing.T) {
	cases := []struct {
		path, src, format string
		want              bool
	}{
		{"appsettings.json", "", "", true},
		{"APP.JSON", "A=1", "", true},
		{"app.json", `{"A": "1"}`, "env", false},
		{".env", "A=1", "json", true},
		{".env", "A=1\n", "", false},
		{".env", "# {\nA=1\n", "", false},
		{".env", "", "", false},
		{"config.txt", "\ufeff \r\n\t{\"A\": 1}", "", true},
		{"config.txt", `["a"]`, "", true},
		{"config.txt", "// note\n{}", "", true},
		{"config.txt", "/* note */ {}", "", true},
		{"json", "A=1", "", false},
	}
	for _, c := range cases {
		if got := isJSON(c.path, c.src, c.format); got != c.want {
			t.Errorf("isJSON(%q, %q, %q) = %v", c.path, c.src, c.format, got)
		}
	}
}

func TestImportJSON(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := setup(t, "dev")
		useLang(t, "JOHNNYCAT_LANG", lang)

		// By extension, with what was skipped said on standard error.
		os.WriteFile("appsettings.json", []byte(appsettings), 0o600)
		out, errs, err := both(t, false, "", "secrets", "import", "appsettings.json")
		if err != nil || out != "" {
			t.Fatal(out, errs, err)
		}
		if f.secrets["LOGGING__LOGLEVEL__DEFAULT"] != "Warning" || f.secrets["CORS__ORIGINS__0"] != "https://a.com" || f.secrets["PORT"] != "8080" || len(f.secrets) != 5 {
			t.Fatal(f.secrets)
		}
		wantAll(t, errs,
			byLang(lang, "Gravado em dev: ", "Set in dev: "),
			byLang(lang, "Pulados por estarem vazios (2): Proxy, Tags\n", "Skipped because they are empty (2): Proxy, Tags\n"),
		)

		// By content, whatever the name.
		os.WriteFile("config.txt", []byte("\ufeff\n  {\"B\": \"2\"}"), 0o600)
		if _, errs, err = both(t, false, "", "secrets", "import", "config.txt"); err != nil || f.secrets["B"] != "2" || strings.Contains(errs, "(0)") {
			t.Fatal(errs, err)
		}
		os.WriteFile("commented", []byte("// first line\n{\"C\": true}"), 0o600)
		if _, _, err = both(t, false, "", "secrets", "import", "commented"); err != nil || f.secrets["C"] != "true" {
			t.Fatal(err)
		}
		// A list is JSON that cannot be imported, not a broken .env.
		n := patches(f)
		os.WriteFile("list.txt", []byte(`["a"]`), 0o600)
		_, _, err = both(t, false, "", "secrets", "import", "list.txt")
		if err == nil || patches(f) != n || err.Error() != "list.txt: "+byLang(lang, `o JSON precisa ser um objeto, como {"NOME": "valor"}`, `the JSON must be an object, such as {"NAME": "value"}`) {
			t.Fatal(err)
		}

		// --format wins over the extension and the content.
		os.WriteFile("vars.json", []byte("D=4\n"), 0o600)
		if _, _, err = both(t, false, "", "secrets", "import", "vars.json"); err == nil || !strings.Contains(err.Error(), byLang(lang, "JSON inválido na linha 1", "invalid JSON on line 1")) {
			t.Fatal(err)
		}
		if _, _, err = both(t, false, "", "secrets", "import", "vars.json", "--format", "env"); err != nil || f.secrets["D"] != "4" {
			t.Fatal(err)
		}
		os.WriteFile("vars.env", []byte("E=5\n"), 0o600)
		n = patches(f)
		if _, _, err = both(t, false, "", "secrets", "import", "vars.env", "-f", "json"); err == nil || patches(f) != n || f.secrets["E"] != "" {
			t.Fatal(err)
		}
		_, _, err = both(t, false, "", "secrets", "import", "vars.env", "--format", "yaml")
		if err == nil || patches(f) != n || err.Error() != byLang(lang, "formato inválido; use um destes: env, json", "invalid format; use one of: env, json") {
			t.Fatal(err)
		}

		// A refusal writes nothing, not even the keys that were fine.
		os.WriteFile("bad.json", []byte(`{"Fine": "1", "Nested": {"my-key": "x"}}`), 0o600)
		_, _, err = both(t, false, "", "secrets", "import", "bad.json")
		if err == nil || patches(f) != n || f.secrets["FINE"] != "" || !strings.HasPrefix(err.Error(), "bad.json: "+byLang(lang, "chave", "key")+` "Nested:my-key"`) {
			t.Fatal(err, f.secrets)
		}
		os.WriteFile("clash.json", []byte(`{"a": {"b": "1"}, "A__B": "2"}`), 0o600)
		if _, _, err = both(t, false, "", "secrets", "import", "clash.json"); err == nil || patches(f) != n || !strings.Contains(err.Error(), `"a:b"`) || !strings.Contains(err.Error(), "A__B") {
			t.Fatal(err)
		}
		os.WriteFile("empty.json", []byte(`{"A": null, "B": {}}`), 0o600)
		if _, _, err = both(t, false, "", "secrets", "import", "empty.json"); err == nil || patches(f) != n || !strings.HasPrefix(err.Error(), "empty.json ") {
			t.Fatal(err)
		}

		// Production still confirms.
		if _, _, err = both(t, false, "", "secrets", "import", "appsettings.json", "-e", "prd"); err == nil || patches(f) != n || !strings.Contains(err.Error(), "--yes") {
			t.Fatal(err)
		}

		// --json carries the skipped paths; a .env has none to tell.
		out, _, err = both(t, false, "", "secrets", "import", "appsettings.json", "--json")
		var doc map[string]any
		if err != nil || json.Unmarshal([]byte(out), &doc) != nil {
			t.Fatal(out, err)
		}
		if got := doc["skipped"].([]any); len(got) != 2 || got[0] != "Proxy" || got[1] != "Tags" || len(doc["changed"].([]any)) != 3 || doc["environment"] != "dev" {
			t.Fatal(out)
		}
		if out, _, err = both(t, false, "", "secrets", "import", "config.txt", "--json"); err != nil || !strings.Contains(out, `"skipped": []`) {
			t.Fatal(out, err)
		}
		if out, _, err = both(t, false, "", "secrets", "import", "vars.json", "-f", "env", "--json"); err != nil || strings.Contains(out, "skipped") {
			t.Fatal(out, err)
		}
	})
}
