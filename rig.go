package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// rigStatus returns the rig spec to start and what is missing before it can
// start; swapped by tests.
var rigStatus = realRigStatus

func realRigStatus() (spec string, missing []string) {
	if !rigInstalled() {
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

// rigInstalled says whether the rig command is on the PATH; swapped by tests.
var rigInstalled = func() bool { _, err := exec.LookPath("rig"); return err == nil }

// daemonTimeout bounds `rig daemon status`; swapped by tests.
var daemonTimeout = 10 * time.Second

type daemonState int

const (
	daemonUnconfirmed daemonState = iota // no answer, or one that is not understood
	daemonStopped
	daemonUp
)

// daemonProbe asks OpenRig about its daemon; swapped by tests.
var daemonProbe = realDaemonProbe

func daemonRunning() bool { return daemonProbe() == daemonUp }

// shortcut: reads the first line of `rig daemon status` (stdout and stderr), because it has no machine-readable form. Only "Daemon running" counts as up and only "Daemon stopped" as stopped; no answer in time or any other wording is unconfirmed, and unconfirmed never starts the rig, since `rig up` would start the daemon and its kernel. upgrade: use a JSON status or the daemon's health endpoint when rig offers one, or if the wording changes.
func realDaemonProbe() daemonState {
	path, err := exec.LookPath("rig")
	if err != nil {
		return daemonUnconfirmed
	}
	ctx, cancel := context.WithTimeout(context.Background(), daemonTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "daemon", "status")
	cmd.WaitDelay = time.Second // a child holding the pipe must not outlast the timeout
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil || err != nil {
		return daemonUnconfirmed
	}
	// Stopped prints "Daemon stopped" and exits 0, so the text decides.
	line, _, _ := strings.Cut(string(out), "\n")
	switch {
	case strings.HasPrefix(line, "Daemon running") && !strings.Contains(line, "UNHEALTHY"):
		return daemonUp
	case strings.HasPrefix(line, "Daemon stopped"):
		return daemonStopped
	}
	return daemonUnconfirmed
}

// nextStep is the one setup step the menu offers. Each step needs the one
// before it: Claude, OpenRig, the team, the daemon, the start, and once the rig
// runs, stopping it. Only the first unmet step is shown, and once everything is
// set up no configuration step is shown at all. Creating the team is an agent
// prompt and needs no daemon; only starting the rig does. When no step can be
// offered, hint says what is missing instead. head is the block shown above the
// menu when the team is set up.
func nextStep() (label, action, hint string, head []string) {
	claude := claudeInstalled()
	if !rigInstalled() {
		if claude {
			return "Install and configure OpenRig with Claude", "openrig", "", nil
		}
		return "", "", "Setting up OpenRig needs Claude Code (the claude command), which is not installed.", nil
	}
	spec, missing := rigStatus()
	switch {
	case len(missing) == 0 && !daemonRunning():
		return "Start the OpenRig daemon (rig daemon start)", "daemon", "", nil
	case len(missing) == 0:
		name := rigName(spec)
		facts, err := rigPs(name)
		switch {
		case name == "" || err != nil:
			return "", "", "Could not read the state of the rig. Check with: rig ps", nil
		case facts.found && facts.status == "running":
			return "Stop the team (rig down)", "down", "", configuredBlock("Everything is configured and the rig is running", spec, name, facts)
		}
		return "Start the rig (OpenRig)", "rig", "", configuredBlock("Everything is configured; the rig is not running", spec, name, facts)
	case !claude && spec == "":
		return "", "", "Creating the team needs Claude Code (the claude command), which is not installed.", nil
	case !claude:
		return "", "", "To start the rig: " + strings.Join(missing, "; ") + ".", nil
	case spec == "":
		return "Create the team with Claude", "openrig", "", nil
	}
	return "Finish setting up OpenRig with Claude", "openrig", "", nil
}

// down stops the team's rig after an explicit yes; anything else, or no answer, stops nothing.
func (c *cli) down(read func(prompt string) (string, error)) int {
	spec, missing := rigStatus()
	name := rigName(spec)
	if len(missing) > 0 || name == "" {
		fmt.Fprintln(c.stderr, "spacekid: down: no configured team to stop.")
		return 1
	}
	c.println("This stops every agent in the rig '" + name + "': their sessions end and work in progress stops with them.")
	line, err := read("This shuts the team down; confirm? [y/N] ")
	if answer := strings.ToLower(strings.TrimSpace(line)); err != nil || (answer != "y" && answer != "yes") {
		c.println("Nothing was stopped.")
		return 0
	}
	path, err := exec.LookPath("rig")
	if err != nil {
		return c.fail(err)
	}
	return c.handOver(path, "down", name)
}

// daemon starts the OpenRig daemon; it runs nothing else.
func (c *cli) daemon() int {
	path, err := exec.LookPath("rig")
	if err != nil {
		return c.fail(err)
	}
	return c.handOver(path, "daemon", "start")
}

// rigReady says the rig can start: the tools and the team are there and the daemon is up.
func rigReady() bool { _, missing := rigStatus(); return len(missing) == 0 && daemonRunning() }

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
	switch daemonProbe() {
	case daemonStopped:
		fmt.Fprintln(c.stderr, "spacekid: rig: Start the daemon first: rig daemon start")
		return 1
	case daemonUnconfirmed:
		fmt.Fprintln(c.stderr, "spacekid: rig: Could not confirm the daemon is running. Check with: rig daemon status")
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
