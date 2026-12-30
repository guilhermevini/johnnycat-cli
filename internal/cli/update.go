package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const (
	releases = "https://github.com/guilhermevini/johnnycat-cli/releases"
	// A release file is a few megabytes; anything far beyond that is not one.
	maxArchive = 64 << 20
	maxBinary  = 128 << 20
)

// Replaced in tests.
var (
	updateOS, updateArch = runtime.GOOS, runtime.GOARCH
	// updateTarget is the file to replace: the one running, with links resolved,
	// so that a link in the PATH keeps pointing to the new binary.
	updateTarget = func() (string, error) {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(exe)
	}
)

var releaseVersion = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func (a *app) updateCmd() *cobra.Command {
	var check bool
	var want string
	cmd := a.jsonFlag(&cobra.Command{
		Use: "update", Short: tr.UpdateShort.String(), Long: tr.UpdateLong.String(), Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return a.selfUpdate(cmd.Context(), check, want) },
	})
	cmd.Flags().BoolVar(&check, "check", false, tr.FlagUpdateCheck.String())
	cmd.Flags().StringVar(&want, "version", "", tr.FlagUpdateVersion.String())
	cmd.MarkFlagsMutuallyExclusive("check", "version")
	return cmd
}

func (a *app) selfUpdate(ctx context.Context, check bool, want string) error {
	base, local, err := releasesBase()
	if err != nil {
		return err
	}
	if want = strings.TrimPrefix(want, "v"); want != "" && !releaseVersion.MatchString(want) {
		return tr.UpdateBadVersion.Errorf(want)
	}
	if want == "" && !check && !releaseVersion.MatchString(Version) {
		return tr.UpdateDev.Errorf(Version)
	}
	// Downloads follow the redirects of the release host, but never out of HTTPS.
	client := &http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || !safeURL(req.URL, local) {
			return tr.UpdateBadURL.Errorf()
		}
		return nil
	}}
	target := want
	if target == "" {
		if target, err = latestRelease(ctx, base); err != nil {
			return err
		}
	}
	report := func(updated bool, text string) error {
		if a.json {
			return a.printJSON(map[string]any{"current": Version, "latest": target, "updated": updated})
		}
		_, err := fmt.Fprintln(a.out, text)
		return err
	}
	switch {
	case check && newer(target, Version):
		return report(false, tr.UpdateAvailable.Sprintf(Version, target))
	case check, target == Version, want == "" && !newer(target, Version):
		return report(false, tr.UpdateCurrent.Sprintf(Version))
	}
	path, err := install(ctx, client, base, target, a.err)
	if err != nil {
		return err
	}
	return report(true, tr.UpdateDone.Sprintf(Version, target, path))
}

// releasesBase is where the releases are: only over HTTPS, or a server on this
// machine, as in install.sh.
func releasesBase() (base string, local bool, err error) {
	base = strings.TrimRight(first(os.Getenv("JOHNNYCAT_RELEASES_URL"), releases), "/")
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return "", false, tr.UpdateBadURL.Errorf()
	}
	local = u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")
	if !safeURL(u, local) {
		return "", false, tr.UpdateBadURL.Errorf()
	}
	return base, local, nil
}

func safeURL(u *url.URL, local bool) bool {
	if u.Scheme == "https" {
		return true
	}
	return local && u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1")
}

// latestRelease reads the version from where /latest redirects to, which needs
// no API and so has no request quota.
func latestRelease(ctx context.Context, base string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, base+"/latest", nil)
	if err != nil {
		return "", err
	}
	once := &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := once.Do(req)
	if err != nil {
		return "", tr.UpdateNoLatest.Errorf(base, err)
	}
	res.Body.Close()
	loc := res.Header.Get("Location")
	version := strings.TrimPrefix(loc[strings.LastIndex(loc, "/")+1:], "v")
	if !releaseVersion.MatchString(version) {
		return "", tr.UpdateNoLatest.Errorf(base, res.Status)
	}
	return version, nil
}

// newer tells whether version a comes after version b. A build that is not a
// release, such as dev, comes before every release.
func newer(a, b string) bool {
	if !releaseVersion.MatchString(b) {
		return true
	}
	as, bs := strings.Split(a, "."), strings.Split(b, ".")
	for i := range as {
		x, _ := strconv.Atoi(as[i])
		y, _ := strconv.Atoi(bs[i])
		if x != y {
			return x > y
		}
	}
	return false
}

// install downloads the release, checks its sum and puts its binary in place
// of the one running. Until the last step the installed binary is untouched.
func install(ctx context.Context, client *http.Client, base, version string, progress io.Writer) (string, error) {
	target, err := updateTarget()
	if err != nil {
		return "", err
	}
	name, ext := "johnnycat", "tar.gz"
	if updateOS == "windows" {
		name, ext = "johnnycat.exe", "zip"
	}
	// The new binary is written beside the old one: the swap is then a rename
	// inside one folder. Doing it first tells, before any download, whether the folder can be written.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".johnnycat-*"+filepath.Ext(name))
	if err != nil {
		return "", tr.UpdateNoPermission.Errorf(filepath.Dir(target))
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	file := fmt.Sprintf("johnnycat_%s_%s.%s", updateOS, updateArch, ext)
	from := base + "/download/v" + version
	fmt.Fprintln(progress, tr.UpdateDownloading.Sprintf(version))
	sums, err := fetch(ctx, client, from+"/checksums.txt", 1<<20)
	if err != nil {
		return "", err
	}
	archive, err := fetch(ctx, client, from+"/"+file, maxArchive)
	if err != nil {
		return "", err
	}
	var want string
	for line := range strings.Lines(string(sums)) {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == file {
			want = f[0]
		}
	}
	if want == "" {
		return "", tr.UpdateNoSum.Errorf(file)
	}
	if got := sha256.Sum256(archive); !strings.EqualFold(hex.EncodeToString(got[:]), want) {
		return "", tr.UpdateBadSum.Errorf(file)
	}
	binary, err := unpack(archive, name, ext)
	if err != nil {
		return "", tr.UpdateNoBinary.Errorf(file)
	}
	if _, err := tmp.Write(binary); err != nil {
		return "", err
	}
	if err := tmp.Chmod(0o755); err != nil {
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	// A binary that does not start here must not take the place of one that does.
	probe, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	out, err := exec.CommandContext(probe, tmp.Name(), "--version").Output()
	if err != nil || !strings.Contains(string(out), version) {
		return "", tr.UpdateBroken.Errorf()
	}
	if err := replace(tmp.Name(), target); err != nil {
		return "", err
	}
	return target, nil
}

func fetch(ctx context.Context, client *http.Client, from string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, from, nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, tr.UpdateDownloadFailed.Errorf(from, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, tr.UpdateDownloadFailed.Errorf(from, res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err == nil && int64(len(body)) > limit {
		err = errors.New("too large")
	}
	// A body cut short is an error here: Content-Length says how much was promised.
	if err != nil {
		return nil, tr.UpdateDownloadFailed.Errorf(from, err)
	}
	return body, nil
}

// unpack takes the one file wanted out of the release archive.
func unpack(archive []byte, name, ext string) ([]byte, error) {
	if ext == "zip" {
		z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		for _, f := range z.File {
			if f.Name == name && f.Mode().IsRegular() {
				r, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer r.Close()
				return readBinary(r)
			}
		}
		return nil, os.ErrNotExist
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	for t := tar.NewReader(gz); ; {
		h, err := t.Next()
		if err != nil {
			return nil, err // io.EOF included: the binary was not there
		}
		if h.Name == name && h.Typeflag == tar.TypeReg {
			return readBinary(t)
		}
	}
}

func readBinary(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxBinary+1))
	if err == nil && (len(b) == 0 || len(b) > maxBinary) {
		err = errors.New("unexpected size")
	}
	return b, err
}
