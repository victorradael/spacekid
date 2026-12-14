package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitEnv() []string {
	return append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// clone creates repo name under parent with a bare origin; it returns (repo, origin).
func clone(t *testing.T, parent, name string) (string, string) {
	t.Helper()
	up := filepath.Dir(parent)
	origin := filepath.Join(up, fmt.Sprintf("%s-%s-origin.git", filepath.Base(parent), name))
	git(t, up, "init", "-q", "--bare", "-b", "main", origin)
	repo := filepath.Join(parent, name)
	git(t, up, "clone", "-q", origin, repo)
	git(t, repo, "checkout", "-q", "-b", "main")
	write(t, filepath.Join(repo, "a.txt"), "1\n")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-q", "-m", "one")
	git(t, repo, "push", "-q", "-u", "origin", "main")
	return repo, origin
}

// advance pushes a new commit to origin from a throwaway clone.
func advance(t *testing.T, origin, tmp, name string) {
	t.Helper()
	other := filepath.Join(tmp, "other-"+name)
	git(t, tmp, "clone", "-q", origin, other)
	write(t, filepath.Join(other, "b.txt"), "2\n")
	git(t, other, "add", ".")
	git(t, other, "commit", "-q", "-m", "two")
	git(t, other, "push", "-q", "origin", "main")
}

type result struct {
	code           int
	stdout, stderr string
}

func syncScript(t *testing.T, mv string, args ...string) result {
	t.Helper()
	cmd := exec.Command(filepath.Join(mv, "scripts", "sync.sh"), args...)
	cmd.Dir = mv
	cmd.Env = gitEnv()
	var out, errOut strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{code, out.String(), errOut.String()}
}

// workspace scaffolds tmp/ws and returns its miniverse folder.
func workspace(t *testing.T, tmp string) string {
	return miniverse(t, filepath.Join(tmp, "ws"), "ws", "")
}

func TestSyncLogsBranchAndPullsEachSiblingRepository(t *testing.T) {
	tmp := t.TempDir()
	mv := workspace(t, tmp)
	api, apiOrigin := clone(t, filepath.Dir(mv), "api")
	clone(t, filepath.Dir(mv), "web")
	advance(t, apiOrigin, tmp, "api")

	r := syncScript(t, mv)

	if r.code != 0 {
		t.Fatalf("exit %d\n%s", r.code, r.stdout)
	}
	contains(t, r.stdout, "../api  branch=main\n  updated", "../web  branch=main\n  up to date",
		"2 repositories, all up to date")
	if !exists(filepath.Join(api, "b.txt")) {
		t.Error("api not pulled")
	}
}

func TestSyncFindsRepositoriesAtEveryNestedLevelThroughTheCatalog(t *testing.T) {
	tmp := t.TempDir()
	mv := workspace(t, tmp)
	mid := filepath.Join(filepath.Dir(mv), "mid")
	miniverse(t, mid, "mid", "")
	miniverse(t, filepath.Join(mid, "leaf"), "leaf", "")
	clone(t, mid, "svc")
	clone(t, filepath.Join(mid, "leaf"), "deep")

	contains(t, syncScript(t, mv).stdout, "../mid/svc  branch=main", "../mid/leaf/deep  branch=main")
}

func TestSyncMainMovesCleanReposAndSkipsDirtyOnes(t *testing.T) {
	tmp := t.TempDir()
	mv := workspace(t, tmp)
	clean, _ := clone(t, filepath.Dir(mv), "clean")
	dirty, _ := clone(t, filepath.Dir(mv), "dirty")
	for _, repo := range []string{clean, dirty} {
		git(t, repo, "checkout", "-q", "-b", "feature")
	}
	write(t, filepath.Join(dirty, "a.txt"), "uncommitted\n")

	r := syncScript(t, mv, "--main")

	if git(t, clean, "branch", "--show-current") != "main" {
		t.Error("clean repo not moved")
	}
	if git(t, dirty, "branch", "--show-current") != "feature" || read(t, filepath.Join(dirty, "a.txt")) != "uncommitted\n" {
		t.Error("dirty repo touched")
	}
	contains(t, r.stdout, "../clean  branch=feature -> main", "../dirty  branch=feature  skipped: uncommitted changes")
	if r.code != 1 {
		t.Errorf("exit %d", r.code)
	}
}

func TestSyncProblemInOneRepositoryDoesNotStopTheOthers(t *testing.T) {
	tmp := t.TempDir()
	mv := workspace(t, tmp)
	git(t, filepath.Dir(mv), "init", "-q", "-b", "main", filepath.Join(filepath.Dir(mv), "a-broken"))
	clone(t, filepath.Dir(mv), "ok")

	r := syncScript(t, mv)

	contains(t, r.stdout, "../a-broken  branch=main\n  failed:", "../ok  branch=main\n  up to date", "1 need attention")
	if r.code != 1 {
		t.Errorf("exit %d", r.code)
	}
}

func TestSyncDivergedBranchIsNotMerged(t *testing.T) {
	tmp := t.TempDir()
	mv := workspace(t, tmp)
	repo, origin := clone(t, filepath.Dir(mv), "api")
	advance(t, origin, tmp, "api")
	write(t, filepath.Join(repo, "c.txt"), "local\n")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-q", "-m", "local")
	head := git(t, repo, "rev-parse", "HEAD")

	if r := syncScript(t, mv); r.code != 1 {
		t.Errorf("exit %d", r.code)
	}
	if git(t, repo, "rev-parse", "HEAD") != head {
		t.Error("diverged branch merged")
	}
}

func TestSyncUnknownOptionPrintsUsage(t *testing.T) {
	r := syncScript(t, workspace(t, t.TempDir()), "--nope")
	if r.code != 2 {
		t.Errorf("exit %d", r.code)
	}
	contains(t, r.stderr, "usage")
}

func TestSyncWorksWithoutSpacekidFromAnyDirectory(t *testing.T) {
	mv := workspace(t, t.TempDir())
	clone(t, filepath.Dir(mv), "api")

	cmd := exec.Command("sh", filepath.Join(mv, "scripts", "sync.sh"))
	cmd.Dir = "/"
	cmd.Env = gitEnv()
	out, _ := cmd.Output()

	contains(t, string(out), "../api  branch=main")
	entries, _ := os.ReadDir(mv)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".sync.") {
			t.Errorf("leftover %s", e.Name())
		}
	}
}

func TestSyncOutputIsColorfulOnATerminalAndPlainOtherwise(t *testing.T) {
	mv := workspace(t, t.TempDir())
	clone(t, filepath.Dir(mv), "api")

	colored := onTerminal(t, filepath.Join(mv, "scripts", "sync.sh"))
	optedOut := onTerminal(t, filepath.Join(mv, "scripts", "sync.sh"), "NO_COLOR=1")
	piped := syncScript(t, mv).stdout

	contains(t, colored, "\033[", "◆", "✔", "✦", "repository sync")
	lacks(t, colored, "____") // compact mark, not the big logo
	lacks(t, optedOut, "\033[", "◆", "✦")
	lacks(t, piped, "\033[", "✦")
}

// The CLI's scan and sync run the miniverse's own scripts.

func project(t *testing.T, tmp string) string {
	return filepath.Dir(miniverse(t, filepath.Join(tmp, "proj"), "proj", ""))
}

func TestCLIScanRunsTheMiniverseScript(t *testing.T) {
	root := project(t, t.TempDir())
	write(t, filepath.Join(root, "miniverse", "catalog.md"), "stale\n")

	code, out, _ := runCLI(t, "", "scan", "--path", root)

	if code != 0 {
		t.Errorf("exit %d", code)
	}
	lacks(t, read(t, filepath.Join(root, "miniverse", "catalog.md")), "stale")
	contains(t, out, "catalog.md")
}

func TestCLIScanAcceptsTheMiniverseFolder(t *testing.T) {
	root := project(t, t.TempDir())
	if code, _, _ := runCLI(t, "", "scan", "--path", filepath.Join(root, "miniverse")); code != 0 {
		t.Errorf("exit %d", code)
	}
}

func TestCLISyncPullsRepositories(t *testing.T) {
	tmp := t.TempDir()
	root := project(t, tmp)
	repo, origin := clone(t, root, "app")
	advance(t, origin, tmp, "app")

	code, out, _ := runCLI(t, "", "sync", "--path", root)

	if code != 0 || !exists(filepath.Join(repo, "b.txt")) {
		t.Errorf("exit %d\n%s", code, out)
	}
	contains(t, out, "updated")
}

func TestCLISyncMainMovesRepositories(t *testing.T) {
	root := project(t, t.TempDir())
	repo, _ := clone(t, root, "app")
	git(t, repo, "checkout", "-q", "-b", "feature")

	if code, _, _ := runCLI(t, "", "sync", "--main", "--path", root); code != 0 {
		t.Errorf("exit %d", code)
	}
	if git(t, repo, "rev-parse", "--abbrev-ref", "HEAD") != "main" {
		t.Error("not moved to main")
	}
}

func TestCLISyncExitStatusIsTheScripts(t *testing.T) {
	root := project(t, t.TempDir())
	git(t, root, "init", "-q", filepath.Join(root, "norem"))

	if code, _, _ := runCLI(t, "", "sync", "--path", root); code != 1 {
		t.Errorf("exit %d", code)
	}
}

func TestCLIMissingMiniverseOrScriptPointsToInit(t *testing.T) {
	for _, command := range []string{"scan", "sync"} {
		code, _, errOut := runCLI(t, "", command, "--path", t.TempDir())
		if code != 1 {
			t.Errorf("%s without miniverse: exit %d", command, code)
		}
		contains(t, errOut, "spacekid init")

		root := project(t, t.TempDir())
		os.Remove(filepath.Join(root, "miniverse", "scripts", command+".sh"))
		code, _, errOut = runCLI(t, "", command, "--path", root)
		if code != 1 {
			t.Errorf("%s without script: exit %d", command, code)
		}
		contains(t, errOut, "spacekid init")
	}
}
