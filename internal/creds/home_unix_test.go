//go:build unix

package creds

import (
	"os"
	"path/filepath"
	"testing"
)

// A systemd service without User= has no HOME: the folder is the one the same
// account uses in a shell.
func TestDirWithoutHome(t *testing.T) {
	t.Setenv("JOHNNYCAT_CONFIG_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	want, err := Dir()
	if err != nil {
		t.Skip("this account has no HOME to compare with")
	}
	t.Setenv("HOME", "")
	os.Unsetenv("HOME")
	got, err := Dir()
	if err != nil || got != want || !filepath.IsAbs(got) {
		t.Fatal(got, want, err)
	}
}
