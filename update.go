package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Self-update and uninstall: the same checks as scripts/install.sh, done by the binary.

// Swapped by tests.
var (
	releaseURL     = "https://github.com/victorradael/spacekid/releases"
	executablePath = os.Executable
)

// parseVersion reads "X.Y.Z"; ok is false for anything else, like "dev".
func parseVersion(v string) (n [3]int, ok bool) {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return n, false
	}
	for i, p := range parts {
		var err error
		if n[i], err = strconv.Atoi(p); err != nil || n[i] < 0 {
			return n, false
		}
	}
	return n, true
}

// newer reports whether release a is newer than b; false if either is not X.Y.Z.
func newer(a, b string) bool {
	x, okA := parseVersion(a)
	y, okB := parseVersion(b)
	if !okA || !okB {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// latestVersion reads the newest release from the releases/latest redirect
// (…/releases/tag/vX.Y.Z), which needs no API token.
func latestVersion(timeout time.Duration) (string, error) {
	client := &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Get(releaseURL + "/latest")
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	latest := strings.TrimPrefix(path.Base(resp.Header.Get("Location")), "v")
	if _, ok := parseVersion(latest); !ok {
		return "", fmt.Errorf("no release found at %s/latest", releaseURL)
	}
	return latest, nil
}

func download(url string) ([]byte, error) {
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed: %s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 200<<20))
}

// verify checks data against the line for file in a SHA256SUMS listing.
func verify(data, sums []byte, file string) error {
	sum := sha256.Sum256(data)
	for line := range strings.Lines(string(sums)) {
		f := strings.Fields(line)
		if len(f) == 2 && (f[1] == file || f[1] == "*"+file) {
			if f[0] != hex.EncodeToString(sum[:]) {
				return fmt.Errorf("checksum mismatch for %s: the download is damaged or was altered", file)
			}
			return nil
		}
	}
	return fmt.Errorf("SHA256SUMS lists no %s", file)
}

func installedPath() (string, error) {
	exe, err := executablePath()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// replace swaps target for data in one rename, so a failure leaves target as it was.
func replace(target string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(target), ".spacekid-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after the rename
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), target)
}

func (c *cli) update() int {
	if _, ok := parseVersion(version); !ok {
		return c.fail(fmt.Errorf("this is a development build (%s): install a release with install.sh", version))
	}
	latest, err := latestVersion(30 * time.Second)
	if err != nil {
		return c.fail(fmt.Errorf("cannot check for a new release: %w", err))
	}
	if !newer(latest, version) {
		c.println("SpaceKid " + version + " is the latest release. Nothing to update.")
		return 0
	}
	exe, err := installedPath()
	if err != nil {
		return c.fail(err)
	}
	file := "spacekid-" + runtime.GOOS + "-" + runtime.GOARCH
	base := releaseURL + "/download/v" + latest + "/"
	c.println("Downloading SpaceKid " + latest + " (" + file + ")...")
	data, err := download(base + file)
	if err != nil {
		return c.fail(err)
	}
	sums, err := download(base + "SHA256SUMS")
	if err != nil {
		return c.fail(err)
	}
	if err := verify(data, sums, file); err != nil {
		return c.fail(fmt.Errorf("%w. Nothing was changed", err))
	}
	if err := replace(exe, data); err != nil {
		return c.fail(fmt.Errorf("cannot replace %s: %w. Nothing was changed", exe, err))
	}
	c.println("Checksum OK. Updated " + exe + " from " + version + " to " + latest + ".")
	c.println("Run `spacekid init` in each miniverse to bring its scripts and guides up to date.")
	return 0
}

// confirm asks on the terminal; with no terminal the answer is no.
func (c *cli) confirm(question string) bool {
	if !stdinIsTTY() {
		return false
	}
	fmt.Fprint(c.stdout, question+" [y/N] ")
	answer, _ := c.stdin.ReadString('\n')
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(answer)), "y")
}

func (c *cli) uninstall(yes bool) int {
	exe, err := installedPath()
	if err != nil {
		return c.fail(err)
	}
	if !yes && !c.confirm("Remove "+exe+"?") {
		c.println("Nothing removed. To remove SpaceKid without a question: spacekid uninstall --yes")
		return 0
	}
	if err := os.Remove(exe); err != nil && !errors.Is(err, os.ErrNotExist) {
		return c.fail(err)
	}
	c.println("Removed " + exe + ". SpaceKid wrote nothing else to this computer;")
	c.println("the miniverses you created are your files and stay where they are.")
	return 0
}

// updateNotice is the menu's one-line suggestion, or "" when up to date or the check fails.
func updateNotice() string {
	if _, ok := parseVersion(version); !ok {
		return ""
	}
	latest, err := latestVersion(2 * time.Second)
	if err != nil || !newer(latest, version) {
		return ""
	}
	return paint(fmt.Sprintf("↑ SpaceKid %s is available (you have %s). Choose Update below, or run: spacekid update", latest, version), 214, true, false)
}
