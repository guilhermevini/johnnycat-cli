//go:build unix

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These tests read through --mount: without it `run` replaces the test process.
func TestRunFallback(t *testing.T) {
	eachLang(t, func(t *testing.T, lang string) {
		f := newFake(t)
		t.Setenv("JOHNNYCAT_HOST", f.URL)
		t.Setenv("JOHNNYCAT_TOKEN", "svc")
		useLang(t, "JOHNNYCAT_LANG", lang)
		dir := filepath.Join(os.Getenv("JOHNNYCAT_CONFIG_DIR"), "fallback")
		copies := func() []string {
			out := []string{}
			files, _ := os.ReadDir(dir)
			for _, e := range files {
				out = append(out, e.Name())
			}
			return out
		}
		read := func(args ...string) (string, string, error) {
			return both(t, false, "", append(append([]string{"run"}, args...), "--mount", "s.env", "--", "cat", "s.env")...)
		}
		using := byLang(lang, "Aviso: usando a cópia dos secrets gravada em ", "Warning: using the copy of the secrets saved on ")

		// With the server down and no copy yet, the failure is the server's.
		f.status = 503
		if _, errs, err := read(); err == nil || strings.Contains(errs, using) || len(copies()) != 0 {
			t.Fatal(errs, err)
		}

		// A service token keeps a copy by default: one private file, with nothing readable in it.
		f.status = 0
		out, errs, err := read()
		if err != nil || !strings.Contains(out, "A=") || strings.Contains(errs, using) || len(copies()) != 1 {
			t.Fatal(out, errs, err, copies())
		}
		raw, _ := os.ReadFile(filepath.Join(dir, copies()[0]))
		if info, _ := os.Stat(filepath.Join(dir, copies()[0])); info.Mode().Perm() != 0o600 || strings.Contains(string(raw), "MULTI") {
			t.Fatal(info.Mode(), string(raw))
		}

		// The server fails on its side: the copy is used, and the output says so.
		f.status = 503
		if out, errs, err = read(); err != nil || !strings.Contains(out, "A=") || !strings.Contains(out, "MULTI=") || !strings.Contains(errs, using) {
			t.Fatal(out, errs, err)
		}
		// --no-fallback does not use it, and an old copy is refused and removed.
		if _, errs, err = read("--no-fallback"); err == nil || strings.Contains(errs, using) || len(copies()) != 1 {
			t.Fatal(errs, err)
		}
		if _, _, err = read("--fallback-max-age", "1ns"); err == nil || !strings.Contains(err.Error(), byLang(lang, "mais antiga que o permitido", "older than allowed")) || len(copies()) != 0 {
			t.Fatal(err, copies())
		}

		// --fallback-only never calls the server.
		f.status = 0
		read()
		n := len(f.calls)
		if out, errs, err = read("--fallback-only"); err != nil || !strings.Contains(out, "A=") || !strings.Contains(errs, using) || len(f.calls) != n {
			t.Fatal(out, errs, err, f.calls[n:])
		}

		// A refusal is never worked around: the copy goes away, so revoking a token takes the access away.
		for _, status := range []int{401, 403, 404} {
			f.status = 0
			read()
			f.status = status
			if _, errs, err = read(); err == nil || strings.Contains(errs, using) || len(copies()) != 0 {
				t.Fatal(status, errs, err, copies())
			}
			f.status = 503
			if _, errs, err = read(); err == nil || strings.Contains(errs, using) {
				t.Fatal(status, "a copy survived the refusal", errs)
			}
		}

		// A damaged copy is not used and is removed.
		f.status = 0
		read()
		path := filepath.Join(dir, copies()[0])
		os.WriteFile(path, []byte("JCF1 not a real copy"), 0o600)
		f.status = 503
		if _, _, err = read(); err == nil || !strings.Contains(err.Error(), byLang(lang, "danificada ou é de outro token", "damaged or belongs to another token")) || len(copies()) != 0 {
			t.Fatal(err, copies())
		}

		// The copy of one token is of no use to another.
		f.status = 0
		read()
		t.Setenv("JOHNNYCAT_TOKEN", "cli")
		f.status = 503
		if _, errs, err = both(t, false, "", "run", "--fallback", "-p", "id1", "-e", "prd", "--mount", "s.env", "--", "cat", "s.env"); err == nil || strings.Contains(errs, using) {
			t.Fatal(errs, err)
		}
		if _, _, err = both(t, false, "", "run", "--fallback-only", "-p", "id1", "-e", "prd", "--mount", "s.env", "--", "cat", "s.env"); err == nil || !strings.Contains(err.Error(), byLang(lang, "ainda não há cópia", "there is no copy")) {
			t.Fatal(err)
		}

		// The server gone altogether counts as unavailable too.
		t.Setenv("JOHNNYCAT_TOKEN", "svc")
		f.status = 0
		read()
		f.Close()
		if out, errs, err = read(); err != nil || !strings.Contains(out, "A=") || !strings.Contains(errs, using) {
			t.Fatal(out, errs, err)
		}
	})
}

func TestRunFallbackWithLogin(t *testing.T) {
	f := setup(t, "dev")
	dir := filepath.Join(os.Getenv("JOHNNYCAT_CONFIG_DIR"), "fallback")
	count := func() int {
		files, _ := os.ReadDir(dir)
		return len(files)
	}
	read := func(args ...string) (string, string, error) {
		return both(t, false, "", append(append([]string{"run"}, args...), "--mount", "s.env", "--", "cat", "s.env")...)
	}
	// --no-fallback keeps nothing, so there is nothing to use later.
	if out, _, err := read("--no-fallback"); err != nil || !strings.Contains(out, "A=") || count() != 0 {
		t.Fatal(out, err, count())
	}
	f.status = 503
	if _, _, err := read(); err == nil {
		t.Fatal("used a copy that should not exist")
	}
	// A person's login keeps a copy like a service token does.
	f.status = 0
	if _, _, err := read(); err != nil || count() != 1 {
		t.Fatal(err, count())
	}
	f.status = 503
	if out, errs, err := read(); err != nil || !strings.Contains(out, "A=") || !strings.Contains(errs, "usando a cópia") {
		t.Fatal(out, errs, err)
	}
	// The flag from 0.4.0 is still accepted, and contradicting it is still refused.
	if _, _, err := read("--fallback"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := read("--fallback", "--no-fallback"); err == nil {
		t.Fatal("contradictory flags accepted")
	}
}
