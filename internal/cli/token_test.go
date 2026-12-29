package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupToken(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := newFake(t)
		t.Setenv("JOHNNYCAT_HOST", f.URL)
		useLang(t, "JOHNNYCAT_LANG", lang)
		config := filepath.Join(os.Getenv("JOHNNYCAT_CONFIG_DIR"), "config.json")
		stored := func() string {
			b, _ := os.ReadFile(config)
			return string(b)
		}

		// Nothing is stored for an empty input, a refused token or a person's token.
		if _, _, err := both(t, false, "", "setup", "--token"); err == nil || !strings.Contains(err.Error(), byLang(lang, "nenhum token informado", "no token given")) {
			t.Fatal(err)
		}
		if _, _, err := both(t, false, "wrong\n", "setup", "--token"); err == nil {
			t.Fatal("a refused token was accepted")
		}
		if _, _, err := both(t, false, "cli\n", "setup", "--token"); err == nil || !strings.Contains(err.Error(), "johnnycat login") {
			t.Fatal(err)
		}
		// The token says which project and environment it is for; asking for another is an error.
		if _, _, err := both(t, false, "svc\n", "setup", "--token", "-e", "dev"); err == nil || !strings.Contains(err.Error(), "api/prd") {
			t.Fatal(err)
		}
		if _, err := os.Stat(projectFile); err == nil || strings.Contains(stored(), "folders") {
			t.Fatal("something was stored: " + stored())
		}

		out, errs, err := both(t, false, "  svc\n", "setup", "--token")
		if err != nil || out != "" {
			t.Fatal(out, errs, err)
		}
		wantAll(t, errs, "api/prd", byLang(lang, `Service token "ci" guardado para a pasta `, `Service token "ci" stored for the folder `))
		if b, _ := os.ReadFile(projectFile); !strings.Contains(string(b), "project: id1") || !strings.Contains(string(b), "environment: prd") || strings.Contains(string(b), "svc") {
			t.Fatal(string(b))
		}
		// With a keyring, the file only says that the folder has a token.
		if s := stored(); !strings.Contains(s, "folders") || strings.Contains(s, `"token"`) {
			t.Fatal(s)
		}

		// From then on the folder, and the ones inside it, work without the variable.
		out, errs, err = both(t, false, "", "whoami", "--json")
		if err != nil || !strings.Contains(out, `"type": "service"`) || !strings.Contains(out, `"token_source": "folder"`) {
			t.Fatal(out, errs, err)
		}
		if _, errs, err = both(t, false, "", "whoami"); err != nil || !strings.Contains(errs, byLang(lang, "Token: guardado para a pasta ", "Token: stored for the folder ")) {
			t.Fatal(errs, err)
		}
		if out, _, err = both(t, false, "", "secrets", "--json"); err != nil || !strings.Contains(out, `"environment": "prd"`) {
			t.Fatal(out, err)
		}
		if _, _, err = both(t, false, "", "secrets", "-e", "dev"); err == nil || !strings.Contains(err.Error(), "api/prd") {
			t.Fatal(err)
		}
		os.Mkdir("sub", 0o700)
		t.Chdir("sub")
		if out, _, err = both(t, false, "", "whoami", "--json"); err != nil || !strings.Contains(out, `"token_source": "folder"`) {
			t.Fatal(out, err)
		}
		t.Chdir("..")

		// The variable wins over the stored token.
		t.Setenv("JOHNNYCAT_TOKEN", "cli")
		if out, _, err = both(t, false, "", "whoami", "--json"); err != nil || !strings.Contains(out, `"type": "user"`) || !strings.Contains(out, `"token_source": "env"`) {
			t.Fatal(out, err)
		}
		t.Setenv("JOHNNYCAT_TOKEN", "")

		// The stored token is never sent to another address.
		n := len(f.calls)
		if _, _, err = both(t, false, "", "whoami", "--host", "http://localhost:1"); err == nil || !strings.Contains(err.Error(), "johnnycat login") || len(f.calls) != n {
			t.Fatal(err)
		}
		// Outside the folder there is no token.
		back, _ := os.Getwd()
		t.Chdir(t.TempDir())
		if _, _, err = both(t, false, "", "whoami"); err == nil {
			t.Fatal("the token leaked to another folder")
		}
		t.Chdir(back)

		// logout forgets it, without calling the server: revoking is done in the dashboard.
		n = len(f.calls)
		if _, errs, err = both(t, false, "", "logout"); err != nil || len(f.calls) != n {
			t.Fatal(errs, err, f.calls[n:])
		}
		wantAll(t, errs, byLang(lang, "removido desta máquina", "removed from this machine"))
		if strings.Contains(errs, byLang(lang, "Você já não estava conectado", "You were not signed in")) || strings.Contains(stored(), "folders") {
			t.Fatal(errs, stored())
		}
		if _, _, err = both(t, false, "", "whoami"); err == nil {
			t.Fatal("still signed in")
		}
	})
}
