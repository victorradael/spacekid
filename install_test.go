package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

const oldAlias = `alias spacekid='docker run -it --rm -e NO_COLOR -u "$(id -u):$(id -g)" -v "$PWD:/project" victorradael/spacekid'`

type installEnv struct {
	home, bin, docker, fakebin string
	env                        []string
}

// newInstallEnv fakes a release folder, a home with the old shortcut, and a
// docker that has the old image, so install.sh never touches the real ones.
func newInstallEnv(t *testing.T, checksum string) installEnv {
	t.Helper()
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("install.sh tests download with curl")
	}
	root := t.TempDir()
	release, fake := filepath.Join(root, "release"), filepath.Join(root, "fakebin")
	e := installEnv{home: filepath.Join(root, "home"), bin: filepath.Join(root, "home", "bin"), docker: filepath.Join(root, "docker.log"), fakebin: fake}
	for _, d := range []string{release, fake, e.home} {
		os.MkdirAll(d, 0o755)
	}
	name := fmt.Sprintf("spacekid-%s-%s", runtime.GOOS, runtime.GOARCH)
	program := []byte("#!/bin/sh\necho spacekid 9.9.9\n")
	write(t, filepath.Join(release, name), string(program))
	if checksum == "" {
		checksum = fmt.Sprintf("%x", sha256.Sum256(program))
	}
	write(t, filepath.Join(release, "SHA256SUMS"), checksum+"  "+name+"\n")
	write(t, filepath.Join(e.home, ".zshrc"), "export EDITOR=vi\n"+oldAlias+"\nalias ll='ls -l'\n")
	write(t, filepath.Join(fake, "docker"), "#!/bin/sh\n"+
		`case $1 in images) echo abc123 ;; rmi) echo "$@" >> `+e.docker+` ;; esac`+"\n")
	os.Chmod(filepath.Join(fake, "docker"), 0o755)
	e.env = append(os.Environ(), "HOME="+e.home, "SHELL=/bin/zsh", "XDG_CONFIG_HOME="+e.home+"/.config",
		"SPACEKID_INSTALL_DIR="+e.bin, "SPACEKID_DOWNLOAD_URL=file://"+release,
		"PATH="+fake+string(os.PathListSeparator)+os.Getenv("PATH"))
	return e
}

func (e installEnv) run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{filepath.Join("scripts", "install.sh")}, args...)...)
	cmd.Env = e.env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestInstallVerifiesInstallsAndRemovesOldShortcut(t *testing.T) {
	e := newInstallEnv(t, "")

	out, err := e.run(t, "--yes")

	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, "Checksum OK", "Installed spacekid 9.9.9", "is not on your PATH", "~/.zshrc", "Removed the image")
	if info, err := os.Stat(filepath.Join(e.bin, "spacekid")); err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("not installed as an executable: %v", err)
	}
	if got := read(t, filepath.Join(e.home, ".zshrc")); got != "export EDITOR=vi\nalias ll='ls -l'\n" {
		t.Errorf("profile = %q", got)
	}
	contains(t, read(t, filepath.Join(e.home, ".zshrc.spacekid-backup")), oldAlias)
	contains(t, read(t, e.docker), "rmi -f abc123")
}

func TestInstallWithoutTerminalAsksNothingAndKeepsProfile(t *testing.T) {
	e := newInstallEnv(t, "")

	out, err := e.run(t)

	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, "Installed spacekid 9.9.9", "keeps running the container", "docker rmi")
	contains(t, read(t, filepath.Join(e.home, ".zshrc")), oldAlias)
	if _, err := os.Stat(e.docker); err == nil {
		t.Error("removed the image without a yes")
	}
}

func TestInstallSurvivesAProfileItCannotEditAndAFailedImageRemoval(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	e := newInstallEnv(t, "")
	profile := filepath.Join(e.home, ".zshrc")
	os.Chmod(profile, 0o444)
	write(t, filepath.Join(e.fakebin, "docker"), "#!/bin/sh\ncase $1 in images) echo abc123 ;; rmi) exit 1 ;; esac\n")

	out, err := e.run(t, "--yes")

	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, "Cannot edit "+profile, "Could not remove it", "Done.")
	lacks(t, out, "Removed. Backup")
	contains(t, read(t, profile), oldAlias)
}

func TestInstallRefusesABadChecksum(t *testing.T) {
	e := newInstallEnv(t, fmt.Sprintf("%064x", 0))

	out, err := e.run(t, "--yes")

	if err == nil {
		t.Fatalf("succeeded:\n%s", out)
	}
	contains(t, out, "checksum mismatch", "Nothing was installed")
	if _, err := os.Stat(filepath.Join(e.bin, "spacekid")); err == nil {
		t.Error("installed a file that failed the check")
	}
}

func TestUninstallRemovesTheProgram(t *testing.T) {
	e := newInstallEnv(t, "")
	if out, err := e.run(t); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	out, err := e.run(t, "--uninstall")

	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	contains(t, out, "Removed "+filepath.Join(e.bin, "spacekid"))
	if _, err := os.Stat(filepath.Join(e.bin, "spacekid")); err == nil {
		t.Error("still installed")
	}
}

func TestInstallRejectsBadOptions(t *testing.T) {
	e := newInstallEnv(t, "")
	for _, args := range [][]string{{"--nope"}, {"--version", "main"}, {"--version"}} {
		if out, err := e.run(t, args...); err == nil {
			t.Errorf("%v accepted:\n%s", args, out)
		}
	}
}
