package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/guilhermevini/johnnycat-cli/internal/creds"
)

// both runs a command and also returns what went to standard error.
func both(t *testing.T, tty bool, stdin string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	var out, errb bytes.Buffer
	root := newRoot(&app{in: bufio.NewReader(strings.NewReader(stdin)), out: &out, err: &errb, tty: func() bool { return tty }})
	root.SetArgs(args)
	err = root.ExecuteContext(t.Context())
	return out.String(), errb.String(), err
}

// signedIn is a logged-in person in a folder that is not linked yet.
func signedIn(t *testing.T, lang string) *fake {
	t.Helper()
	f := newFake(t)
	t.Setenv("JOHNNYCAT_HOST", f.URL)
	if _, err := creds.Save(f.URL, "cli"); err != nil {
		t.Fatal(err)
	}
	useLang(t, "JOHNNYCAT_LANG", lang)
	return f
}

// gitRepo turns the current folder into a repository that ignores the
// settings of the machine: a global ignore file could already list .env.
func gitRepo(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	git(t, "init", "-q")
}

func git(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func exists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}

func read(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func wantAll(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Fatalf("missing %q in:\n%s", p, text)
		}
	}
}

// pt and en pick the text of the language of the subtest.
func byLang(lang, pt, en string) string {
	if lang == "pt" {
		return pt
	}
	return en
}

func eachLang(t *testing.T, fn func(t *testing.T, lang string)) {
	for _, lang := range []string{"pt", "en"} {
		t.Run(lang, func(t *testing.T) { fn(t, lang) })
	}
}

func TestInitWithEnvFile(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		os.WriteFile(".env", []byte("B=2\nC=3\n"), 0o600)
		// Project 1, environment 1, Enter to import, Enter to keep the file.
		out, errs, err := both(t, true, "1\n1\n\n\n", "init")
		if err != nil || out != "" {
			t.Fatal(out, errs, err)
		}
		if got := read(t, projectFile); !strings.Contains(got, "project: id1") || !strings.Contains(got, "environment: dev") {
			t.Fatal(got)
		}
		if f.secrets["B"] != "2" || f.secrets["C"] != "3" || !exists(".env") || exists(".gitignore") {
			t.Fatal(f.secrets)
		}
		if !slices.Contains(f.calls, "PATCH /api/v1/projects/id1/environments/dev/secrets") {
			t.Fatal(f.calls)
		}
		wantAll(t, errs,
			byLang(lang, ".johnnycat.yaml criado: api/dev", ".johnnycat.yaml created: api/dev"),
			byLang(lang, "Importar 2 secrets de .env para api/dev? [S/n]: ", "Import 2 secrets from .env into api/dev? [Y/n]: "),
			byLang(lang, "Gravado em dev: ", "Set in dev: "),
			byLang(lang, "Apagar .env? Ele não vai para a lixeira. [s/N]: ", "Delete .env? It does not go to the trash. [y/N]: "),
			byLang(lang, "Próximo passo: johnnycat run -- <comando>\n", "Next step: johnnycat run -- <command>\n"),
		)
	})
}

func TestInitWithoutEnvFile(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		_, errs, err := both(t, true, "", "init", "-p", "api", "-e", "dev")
		if err != nil || !exists(projectFile) || patches(f) != 0 {
			t.Fatal(errs, err)
		}
		wantAll(t, errs,
			byLang(lang, "Nenhum .env nesta pasta. Para importar depois: johnnycat secrets import ARQUIVO", "No .env in this folder. To import later: johnnycat secrets import FILE"),
			byLang(lang, "johnnycat run -- <comando>", "johnnycat run -- <command>"),
		)
	})
}

func TestInitReusesLinkedFolder(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := setup(t, "dev")
		useLang(t, "JOHNNYCAT_LANG", lang)
		before := read(t, projectFile)
		os.WriteFile(".env", []byte("B=2\n"), 0o600)
		// No question about project or environment: the first answer is for the import.
		_, errs, err := both(t, true, "\n\n", "init")
		if err != nil || f.secrets["B"] != "2" || read(t, projectFile) != before {
			t.Fatal(errs, err, f.secrets)
		}
		wantAll(t, errs, byLang(lang, "Pasta já ligada por .johnnycat.yaml: api/dev", "Folder already linked by .johnnycat.yaml: api/dev"))
		if strings.Contains(errs, "[1-") {
			t.Fatal("asked again:", errs)
		}
		// A flag asks for another target, and the file follows.
		if _, _, err := both(t, false, "", "init", "-p", "web", "-e", "dev", "--yes"); err == nil {
			t.Fatal("an ambiguous name should fail")
		}
		if _, _, err := both(t, false, "", "init", "-p", "id2", "-e", "dev", "--yes"); err != nil || !strings.Contains(read(t, projectFile), "id2") {
			t.Fatal(err)
		}
	})
}

func TestInitProduction(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		os.WriteFile(".env", []byte("B=2\n"), 0o600)
		// The confirmation with the names is the question, and its default is no.
		_, errs, err := both(t, true, "\n", "init", "-p", "api", "-e", "prd")
		if err != nil || patches(f) != 0 || !exists(projectFile) || !exists(".env") {
			t.Fatal(errs, err)
		}
		wantAll(t, errs,
			byLang(lang, "Gravar B em api/prd? [s/N]: ", "Set B in api/prd? [y/N]: "),
			byLang(lang, "Nada foi importado. Para importar depois: johnnycat secrets import .env", "Nothing was imported. To import later: johnnycat secrets import .env"),
		)
		if strings.Contains(errs, byLang(lang, "Apagar", "Delete")) || strings.Contains(errs, byLang(lang, "Importar 1", "Import 1")) {
			t.Fatal(errs)
		}
		if _, errs, err := both(t, true, byLang(lang, "sim\n\n", "yes\n\n"), "init", "-p", "api", "-e", "prd"); err != nil || f.secrets["B"] != "2" {
			t.Fatal(errs, err)
		}
		if last := f.calls[len(f.calls)-1]; last != "PATCH /api/v1/projects/id1/environments/prd/secrets" {
			t.Fatal(last)
		}
	})
}

func TestInitWithoutTerminal(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		os.WriteFile(".env", []byte("B=2\n"), 0o600)
		refused := func(want string, args ...string) {
			t.Helper()
			out, _, err := both(t, false, "", args...)
			if err == nil || out != "" || !strings.HasSuffix(err.Error(), ": "+byLang(lang, "informe ", "pass ")+want) {
				t.Fatal(out, err)
			}
			if len(f.calls) != 0 || exists(projectFile) || !exists(".env") || exists(".gitignore") {
				t.Fatal("something changed", f.calls)
			}
		}
		refused("--project, --env, --yes", "init")
		refused("--yes", "init", "-p", "api", "-e", "dev")
		refused("--env", "init", "-p", "api", "--yes")
		// With --json nobody can be asked, even at the terminal.
		if out, _, err := both(t, true, "1\n1\n\n", "init", "--json"); err == nil || out != "" || len(f.calls) != 0 || exists(projectFile) {
			t.Fatal(out, err)
		}
		// A wrong --from is found before anything is changed.
		if _, _, err := both(t, false, "", "init", "-p", "api", "-e", "dev", "--yes", "--from", "missing.env"); err == nil || len(f.calls) != 0 || exists(projectFile) {
			t.Fatal(err, f.calls)
		}

		_, errs, err := both(t, false, "", "init", "-p", "api", "-e", "dev", "--yes")
		if err != nil || f.secrets["B"] != "2" || !exists(projectFile) || !exists(".env") {
			t.Fatal(errs, err)
		}
		// Outside a repository the Git step is skipped in silence.
		if exists(".gitignore") || strings.Contains(errs, "gitignore") || strings.Contains(errs, "Git") {
			t.Fatal(errs)
		}
		wantAll(t, errs,
			byLang(lang, ".env continua no lugar. Para apagar: rm .env", ".env is still in place. To delete it: rm .env"),
			"johnnycat run -- <",
		)
		// A linked folder already says the project and the environment.
		os.WriteFile(".env", []byte("C=3\n"), 0o600)
		if _, errs, err := both(t, false, "", "init", "--yes"); err != nil || f.secrets["C"] != "3" {
			t.Fatal(errs, err)
		}
		if _, _, err := both(t, false, "", "init"); err == nil || !strings.HasSuffix(err.Error(), " --yes") {
			t.Fatal(err)
		}
		// Production does not need more than --yes.
		if _, _, err := both(t, false, "", "init", "-p", "api", "-e", "prd", "--yes"); err != nil || !exists(".env") {
			t.Fatal(err)
		}
		// A broken file fails the import, and the folder stays linked.
		os.Remove(projectFile)
		os.WriteFile(".env", []byte("no equals\n"), 0o600)
		n := patches(f)
		if _, _, err := both(t, false, "", "init", "-p", "api", "-e", "dev", "--yes"); err == nil || !strings.HasPrefix(err.Error(), ".env: ") || patches(f) != n || !exists(projectFile) {
			t.Fatal(err)
		}
	})
}

func TestInitGitignore(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		gitRepo(t)
		os.WriteFile(".env", []byte("B=2\n"), 0o600)
		added := byLang(lang, ".env acrescentado ao .gitignore.", ".env added to .gitignore.")

		// At the terminal the person can say no.
		_, errs, err := both(t, true, "\nn\n\n", "init", "-p", "api", "-e", "dev")
		if err != nil || exists(".gitignore") || f.secrets["B"] != "2" {
			t.Fatal(errs, err)
		}
		wantAll(t, errs, byLang(lang, ".env não está no .gitignore. Acrescentar? [S/n]: ", ".env is not in .gitignore. Add it? [Y/n]: "))

		// Enter is yes, and the file is created.
		if _, errs, err = both(t, true, "\n\n\n", "init"); err != nil || read(t, ".gitignore") != ".env\n" {
			t.Fatal(errs, err)
		}
		wantAll(t, errs, added)

		// Already ignored: no question and no second line.
		_, errs, err = both(t, true, "\n\n", "init")
		if err != nil || read(t, ".gitignore") != ".env\n" || strings.Contains(errs, "gitignore") {
			t.Fatal(errs, err)
		}
		os.WriteFile(".gitignore", []byte("*.env\n.e*\n"), 0o644)
		if _, errs, err = both(t, false, "", "init", "--yes"); err != nil || read(t, ".gitignore") != "*.env\n.e*\n" || strings.Contains(errs, "gitignore") {
			t.Fatal(errs, err)
		}

		// --yes appends, keeping what was there and ending with a line break.
		os.WriteFile(".gitignore", []byte("node_modules"), 0o644)
		if _, errs, err = both(t, false, "", "init", "--yes"); err != nil || read(t, ".gitignore") != "node_modules\n.env\n" {
			t.Fatal(errs, err)
		}
		wantAll(t, errs, added)

		// A file in a subfolder is named from this folder.
		os.Mkdir("config", 0o755)
		os.WriteFile("config/app.json", []byte(`{"K": "v"}`), 0o600)
		if _, errs, err = both(t, false, "", "init", "--yes", "--from", "config/app.json"); err != nil || read(t, ".gitignore") != "node_modules\n.env\nconfig/app.json\n" || f.secrets["K"] != "v" {
			t.Fatal(errs, err)
		}
	})
}

func TestInitTrackedFile(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		gitRepo(t)
		os.WriteFile(".env", []byte("B=2\n"), 0o600)
		git(t, "add", ".env")
		out, errs, err := both(t, false, "", "init", "-p", "api", "-e", "dev", "--yes", "--json")
		if err != nil || f.secrets["B"] != "2" || exists(".gitignore") {
			t.Fatal(errs, err)
		}
		wantAll(t, errs,
			byLang(lang, "Aviso: .env está versionado no Git. Os valores estão no histórico: troque esses secrets.", "Warning: .env is tracked by Git. The values are in the history: rotate these secrets."),
			"git rm --cached .env",
		)
		// The index is left alone.
		if strings.TrimSpace(git(t, "ls-files")) != ".env" {
			t.Fatal(git(t, "ls-files"))
		}
		var doc map[string]any
		if json.Unmarshal([]byte(out), &doc) != nil || doc["git_tracked"] != true || doc["gitignore_changed"] != false || doc["file_in_place"] != true {
			t.Fatal(out)
		}
	})
}

func TestInitDelete(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := signedIn(t, lang)
		deleted := byLang(lang, ".env apagado.", ".env deleted.")
		question := byLang(lang, "Apagar .env?", "Delete .env?")
		os.WriteFile(".env", []byte("B=2\n"), 0o600)

		// Without an import there is no question.
		_, errs, err := both(t, true, "n\ny\n", "init", "-p", "api", "-e", "dev")
		if err != nil || !exists(".env") || patches(f) != 0 || strings.Contains(errs, question) {
			t.Fatal(errs, err)
		}
		// Enter keeps the file.
		if _, errs, err = both(t, true, "\n\n", "init"); err != nil || !exists(".env") || strings.Contains(errs, deleted) {
			t.Fatal(errs, err)
		}
		// --yes imports without asking, and still does not answer this question.
		if _, errs, err = both(t, true, "\n", "init", "--yes"); err != nil || !exists(".env") || !strings.Contains(errs, question) || strings.Contains(errs, "[S/n]") || strings.Contains(errs, "[Y/n]") {
			t.Fatal(errs, err)
		}
		// Closed input is not a yes either.
		if _, errs, err = both(t, true, "", "init", "--yes"); err != nil || !exists(".env") {
			t.Fatal(errs, err)
		}
		// Only an explicit yes deletes.
		if _, errs, err = both(t, true, "\n"+byLang(lang, "s", "y")+"\n", "init"); err != nil || exists(".env") {
			t.Fatal(errs, err)
		}
		wantAll(t, errs, deleted)
	})
}

func TestInitJSON(t *testing.T) {
	f := signedIn(t, "en")
	gitRepo(t)
	parse := func(out string, err error) map[string]any {
		t.Helper()
		var m map[string]any
		if err != nil || json.Unmarshal([]byte(out), &m) != nil {
			t.Fatalf("output is not a JSON document: %q %v", out, err)
		}
		return m
	}
	out, _, err := both(t, false, "", "init", "-p", "api", "-e", "dev", "--yes", "--json")
	m := parse(out, err)
	if _, has := m["file"]; has || m["project"] != "api" || m["project_id"] != "id1" || m["environment"] != "dev" || len(m["imported"].([]any)) != 0 || m["file_in_place"] != false || m["gitignore_changed"] != false || m["git_tracked"] != false {
		t.Fatal(out)
	}
	if _, has := m["skipped"]; has {
		t.Fatal(out)
	}

	os.WriteFile("appsettings.json", []byte(`{
  // local settings
  "ConnectionStrings": { "Default": "Server=db;Password=topsecret" },
  "Proxy": null,
  "Port": 8080,
}`), 0o600)
	out, errs, err := both(t, true, "y\n", "init", "--yes", "--json", "--from", "appsettings.json")
	m = parse(out, err)
	if strings.Contains(out, "topsecret") || m["file"] != "appsettings.json" || m["file_in_place"] != true || m["gitignore_changed"] != true {
		t.Fatal(out)
	}
	if got := m["imported"].([]any); len(got) != 2 || got[0] != "CONNECTIONSTRINGS__DEFAULT" || got[1] != "PORT" {
		t.Fatal(out)
	}
	if got := m["skipped"].([]any); len(got) != 1 || got[0] != "Proxy" {
		t.Fatal(out)
	}
	if f.secrets["CONNECTIONSTRINGS__DEFAULT"] != "Server=db;Password=topsecret" || f.secrets["PORT"] != "8080" || !exists("appsettings.json") {
		t.Fatal(f.secrets)
	}
	wantAll(t, errs, "Skipped because they are empty (1): Proxy", "appsettings.json is still in place")
	if strings.Contains(errs, "Delete") || read(t, ".gitignore") != "appsettings.json\n" {
		t.Fatal(errs)
	}
}
