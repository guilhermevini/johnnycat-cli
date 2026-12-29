package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// In GitHub Actions, JOHNNYCAT_IDENTITY is enough: the CLI asks the runner for
// the OIDC token, with the server as audience, and trades it.
func TestOIDCLogin(t *testing.T) {
	f := newFake(t)
	var audience string
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer runner" {
			w.WriteHeader(401)
			return
		}
		audience = r.URL.Query().Get("audience")
		io.WriteString(w, `{"value":"run-token"}`)
	}))
	t.Cleanup(gh.Close)
	t.Setenv("JOHNNYCAT_HOST", f.URL)
	t.Setenv("JOHNNYCAT_IDENTITY", "rule-1")

	// Outside a job with id-token: write there is nothing to trade.
	if _, err := run(t, "", "whoami"); err == nil || !strings.Contains(err.Error(), "id-token: write") {
		t.Fatal(err)
	}
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_URL", gh.URL+"/token?api-version=2")
	t.Setenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN", "runner")
	out, err := run(t, "", "whoami", "--json")
	if err != nil || !strings.Contains(out, `"token_source": "oidc"`) || !strings.Contains(out, `"environment": "prd"`) {
		t.Fatal(out, err)
	}
	if audience != f.URL {
		t.Fatalf("audience %q, want the server's address", audience)
	}
	if out, err := run(t, "", "run", "--", "sh", "-c", "echo $A"); err != nil || !strings.Contains(out, "1") {
		t.Fatal(out, err)
	}
	// A rule that does not accept the run: the server's reason reaches the person.
	t.Setenv("JOHNNYCAT_IDENTITY", "rule-2")
	if _, err := run(t, "", "whoami"); err == nil || !strings.Contains(err.Error(), "Nenhuma regra aceita") {
		t.Fatal(err)
	}
	// The variable with a token wins.
	t.Setenv("JOHNNYCAT_TOKEN", "cli")
	if out, err := run(t, "", "whoami"); err != nil || !strings.Contains(out, "ana@x.com") {
		t.Fatal(out, err)
	}
}
