package fallback

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCopy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fallback")
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	vars := map[string]string{"DATABASE_URL": "postgres://secret-value", "EMPTY": ""}

	if _, _, err := Load(dir, "token-a", "scope"); !errors.Is(err, ErrNone) {
		t.Fatal(err)
	}
	if err := Save(dir, "token-a", "scope", vars, now); err != nil {
		t.Fatal(err)
	}
	got, at, err := Load(dir, "token-a", "scope")
	if err != nil || got["DATABASE_URL"] != vars["DATABASE_URL"] || len(got) != 2 || !at.Equal(now) {
		t.Fatal(got, at, err)
	}

	// On disk there is one file, private, with neither names nor values readable.
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Fatal(files)
	}
	path := filepath.Join(dir, files[0].Name())
	info, _ := os.Stat(path)
	raw, _ := os.ReadFile(path)
	if info.Mode().Perm() != 0o600 || bytes.Contains(raw, []byte("DATABASE_URL")) || bytes.Contains(raw, []byte("secret-value")) {
		t.Fatal(info.Mode(), string(raw))
	}

	// Another token or another scope does not find it; each has its own file.
	if _, _, err := Load(dir, "token-b", "scope"); !errors.Is(err, ErrNone) {
		t.Fatal(err)
	}
	if _, _, err := Load(dir, "token-a", "other"); !errors.Is(err, ErrNone) {
		t.Fatal(err)
	}
	// Even renamed into place, a copy does not open with another token or scope.
	for _, c := range [][2]string{{"token-b", "scope"}, {"token-a", "other"}} {
		other, _ := file(dir, c[0], c[1])
		os.WriteFile(other, raw, 0o600)
		if _, _, err := Load(dir, c[0], c[1]); !errors.Is(err, ErrUnreadable) {
			t.Fatal(c, err)
		}
	}

	// Damaged in any way, it is unreadable and never half-trusted.
	for _, bad := range [][]byte{raw[:len(raw)-1], raw[:10], {}, append([]byte("XXXX"), raw[4:]...), flip(raw, len(raw)/2)} {
		os.WriteFile(path, bad, 0o600)
		if _, _, err := Load(dir, "token-a", "scope"); !errors.Is(err, ErrUnreadable) {
			t.Fatal(len(bad), err)
		}
	}

	// Saving again replaces it, and two saves never produce the same bytes.
	Save(dir, "token-a", "scope", vars, now)
	again, _ := os.ReadFile(path)
	if bytes.Equal(again, raw) {
		t.Fatal("same salt and nonce twice")
	}
	if err := Delete(dir, "token-a", "scope"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(dir, "token-a", "scope"); !errors.Is(err, ErrNone) {
		t.Fatal(err)
	}
	if err := Delete(dir, "token-a", "scope"); err != nil {
		t.Fatal(err)
	}
}

func flip(b []byte, i int) []byte {
	out := bytes.Clone(b)
	out[i] ^= 1
	return out
}
