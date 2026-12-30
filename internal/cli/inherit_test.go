package cli

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestInheritedOrigin(t *testing.T) {
	f := setup(t, "dev")
	f.envs = map[string]map[string]string{
		"dev": {"API_KEY": "k", "REDIS_URL": "redis://common", "ONLY_DEV": "x"},
		"prd": {"API_KEY": "other", "REDIS_URL": "redis://prd"},
	}

	// A server from before inheritance: everything is the environment's own, and the table has no column for it.
	out, err := run(t, "", "secrets")
	if err != nil || strings.Contains(out, "ORIGEM") {
		t.Fatal(out, err)
	}
	var doc struct {
		Secrets []map[string]any
	}
	if out, err = run(t, "", "secrets", "--json"); err != nil || json.Unmarshal([]byte(out), &doc) != nil || len(doc.Secrets) != 3 {
		t.Fatal(out, err)
	}
	for _, s := range doc.Secrets {
		if _, has := s["inherited_from"]; s["origin"] != "own" || has {
			t.Fatal(s)
		}
	}

	f.inherited = map[string]map[string]string{"dev": {"REDIS_URL": "common/dev"}, "prd": {"REDIS_URL": "common/prd"}}
	if out, err = run(t, "", "secrets"); err != nil || !strings.Contains(out, "ORIGEM") || !strings.Contains(out, "herdado de common/dev") || strings.Count(out, "próprio") != 2 {
		t.Fatal(out, err)
	}
	if out, err = run(t, "", "secrets", "--json"); err != nil || json.Unmarshal([]byte(out), &doc) != nil {
		t.Fatal(out, err)
	}
	got := map[string]string{}
	for _, s := range doc.Secrets {
		from, _ := s["inherited_from"].(string)
		got[s["name"].(string)] = s["origin"].(string) + ":" + from
	}
	if !reflect.DeepEqual(got, map[string]string{"API_KEY": "own:", "ONLY_DEV": "own:", "REDIS_URL": "inherited:common/dev"}) {
		t.Fatal(got)
	}
	// run and download deliver own and inherited alike.
	if out, err = run(t, "", "secrets", "download", "-f", "json"); err != nil || !strings.Contains(out, `"REDIS_URL": "redis://common"`) {
		t.Fatal(out, err)
	}

	// The diff marks, on each side, the names that are inherited there.
	var code exitCode
	out, err = run(t, "", "secrets", "diff", "prd")
	if !errors.As(err, &code) || code != 1 {
		t.Fatal(out, err)
	}
	want := "API_KEY    valor diferente\n" +
		"ONLY_DEV   só em dev\n" +
		"REDIS_URL  valor diferente (em dev, herdado de common/dev) (em prd, herdado de common/prd)\n"
	if out != want {
		t.Fatalf("%q", out)
	}
	var diff struct {
		Here  map[string]string `json:"inherited_in_environment"`
		There map[string]string `json:"inherited_in_with"`
	}
	out, _ = run(t, "", "secrets", "diff", "prd", "--json")
	if json.Unmarshal([]byte(out), &diff) != nil || !reflect.DeepEqual(diff.Here, map[string]string{"REDIS_URL": "common/dev"}) || !reflect.DeepEqual(diff.There, map[string]string{"REDIS_URL": "common/prd"}) {
		t.Fatal(out)
	}
	delete(f.envs["prd"], "REDIS_URL")
	if out, _ = run(t, "", "secrets", "diff", "prd", "--names-only"); !strings.Contains(out, "REDIS_URL  só em dev (em dev, herdado de common/dev)") {
		t.Fatalf("%q", out)
	}
}
