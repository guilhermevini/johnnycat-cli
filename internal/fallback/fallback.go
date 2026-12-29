// Package fallback keeps an encrypted copy of the last secrets read, for
// `johnnycat run` to use when the server cannot be reached. The key is derived
// from the token in use, so the copy is of no use to someone without the token.
package fallback

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

var (
	// ErrNone means there is no copy for this token and scope.
	ErrNone = errors.New("no fallback copy")
	// ErrUnreadable means the file is there but is damaged or belongs to another token.
	ErrUnreadable = errors.New("unreadable fallback copy")
)

const (
	magic    = "JCF1"
	saltSize = 16
)

type content struct {
	SavedAt time.Time         `json:"saved_at"`
	Vars    map[string]string `json:"vars"`
}

// file names the copy without revealing the token, the project or the environment.
func file(dir, token, scope string) (string, error) {
	k, err := hkdf.Key(sha256.New, []byte(token), nil, "johnnycat fallback name", 32)
	if err != nil {
		return "", err
	}
	m := hmac.New(sha256.New, k)
	m.Write([]byte(scope))
	return filepath.Join(dir, hex.EncodeToString(m.Sum(nil)[:16])+".jcf"), nil
}

func seal(token string, salt []byte) (cipher.AEAD, error) {
	k, err := hkdf.Key(sha256.New, []byte(token), salt, "johnnycat fallback v1", 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Save writes the copy for this token and scope, replacing the previous one.
func Save(dir, token, scope string, vars map[string]string, now time.Time) error {
	path, err := file(dir, token, scope)
	if err != nil {
		return err
	}
	plain, err := json.Marshal(content{SavedAt: now.UTC(), Vars: vars})
	if err != nil {
		return err
	}
	head := make([]byte, len(magic)+saltSize, len(magic)+saltSize+12)
	copy(head, magic)
	rand.Read(head[len(magic):])
	aead, err := seal(token, head[len(magic):])
	if err != nil {
		return err
	}
	nonce := make([]byte, aead.NonceSize())
	rand.Read(nonce)
	out := aead.Seal(append(head, nonce...), nonce, plain, []byte(scope))
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	// Writes next to it and renames, to never leave a half-written copy.
	tmp, err := os.CreateTemp(dir, ".copy-*") // created as 0600
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Load returns the copy and when it was saved.
func Load(dir, token, scope string) (map[string]string, time.Time, error) {
	path, err := file(dir, token, scope)
	if err != nil {
		return nil, time.Time{}, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, time.Time{}, ErrNone
	}
	if err != nil {
		return nil, time.Time{}, err
	}
	head := len(magic) + saltSize
	if len(raw) < head || string(raw[:len(magic)]) != magic {
		return nil, time.Time{}, ErrUnreadable
	}
	aead, err := seal(token, raw[len(magic):head])
	if err != nil {
		return nil, time.Time{}, err
	}
	if len(raw) < head+aead.NonceSize() {
		return nil, time.Time{}, ErrUnreadable
	}
	plain, err := aead.Open(nil, raw[head:head+aead.NonceSize()], raw[head+aead.NonceSize():], []byte(scope))
	if err != nil {
		return nil, time.Time{}, ErrUnreadable
	}
	var c content
	if err := json.Unmarshal(plain, &c); err != nil || c.Vars == nil {
		return nil, time.Time{}, ErrUnreadable
	}
	return c.Vars, c.SavedAt, nil
}

// Delete removes the copy; a copy that is not there is not an error.
func Delete(dir, token, scope string) error {
	path, err := file(dir, token, scope)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
