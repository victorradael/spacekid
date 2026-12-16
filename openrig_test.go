package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeClaude puts a `claude` on PATH that records its first argument and exits with status.
func fakeClaude(t *testing.T, status string) string {
	t.Helper()
	dir := t.TempDir()
	record := filepath.Join(dir, "arg")
	write(t, filepath.Join(dir, "claude"), "#!/bin/sh\nprintf %s \"$1\" > "+record+"\nexit "+status+"\n")
	if err := os.Chmod(filepath.Join(dir, "claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return record
}

func TestPromptPrintsTheTeamAndOpenRigPrompts(t *testing.T) {
	code, team, _ := runCLI(t, "", "prompt", "team")
	if code != 0 {
		t.Fatalf("exit %d", code)
	}
	contains(t, team, "miniverse/.local/teams/AGENTS.md", "fewest seats", "never\n   replace its seats")

	_, openrig, _ := runCLI(t, "", "prompt", "openrig")
	contains(t, openrig, "spacekid prompt team", "sort -V", "docs/reference/rig-spec.md", "only after I say yes", "install.sh", "--dry-run", "spacekid rig", "rig.yaml")
}

func TestPromptRejectsAnUnknownName(t *testing.T) {
	for _, args := range [][]string{{"prompt"}, {"prompt", "nope"}, {"prompt", "team", "openrig"}} {
		if code, out, _ := runCLI(t, "", args...); code != 2 || out != "" {
			t.Errorf("%v: exit %d, output %q", args, code, out)
		}
	}
}

func TestOpenRigStartsClaudeWithThePrompt(t *testing.T) {
	record := fakeClaude(t, "0")
	if code, _, errOut := runCLI(t, "", "openrig"); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if got := read(t, record); got != loadTemplate("prompt_openrig.md") {
		t.Errorf("claude got %q", got)
	}
}

func TestOpenRigPassesClaudeExitStatus(t *testing.T) {
	fakeClaude(t, "3")
	if code, _, _ := runCLI(t, "", "openrig"); code != 3 {
		t.Errorf("exit %d", code)
	}
}

func TestOpenRigWithoutClaudeStartsNothing(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	code, _, errOut := runCLI(t, "", "openrig")
	if code != 1 {
		t.Errorf("exit %d", code)
	}
	contains(t, errOut, "Claude Code", "spacekid prompt openrig")
}

func TestMenuListsOpenRigOnlyWithClaude(t *testing.T) {
	without := renderMenu()
	lacks(t, without, "OpenRig")

	set(t, &claudeInstalled, func() bool { return true })
	with := renderMenu()
	contains(t, with, "4) Configure OpenRig with Claude", "7) About SpaceKid", "8) Quit")
	if got := chooseFromMenu(func(string) (string, error) { return "4", nil }, func(string) {}); got != "openrig" {
		t.Errorf("choice = %s", got)
	}
	if !strings.Contains(without, "6) About SpaceKid") {
		t.Errorf("numbers shifted without Claude:\n%s", without)
	}
}

// ready makes the rig look startable, with a fake `rig` that records its arguments.
func ready(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	record := filepath.Join(dir, "args")
	write(t, filepath.Join(dir, "rig"), "#!/bin/sh\necho \"$@\" > "+record+"\nexit 0\n")
	if err := os.Chmod(filepath.Join(dir, "rig"), 0o755); err != nil {
		t.Fatal(err)
	}
	set(t, &rigStatus, func() (string, []string) { return "miniverse/.local/teams/t/rig.yaml", nil })
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return record
}

func TestRigIsHiddenUnlessItCanRun(t *testing.T) {
	lacks(t, renderMenu(), "rig")
	lacks(t, mainHelp(), "  rig ")
	_, _, errOut := runCLI(t, "", "bogus")
	lacks(t, errOut, ", rig,")

	ready(t)
	contains(t, renderMenu(), "Start the rig (OpenRig)")
	contains(t, mainHelp(), "  rig       Start this miniverse's team")
	_, _, errOut = runCLI(t, "", "bogus")
	contains(t, errOut, ", rig,")
}

func TestRigRefusalNamesEachMissingItem(t *testing.T) {
	set(t, &rigStatus, func() (string, []string) { return "", []string{"tmux is not installed", "no configured team"} })
	code, out, errOut := runCLI(t, "", "rig")
	if code != 1 || out != "" {
		t.Errorf("exit %d, output %q", code, out)
	}
	contains(t, errOut, "tmux is not installed", "no configured team", "spacekid openrig")
}

func TestRigStartsTheTeamFromItsSpec(t *testing.T) {
	record := ready(t)
	if code, _, errOut := runCLI(t, "", "rig"); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	got := strings.TrimSpace(read(t, record))
	if !strings.HasPrefix(got, "up /") || !strings.HasSuffix(got, "miniverse/.local/teams/t/rig.yaml --cwd .") {
		t.Errorf("rig got %q", got)
	}
}

func TestRigStatusNeedsToolsAndAConfiguredTeam(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("PATH", t.TempDir())
	set(t, &rigStatus, realRigStatus)
	_, missing := rigStatus()
	if len(missing) != 3 {
		t.Fatalf("missing = %v", missing)
	}
	write(t, filepath.Join("miniverse", ".local", "teams", "t", "rig.yaml"), "")
	if _, missing = rigStatus(); len(missing) != 3 {
		t.Errorf("rig.yaml without TEAM.md counted as configured: %v", missing)
	}
	write(t, filepath.Join("miniverse", ".local", "teams", "t", "TEAM.md"), "")
	if spec, missing := rigStatus(); len(missing) != 2 || !strings.HasSuffix(spec, "t/rig.yaml") {
		t.Errorf("spec %q, missing %v", spec, missing)
	}
}
