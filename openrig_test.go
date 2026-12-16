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
	contains(t, openrig, "spacekid prompt team", "sort -V", "docs/reference/rig-spec.md", "only after I say yes")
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
