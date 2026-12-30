//go:build !windows

package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// releaseHost serves releases the way GitHub does: /latest redirects to the tag,
// and each version has its files and their sums.
type releaseHost struct {
	*httptest.Server
	mu       sync.Mutex
	calls    []string
	latest   string
	badSum   bool   // the sums are of another file
	cut      bool   // the archive stops halfway
	broken   bool   // the binary exits with an error
	redirect string // where the archive is said to be
}

// script is a binary for the test: it answers --version like the real one.
func script(version string, broken bool) []byte {
	if broken {
		return []byte("#!/bin/sh\nexit 1\n")
	}
	return []byte("#!/bin/sh\necho johnnycat version " + version + "\n")
}

func archiveOf(binary []byte) []byte {
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	w := tar.NewWriter(gz)
	// Always in the same order: the sum of the archive must not change between requests.
	for _, f := range []struct {
		name string
		body []byte
	}{{"README.md", []byte("docs")}, {"johnnycat", binary}} {
		w.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.body)), Typeflag: tar.TypeReg})
		w.Write(f.body)
	}
	w.Close()
	gz.Close()
	return b.Bytes()
}

// releasesFor starts the host and an installed binary of the given version.
func releasesFor(t *testing.T, installed, latest string) (*releaseHost, string) {
	t.Helper()
	newFake(t)
	h := &releaseHost{latest: latest}
	h.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.calls = append(h.calls, r.Method+" "+r.URL.Path)
		if r.URL.Path == "/latest" {
			http.Redirect(w, r, "/tag/v"+h.latest, http.StatusFound)
			return
		}
		version, file, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/download/v"), "/")
		if !ok || !strings.HasPrefix(r.URL.Path, "/download/v") {
			http.NotFound(w, r)
			return
		}
		name := fmt.Sprintf("johnnycat_%s_%s.tar.gz", updateOS, updateArch)
		archive := archiveOf(script(version, h.broken))
		switch file {
		case "checksums.txt":
			sum := sha256.Sum256(archive)
			if h.badSum {
				sum = sha256.Sum256([]byte("something else"))
			}
			fmt.Fprintf(w, "%x  johnnycat_other_arch.tar.gz\n%x  %s\n", sha256.Sum256(nil), sum, name)
		case name:
			if h.redirect != "" {
				http.Redirect(w, r, h.redirect, http.StatusFound)
				return
			}
			if h.cut {
				w.Header().Set("Content-Length", fmt.Sprint(len(archive)))
				w.Write(archive[:len(archive)/2])
				return
			}
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(h.Close)
	t.Setenv("JOHNNYCAT_RELEASES_URL", h.URL)

	target := filepath.Join(t.TempDir(), "johnnycat")
	if err := os.WriteFile(target, script(installed, false), 0o755); err != nil {
		t.Fatal(err)
	}
	was, at := Version, updateTarget
	Version, updateTarget = installed, func() (string, error) { return target, nil }
	t.Cleanup(func() { Version, updateTarget = was, at })
	return h, target
}

func (h *releaseHost) downloads() (n int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, c := range h.calls {
		if strings.Contains(c, "/download/") {
			n++
		}
	}
	return
}

// unchanged tells that the installed binary is the same and nothing was left beside it.
func unchanged(t *testing.T, target, version string) {
	t.Helper()
	got, err := os.ReadFile(target)
	if err != nil || string(got) != string(script(version, false)) {
		t.Fatalf("the installed binary changed: %q %v", got, err)
	}
	if left, _ := os.ReadDir(filepath.Dir(target)); len(left) != 1 {
		t.Fatal("files left beside the binary:", left)
	}
}

func TestUpdate(t *testing.T) {
	h, target := releasesFor(t, "0.5.2", "0.6.0")

	// Only checking changes nothing and downloads nothing.
	out, err := run(t, "", "update", "--check")
	if err != nil || !strings.Contains(out, "0.5.2") || !strings.Contains(out, "0.6.0") || h.downloads() != 0 {
		t.Fatal(out, err, h.calls)
	}
	unchanged(t, target, "0.5.2")
	out, err = run(t, "", "update", "--check", "--json")
	var checked struct {
		Current, Latest string
		Updated         bool
	}
	if json.Unmarshal([]byte(out), &checked); err != nil || checked.Current != "0.5.2" || checked.Latest != "0.6.0" || checked.Updated {
		t.Fatal(out, err)
	}

	out, err = run(t, "", "update")
	if err != nil || !strings.Contains(out, "0.5.2 para 0.6.0") || !strings.Contains(out, target) {
		t.Fatal(out, err)
	}
	unchanged(t, target, "0.6.0")
	if info, _ := os.Stat(target); info.Mode().Perm() != 0o755 {
		t.Fatal(info.Mode())
	}

	// Already there: it says so and downloads nothing.
	Version = "0.6.0"
	before := h.downloads()
	out, err = run(t, "", "update")
	if err != nil || !strings.Contains(out, "já é a versão mais recente") || h.downloads() != before {
		t.Fatal(out, err)
	}
	// A build ahead of the latest release is not taken back without being asked.
	Version = "0.7.0"
	if out, err = run(t, "", "update"); err != nil || h.downloads() != before {
		t.Fatal(out, err)
	}
	unchanged(t, target, "0.6.0")

	// Going back to a version takes naming it.
	out, err = run(t, "", "update", "--version", "v0.5.1", "--json")
	if err != nil || !strings.Contains(out, `"updated": true`) || !strings.Contains(out, `"latest": "0.5.1"`) {
		t.Fatal(out, err)
	}
	unchanged(t, target, "0.5.1")
}

func TestUpdateRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		break_ func(h *releaseHost)
		args   []string
		want   string
	}{
		"sum":           {func(h *releaseHost) { h.badSum = true }, nil, "não confere"},
		"cut download":  {func(h *releaseHost) { h.cut = true }, nil, "não foi possível baixar"},
		"binary":        {func(h *releaseHost) { h.broken = true }, nil, "não rodou"},
		"no such":       {func(h *releaseHost) {}, []string{"--version", "9.9.9"}, "não foi possível baixar"},
		"left https":    {func(h *releaseHost) { h.redirect = "http://example.invalid/johnnycat.tar.gz" }, nil, "HTTPS"},
		"bad version":   {func(h *releaseHost) {}, []string{"--version", "../../etc"}, "versão inválida"},
		"check and set": {func(h *releaseHost) {}, []string{"--check", "--version", "0.6.0"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			h, target := releasesFor(t, "0.5.2", "0.6.0")
			c.break_(h)
			if name == "no such" {
				h.mu.Lock()
				h.Config.Handler = http.NotFoundHandler()
				h.mu.Unlock()
			}
			out, err := run(t, "", append([]string{"update"}, c.args...)...)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatal(out, err)
			}
			unchanged(t, target, "0.5.2")
		})
	}
}

// The Windows release is a .zip; taking the executable out of it is the same code on every system.
func TestUnpackZip(t *testing.T) {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, name := range []string{"LICENSE", "johnnycat.exe"} {
		w, _ := z.Create(name)
		w.Write([]byte("content of " + name))
	}
	z.Close()
	if got, err := unpack(b.Bytes(), "johnnycat.exe", "zip"); err != nil || string(got) != "content of johnnycat.exe" {
		t.Fatal(string(got), err)
	}
	if _, err := unpack(b.Bytes(), "johnnycat", "zip"); err == nil {
		t.Fatal("found a binary that is not there")
	}
	if _, err := unpack([]byte("not an archive"), "johnnycat", "tar.gz"); err == nil {
		t.Fatal("unpacked garbage")
	}
}

// Without permission the command stops before downloading, and asks for no password.
func TestUpdateWithoutPermission(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes anywhere")
	}
	h, target := releasesFor(t, "0.5.2", "0.6.0")
	dir := filepath.Dir(target)
	os.Chmod(dir, 0o555)
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
	_, err := run(t, "", "update")
	if err == nil || !strings.Contains(err.Error(), dir) || !strings.Contains(err.Error(), "sudo johnnycat update") || h.downloads() != 0 {
		t.Fatal(err, h.calls)
	}
	os.Chmod(dir, 0o755)
	unchanged(t, target, "0.5.2")
}

func TestUpdateOrigin(t *testing.T) {
	h, target := releasesFor(t, "0.5.2", "0.6.0")
	for _, origin := range []string{"http://example.com/releases", "ftp://localhost/x", "http://localhost.evil.com", "releases"} {
		t.Setenv("JOHNNYCAT_RELEASES_URL", origin)
		if _, err := run(t, "", "update"); err == nil || !strings.Contains(err.Error(), "https://") {
			t.Fatal(origin, err)
		}
	}
	if len(h.calls) != 0 {
		t.Fatal(h.calls)
	}
	unchanged(t, target, "0.5.2")

	// A build that is not a release does not guess what to become.
	t.Setenv("JOHNNYCAT_RELEASES_URL", h.URL)
	Version = "dev"
	if _, err := run(t, "", "update"); err == nil || !strings.Contains(err.Error(), "--version") || len(h.calls) != 0 {
		t.Fatal(err, h.calls)
	}
	if out, err := run(t, "", "update", "--check"); err != nil || !strings.Contains(out, "0.6.0") {
		t.Fatal(out, err)
	}
}

// No other command asks the releases anything.
func TestOnlyUpdateAsksForReleases(t *testing.T) {
	h, _ := releasesFor(t, "0.5.2", "0.6.0")
	f := setup(t, "dev")
	t.Setenv("JOHNNYCAT_RELEASES_URL", h.URL)
	for _, args := range [][]string{{"whoami"}, {"projects"}, {"secrets"}, {"run", "--", "true"}, {"--version"}} {
		if _, err := run(t, "", args...); err != nil {
			t.Fatal(args, err)
		}
	}
	if len(h.calls) != 0 || len(f.calls) == 0 {
		t.Fatal(h.calls)
	}
}
