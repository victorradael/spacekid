package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// miniverse scaffolds dir with name and returns its miniverse folder, renamed to folder if given.
func miniverse(t *testing.T, dir, name, folder string) string {
	t.Helper()
	mkdir(t, dir)
	mustScaffold(t, dir, name)
	mv := filepath.Join(dir, "miniverse")
	if folder != "" {
		renamed := filepath.Join(dir, folder)
		if err := os.Rename(mv, renamed); err != nil {
			t.Fatal(err)
		}
		mv = renamed
	}
	return mv
}

// scan runs mv's scan.sh and returns the catalog.
func scan(t *testing.T, mv string) string {
	t.Helper()
	cmd := exec.Command(filepath.Join(mv, "scripts", "scan.sh"))
	cmd.Dir = mv
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("scan.sh: %v\n%s", err, out)
	}
	return read(t, filepath.Join(mv, "catalog.md"))
}

// nested returns the tree lines of the catalog's nested miniverses.
func nested(catalog string) []string {
	_, after, _ := strings.Cut(catalog, "## Nested miniverses")
	var lines []string
	for _, ln := range strings.Split(after, "\n") {
		if strings.HasPrefix(strings.TrimLeft(ln, " "), "- `../") {
			lines = append(lines, ln)
		}
	}
	return lines
}

func nestedSection(catalog string) string {
	_, after, _ := strings.Cut(catalog, "## Nested miniverses")
	return after
}

func TestFreshMiniverseCatalogIsAlreadyCurrent(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "solo")
	mv := filepath.Join(root, "miniverse")
	before := read(t, filepath.Join(mv, "catalog.md"))

	if scan(t, mv) != before {
		t.Error("catalog changed")
	}
	contains(t, before, "## Nested miniverses\n\nnone")
}

func TestSingleRepositoryIsDeclaredASingleProject(t *testing.T) {
	root := t.TempDir()
	mkdir(t, filepath.Join(root, ".git"))
	top := miniverse(t, root, "solo", "")

	contains(t, scan(t, top), "## Projects\n\nSingle project: this miniverse belongs only to `solo` (`..`).")
}

func TestOneRepositoryBelowIsTheSingleProject(t *testing.T) {
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "api", ".git"))
	mkdir(t, filepath.Join(root, "docs"))
	top := miniverse(t, root, "top", "")

	contains(t, scan(t, top), "belongs only to `../api`.")
}

func TestSeveralRepositoriesAreCatalogedAsProjects(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"web", "api"} {
		write(t, filepath.Join(root, name, ".git"), "gitdir: elsewhere\n")
	}
	mkdir(t, filepath.Join(root, "notes"))
	top := miniverse(t, root, "top", "")

	catalog := scan(t, top)

	contains(t, catalog, "side by side", "- `../api`\n- `../web`\n")
	lacks(t, catalog, "notes", "Single project")
	if n := nested(catalog); len(n) != 0 {
		t.Errorf("nested = %v", n)
	}
}

func TestProjectsAreNotMistakenForNestedMiniverses(t *testing.T) {
	root := t.TempDir()
	mkdir(t, filepath.Join(root, "web", ".git"))
	mkdir(t, filepath.Join(root, "api", ".git"))
	top := miniverse(t, root, "top", "")

	catalog := scan(t, top)

	if strings.Index(catalog, "## Projects") > strings.Index(catalog, "## Nested miniverses") {
		t.Error("projects after nested miniverses")
	}
	contains(t, catalog, "## Nested miniverses\n\nnone")
}

func TestNestedMiniverseFoundByMarkerEvenIfFolderIsRenamed(t *testing.T) {
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	miniverse(t, filepath.Join(root, "backend"), "backend", "knowledge-base")

	contains(t, scan(t, top), "- `../backend/knowledge-base` — backend\n")
}

func TestUnmarkedFolderNamedMiniverseIsNotAMiniverse(t *testing.T) {
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	mkdir(t, filepath.Join(root, "x", "miniverse"))

	contains(t, scan(t, top), "## Nested miniverses\n\nnone")
}

func TestCatalogHoldsOnlyPathsNeverContextsSpecsOrAncestors(t *testing.T) {
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	api := miniverse(t, filepath.Join(root, "api"), "api", "")
	write(t, filepath.Join(api, ".local", "contexts", "auth.md"),
		"# Auth\n\nSummary: how tokens work\nCreated: 2026-01-01\nUpdated: 2026-02-02\n")
	write(t, filepath.Join(api, ".local", "specs", "login.md"),
		"# Login\n\nStatus: Approved\nCreated: 2026-03-03\nUpdated: 2026-04-04\n")
	write(t, filepath.Join(top, ".local", "contexts", "own.md"),
		"# Own\n\nSummary: top knowledge\nCreated: 2026-01-01\nUpdated: 2026-02-02\n")

	catalog := scan(t, top)
	apiCatalog := scan(t, api)

	contains(t, catalog, "- `../api/miniverse` — api")
	lacks(t, nestedSection(catalog), "auth", "login", "how tokens work", "Approved", "own", "created", "Level", "Ancestors")
	lacks(t, nestedSection(apiCatalog), "top")
	contains(t, apiCatalog, "## Nested miniverses\n\nnone")
}

func TestHierarchyIsAnIndentedTreeOfPaths(t *testing.T) {
	//  top ── mid ── leaf
	//     └── side
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	mid := miniverse(t, filepath.Join(root, "mid"), "mid", "")
	miniverse(t, filepath.Join(root, "mid", "leaf"), "leaf", "")
	miniverse(t, filepath.Join(root, "side"), "side", "")

	want := []string{
		"- `../mid/miniverse` — mid",
		"  - `../mid/leaf/miniverse` — leaf",
		"- `../side/miniverse` — side",
	}
	if got := nested(scan(t, top)); !reflect.DeepEqual(got, want) {
		t.Errorf("top tree = %q", got)
	}
	if got := nested(scan(t, mid)); !reflect.DeepEqual(got, []string{"- `../leaf/miniverse` — leaf"}) {
		t.Errorf("mid tree = %q", got)
	}
}

func TestCatalogPathsResolveFromTheMiniverseFolder(t *testing.T) {
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	a := miniverse(t, filepath.Join(root, "a"), "a", "")
	miniverse(t, filepath.Join(root, "a", "b"), "b", "")

	for _, origin := range []string{top, a} {
		lines := nested(scan(t, origin))
		if len(lines) == 0 {
			t.Fatalf("no paths from %s", origin)
		}
		for _, ln := range lines {
			rel := strings.Split(ln, "`")[1]
			if !exists(filepath.Join(origin, rel, "AGENTS.md")) {
				t.Errorf("%s from %s", rel, origin)
			}
		}
	}
}

func TestIgnoredDirectoriesArePruned(t *testing.T) {
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	for _, ignored := range []string{".git", "node_modules", ".venv", "venv", "dist", "build", "target", "__pycache__"} {
		miniverse(t, filepath.Join(root, ignored, "pkg"), "hidden", "")
	}

	contains(t, scan(t, top), "## Nested miniverses\n\nnone")
}

func TestSecondScanIsByteIdentical(t *testing.T) {
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	miniverse(t, filepath.Join(root, "a"), "a", "")
	miniverse(t, filepath.Join(root, "a", "b"), "b", "")

	first := scan(t, top)
	cmd := exec.Command(filepath.Join(top, "scripts", "scan.sh"))
	cmd.Dir = top
	out, _ := cmd.Output()

	if read(t, filepath.Join(top, "catalog.md")) != first {
		t.Error("catalog changed")
	}
	contains(t, string(out), "unchanged")
	entries, _ := os.ReadDir(top)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".scan.") {
			t.Errorf("leftover %s", e.Name())
		}
	}
}

func TestScanWorksWithoutSpacekidFromAnyDirectory(t *testing.T) {
	root := t.TempDir()
	top := miniverse(t, root, "top", "")
	miniverse(t, filepath.Join(root, "a"), "a", "")

	cmd := exec.Command("sh", filepath.Join(top, "scripts", "scan.sh"))
	cmd.Dir = "/"
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	contains(t, read(t, filepath.Join(top, "catalog.md")), "`../a/miniverse` — a")
}

func TestScanOutputIsColorfulOnATerminalAndPlainOtherwise(t *testing.T) {
	mv := miniverse(t, t.TempDir(), "ws", "")

	colored := onTerminal(t, filepath.Join(mv, "scripts", "scan.sh"))
	optedOut := onTerminal(t, filepath.Join(mv, "scripts", "scan.sh"), "NO_COLOR=1")
	piped, _ := exec.Command(filepath.Join(mv, "scripts", "scan.sh")).Output()

	contains(t, colored, "\033[", "catalog.md unchanged", "✦")
	lacks(t, colored, "____")
	lacks(t, optedOut, "\033[")
	if string(piped) != "catalog.md unchanged\n" {
		t.Errorf("piped = %q", piped)
	}
}
