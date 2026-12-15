package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"testing"
)

// fakeRelease serves releases/latest -> tag, the binary and SHA256SUMS (sum of
// listed, which may differ from binary to fake a tampered download).
func fakeRelease(t *testing.T, tag, binary, listed string) {
	t.Helper()
	file := "spacekid-" + runtime.GOOS + "-" + runtime.GOARCH
	mux := http.NewServeMux()
	mux.HandleFunc("/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/tag/"+tag, http.StatusFound)
	})
	mux.HandleFunc("/download/"+tag+"/"+file, func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, binary)
	})
	mux.HandleFunc("/download/"+tag+"/SHA256SUMS", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%x  install.sh\n%x  %s\n", sha256.Sum256(nil), sha256.Sum256([]byte(listed)), file)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	set(t, &releaseURL, srv.URL)
}

// installed fakes the running binary at a temp path and returns it.
func installed(t *testing.T, ver string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "spacekid")
	write(t, exe, "old binary")
	set(t, &version, ver)
	set(t, &executablePath, func() (string, error) { return exe, nil })
	return exe
}

func TestNewerComparesNumerically(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"4.0.1", "4.0.0", true}, {"4.10.0", "4.9.9", true}, {"5.0.0", "4.99.99", true},
		{"4.0.0", "4.0.0", false}, {"3.9.9", "4.0.0", false},
		{"4.0.0", "dev", false}, {"x.y.z", "1.0.0", false}, {"4.0", "3.0.0", false},
	}
	for _, tc := range cases {
		if got := newer(tc.a, tc.b); got != tc.want {
			t.Errorf("newer(%s, %s) = %v", tc.a, tc.b, got)
		}
	}
}

func TestUpdateReplacesTheBinary(t *testing.T) {
	exe := installed(t, "4.0.0")
	fakeRelease(t, "v4.1.0", "new binary", "new binary")

	code, out, errOut := runCLI(t, "", "update")

	if code != 0 || read(t, exe) != "new binary" {
		t.Fatalf("exit %d, binary %q, stderr %s", code, read(t, exe), errOut)
	}
	contains(t, out, "Checksum OK", "from 4.0.0 to 4.1.0", "spacekid init")
}

func TestUpdateRefusesATamperedDownload(t *testing.T) {
	exe := installed(t, "4.0.0")
	fakeRelease(t, "v4.1.0", "evil binary", "new binary")

	code, _, errOut := runCLI(t, "", "update")

	if code != 1 || read(t, exe) != "old binary" {
		t.Fatalf("exit %d, binary %q", code, read(t, exe))
	}
	contains(t, errOut, "checksum mismatch", "Nothing was changed")
}

func TestUpdateOnTheLatestChangesNothing(t *testing.T) {
	exe := installed(t, "4.1.0")
	fakeRelease(t, "v4.1.0", "new binary", "new binary")

	code, out, _ := runCLI(t, "", "update")

	if code != 0 || read(t, exe) != "old binary" {
		t.Fatalf("exit %d, binary %q", code, read(t, exe))
	}
	contains(t, out, "latest release")
}

func TestUninstallNeedsAYes(t *testing.T) {
	exe := installed(t, "4.0.0")

	code, out, _ := runCLI(t, "", "uninstall")
	if code != 0 || !exists(exe) {
		t.Fatalf("removed without a yes: exit %d", code)
	}
	contains(t, out, "Nothing removed", "--yes")

	set(t, &stdinIsTTY, func() bool { return true })
	if runCLI(t, "n\n", "uninstall"); !exists(exe) {
		t.Fatal("removed after a no")
	}
	if code, _, _ := runCLI(t, "y\n", "uninstall"); code != 0 || exists(exe) {
		t.Fatalf("not removed after a yes: exit %d", code)
	}
}

func TestUninstallYesRemoves(t *testing.T) {
	exe := installed(t, "4.0.0")
	code, out, _ := runCLI(t, "", "uninstall", "--yes")
	if code != 0 || exists(exe) {
		t.Fatalf("exit %d, still there: %v", code, exists(exe))
	}
	contains(t, out, "miniverses you created")
}

func TestMenuSuggestsANewerRelease(t *testing.T) {
	interactive(t)
	installed(t, "4.0.0")
	fakeRelease(t, "v4.1.0", "", "")
	_, out, _ := runCLI(t, "7\n")
	contains(t, out, "4.1.0 is available", "spacekid update", "Update SpaceKid", "Uninstall SpaceKid")

	set(t, &version, "4.1.0")
	_, out, _ = runCLI(t, "7\n")
	lacks(t, out, "is available")

	set(t, &version, "4.0.0")
	set(t, &releaseURL, "http://127.0.0.1:1") // nothing listens: the check fails quietly
	code, out, _ := runCLI(t, "7\n")
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	lacks(t, out, "is available")
}
