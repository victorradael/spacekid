package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// rigStatus returns the rig spec to start and what is missing before it can
// start; swapped by tests.
var rigStatus = realRigStatus

func realRigStatus() (spec string, missing []string) {
	if _, err := exec.LookPath("rig"); err != nil {
		missing = append(missing, "OpenRig (the rig command) is not installed")
	}
	if _, err := exec.LookPath("tmux"); err != nil {
		missing = append(missing, "tmux is not installed")
	}
	// shortcut: with several teams it takes the first by name, upgrade when a miniverse keeps more than one configured team
	specs, _ := filepath.Glob(filepath.Join("miniverse", ".local", "teams", "*", "rig.yaml"))
	for _, s := range specs {
		if _, err := os.Stat(filepath.Join(filepath.Dir(s), "TEAM.md")); err == nil {
			spec = s
			break
		}
	}
	if spec == "" {
		missing = append(missing, "no configured team (needs miniverse/.local/teams/<team>/TEAM.md and rig.yaml)")
	}
	return spec, missing
}

func rigReady() bool { _, missing := rigStatus(); return len(missing) == 0 }

// rig starts the miniverse's team with OpenRig. It runs nothing else and installs nothing.
func (c *cli) rig() int {
	spec, missing := rigStatus()
	if len(missing) > 0 {
		for _, m := range missing {
			fmt.Fprintf(c.stderr, "spacekid: rig: %s.\n", m)
		}
		fmt.Fprintln(c.stderr, "Run `spacekid openrig` to set up what is missing with your agent.")
		return 1
	}
	abs, err := filepath.Abs(spec)
	if err != nil {
		return c.fail(err)
	}
	path, err := exec.LookPath("rig")
	if err != nil {
		return c.fail(err)
	}
	return c.handOver(path, "up", abs, "--cwd", ".")
}

// handOver gives the terminal to an external program and returns its exit status.
func (c *cli) handOver(path string, args ...string) int {
	cmd := exec.Command(path, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, c.stdout, c.stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode()
		}
		return c.fail(err)
	}
	return 0
}

// mainHelp is the main usage, listing `rig` only where it can run.
func mainHelp() string {
	if !rigReady() {
		return mainUsage
	}
	const after = "(needs Claude Code).\n"
	return strings.Replace(mainUsage, after, after+"  rig       Start this miniverse's team in OpenRig.\n", 1)
}
