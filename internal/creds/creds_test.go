package creds

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestFolderTokenWithoutKeyring(t *testing.T) {
	keyring.MockInitWithError(errors.New("no keyring here"))
	dir := t.TempDir()
	t.Setenv("JOHNNYCAT_CONFIG_DIR", dir)

	if in, err := SaveFolder("/srv/app", "https://jc.test", "jcs_x"); in || err != nil {
		t.Fatal(in, err)
	}
	// The file is the only place left, and only the owner reads it.
	info, err := os.Stat(filepath.Join(dir, "config.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal(info, err)
	}
	if found, host, token := Folder("/srv/app/releases/1"); found != "/srv/app" || host != "https://jc.test" || token != "jcs_x" {
		t.Fatal(found, host, token)
	}
	if found, _, _ := Folder("/srv/other"); found != "" {
		t.Fatal(found)
	}
	// A login is kept apart from the folders, and the other way around.
	if _, err := Save("https://jc.test", "login-token"); err != nil {
		t.Fatal(err)
	}
	if _, _, token := Folder("/srv/app"); token != "jcs_x" || Token("https://jc.test") != "login-token" {
		t.Fatal(token)
	}
	if err := DeleteFolder("/srv/app/releases/1"); err != nil {
		t.Fatal(err)
	}
	if found, _, _ := Folder("/srv/app"); found == "" {
		t.Fatal("deleting another folder removed this one")
	}
	if err := DeleteFolder("/srv/app"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "config.json"))
	if found, _, _ := Folder("/srv/app"); found != "" || strings.Contains(string(b), "jcs_x") || Token("https://jc.test") != "login-token" {
		t.Fatal(string(b))
	}
}
