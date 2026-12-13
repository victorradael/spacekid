package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSupportsColor(t *testing.T) {
	tty(t)
	if !supportsColor() {
		t.Error("no color on a terminal")
	}
	t.Setenv("NO_COLOR", "1")
	if supportsColor() {
		t.Error("NO_COLOR ignored")
	}
	os.Unsetenv("NO_COLOR")
	t.Setenv("TERM", "dumb")
	if supportsColor() {
		t.Error("color on a dumb terminal")
	}
	t.Setenv("TERM", "xterm-256color")
	stdoutIsTTY = func() bool { return false }
	if supportsColor() {
		t.Error("color when not a terminal")
	}
}

func TestPaintIsIdentityWithoutColor(t *testing.T) {
	if paint("hello", 42, true, false) != "hello" {
		t.Error("painted without color")
	}
	if got := statusLine("created", "AGENTS.md"); got != "✔ created AGENTS.md" {
		t.Errorf("status line = %q", got)
	}
	tty(t)
	if !strings.HasPrefix(paint("hi", 42, false, false), "\033[") {
		t.Error("no codes with color")
	}
}

func TestNoArgsNonInteractivePrintsHelp(t *testing.T) {
	code, out, _ := runCLI(t, "")
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	contains(t, out, "Usage:", "spacekid <command>")
	lacks(t, out, "\033[")
}

func TestPipedInitOutputIsPlain(t *testing.T) {
	_, out, _ := runCLI(t, "", "init", "--path", t.TempDir())
	contains(t, out, "created: AGENTS.md", "created: miniverse/AGENTS.md")
	lacks(t, out, "\033[", "mode")
}

func TestMenuRejectsInvalidInputThenAcceptsValid(t *testing.T) {
	answers := []string{"9", "nope", "1"}
	var output []string
	choice := chooseFromMenu(func(string) (string, error) {
		a := answers[0]
		answers = answers[1:]
		return a, nil
	}, func(s string) { output = append(output, s) })

	if choice != "init" {
		t.Errorf("choice = %s", choice)
	}
	if n := strings.Count(strings.Join(output, "\n"), "Invalid choice"); n != 2 {
		t.Errorf("%d invalid-choice messages", n)
	}
}

func TestMenuTreatsEOFAsQuit(t *testing.T) {
	choice := chooseFromMenu(func(string) (string, error) { return "", io.EOF }, func(string) {})
	if choice != "quit" {
		t.Errorf("choice = %s", choice)
	}
}

func interactive(t *testing.T) {
	set(t, &stdinIsTTY, func() bool { return true })
	tty(t)
}

func TestInteractiveMenuRunsInit(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	interactive(t)

	code, out, _ := runCLI(t, "1\n")

	if code != 0 || !exists(filepath.Join(dir, "AGENTS.md")) || !exists(filepath.Join(dir, "miniverse", "AGENTS.md")) {
		t.Fatalf("menu init failed: %d", code)
	}
	contains(t, out, "created", "AGENTS.md")
}

func TestInteractiveMenuAboutAndQuit(t *testing.T) {
	interactive(t)
	code, out, _ := runCLI(t, "4\n")
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	contains(t, out, "SpaceKid creates a miniverse")

	if code, _, _ := runCLI(t, "5\n"); code != 0 {
		t.Errorf("exit %d", code)
	}
	if code, _, _ := runCLI(t, ""); code != 0 {
		t.Errorf("EOF exit %d", code)
	}
}

func TestHelpShowsBannerWithColor(t *testing.T) {
	tty(t)
	code, out, _ := runCLI(t, "", "--help")
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	contains(t, out, "\033[", "Usage:")
}

func TestHelpHasNoBannerWithoutColor(t *testing.T) {
	_, out, _ := runCLI(t, "", "init", "--help")
	lacks(t, out, "\033[", "|_")
	contains(t, out, "--path PATH", "--name NAME")
}

func TestBigLogoOnlyOnTheMainCommand(t *testing.T) {
	tty(t)
	_, mainHelp, _ := runCLI(t, "", "--help")
	_, initHelp, _ := runCLI(t, "", "init", "--help")
	_, initRun, _ := runCLI(t, "", "init", "--path", t.TempDir())
	set(t, &stdinIsTTY, func() bool { return true })
	t.Chdir(t.TempDir())
	_, menuScan, _ := runCLI(t, "2\n")

	contains(t, mainHelp, "|_")
	contains(t, menuScan, "|_")
	if n := strings.Count(menuScan, "a minimalist spec kit"); n != 1 {
		t.Errorf("banner shown %d times", n)
	}
	for _, compact := range []string{initHelp, initRun} {
		lacks(t, compact, "|_")
		contains(t, compact, "✦")
	}
}

func TestVersionFlagReportsTheVersion(t *testing.T) {
	set(t, &version, "1.2.3")
	for _, flag := range []string{"--version", "-version", "version"} {
		code, out, _ := runCLI(t, "", flag)
		if code != 0 || out != "spacekid 1.2.3\n" {
			t.Errorf("%s: %d %q", flag, code, out)
		}
	}
}

func TestBadArgumentsSayWhatToTypeNext(t *testing.T) {
	cases := []struct {
		args []string
		want []string
	}{
		{[]string{"bogus"}, []string{`unknown command "bogus"`, "init, scan, sync", "spacekid --help"}},
		{[]string{"help", "bogus"}, []string{`unknown command "bogus"`}},
		{[]string{"init", "--nope"}, []string{"unknown option --nope", "spacekid init --help"}},
		{[]string{"init", "--path"}, []string{"missing value for option --path"}},
		{[]string{"scan", "extra"}, []string{`unexpected argument "extra"`, "spacekid scan --help"}},
	}
	for _, tc := range cases {
		code, out, errOut := runCLI(t, "", tc.args...)
		if code != 2 || out != "" {
			t.Errorf("%v: exit %d, stdout %q", tc.args, code, out)
		}
		contains(t, errOut, tc.want...)
		lacks(t, errOut, "Usage:")
	}
}

func TestHelpCommandShowsCommandHelp(t *testing.T) {
	_, mainHelp, _ := runCLI(t, "", "help")
	contains(t, mainHelp, "Commands:", "Examples:", "spacekid help init", "#install-update-and-uninstall")
	for _, args := range [][]string{{"help", "help"}, {"help", "-h"}, {"help", "version"}} {
		code, out, _ := runCLI(t, "", args...)
		if code != 0 || !strings.Contains(out, "Usage:") {
			t.Errorf("%v: exit %d, %q", args, code, out)
		}
	}
	for cmd, option := range map[string]string{"init": "--name NAME", "scan": "--path PATH", "sync": "--main"} {
		code, out, _ := runCLI(t, "", "help", cmd)
		_, flagOut, _ := runCLI(t, "", cmd, "--help")
		if code != 0 || out != flagOut {
			t.Errorf("help %s: exit %d, differs from %s --help", cmd, code, cmd)
		}
		contains(t, out, "spacekid "+cmd, option)
	}
}

func TestInitReportsWriteErrors(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	root := t.TempDir()
	if err := os.Chmod(root, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(root, 0o700) })

	code, _, errOut := runCLI(t, "", "init", "--path", root)

	if code != 1 {
		t.Errorf("exit %d", code)
	}
	contains(t, errOut, "spacekid:", "permission denied")
}

func TestDevNullIsNotATerminal(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if isTerminal(f) {
		t.Error("/dev/null taken for a terminal: redirected runs would open the menu")
	}
}
