package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var guides = []string{
	"adrs/AGENTS.md",
	".local/contexts/AGENTS.md",
	".local/artifacts/AGENTS.md",
	".local/specs/AGENTS.md",
	".local/plans/AGENTS.md",
	".local/teams/AGENTS.md",
}

// snapshot maps every file under root (relative, slash-separated) to its content.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		files[filepath.ToSlash(rel)] = read(t, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func statuses(results []FileResult, root string) map[string]string {
	m := map[string]string{}
	for _, r := range results {
		rel, _ := filepath.Rel(root, r.Path)
		m[filepath.ToSlash(rel)] = r.Status
	}
	return m
}

func TestFreshDirectoryCreatesFullMiniverse(t *testing.T) {
	root := t.TempDir()
	for _, r := range mustScaffold(t, root, "") {
		if r.Status != "created" {
			t.Errorf("%s: %s", r.Path, r.Status)
		}
	}
	mv := filepath.Join(root, "miniverse")
	paths := []string{filepath.Join(root, "AGENTS.md")}
	for _, p := range append([]string{"AGENTS.md", ".miniverse", ".gitignore", "scripts/scan.sh", "scripts/sync.sh", "catalog.md",
		"ponytail.md"}, guides...) {
		paths = append(paths, filepath.Join(mv, p))
	}
	for _, p := range paths {
		if info, err := os.Stat(p); err != nil || !info.Mode().IsRegular() {
			t.Errorf("missing %s", p)
		}
	}
}

func TestStructureIsIdenticalForRepoMultiRepoAndEmptyDirectories(t *testing.T) {
	tmp := t.TempDir()
	single := mkdir(t, filepath.Join(tmp, "single", ".git"))
	single = filepath.Dir(single)
	multi := filepath.Join(tmp, "multi")
	mkdir(t, filepath.Join(multi, "api", ".git"))
	mkdir(t, filepath.Join(multi, "web", ".git"))
	empty := mkdir(t, filepath.Join(tmp, "empty"))

	var trees []map[string]string
	for _, dir := range []string{single, multi, empty} {
		mustScaffold(t, dir, "x")
		trees = append(trees, snapshot(t, dir))
	}
	if !reflect.DeepEqual(trees[0], trees[1]) || !reflect.DeepEqual(trees[1], trees[2]) {
		t.Fatalf("trees differ:\n%v\n%v\n%v", trees[0], trees[1], trees[2])
	}
}

func TestNameComesFromPyprojectThenDirectoryThenOverride(t *testing.T) {
	tmp := t.TempDir()
	write(t, filepath.Join(tmp, "pyproject.toml"), "[project]\nname = \"widgets\"\n")
	mustScaffold(t, tmp, "")
	contains(t, read(t, filepath.Join(tmp, "AGENTS.md")), "Agent Guide — widgets")
	if got := read(t, filepath.Join(tmp, "miniverse", ".miniverse")); got != "widgets\n" {
		t.Errorf("marker = %q", got)
	}

	folder := mkdir(t, filepath.Join(tmp, "my-project"))
	mustScaffold(t, folder, "")
	contains(t, read(t, filepath.Join(folder, "AGENTS.md")), "Agent Guide — my-project")

	other := mkdir(t, filepath.Join(tmp, "other"))
	mustScaffold(t, other, "override")
	contains(t, read(t, filepath.Join(other, "miniverse", "AGENTS.md")), "Miniverse — override")
}

func TestRootAgentsIsAShortPointerToTheMiniverse(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	text := read(t, filepath.Join(root, "AGENTS.md"))

	contains(t, text, "miniverse/AGENTS.md", "AGENT TODO")
	lacks(t, text, "{{APP_NAME}}")
	if n := strings.Count(text, "\n"); n >= 40 {
		t.Errorf("%d lines", n)
	}
}

func TestExistingRootAgentsIsLeftUntouched(t *testing.T) {
	root := t.TempDir()
	existing := "# My own AGENTS.md\n\ncustom content\n"
	write(t, filepath.Join(root, "AGENTS.md"), existing)

	if s := statuses(mustScaffold(t, root, ""), root)["AGENTS.md"]; s != "skipped" {
		t.Errorf("status = %s", s)
	}
	if read(t, filepath.Join(root, "AGENTS.md")) != existing {
		t.Error("AGENTS.md changed")
	}
}

func TestInitReplacesTheScriptsAndGuidesItOwns(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	fresh := snapshot(t, root)
	mv := filepath.Join(root, "miniverse")
	owned := append([]string{"AGENTS.md", "scripts/scan.sh", "scripts/sync.sh"}, guides...)
	for _, name := range owned {
		write(t, filepath.Join(mv, name), "old\n")
	}
	if err := os.Chmod(filepath.Join(mv, "scripts", "sync.sh"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := statuses(mustScaffold(t, root, ""), mv)

	for _, name := range owned {
		if got[name] != "updated" {
			t.Errorf("%s: %s", name, got[name])
		}
	}
	if !reflect.DeepEqual(snapshot(t, root), fresh) {
		t.Error("files differ from a fresh init")
	}
	if info, _ := os.Stat(filepath.Join(mv, "scripts", "sync.sh")); info.Mode().Perm() != 0o755 {
		t.Errorf("sync.sh mode %v", info.Mode().Perm())
	}
}

func TestInitKeepsTheFilesTheProjectOwns(t *testing.T) {
	root := t.TempDir()
	mv := filepath.Join(root, "miniverse")
	write(t, filepath.Join(root, "AGENTS.md"), "custom\n")
	write(t, filepath.Join(mv, ".miniverse"), "custom\n")
	write(t, filepath.Join(mv, "catalog.md"), "custom\n")
	write(t, filepath.Join(mv, "ponytail.md"), "custom\n")
	write(t, filepath.Join(mv, ".gitignore"), "custom\n")

	got := statuses(mustScaffold(t, root, ""), root)

	for _, name := range []string{"AGENTS.md", "miniverse/.miniverse", "miniverse/catalog.md", "miniverse/ponytail.md"} {
		if got[name] != "skipped" || read(t, filepath.Join(root, name)) != "custom\n" {
			t.Errorf("%s overwritten", name)
		}
	}
	if got["miniverse/.gitignore"] != "appended" || !strings.HasPrefix(read(t, filepath.Join(mv, ".gitignore")), "custom\n") {
		t.Errorf(".gitignore: %s", got["miniverse/.gitignore"])
	}
}

func TestUpdateKeepsTheMiniverseName(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "My App")
	write(t, filepath.Join(root, "miniverse", "AGENTS.md"), "old\n")

	mustScaffold(t, root, "")

	contains(t, read(t, filepath.Join(root, "miniverse", "AGENTS.md")), "Miniverse — My App")
}

func TestLinksAreNeverWrittenThrough(t *testing.T) {
	tmp := t.TempDir()
	project := filepath.Join(tmp, "project")
	contexts := mkdir(t, filepath.Join(project, "miniverse", ".local", "contexts"))
	outside := filepath.Join(tmp, "outside.txt")
	write(t, outside, "secret\n")
	if err := os.Symlink(filepath.Join(tmp, "missing.txt"), filepath.Join(project, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(contexts, "AGENTS.md")); err != nil {
		t.Fatal(err)
	}

	got := statuses(mustScaffold(t, project, ""), project)

	if got["AGENTS.md"] != "skipped" || got["miniverse/.local/contexts/AGENTS.md"] != "skipped" {
		t.Errorf("statuses: %v", got)
	}
	if exists(filepath.Join(tmp, "missing.txt")) {
		t.Error("wrote through a dangling link")
	}
	if read(t, outside) != "secret\n" {
		t.Error("wrote through a link")
	}
}

func TestScriptsAreExecutable(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	for _, name := range []string{"scan.sh", "sync.sh"} {
		info, err := os.Stat(filepath.Join(root, "miniverse", "scripts", name))
		if err != nil || info.Mode().Perm()&0o111 == 0 {
			t.Errorf("%s not executable", name)
		}
	}
}

func TestSecondRunChangesNothing(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	before := snapshot(t, root)

	for _, r := range mustScaffold(t, root, "") {
		if r.Status != "skipped" {
			t.Errorf("%s: %s", r.Path, r.Status)
		}
	}
	if !reflect.DeepEqual(snapshot(t, root), before) {
		t.Error("second run changed files")
	}
}

func TestCLIInitCreatesMiniverseAndHasNoModeOption(t *testing.T) {
	root := t.TempDir()
	code, out, _ := runCLI(t, "", "init", "--path", root)

	if code != 0 || !exists(filepath.Join(root, "miniverse", "AGENTS.md")) {
		t.Fatalf("init failed: %d", code)
	}
	lacks(t, out, "mode")
}

func TestMiniverseGuidePutsTheFlowFirstAndStatesItsRules(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	text := read(t, filepath.Join(root, "miniverse", "AGENTS.md"))

	flow := strings.Index(text, "## The Flow")
	if flow < 0 || flow > strings.Index(text, "## Map") || flow > strings.Index(text, "## Where Things Go") {
		t.Error("the flow does not come first")
	}
	contains(t, text, "Context (mandatory first step)", "saved as a context", "is an artifact",
		"./scripts/scan.sh", "catalog.md", "before starting any spec and before starting any plan",
		"never search the file tree", "reuse its `.local/contexts/`", "./scripts/sync.sh", "limitations", "decisions",
		"higher-level ADR prevails", "the higher the level, the higher the precedence",
		"is an ADR in `adrs/`", "Never commit anything in `.local/`", "read that folder's")
	contains(t, strings.ToLower(text), "never read the current state of the projects")
	contains(t, text, guides...)
	lacks(t, text, "{{APP_NAME}}")
}

func TestADRRulesKeepEachDecisionShortNumberedAndImmutable(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	contains(t, read(t, filepath.Join(root, "miniverse", "adrs", "AGENTS.md")),
		"One decision per ADR", "Simple and direct", "`NNNN-<kebab-title>.md`", "never reused",
		"Immutable once accepted", "Superseded by NNNN", "Status: Proposed | Accepted | Superseded by NNNN",
		"Date: YYYY-MM-DD", "## Context", "## Decision", "## Consequences", "never\n  to anything in `.local/`")
}

func TestSpecsAndPlansAreDraftsAndNothingIsTraced(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	for _, g := range []string{".local/specs", ".local/plans"} {
		contains(t, read(t, filepath.Join(root, "miniverse", g, "AGENTS.md")), "Working draft", "never committed", "ADR")
	}
	for _, g := range []string{".local/specs", ".local/plans", ".local/contexts", ".local/artifacts"} {
		lacks(t, read(t, filepath.Join(root, "miniverse", g, "AGENTS.md")), "Traceability")
	}
}

func TestGitKeepsADRsAndScaffoldButNothingLocal(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	mv := filepath.Join(root, "miniverse")
	write(t, filepath.Join(mv, ".local", "specs", "login.md"), "draft\n")
	write(t, filepath.Join(mv, "adrs", "0001-use-tokens.md"), "adr\n")
	git(t, root, "init", "-q")

	untracked := git(t, root, "ls-files", "--others", "--exclude-standard")

	contains(t, untracked, "miniverse/adrs/0001-use-tokens.md", "miniverse/adrs/AGENTS.md",
		"miniverse/AGENTS.md", "miniverse/ponytail.md", "miniverse/scripts/scan.sh", "miniverse/.gitignore")
	lacks(t, untracked, ".local")
}

func TestContextRulesRequireSummaryAndDates(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	contains(t, read(t, filepath.Join(root, "miniverse", ".local", "contexts", "AGENTS.md")),
		"Summary:", "Created:", "Updated:", "one line")
}

func TestTeamGuideOrganizesWorkInSeatsWithoutCreatingAgents(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	guide := read(t, filepath.Join(root, "miniverse", ".local", "teams", "AGENTS.md"))
	contains(t, guide, "never creates agents", "ships no seats,\nagents or ready-made teams",
		"Seat", "Occupant", "Pod", "Link", "Memory", "<seat>@<team>",
		"`lead`", "`builder`", "`reviewer`", "`scout`",
		"Strongest reasoning", "Fast and cheap", "exact model",
		"Occupant swap", "A blocked occupant stops and escalates", "Every occupant follows `ponytail.md`",
		"`Verdict: Ship.`", "Nothing is installed", "Seats stay when a loop closes",
		".local/teams/<team>/", "TEAM.md", "seats/<seat>/", "SEAT.md", "memory.md",
		"occupant:", "ponytail:", "https://github.com/mvschwarz/openrig")
	lacks(t, guide, "agents/<member>/AGENTS.md", "reportsTo:", "includes:", "manager:")
}

func TestPonytailRulesAreVendoredAndAlwaysOn(t *testing.T) {
	root := t.TempDir()
	mustScaffold(t, root, "")
	mv := filepath.Join(root, "miniverse")
	contains(t, read(t, filepath.Join(mv, "ponytail.md")),
		"on every task,\nalways", "do not install the upstream skill",
		"## Levels", "## The smallest complete change", "## Review a change", "## Audit a codebase", "## Shortcut debt",
		"Copyright (c) 2026 DietrichGebert", "MIT License")

	guide := read(t, filepath.Join(mv, "AGENTS.md"))
	if strings.Index(guide, "## Always On: Ponytail") > strings.Index(guide, "## The Flow") {
		t.Error("ponytail does not come before the flow")
	}
	contains(t, guide, "Never work on any task without following `ponytail.md`.")
	contains(t, read(t, filepath.Join(root, "AGENTS.md")), "miniverse/ponytail.md")
}

func TestExistingPonytailRulesAreNeverOverwritten(t *testing.T) {
	root := t.TempDir()
	mv := filepath.Join(root, "miniverse")
	write(t, filepath.Join(mv, "ponytail.md"), "tailored\n")

	if s := statuses(mustScaffold(t, root, ""), mv)["ponytail.md"]; s != "skipped" {
		t.Errorf("status = %s", s)
	}
	if read(t, filepath.Join(mv, "ponytail.md")) != "tailored\n" {
		t.Error("ponytail.md overwritten")
	}
}

func TestLinkedFoldersNeverLeadWritesOutside(t *testing.T) {
	tmp := t.TempDir()
	project := mkdir(t, filepath.Join(tmp, "project"))
	outside := mkdir(t, filepath.Join(tmp, "outside"))
	if err := os.Symlink(outside, filepath.Join(project, "miniverse")); err != nil {
		t.Fatal(err)
	}

	code, _, errOut := runCLI(t, "", "init", "--path", project)

	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Errorf("wrote outside the project: %v", entries)
	}
	if code != 1 {
		t.Errorf("exit %d", code)
	}
	contains(t, errOut, "spacekid:")
}
