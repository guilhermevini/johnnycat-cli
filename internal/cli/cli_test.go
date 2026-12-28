package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/guilhermevini/johnnycat-cli/internal/creds"
)

type fake struct {
	*httptest.Server
	secrets map[string]string
	calls   []string
}

func newFake(t *testing.T) *fake {
	keyring.MockInit()
	t.Setenv("JOHNNYCAT_CONFIG_DIR", t.TempDir())
	for _, k := range []string{"JOHNNYCAT_TOKEN", "JOHNNYCAT_HOST", "JOHNNYCAT_PROJECT", "JOHNNYCAT_ENV"} {
		t.Setenv(k, "")
	}
	t.Chdir(t.TempDir())
	f := &fake{secrets: map[string]string{"A": "1", "MULTI": "x\ny"}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		put := func(v any) { json.NewEncoder(w).Encode(v) }
		auth := r.Header.Get("Authorization")
		if auth != "Bearer cli" && auth != "Bearer svc" {
			w.WriteHeader(401)
			io.WriteString(w, `{"error":{"code":"unauthorized","message":"Entre na sua conta."}}`)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/me" && auth == "Bearer svc":
			put(map[string]string{"type": "service", "name": "ci", "project_id": "id1", "project": "api", "environment": "prd"})
		case r.URL.Path == "/api/v1/me":
			put(map[string]string{"type": "user", "name": "Ana", "email": "ana@x.com"})
		case r.URL.Path == "/api/v1/projects":
			put(map[string]any{"projects": []any{
				map[string]any{"id": "id1", "slug": "api", "workspace_name": "Acme", "environments": []string{"dev", "prd"}},
				map[string]any{"id": "id2", "slug": "web", "workspace_name": "Acme", "environments": []string{"dev"}},
				map[string]any{"id": "id3", "slug": "web", "workspace_name": "Outra", "environments": []string{"dev"}},
			}})
		case strings.HasSuffix(r.URL.Path, "/secrets") && r.Method == "GET":
			list := []any{}
			for k, v := range f.secrets {
				s := map[string]any{"name": k, "version": 1}
				if r.URL.Query().Get("names_only") == "" {
					s["value"] = v
				}
				list = append(list, s)
			}
			put(map[string]any{"secrets": list})
		case strings.HasSuffix(r.URL.Path, "/secrets"):
			var in struct{ Set map[string]string }
			json.NewDecoder(r.Body).Decode(&in)
			changed := []string{}
			for k, v := range in.Set {
				f.secrets[k] = v
				changed = append(changed, k)
			}
			put(map[string]any{"changed": changed})
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var out, errb bytes.Buffer
	root := newRoot(&app{in: bufio.NewReader(strings.NewReader(stdin)), out: &out, err: &errb})
	root.SetArgs(args)
	err := root.ExecuteContext(t.Context())
	return out.String(), err
}

func TestWorkflow(t *testing.T) {
	f := newFake(t)
	if _, err := run(t, "", "whoami", "--host", f.URL); err == nil {
		t.Fatal("deveria exigir login")
	}
	if ok, err := creds.Save(f.URL, "cli"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if out, err := run(t, "", "whoami"); err != nil || !strings.Contains(out, "ana@x.com") {
		t.Fatal(out, err)
	}
	if _, err := run(t, "", "secrets"); err == nil || !strings.Contains(err.Error(), "setup") {
		t.Fatal(err)
	}
	if _, err := run(t, "", "setup", "-p", "web", "-e", "dev"); err == nil {
		t.Fatal("nome ambíguo deveria falhar")
	}
	if _, err := run(t, "", "setup", "-p", "api", "-e", "nada"); err == nil {
		t.Fatal("ambiente inexistente deveria falhar")
	}
	if _, err := run(t, "", "setup", "-p", "api", "-e", "dev"); err != nil {
		t.Fatal(err)
	}
	os.Mkdir("sub", 0o755)
	t.Chdir("sub") // o arquivo é achado a partir de subpastas
	out, err := run(t, "", "secrets")
	if err != nil || strings.Contains(out, `"1"`) || !strings.Contains(out, "MULTI") {
		t.Fatal(out, err)
	}
	if last := f.calls[len(f.calls)-1]; last != "GET /api/v1/projects/id1/environments/dev/secrets" {
		t.Fatal(last)
	}
	run(t, "", "secrets", "-e", "prd")
	if last := f.calls[len(f.calls)-1]; !strings.Contains(last, "/prd/") {
		t.Fatal(last)
	}
	if _, err := run(t, "valor com = e espaço\n", "secrets", "set", "NOVO"); err != nil || f.secrets["NOVO"] != "valor com = e espaço" {
		t.Fatal(f.secrets, err)
	}
	if _, err := run(t, "", "secrets", "set", "URL=a=b"); err != nil || f.secrets["URL"] != "a=b" {
		t.Fatal(f.secrets, err)
	}
	os.WriteFile("s.env", nil, 0o644)
	if _, err := run(t, "", "secrets", "download", "-o", "s.env"); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat("s.env"); st.Mode().Perm() != 0o600 {
		t.Fatal(st.Mode())
	}
	if _, err := run(t, "", "secrets", "download", "-f", "docker"); err == nil {
		t.Fatal("docker com várias linhas deveria falhar")
	}
}

func TestServiceToken(t *testing.T) {
	f := newFake(t)
	t.Setenv("JOHNNYCAT_HOST", f.URL)
	t.Setenv("JOHNNYCAT_TOKEN", "svc")
	os.WriteFile(projectFile, []byte("project: id2\nenvironment: dev\n"), 0o644)
	if out, err := run(t, "", "secrets", "download", "-f", "json"); err != nil || !strings.Contains(out, `"A": "1"`) {
		t.Fatal(out, err)
	}
	if last := f.calls[len(f.calls)-1]; last != "GET /api/v1/projects/id1/environments/prd/secrets" {
		t.Fatal(last)
	}
	if _, err := run(t, "", "secrets", "-e", "dev"); err == nil {
		t.Fatal("token de prd não pode fingir ser dev")
	}
}

func TestInsecureHost(t *testing.T) {
	newFake(t)
	t.Setenv("JOHNNYCAT_TOKEN", "svc")
	if _, err := run(t, "", "whoami", "--host", "http://exemplo.com"); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatal(err)
	}
}

func TestMergeEnv(t *testing.T) {
	base := []string{"PATH=/bin", "A=velho"}
	got := mergeEnv(base, map[string]string{"A": "novo"}, false)
	if !slices.Contains(got, "A=novo") || slices.Contains(got, "A=velho") {
		t.Fatal(got)
	}
	got = mergeEnv(base, map[string]string{"A": "novo"}, true)
	if !slices.Contains(got, "A=velho") || len(got) != 2 {
		t.Fatal(got)
	}
}

func TestFileFallback(t *testing.T) {
	newFake(t)
	keyring.MockInitWithError(keyring.ErrUnsupportedPlatform)
	if inKeyring, err := creds.Save("h", "tok"); inKeyring || err != nil {
		t.Fatal(inKeyring, err)
	}
	st, err := os.Stat(filepath.Join(os.Getenv("JOHNNYCAT_CONFIG_DIR"), "config.json"))
	if err != nil || st.Mode().Perm() != 0o600 || creds.Token("h") != "tok" {
		t.Fatal(st, err)
	}
	if err := creds.Delete("h"); err != nil || creds.Token("h") != "" {
		t.Fatal(err)
	}
}
