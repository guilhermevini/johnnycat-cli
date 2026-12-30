package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/guilhermevini/johnnycat-cli/internal/creds"
	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
)

type fake struct {
	*httptest.Server
	secrets    map[string]string
	envs       map[string]map[string]string // per environment, when a test needs more than one
	inherited  map[string]map[string]string // per environment, name -> parent; nil is a server without inheritance
	calls      []string
	langs      []string // Accept-Language of each call
	readOnly   bool
	production []string   // nil is a server without the mark
	status     int        // when set, every call is answered with it
	expires    *time.Time // when the service token expires; nil is one that never does
	// What a person manages: workspaces, projects created and service tokens.
	workspaces []map[string]string
	created    []map[string]any
	tokens     []map[string]any
	issued     map[string]bool // values of the tokens created, accepted as service tokens
	bodies     []string        // what the server wrote, to check that no value leaks into a list
	// When set, the secrets live here, per "projectID/environment", and one secret can be read alone.
	stores map[string]map[string]string
}

func newFake(t *testing.T) *fake {
	keyring.MockInit()
	t.Setenv("JOHNNYCAT_CONFIG_DIR", t.TempDir())
	// The expectations of these tests are in Portuguese.
	t.Setenv("JOHNNYCAT_LANG", "pt")
	t.Cleanup(func() { i18n.Set(i18n.EN) })
	for _, k := range []string{"JOHNNYCAT_TOKEN", "JOHNNYCAT_HOST", "JOHNNYCAT_PROJECT", "JOHNNYCAT_ENV", "JOHNNYCAT_IDENTITY", "ACTIONS_ID_TOKEN_REQUEST_URL", "ACTIONS_ID_TOKEN_REQUEST_TOKEN"} {
		t.Setenv(k, "")
	}
	t.Chdir(t.TempDir())
	f := &fake{secrets: map[string]string{"A": "1", "MULTI": "x\ny"}, issued: map[string]bool{},
		workspaces: []map[string]string{{"id": "w1", "name": "Acme", "role": "owner"}}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		f.langs = append(f.langs, r.Header.Get("Accept-Language"))
		put := func(v any) { json.NewEncoder(w).Encode(v) }
		if f.status != 0 {
			w.WriteHeader(f.status)
			io.WriteString(w, `{"error":{"code":"refused","message":"refused by the test"}}`)
			return
		}
		if r.URL.Path == "/api/v1/auth/oidc" {
			var in struct{ Identity, Token string }
			json.NewDecoder(r.Body).Decode(&in)
			if in.Identity != "rule-1" || in.Token != "run-token" {
				w.WriteHeader(401)
				io.WriteString(w, `{"error":{"code":"oidc_denied","message":"Nenhuma regra aceita."}}`)
				return
			}
			put(map[string]string{"token": "svc"})
			return
		}
		auth := r.Header.Get("Authorization")
		if f.issued[strings.TrimPrefix(auth, "Bearer ")] {
			auth = "Bearer svc"
		}
		if auth != "Bearer cli" && auth != "Bearer svc" {
			w.WriteHeader(401)
			io.WriteString(w, `{"error":{"code":"unauthorized","message":"Entre na sua conta."}}`)
			return
		}
		switch {
		case r.URL.Path == "/api/v1/me" && auth == "Bearer svc":
			me := map[string]any{"type": "service", "name": "ci", "project_id": "id1", "project": "api", "environment": "prd"}
			if f.production != nil {
				me["production"] = slices.Contains(f.production, "prd")
			}
			if f.expires != nil {
				me["expires_at"] = f.expires
			}
			put(me)
		case r.URL.Path == "/api/v1/me":
			put(map[string]any{"type": "user", "name": "Ana", "email": "ana@x.com", "workspaces": f.workspaces})
		case auth == "Bearer svc" && (strings.HasSuffix(r.URL.Path, "/tokens") || strings.Contains(r.URL.Path, "/tokens/") || strings.HasPrefix(r.URL.Path, "/api/v1/workspaces/")):
			w.WriteHeader(403)
			io.WriteString(w, `{"error":{"code":"user_required","message":"Só para pessoas."}}`)
		case strings.HasPrefix(r.URL.Path, "/api/v1/workspaces/") && strings.HasSuffix(r.URL.Path, "/projects") && r.Method == "POST":
			var in struct{ Slug string }
			json.NewDecoder(r.Body).Decode(&in)
			ws := strings.Split(r.URL.Path, "/")[4]
			name := ""
			for _, w := range f.workspaces {
				if w["id"] == ws {
					name = w["name"]
				}
			}
			if in.Slug == "api" {
				w.WriteHeader(409)
				io.WriteString(w, `{"error":{"code":"slug_taken","message":"Já existe um projeto com esse nome."}}`)
				return
			}
			id := fmt.Sprint("new", len(f.created)+1)
			f.created = append(f.created, map[string]any{"id": id, "slug": in.Slug, "workspace_id": ws, "workspace_name": name, "environments": []string{"dev", "stg", "prd"}, "production": []string{"prd"}})
			w.WriteHeader(201)
			put(map[string]string{"id": id, "slug": in.Slug})
		case strings.HasSuffix(r.URL.Path, "/tokens") && r.Method == "GET":
			b, _ := json.Marshal(map[string]any{"tokens": append([]map[string]any{}, f.tokens...)})
			f.bodies = append(f.bodies, string(b))
			w.Write(b)
		case strings.HasSuffix(r.URL.Path, "/tokens") && r.Method == "POST":
			var in struct {
				Name, Environment string
				CanWrite          bool `json:"can_write"`
				ExpiresInDays     int  `json:"expires_in_days"`
			}
			json.NewDecoder(r.Body).Decode(&in)
			n := len(f.issued) + 1
			tok := map[string]any{"id": fmt.Sprint("t", n), "name": in.Name, "environment": in.Environment, "can_write": in.CanWrite,
				"created_by": "ana@x.com", "created_at": time.Now().Add(time.Duration(n) * time.Millisecond), "last_used_at": nil, "expires_at": nil}
			if in.ExpiresInDays > 0 {
				tok["expires_at"] = time.Now().AddDate(0, 0, in.ExpiresInDays)
			}
			value := fmt.Sprint("jcs_value_", n)
			f.tokens, f.issued[value] = append(f.tokens, tok), true
			w.WriteHeader(201)
			put(map[string]string{"token": value})
		case strings.Contains(r.URL.Path, "/tokens/") && r.Method == "DELETE":
			id := path.Base(r.URL.Path)
			f.tokens = slices.DeleteFunc(f.tokens, func(t map[string]any) bool { return t["id"] == id })
			w.WriteHeader(204)
		case r.URL.Path == "/api/v1/projects":
			api := map[string]any{"id": "id1", "slug": "api", "workspace_name": "Acme", "environments": []string{"dev", "prd"}}
			if f.production != nil {
				api["production"] = f.production
			}
			list := []any{
				api,
				map[string]any{"id": "id2", "slug": "web", "workspace_name": "Acme", "environments": []string{"dev"}},
				map[string]any{"id": "id3", "slug": "web", "workspace_name": "Other", "environments": []string{"dev"}},
			}
			for _, p := range f.created {
				list = append(list, p)
			}
			put(map[string]any{"projects": list})
		case f.stores != nil && strings.Contains(r.URL.Path, "/secrets") && !strings.HasSuffix(r.URL.Path, "/compare"):
			parts := strings.Split(r.URL.Path, "/")
			key := parts[4] + "/" + parts[6]
			switch {
			case len(parts) == 9:
				v, ok := f.stores[key][parts[8]]
				if !ok {
					w.WriteHeader(404)
					io.WriteString(w, `{"error":{"code":"not_found","message":"Não encontrado."}}`)
					return
				}
				put(map[string]any{"name": parts[8], "value": v, "version": 1})
			case r.Method == "GET":
				list := []any{}
				for k, v := range f.stores[key] {
					s := map[string]any{"name": k, "version": 1}
					if r.URL.Query().Get("names_only") == "" {
						s["value"] = v
					}
					list = append(list, s)
				}
				put(map[string]any{"secrets": list})
			default:
				var in struct{ Set map[string]string }
				json.NewDecoder(r.Body).Decode(&in)
				if f.stores[key] == nil {
					f.stores[key] = map[string]string{}
				}
				changed := []string{}
				for _, k := range slices.Sorted(maps.Keys(in.Set)) {
					if old, ok := f.stores[key][k]; !ok || old != in.Set[k] {
						f.stores[key][k] = in.Set[k]
						changed = append(changed, k)
					}
				}
				put(map[string]any{"changed": changed, "deleted": []string{}})
			}
		case strings.HasSuffix(r.URL.Path, "/secrets/compare"):
			if auth == "Bearer svc" {
				w.WriteHeader(403)
				io.WriteString(w, `{"error":{"code":"forbidden","message":"Sem permissão."}}`)
				return
			}
			here, there := f.envs[strings.Split(r.URL.Path, "/")[6]], f.envs[r.URL.Query().Get("with")]
			d := map[string]any{"only_here": []string{}, "only_there": []string{}, "different": []string{}, "equal": 0}
			for _, k := range slices.Sorted(maps.Keys(here)) {
				switch v, ok := there[k]; {
				case !ok:
					d["only_here"] = append(d["only_here"].([]string), k)
				case v != here[k]:
					d["different"] = append(d["different"].([]string), k)
				default:
					d["equal"] = d["equal"].(int) + 1
				}
			}
			for _, k := range slices.Sorted(maps.Keys(there)) {
				if _, ok := here[k]; !ok {
					d["only_there"] = append(d["only_there"].([]string), k)
				}
			}
			put(d)
		case strings.HasSuffix(r.URL.Path, "/secrets") && r.Method == "GET":
			list := []any{}
			secrets := f.secrets
			if f.envs != nil {
				secrets = f.envs[strings.Split(r.URL.Path, "/")[6]]
			}
			for k, v := range secrets {
				s := map[string]any{"name": k, "version": 1}
				if f.inherited != nil {
					s["origin"] = "own"
					if from := f.inherited[strings.Split(r.URL.Path, "/")[6]][k]; from != "" {
						s["origin"], s["inherited_from"] = "inherited", from
					}
				}
				if r.URL.Query().Get("names_only") == "" {
					s["value"] = v
				}
				list = append(list, s)
			}
			put(map[string]any{"secrets": list})
		case strings.HasSuffix(r.URL.Path, "/secrets"):
			var in struct {
				Set    map[string]string
				Delete []string
			}
			json.NewDecoder(r.Body).Decode(&in)
			if auth == "Bearer svc" && f.readOnly {
				w.WriteHeader(403)
				io.WriteString(w, `{"error":{"code":"forbidden","message":"Este token só lê."}}`)
				return
			}
			changed, deleted := []string{}, []string{}
			for k, v := range in.Set {
				f.secrets[k] = v
				changed = append(changed, k)
			}
			for _, k := range in.Delete {
				if _, ok := f.secrets[k]; ok {
					delete(f.secrets, k)
					deleted = append(deleted, k)
				}
			}
			put(map[string]any{"changed": changed, "deleted": deleted})
		}
	}))
	t.Cleanup(f.Close)
	return f
}

func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	return invoke(t, false, stdin, args...)
}

// runTTY simulates a person at the terminal answering with stdin.
func runTTY(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	return invoke(t, true, stdin, args...)
}

func invoke(t *testing.T, tty bool, stdin string, args ...string) (string, error) {
	t.Helper()
	var out, errb bytes.Buffer
	root := newRoot(&app{in: bufio.NewReader(strings.NewReader(stdin)), out: &out, err: &errb, tty: func() bool { return tty }})
	root.SetArgs(args)
	err := root.ExecuteContext(t.Context())
	return out.String(), err
}

func TestWorkflow(t *testing.T) {
	f := newFake(t)
	if _, err := run(t, "", "whoami", "--host", f.URL); err == nil {
		t.Fatal("should require login")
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
		t.Fatal("an ambiguous name should fail")
	}
	if _, err := run(t, "", "setup", "-p", "api", "-e", "missing"); err == nil {
		t.Fatal("a missing environment should fail")
	}
	if _, err := run(t, "", "setup", "-p", "api", "-e", "dev"); err != nil {
		t.Fatal(err)
	}
	os.Mkdir("sub", 0o755)
	t.Chdir("sub") // the file is found from subfolders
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
	if _, err := run(t, "café with = and a space\n", "secrets", "set", "NEW"); err != nil || f.secrets["NEW"] != "café with = and a space" {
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
		t.Fatal("docker with multi-line values should fail")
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
		t.Fatal("a prd token cannot pretend to be dev")
	}
}

func TestInsecureHost(t *testing.T) {
	newFake(t)
	t.Setenv("JOHNNYCAT_TOKEN", "svc")
	if _, err := run(t, "", "whoami", "--host", "http://example.com"); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatal(err)
	}
}

func TestMergeEnv(t *testing.T) {
	base := []string{"PATH=/bin", "A=old"}
	got := mergeEnv(base, map[string]string{"A": "new"}, false)
	if !slices.Contains(got, "A=new") || slices.Contains(got, "A=old") {
		t.Fatal(got)
	}
	got = mergeEnv(base, map[string]string{"A": "new"}, true)
	if !slices.Contains(got, "A=old") || len(got) != 2 {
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

func setup(t *testing.T, env string) *fake {
	t.Helper()
	f := newFake(t)
	t.Setenv("JOHNNYCAT_HOST", f.URL)
	if _, err := creds.Save(f.URL, "cli"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "", "setup", "-p", "api", "-e", env); err != nil {
		t.Fatal(err)
	}
	return f
}

func patches(f *fake) (n int) {
	for _, c := range f.calls {
		if strings.HasPrefix(c, "PATCH ") {
			n++
		}
	}
	return
}

func TestConfirm(t *testing.T) {
	f := setup(t, "dev")

	// Deleting confirms in any environment; without a terminal, only with --yes.
	_, err := run(t, "", "secrets", "delete", "A")
	if err == nil || !strings.Contains(err.Error(), "--yes") || !strings.Contains(err.Error(), "api/dev") || f.secrets["A"] != "1" || patches(f) != 0 {
		t.Fatal(err, f.secrets, f.calls)
	}
	if _, err := runTTY(t, "n\n", "secrets", "delete", "A"); err == nil || f.secrets["A"] != "1" {
		t.Fatal("answering no should cancel", err)
	}
	if _, err := runTTY(t, "\n", "secrets", "delete", "A"); err == nil || patches(f) != 0 {
		t.Fatal("the default is no", err)
	}
	if _, err := runTTY(t, "s\n", "secrets", "delete", "A"); err != nil || f.secrets["A"] != "" {
		t.Fatal(err, f.secrets)
	}
	if _, err := run(t, "", "secrets", "delete", "MULTI", "--yes"); err != nil || len(f.secrets) != 0 {
		t.Fatal(err, f.secrets)
	}

	// Setting outside production does not ask.
	if _, err := run(t, "", "secrets", "set", "PORT=8080"); err != nil || f.secrets["PORT"] != "8080" {
		t.Fatal(err)
	}

	// In production, setting and importing confirm.
	n := patches(f)
	if _, err := run(t, "", "secrets", "set", "PORT=1", "-e", "prd"); err == nil || !strings.Contains(err.Error(), "api/prd") || patches(f) != n {
		t.Fatal(err)
	}
	os.WriteFile("x.env", []byte("B=2\n"), 0o644)
	if _, err := run(t, "", "secrets", "import", "x.env", "-e", "prod-eu"); err == nil || patches(f) != n {
		t.Fatal(err)
	}
	if _, err := runTTY(t, "sim\n", "secrets", "import", "x.env", "-e", "prd"); err != nil || f.secrets["B"] != "2" {
		t.Fatal(err)
	}
	if _, err := run(t, "", "secrets", "set", "PORT=1", "-e", "prd", "-y"); err != nil || f.secrets["PORT"] != "1" {
		t.Fatal(err)
	}
	// With --json there is no prompt, even at the terminal.
	n = patches(f)
	if out, err := runTTY(t, "s\n", "secrets", "delete", "B", "--json"); err == nil || out != "" || patches(f) != n {
		t.Fatal(out, err)
	}
}

// The mark on the server decides, not the name of the environment.
func TestConfirmFollowsProductionMark(t *testing.T) {
	f := newFake(t)
	f.production = []string{"live"}
	t.Setenv("JOHNNYCAT_HOST", f.URL)
	if _, err := creds.Save(f.URL, "cli"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".johnnycat.yaml", []byte("project: id1\nenvironment: live\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{}, {"-p", "api", "-e", "live"}} { // linked folder, and by name
		n := patches(f)
		_, err := run(t, "", append([]string{"secrets", "set", "PORT=1"}, args...)...)
		if err == nil || !strings.Contains(err.Error(), "api/live") || patches(f) != n {
			t.Fatal(args, err)
		}
	}
	if _, err := run(t, "", "secrets", "set", "PORT=2", "-e", "prd"); err != nil || f.secrets["PORT"] != "2" {
		t.Fatal("prd is not marked, so it does not ask:", err)
	}

	// A service token learns it from its own environment.
	t.Setenv("JOHNNYCAT_TOKEN", "svc")
	if err := os.Remove(".johnnycat.yaml"); err != nil {
		t.Fatal(err)
	}
	if _, err := run(t, "", "secrets", "set", "PORT=3"); err != nil || f.secrets["PORT"] != "3" {
		t.Fatal(err)
	}
	f.production = []string{"prd"}
	if _, err := run(t, "", "secrets", "set", "PORT=4"); err == nil || f.secrets["PORT"] != "3" {
		t.Fatal("wrote to production without asking:", err)
	}
	f.production = []string{} // nothing marked is an answer, not a missing one
	if _, err := run(t, "", "secrets", "set", "PORT=5"); err != nil || f.secrets["PORT"] != "5" {
		t.Fatal(err)
	}
}

func TestConfirmDoesNotGrantPermission(t *testing.T) {
	f := newFake(t)
	f.readOnly = true
	t.Setenv("JOHNNYCAT_HOST", f.URL)
	t.Setenv("JOHNNYCAT_TOKEN", "svc")
	if _, err := run(t, "", "secrets", "delete", "A", "--yes"); err == nil || f.secrets["A"] != "1" {
		t.Fatal("the API is the one that decides the permission", err)
	}
	// The service token already gives the project name: the message does not need another lookup.
	_, err := run(t, "", "secrets", "delete", "A")
	if err == nil || !strings.Contains(err.Error(), "api/prd") || slices.Contains(f.calls, "GET /api/v1/projects") {
		t.Fatal(err, f.calls)
	}
}

func TestEmptyStdin(t *testing.T) {
	f := setup(t, "dev")
	for _, in := range []string{"", "\n"} {
		if _, err := run(t, in, "secrets", "set", "EMPTY"); err == nil || patches(f) != 0 {
			t.Fatalf("input %q should fail: %v", in, err)
		}
	}
	if _, err := run(t, "", "secrets", "set", "EMPTY="); err != nil {
		t.Fatal(err)
	}
	if v, ok := f.secrets["EMPTY"]; !ok || v != "" {
		t.Fatal(f.secrets)
	}
}

func TestJSON(t *testing.T) {
	f := setup(t, "dev")
	parse := func(out string, err error) map[string]any {
		t.Helper()
		var m map[string]any
		if err != nil || json.Unmarshal([]byte(out), &m) != nil {
			t.Fatalf("output is not a JSON document: %q %v", out, err)
		}
		return m
	}
	out, err := run(t, "", "secrets", "--json")
	m := parse(out, err)
	if strings.Contains(out, "value") || m["environment"] != "dev" || len(m["secrets"].([]any)) != 2 {
		t.Fatal(out)
	}
	if last := f.calls[len(f.calls)-1]; last != "GET /api/v1/projects/id1/environments/dev/secrets" {
		t.Fatal(last)
	}
	out, err = run(t, "", "secrets", "--json", "--show")
	if parse(out, err); !strings.Contains(out, `"value": "1"`) {
		t.Fatal(out)
	}
	out, err = run(t, "", "secrets", "set", "A=topsecret", "--json")
	m = parse(out, err)
	if strings.Contains(out, "topsecret") || m["project_id"] != "id1" || len(m["changed"].([]any)) != 1 || len(m["deleted"].([]any)) != 0 {
		t.Fatal(out)
	}
	out, err = run(t, "", "secrets", "delete", "A", "--json", "--yes")
	if m = parse(out, err); len(m["deleted"].([]any)) != 1 {
		t.Fatal(out)
	}
	os.WriteFile("x.env", []byte("B=2\n"), 0o644)
	out, err = run(t, "", "secrets", "import", "x.env", "--json")
	if m = parse(out, err); len(m["changed"].([]any)) != 1 {
		t.Fatal(out)
	}
	out, err = run(t, "", "projects", "--json")
	if m = parse(out, err); len(m["projects"].([]any)) != 3 {
		t.Fatal(out)
	}
	out, err = run(t, "", "whoami", "--json")
	if m = parse(out, err); m["type"] != "user" || m["email"] != "ana@x.com" || m["host"] != f.URL {
		t.Fatal(out)
	}
	// An empty list is [], not null.
	f.secrets = map[string]string{}
	if out, _ := run(t, "", "secrets", "--json"); !strings.Contains(out, `"secrets": []`) {
		t.Fatal(out)
	}
}
