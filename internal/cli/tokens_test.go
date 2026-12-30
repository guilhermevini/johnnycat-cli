package cli

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// leaks fails when the value of a token is in anything the command wrote.
func leaks(t *testing.T, f *fake, texts ...string) {
	t.Helper()
	for value := range f.issued {
		for _, text := range texts {
			if strings.Contains(text, value) {
				t.Fatalf("the value of a token is in the output:\n%s", text)
			}
		}
	}
}

func TestProjectsCreate(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)

		// One workspace: it is the one.
		out, errs, err := both(t, false, "", "projects", "create", "cloe-api")
		if err != nil || !strings.Contains(out, byLang(lang, "Projeto cloe-api criado em Acme, com os ambientes dev, stg, prd.", "Project cloe-api created in Acme, with the environments dev, stg, prd.")) {
			t.Fatal(out, errs, err)
		}
		// The list has it from then on.
		if out, _, err = both(t, false, "", "projects"); err != nil || !strings.Contains(out, "cloe-api") {
			t.Fatal(out, err)
		}
		// What the server refuses reaches the person.
		if _, _, err = both(t, false, "", "projects", "create", "api"); err == nil || !strings.Contains(err.Error(), "Já existe um projeto com esse nome.") {
			t.Fatal(err)
		}

		// More than one workspace: the flag, by name or by id, or the question at the terminal.
		f.workspaces = append(f.workspaces, map[string]string{"id": "w2", "name": "Other", "role": "admin"})
		before := len(f.created)
		if _, _, err = both(t, false, "", "projects", "create", "x"); err == nil || !strings.Contains(err.Error(), "--workspace (Acme, Other)") || len(f.created) != before {
			t.Fatal(err, f.created)
		}
		if _, _, err = both(t, false, "", "projects", "create", "x", "--workspace", "nope"); err == nil || !strings.Contains(err.Error(), "Acme, Other") || len(f.created) != before {
			t.Fatal(err)
		}
		out, _, err = both(t, false, "", "projects", "create", "one", "--workspace", "other", "--json")
		var doc struct {
			ID, Slug      string
			WorkspaceID   string `json:"workspace_id"`
			WorkspaceName string `json:"workspace_name"`
			Environments  []string
		}
		if err != nil || json.Unmarshal([]byte(out), &doc) != nil || doc.ID == "" || doc.Slug != "one" || doc.WorkspaceID != "w2" || doc.WorkspaceName != "Other" || len(doc.Environments) != 3 {
			t.Fatal(out, err)
		}
		if out, _, err = both(t, false, "", "projects", "create", "two", "--workspace", "w1"); err != nil || !strings.Contains(out, "Acme") {
			t.Fatal(out, err)
		}
		if out, errs, err = both(t, true, "2\n", "projects", "create", "three"); err != nil || !strings.Contains(out, "Other") {
			t.Fatal(out, errs, err)
		}

		// A service token does not create projects, and the one of the folder is not what is used.
		t.Setenv("JOHNNYCAT_TOKEN", "svc")
		before = len(f.created)
		if _, _, err = both(t, false, "", "projects", "create", "y"); err == nil || !strings.Contains(err.Error(), "johnnycat login") || len(f.created) != before {
			t.Fatal(err)
		}
	})
}

func TestTokensCreate(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		f.production = []string{"prd"}
		config := filepath.Join(os.Getenv("JOHNNYCAT_CONFIG_DIR"), "config.json")
		clip := ""
		restore := clipboard
		t.Cleanup(func() { clipboard = restore })
		clipboard = func() (func(string) error, bool) { return func(s string) error { clip = s; return nil }, true }

		// No destination, two destinations, a validity the server does not take: nothing is created.
		for _, args := range [][]string{
			{"tokens", "create", "deploy", "-p", "api", "-e", "dev"},
			{"tokens", "create", "deploy", "-p", "api", "-e", "dev", "--json"},
			{"tokens", "create", "deploy", "-p", "api", "-e", "dev", "--store", "--copy"},
			{"tokens", "create", "deploy", "-p", "api", "-e", "dev", "--reveal", "-o", "t.txt"},
			{"tokens", "create", "deploy", "-p", "api", "-e", "dev", "--copy", "--expires", "45"},
			{"tokens", "create", "deploy", "-p", "api", "-e", "nope", "--copy"},
			{"tokens", "create", "deploy", "-p", "api", "--copy"},
			{"tokens", "create", "deploy", "-e", "dev", "--copy"},
		} {
			if out, errs, err := both(t, true, "", args...); err == nil || out != "" || len(f.tokens) != 0 {
				t.Fatal(args, out, errs, err)
			}
		}
		if _, _, err := both(t, false, "", "tokens", "create", "deploy", "-p", "api", "-e", "dev"); !strings.Contains(err.Error(), "--store") || !strings.Contains(err.Error(), "--copy") || !strings.Contains(err.Error(), "--reveal") {
			t.Fatal(err)
		}
		if _, err := os.Stat("t.txt"); err == nil {
			t.Fatal("a file was left behind")
		}

		// Production: asks at the terminal, and asks for --yes without one.
		if _, _, err := both(t, false, "", "tokens", "create", "deploy", "-p", "api", "-e", "prd", "--copy"); err == nil || !strings.Contains(err.Error(), "--yes") || len(f.tokens) != 0 {
			t.Fatal(err)
		}
		if _, errs, err := both(t, true, "n\n", "tokens", "create", "deploy", "-p", "api", "-e", "prd", "--copy"); err == nil || !strings.Contains(errs, "api/prd") || len(f.tokens) != 0 || clip != "" {
			t.Fatal(errs, err)
		}

		// --copy: the value goes to the clipboard and nowhere else; read-only and 90 days unless told.
		out, errs, err := both(t, true, byLang(lang, "s\n", "y\n"), "tokens", "create", "deploy", "-p", "api", "-e", "prd", "--copy")
		if err != nil || out != "" || clip != "jcs_value_1" || len(f.tokens) != 1 {
			t.Fatal(out, errs, err, clip)
		}
		leaks(t, f, out, errs)
		in90 := time.Now().AddDate(0, 0, 90).Local().Format("2006-01-02")
		wantAll(t, errs, byLang(lang, `Service token "deploy" criado para api/prd, com permissão de leitura; vence em `+in90, `Service token "deploy" created for api/prd, with read access; expires on `+in90),
			byLang(lang, "área de transferência", "clipboard"))
		if got := f.tokens[0]; got["can_write"] != false || got["environment"] != "prd" {
			t.Fatal(got)
		}

		// Without a clipboard nothing is created.
		clipboard = func() (func(string) error, bool) { return nil, false }
		if _, _, err = both(t, false, "", "tokens", "create", "x", "-p", "api", "-e", "dev", "--copy"); err == nil || !strings.Contains(err.Error(), "--store") || len(f.tokens) != 1 {
			t.Fatal(err)
		}
		// A clipboard that fails: the token is revoked, and nothing stays behind.
		clipboard = func() (func(string) error, bool) { return func(string) error { return errors.New("no display") }, true }
		if _, _, err = both(t, false, "", "tokens", "create", "x", "-p", "api", "-e", "dev", "--copy"); err == nil || !strings.Contains(err.Error(), "no display") || len(f.tokens) != 1 || len(f.issued) != 2 {
			t.Fatal(err, f.tokens)
		}

		// -o: a new file only the user reads; one that exists is not touched.
		os.WriteFile("taken.txt", []byte("mine"), 0o644)
		if _, _, err = both(t, false, "", "tokens", "create", "srv", "-p", "api", "-e", "dev", "-o", "taken.txt"); err == nil || len(f.tokens) != 1 {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile("taken.txt"); string(b) != "mine" {
			t.Fatal(string(b))
		}
		out, errs, err = both(t, false, "", "tokens", "create", "srv", "-p", "api", "-e", "dev", "-o", "srv.token", "--write", "--expires", "never", "--json")
		leaks(t, f, out, errs)
		var doc map[string]any
		if err != nil || json.Unmarshal([]byte(out), &doc) != nil || doc["delivered"] != "file" || doc["can_write"] != true || doc["id"] != "t3" || doc["token"] != nil || doc["expires_at"] != nil || !strings.HasSuffix(doc["path"].(string), "srv.token") {
			t.Fatal(out, errs, err)
		}
		st, err := os.Stat("srv.token")
		if b, _ := os.ReadFile("srv.token"); err != nil || string(b) != "jcs_value_3\n" || st.Mode().Perm() != 0o600 {
			t.Fatal(string(b), err, st.Mode())
		}

		// --reveal: the value alone on standard output, the rest on standard error.
		out, errs, err = both(t, false, "", "tokens", "create", "ci", "-p", "api", "-e", "dev", "--reveal", "--expires", "365")
		if err != nil || out != "jcs_value_4\n" || strings.Contains(errs, "jcs_value") || !strings.Contains(errs, `"ci"`) {
			t.Fatal(out, errs, err)
		}
		if out, _, err = both(t, false, "", "tokens", "create", "ci2", "-p", "api", "-e", "dev", "--reveal", "--json"); err != nil || !strings.Contains(out, `"token": "jcs_value_5"`) {
			t.Fatal(out, err)
		}

		// --store: kept for the folder, which gets linked; the value is in no output and in no file.
		out, errs, err = both(t, false, "", "tokens", "create", "here", "-p", "api", "-e", "prd", "--store", "--yes")
		if err != nil || out != "" {
			t.Fatal(out, errs, err)
		}
		leaks(t, f, out, errs)
		wantAll(t, errs, byLang(lang, `Service token "here" guardado para a pasta `, `Service token "here" stored for the folder `))
		if b, _ := os.ReadFile(projectFile); !strings.Contains(string(b), "project: id1") || !strings.Contains(string(b), "environment: prd") {
			t.Fatal(string(b))
		}
		if b, _ := os.ReadFile(config); strings.Contains(string(b), "jcs_value") {
			t.Fatal(string(b))
		}
		if out, _, err = both(t, false, "", "whoami", "--json"); err != nil || !strings.Contains(out, `"token_source": "folder"`) {
			t.Fatal(out, err)
		}
		// The folder has a service token now, and the person's login still manages the tokens;
		// the environment of the folder is the default.
		out, errs, err = both(t, false, "", "tokens", "create", "again", "--copy", "--yes")
		if err == nil || len(f.tokens) != 5 {
			// the failing clipboard of above: created, then revoked
			t.Fatal(out, errs, err, len(f.tokens))
		}

		// The list never has a value.
		out, errs, err = both(t, false, "", "tokens")
		leaks(t, f, append(f.bodies, out, errs)...)
		if err != nil {
			t.Fatal(err)
		}
		wantAll(t, out, "deploy", "srv", "ci2", "here", byLang(lang, "leitura e escrita", "read and write"), byLang(lang, "não vence", "does not expire"), byLang(lang, "nunca", "never"), in90, "t1")
		out, _, err = both(t, false, "", "tokens", "--json")
		var list struct {
			Project string
			Tokens  []struct{ ID, Name, Environment string }
		}
		if err != nil || json.Unmarshal([]byte(out), &list) != nil || list.Project != "api" || len(list.Tokens) != 5 || strings.Contains(out, "jcs_") {
			t.Fatal(out, err)
		}
	})
}

func TestTokensRevoke(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		for _, args := range [][]string{{"deploy", "-e", "dev"}, {"deploy", "-e", "prd", "--yes"}, {"ci", "-e", "dev"}} {
			if _, errs, err := both(t, false, "", append([]string{"tokens", "create", "-p", "api", "-o", args[0] + args[2] + ".token"}, args...)...); err != nil {
				t.Fatal(errs, err)
			}
		}

		if _, _, err := both(t, false, "", "tokens", "revoke", "nope", "-p", "api"); err == nil || !strings.Contains(err.Error(), "johnnycat tokens") {
			t.Fatal(err)
		}
		// Without a terminal it asks for --yes; at the terminal, a no changes nothing.
		if _, _, err := both(t, false, "", "tokens", "revoke", "ci", "-p", "api"); err == nil || !strings.Contains(err.Error(), "--yes") || len(f.tokens) != 3 {
			t.Fatal(err)
		}
		if _, errs, err := both(t, true, "\n", "tokens", "revoke", "ci", "-p", "api"); err == nil || !strings.Contains(errs, "api/dev") || len(f.tokens) != 3 {
			t.Fatal(errs, err)
		}
		// A repeated name revokes nothing and lists the ids.
		if _, _, err := both(t, false, "", "tokens", "revoke", "deploy", "-p", "api", "--yes"); err == nil || !strings.Contains(err.Error(), "t1 (dev)") || !strings.Contains(err.Error(), "t2 (prd)") || len(f.tokens) != 3 {
			t.Fatal(err)
		}
		// The environment settles it, and so does the id.
		_, errs, err := both(t, true, byLang(lang, "sim\n", "yes\n"), "tokens", "revoke", "deploy", "-p", "api", "-e", "prd")
		if err != nil || len(f.tokens) != 2 || !strings.Contains(errs, byLang(lang, `Service token "deploy" de api/prd revogado.`, `Service token "deploy" of api/prd revoked.`)) {
			t.Fatal(errs, err)
		}
		out, _, err := both(t, false, "", "tokens", "revoke", "t1", "-p", "api", "--yes", "--json")
		if err != nil || len(f.tokens) != 1 || !strings.Contains(out, `"revoked": "t1"`) || f.tokens[0]["name"] != "ci" {
			t.Fatal(out, err)
		}

		// A service token does not manage tokens.
		t.Setenv("JOHNNYCAT_TOKEN", "svc")
		if _, _, err := both(t, false, "", "tokens", "-p", "api"); err == nil || !strings.Contains(err.Error(), "johnnycat login") {
			t.Fatal(err)
		}
		if _, _, err := both(t, false, "", "tokens", "revoke", "ci", "-p", "api", "--yes"); err == nil || len(f.tokens) != 1 {
			t.Fatal(err)
		}
	})
}
