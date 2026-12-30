//go:build unix

package cli

import (
	"errors"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestRunMount(t *testing.T) {
	f := setup(t, "dev")
	code := func(err error) int {
		var c exitCode
		if errors.As(err, &c) {
			return int(c)
		}
		return -1
	}
	gone := func(path string) {
		t.Helper()
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s is still there: %v", path, err)
		}
	}

	// The file can be read more than once while the command runs, is a pipe and is gone afterwards.
	out, errs, err := both(t, false, "", "run", "--mount", "app.env", "--", "sh", "-c", `test -p app.env && cat app.env && cat app.env && echo "[$A]"`)
	if err != nil || strings.Count(out, "A=") != 2 || strings.Count(out, "MULTI=") != 2 {
		t.Fatal(out, errs, err)
	}
	// With a mounted file the values are not in the environment.
	if !strings.Contains(out, "[]") {
		t.Fatal(out)
	}
	gone("app.env")

	// The format comes from the extension or from the flag.
	if out, _, err = both(t, false, "", "run", "--mount", "config.json", "--", "cat", "config.json"); err != nil || !strings.Contains(out, `"A": "1"`) {
		t.Fatal(out, err)
	}
	if out, _, err = both(t, false, "", "run", "--mount", "config", "--mount-format", "yaml", "--command", "cat config"); err != nil || !strings.Contains(out, "A: \"1\"") {
		t.Fatal(out, err)
	}
	gone("config.json")
	gone("config")

	// An existing file is never touched, and nothing is read from the server.
	os.WriteFile(".env", []byte("MINE=1\n"), 0o600)
	n := len(f.calls)
	if _, _, err = both(t, false, "", "run", "--mount", ".env", "--", "true"); err == nil || !strings.Contains(err.Error(), "--mount não sobrescreve") {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(".env"); string(b) != "MINE=1\n" || len(f.calls) != n {
		t.Fatal(string(b), f.calls[n:])
	}
	if _, _, err = both(t, false, "", "run", "--mount", "x", "--mount-format", "toml", "--", "true"); err == nil || len(f.calls) != n {
		t.Fatal(err)
	}
	if _, _, err = both(t, false, "", "run", "--mount-format", "json", "--", "true"); err == nil {
		t.Fatal("format without mount")
	}

	// The exit code is the command's, and the file goes away also when it fails or is killed.
	if _, _, err = both(t, false, "", "run", "--mount", "a.env", "--", "sh", "-c", "exit 3"); code(err) != 3 {
		t.Fatal(err)
	}
	gone("a.env")
	if _, _, err = both(t, false, "", "run", "--mount", "b.env", "--", "sh", "-c", "kill -TERM $$"); code(err) != 128+int(syscall.SIGTERM) {
		t.Fatal(err)
	}
	gone("b.env")
	if _, _, err = both(t, false, "", "run", "--mount", "c.env", "--", "no-such-command-here"); err == nil {
		t.Fatal("should fail to start")
	}
	gone("c.env")

	// A signal sent to johnnycat reaches the command, and the file still goes away.
	go func() {
		for range 200 {
			if _, err := os.Lstat("d.env"); err == nil {
				time.Sleep(100 * time.Millisecond)
				syscall.Kill(os.Getpid(), syscall.SIGTERM)
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()
	start := time.Now()
	if _, _, err = both(t, false, "", "run", "--mount", "d.env", "--", "sleep", "30"); code(err) != 128+int(syscall.SIGTERM) || time.Since(start) > 10*time.Second {
		t.Fatal(err, time.Since(start))
	}
	gone("d.env")
}

func TestRunMountNested(t *testing.T) {
	f := setup(t, "dev")
	f.secrets = map[string]string{"JWT__KEY": "abc", "PORT": "8080"}
	out, errs, err := both(t, false, "", "run", "--mount", "appsettings.json", "--nested", "--", "cat", "appsettings.json")
	if err != nil || !strings.Contains(out, "\"JWT\": {\n    \"KEY\": \"abc\"\n  }") || !strings.Contains(out, `"PORT": "8080"`) {
		t.Fatal(out, errs, err)
	}
	// A conflict runs nothing and leaves no file.
	f.secrets["JWT"] = "x"
	if out, _, err = both(t, false, "", "run", "--mount", "appsettings.json", "--nested", "--", "echo", "ran"); err == nil || strings.Contains(out, "ran") {
		t.Fatal(out, err)
	}
	if _, err := os.Lstat("appsettings.json"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("file left behind", err)
	}
	n := len(f.calls)
	if _, _, err = both(t, false, "", "run", "--mount", "app.env", "--nested", "--", "true"); err == nil || len(f.calls) != n {
		t.Fatal(err)
	}
}
