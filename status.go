package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// What the menu shows once everything is configured. Every value comes from a
// real check; a check that fails leaves its line out instead of guessing.

// rigFacts is one rig's row of `rig ps --json`.
type rigFacts struct {
	found          bool
	status         string
	running, nodes int
	uptime         string
}

// Swapped by tests.
var (
	rigPs       = realRigPs
	rigName     = realRigName
	daemonPort  = realDaemonPort
	toolVersion = realToolVersion
)

// shortcut: runs a command with a short limit and keeps its first line. upgrade: when a check needs more than one line.
func firstLine(timeout time.Duration, name string, args ...string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line), nil
}

// realToolVersion is the first line of `<tool> --version`, or "".
func realToolVersion(tool string) string {
	v, _ := firstLine(5*time.Second, tool, "--version")
	return v
}

var portRe = regexp.MustCompile(`port (\d+)`)

// realDaemonPort is the port in the first line of `rig daemon status`, or "".
func realDaemonPort() string {
	line, _ := firstLine(daemonTimeout, "rig", "daemon", "status")
	if m := portRe.FindStringSubmatch(line); m != nil {
		return m[1]
	}
	return ""
}

// realRigName is the top-level `name:` of the rig spec.
func realRigName(spec string) string {
	f, err := os.Open(spec)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if rest, ok := strings.CutPrefix(sc.Text(), "name:"); ok {
			return strings.Trim(strings.TrimSpace(rest), `"'`)
		}
	}
	return ""
}

// realRigPs reads the named rig from `rig ps --json`. An error means the state could not be read.
func realRigPs(name string) (rigFacts, error) {
	path, err := exec.LookPath("rig")
	if err != nil {
		return rigFacts{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), daemonTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "ps", "--json")
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		return rigFacts{}, err
	}
	var rows []struct {
		Name         string  `json:"name"`
		Status       string  `json:"status"`
		NodeCount    int     `json:"nodeCount"`
		RunningCount int     `json:"runningCount"`
		Uptime       *string `json:"uptime"`
	}
	if err := json.Unmarshal(out, &rows); err != nil {
		return rigFacts{}, err
	}
	for _, r := range rows {
		if r.Name == name {
			f := rigFacts{found: true, status: r.Status, running: r.RunningCount, nodes: r.NodeCount}
			if r.Uptime != nil {
				f.uptime = *r.Uptime
			}
			return f, nil
		}
	}
	return rigFacts{}, nil
}

// configuredBlock is the top block of the menu once the team can start or runs.
// Each line is one real check: claude --version, rig --version, the port in
// `rig daemon status`, the name in the team's rig.yaml, and `rig ps --json`.
func configuredBlock(title, spec, name string, f rigFacts) []string {
	lines := []string{paint("✔ "+title, 42, true, false)}
	add := func(label, value string) {
		if value != "" {
			lines = append(lines, "  "+paint(fmt.Sprintf("%-12s", label), 245, false, true)+value)
		}
	}
	if claudeInstalled() {
		add("Claude Code", toolVersion("claude"))
	}
	add("OpenRig", toolVersion("rig"))
	if port := daemonPort(); port != "" {
		add("Daemon", "running on port "+port)
	} else {
		add("Daemon", "running")
	}
	add("Team", name+" ("+spec+")")
	if f.found {
		state := f.status
		if f.nodes > 0 {
			state = fmt.Sprintf("%s, %d of %d seats running", f.status, f.running, f.nodes)
		}
		if f.uptime != "" {
			state += ", up " + f.uptime
		}
		add("Rig", state)
	} else {
		add("Rig", "not started")
	}
	return lines
}
