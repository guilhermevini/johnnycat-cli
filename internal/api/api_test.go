package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/guilhermevini/johnnycat-cli/internal/i18n"
)

func TestAcceptLanguage(t *testing.T) {
	t.Cleanup(func() { i18n.Set(i18n.EN) })
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Header.Get("Accept-Language"))
		if r.URL.Path == "/api/v1/me" {
			w.WriteHeader(403)
			io.WriteString(w, `{"error":{"code":"forbidden","message":"text the API chose"}}`)
			return
		}
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	c, err := New(srv.URL, "t", "test")
	if err != nil {
		t.Fatal(err)
	}

	i18n.Set(i18n.PT)
	c.Projects(t.Context())
	c.Update(t.Context(), Env{ProjectID: "p", Name: "dev"}, map[string]string{"A": "1"}, nil)
	i18n.Set(i18n.EN)
	c.Projects(t.Context())
	c.StartDevice(t.Context(), "machine")
	// The API error message already comes translated: the client does not touch it.
	_, err = c.Me(t.Context())
	if e, ok := err.(*Error); !ok || e.Message != "text the API chose" || e.Code != "forbidden" || e.Status != 403 {
		t.Fatal(err)
	}
	want := []string{"pt-BR", "pt-BR", "en", "en", "en"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("call %d: Accept-Language %q, want %q", i, got[i], want[i])
		}
	}
}

func TestClientErrorsByLanguage(t *testing.T) {
	t.Cleanup(func() { i18n.Set(i18n.EN) })
	i18n.Set(i18n.PT)
	if _, err := New("http://example.com", "", "test"); err == nil || err.Error() != "http://example.com não usa HTTPS; HTTP só é aceito em localhost" {
		t.Fatal(err)
	}
	i18n.Set(i18n.EN)
	if _, err := New("http://example.com", "", "test"); err == nil || err.Error() != "http://example.com does not use HTTPS; HTTP is only accepted on localhost" {
		t.Fatal(err)
	}
	if _, err := New("nothing", "", "test"); err == nil || err.Error() != `invalid address: "nothing"` {
		t.Fatal(err)
	}
}
