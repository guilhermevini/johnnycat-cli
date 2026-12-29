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
			io.WriteString(w, `{"error":{"code":"forbidden","message":"texto que a API escolheu"}}`)
			return
		}
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	c, err := New(srv.URL, "t", "teste")
	if err != nil {
		t.Fatal(err)
	}

	i18n.Set(i18n.PT)
	c.Projects(t.Context())
	c.Update(t.Context(), Env{ProjectID: "p", Name: "dev"}, map[string]string{"A": "1"}, nil)
	i18n.Set(i18n.EN)
	c.Projects(t.Context())
	c.StartDevice(t.Context(), "maquina")
	// A mensagem de erro da API já vem traduzida: o cliente não mexe nela.
	_, err = c.Me(t.Context())
	if e, ok := err.(*Error); !ok || e.Message != "texto que a API escolheu" || e.Code != "forbidden" || e.Status != 403 {
		t.Fatal(err)
	}
	want := []string{"pt-BR", "pt-BR", "en", "en", "en"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("chamada %d: Accept-Language %q, esperado %q", i, got[i], want[i])
		}
	}
}

func TestErrosDoClientePorIdioma(t *testing.T) {
	t.Cleanup(func() { i18n.Set(i18n.EN) })
	i18n.Set(i18n.PT)
	if _, err := New("http://exemplo.com", "", "teste"); err == nil || err.Error() != "http://exemplo.com não usa HTTPS; HTTP só é aceito em localhost" {
		t.Fatal(err)
	}
	i18n.Set(i18n.EN)
	if _, err := New("http://exemplo.com", "", "teste"); err == nil || err.Error() != "http://exemplo.com does not use HTTPS; HTTP is only accepted on localhost" {
		t.Fatal(err)
	}
	if _, err := New("nada", "", "teste"); err == nil || err.Error() != `invalid address: "nada"` {
		t.Fatal(err)
	}
}
