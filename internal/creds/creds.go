// Package creds stores the API address and the login token. The token goes to
// the system keyring; with no keyring available, to a file readable only by its owner.
package creds

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	"github.com/zalando/go-keyring"
)

const service = "johnnycat"

type file struct {
	Host    string            `json:"host,omitempty"`
	Tokens  map[string]string `json:"tokens,omitempty"`  // only when there is no keyring
	Folders map[string]folder `json:"folders,omitempty"` // service tokens stored for a folder
}

// A folder entry says that the folder has a service token and which address it
// belongs to. The token itself is here only when there is no keyring.
type folder struct {
	Host  string `json:"host"`
	Token string `json:"token,omitempty"`
}

func path() (string, error) {
	if d := os.Getenv("JOHNNYCAT_CONFIG_DIR"); d != "" {
		return filepath.Join(d, "config.json"), nil
	}
	d, err := os.UserConfigDir()
	if err != nil && os.Getenv("HOME") == "" {
		d, err = accountConfigDir(err)
	}
	return filepath.Join(d, "johnnycat", "config.json"), err
}

// accountConfigDir finds the same folder without HOME, which systemd does not
// set for a system service without User=, nor launchd for a daemon.
func accountConfigDir(cause error) (string, error) {
	u, err := user.Current()
	if err != nil || u.HomeDir == "" {
		return "", cause
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(u.HomeDir, "Library", "Application Support"), nil
	}
	return filepath.Join(u.HomeDir, ".config"), nil
}

// Dir is the folder where the CLI keeps its own files.
func Dir() (string, error) {
	p, err := path()
	return filepath.Dir(p), err
}

func load() (f file, err error) {
	p, err := path()
	if err != nil {
		return f, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return f, err
	}
	return f, json.Unmarshal(b, &f)
}

func save(f file) error {
	p, err := path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	// Writes next to it and renames, to never leave a half-written file.
	tmp, err := os.CreateTemp(filepath.Dir(p), ".config-*") // created as 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// Host returns the address of the last login, or empty.
func Host() string {
	f, _ := load()
	return f.Host
}

// Save stores the login and reports whether the token went to the system keyring.
func Save(host, token string) (inKeyring bool, err error) {
	f, err := load()
	if err != nil {
		return false, err
	}
	f.Host = host
	delete(f.Tokens, host)
	inKeyring = keyring.Set(service, host, token) == nil
	if !inKeyring {
		if f.Tokens == nil {
			f.Tokens = map[string]string{}
		}
		f.Tokens[host] = token
	}
	return inKeyring, save(f)
}

func Token(host string) string {
	if f, err := load(); err == nil && f.Tokens[host] != "" {
		return f.Tokens[host]
	}
	t, _ := keyring.Get(service, host)
	return t
}

func Delete(host string) error {
	if err := keyring.Delete(service, host); err != nil && Token(host) != "" {
		f, lerr := load()
		if lerr != nil {
			return lerr
		}
		if f.Tokens[host] == "" {
			return err // it is in the keyring and was not removed
		}
	}
	f, err := load()
	if err != nil {
		return err
	}
	if f.Tokens[host] == "" {
		return nil
	}
	delete(f.Tokens, host)
	return save(f)
}

func folderKey(dir string) string { return "folder:" + dir }

// SaveFolder stores a service token for a folder and reports whether it went to the system keyring.
func SaveFolder(dir, host, token string) (inKeyring bool, err error) {
	f, err := load()
	if err != nil {
		return false, err
	}
	if f.Folders == nil {
		f.Folders = map[string]folder{}
	}
	entry := folder{Host: host}
	inKeyring = keyring.Set(service, folderKey(dir), token) == nil
	if !inKeyring {
		entry.Token = token
	}
	f.Folders[dir] = entry
	return inKeyring, save(f)
}

// Folder looks for a stored service token in dir and in the folders above it.
func Folder(dir string) (found, host, token string) {
	f, err := load()
	if err != nil || len(f.Folders) == 0 {
		return "", "", ""
	}
	for {
		if entry, ok := f.Folders[dir]; ok {
			token = entry.Token
			if token == "" {
				token, _ = keyring.Get(service, folderKey(dir))
			}
			return dir, entry.Host, token
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", "", ""
		}
		dir = up
	}
}

// DeleteFolder forgets the token stored for exactly that folder.
func DeleteFolder(dir string) error {
	f, err := load()
	if err != nil {
		return err
	}
	if _, ok := f.Folders[dir]; !ok {
		return nil
	}
	keyring.Delete(service, folderKey(dir)) // absent when the token was in the file
	delete(f.Folders, dir)
	return save(f)
}
