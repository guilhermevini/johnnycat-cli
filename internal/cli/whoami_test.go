package cli

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestWhoamiTokenExpiry(t *testing.T) {
	f := newFake(t)
	t.Setenv("JOHNNYCAT_TOKEN", "svc")
	t.Setenv("JOHNNYCAT_HOST", f.URL)

	// A token that never expires: no date in either output.
	out, err := run(t, "", "whoami")
	if err != nil || strings.Contains(out, "vence") {
		t.Fatal(out, err)
	}
	out, err = run(t, "", "whoami", "--json")
	if err != nil || strings.Contains(out, "expires_at") {
		t.Fatal(out, err)
	}

	exp := time.Now().Add(10*24*time.Hour + time.Hour).UTC().Truncate(time.Second)
	f.expires = &exp
	out, err = run(t, "", "whoami")
	if err != nil || !strings.Contains(out, "vence em "+exp.Local().Format("2006-01-02")+" (faltam 10 dias)") {
		t.Fatal(out, err)
	}
	out, err = run(t, "", "whoami", "--json")
	var me struct {
		Type      string    `json:"type"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err != nil || json.Unmarshal([]byte(out), &me) != nil || me.Type != "service" || !me.ExpiresAt.Equal(exp) {
		t.Fatal(out, err)
	}
}
