// Package creds guarda o endereço da API e o token do login. O token vai para o
// cofre do sistema; sem cofre disponível, para um arquivo legível só pelo dono.
package creds

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

const service = "johnnycat"

type file struct {
	Host   string            `json:"host,omitempty"`
	Tokens map[string]string `json:"tokens,omitempty"` // só quando não há cofre
}

func path() (string, error) {
	if d := os.Getenv("JOHNNYCAT_CONFIG_DIR"); d != "" {
		return filepath.Join(d, "config.json"), nil
	}
	d, err := os.UserConfigDir()
	return filepath.Join(d, "johnnycat", "config.json"), err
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
	// Grava ao lado e renomeia, para nunca deixar um arquivo pela metade.
	tmp, err := os.CreateTemp(filepath.Dir(p), ".config-*") // já nasce 0600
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

// Host devolve o endereço do último login, ou vazio.
func Host() string {
	f, _ := load()
	return f.Host
}

// Save guarda o login e informa se o token foi para o cofre do sistema.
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
			return err // está no cofre e não saiu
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
