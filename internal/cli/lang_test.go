package cli

import (
	"bufio"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/guilhermevini/johnnycat-cli/internal/creds"
)

// useLang deixa só a variável pedida decidir o idioma.
func useLang(t *testing.T, key, value string) {
	t.Helper()
	for _, k := range []string{"JOHNNYCAT_LANG", "LC_ALL", "LC_MESSAGES", "LANG"} {
		t.Setenv(k, "")
	}
	if key != "" {
		t.Setenv(key, value)
	}
}

func TestEnglish(t *testing.T) {
	f := newFake(t)
	useLang(t, "JOHNNYCAT_LANG", "en-US")

	_, err := run(t, "", "whoami", "--host", f.URL)
	if err == nil || !strings.Contains(err.Error(), "you are not signed in to "+f.URL) {
		t.Fatal(err)
	}
	if _, err := creds.Save(f.URL, "cli"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "", "secrets"); err == nil || !strings.Contains(err.Error(), "no project set; run `johnnycat setup`") {
		t.Fatal(err)
	}
	if _, err := run(t, "", "setup", "-p", "api", "-e", "nada"); err == nil || err.Error() != `api has no environment "nada" (available: dev, prd)` {
		t.Fatal(err)
	}
	if _, err := run(t, "", "setup", "-p", "api", "-e", "dev"); err != nil {
		t.Fatal(err)
	}
	if out, err := run(t, "", "projects"); err != nil || !strings.Contains(out, "PROJECT") || !strings.Contains(out, "ENVIRONMENTS") || strings.Contains(out, "PROJETO") {
		t.Fatal(out, err)
	}
	if out, err := run(t, "", "secrets"); err != nil || !strings.Contains(out, "CHANGED BY") || strings.Contains(out, "NOME") {
		t.Fatal(out, err)
	}

	// Sem terminal a recusa vem em inglês; no terminal a resposta é y, e não s.
	_, err = run(t, "", "secrets", "delete", "A")
	if err == nil || err.Error() != "removing A from api/dev needs confirmation: run the command again with --yes" {
		t.Fatal(err)
	}
	if _, err := runTTY(t, "s\n", "secrets", "delete", "A"); err == nil || err.Error() != "canceled, nothing was changed" || f.secrets["A"] != "1" {
		t.Fatal(err, f.secrets)
	}
	if _, err := runTTY(t, "y\n", "secrets", "delete", "A"); err != nil || f.secrets["A"] != "" {
		t.Fatal(err, f.secrets)
	}
	_, err = run(t, "", "secrets", "set", "PORT=1", "-e", "prd")
	if err == nil || !strings.HasPrefix(err.Error(), "setting PORT in api/prd needs confirmation") {
		t.Fatal(err)
	}

	// Toda chamada pede o idioma à API, e o erro dela aparece como veio.
	if len(f.langs) == 0 || slices.ContainsFunc(f.langs, func(l string) bool { return l != "en" }) {
		t.Fatal(f.langs)
	}
	t.Setenv("JOHNNYCAT_HOST", f.URL)
	t.Setenv("JOHNNYCAT_TOKEN", "errado")
	if _, err := run(t, "", "whoami"); err == nil || err.Error() != "Entre na sua conta." {
		t.Fatal(err)
	}
}

func TestPortuguesEnviaAcceptLanguage(t *testing.T) {
	f := setup(t, "dev")
	if len(f.langs) == 0 || slices.ContainsFunc(f.langs, func(l string) bool { return l != "pt-BR" }) {
		t.Fatal(f.langs)
	}
}

func help(t *testing.T, args ...string) string {
	t.Helper()
	out, err := run(t, "", append(args, "--help")...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestHelpSegueOIdioma(t *testing.T) {
	newFake(t)
	cases := []struct {
		key, value string
		want, not  []string
	}{
		{"JOHNNYCAT_LANG", "pt", []string{"Prefira essa forma", "set NOME | NOME=valor...", "chave.pem", "não pede confirmação", "é preciso passar --yes"}, []string{"Prefer this"}},
		{"JOHNNYCAT_LANG", "en", []string{"Prefer this form", "set NAME | NAME=value...", "key.pem", "skip the confirmation", "you must pass --yes", "write the result as JSON"}, []string{"Prefira", "NOME", "ambiente"}},
		{"LANG", "pt_BR.UTF-8", []string{"Prefira essa forma"}, nil},
		{"LC_ALL", "fr_FR.UTF-8", []string{"Prefer this form"}, []string{"Prefira"}},
		{"LANG", "C", []string{"Prefer this form"}, []string{"Prefira"}},
		{"", "", []string{"Prefer this form"}, []string{"Prefira"}},
	}
	for _, c := range cases {
		useLang(t, c.key, c.value)
		out := help(t, "secrets", "set")
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("%s=%q: faltou %q em:\n%s", c.key, c.value, w, out)
			}
		}
		for _, n := range c.not {
			if strings.Contains(out, n) {
				t.Errorf("%s=%q: não deveria ter %q em:\n%s", c.key, c.value, n, out)
			}
		}
	}
}

// surface lista o que não pode mudar com o idioma: comandos e flags.
func surface(t *testing.T) (names []string) {
	t.Helper()
	root := newRoot(&app{in: bufio.NewReader(strings.NewReader("")), out: io.Discard, err: io.Discard})
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		names = append(names, c.CommandPath())
		for _, fs := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
			fs.VisitAll(func(f *pflag.Flag) {
				names = append(names, c.CommandPath()+" --"+f.Name+" -"+f.Shorthand+" ="+f.DefValue)
			})
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
	return names
}

func TestComandosEFlagsIguaisNosDoisIdiomas(t *testing.T) {
	newFake(t)
	useLang(t, "JOHNNYCAT_LANG", "pt")
	pt := surface(t)
	useLang(t, "JOHNNYCAT_LANG", "en")
	en := surface(t)
	if len(pt) < 12 || !slices.Equal(pt, en) {
		t.Fatalf("pt %v\nen %v", pt, en)
	}
	// Nenhuma descrição fica no outro idioma.
	for _, cmd := range [][]string{{}, {"login"}, {"logout"}, {"whoami"}, {"projects"}, {"setup"}, {"run"}, {"secrets"}, {"secrets", "get"}, {"secrets", "set"}, {"secrets", "delete"}, {"secrets", "import"}, {"secrets", "download"}} {
		out := help(t, cmd...)
		for _, w := range []string{"ambiente", "Grava", "Lista", "Mostra", "arquivo", "projeto", "não", "saída", "NOME", "valor", "painel", "navegador"} {
			if strings.Contains(out, w) {
				t.Errorf("johnnycat %s --help em inglês tem %q:\n%s", strings.Join(cmd, " "), w, out)
			}
		}
	}
}
