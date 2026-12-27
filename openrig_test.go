package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	lacks(t, without, "Install and configure")

	set(t, &claudeInstalled, func() bool { return true })
	with := renderMenu()
	contains(t, with, "4) Install and configure OpenRig with Claude", "7) About SpaceKid", "8) Quit")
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
	set(t, &rigInstalled, func() bool { return true })
	setDaemon(t, true)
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

// TestMenuShowsOnlyTheNextSetupStep walks the setup chain: Claude, OpenRig, the
// daemon, the team, the start. Exactly one step shows, never two together.
func TestMenuShowsOnlyTheNextSetupStep(t *testing.T) {
	steps := []string{"Install and configure OpenRig", "rig daemon start", "Create the team", "Finish setting up", "Start the rig"}
	cases := []struct {
		name                  string
		claude, rigIn, daemon bool
		spec                  string
		missing               []string
		want                  string // "" = no setup step
	}{
		{"nothing installed", false, false, false, "", []string{"x"}, ""},
		{"claude only", true, false, false, "", []string{"x"}, "Install and configure OpenRig"},
		{"openrig, no team, daemon stopped", true, true, false, "", []string{"no configured team"}, "Create the team"},
		{"openrig, no team, daemon up", true, true, true, "", []string{"no configured team"}, "Create the team"},
		{"openrig, no team, no claude", false, true, true, "", []string{"no configured team"}, ""},
		{"team ready but tmux missing", true, true, false, "t/rig.yaml", []string{"tmux is not installed"}, "Finish setting up"},
		{"team ready, no tmux, no claude", false, true, true, "t/rig.yaml", []string{"tmux is not installed"}, ""},
		{"team ready, daemon stopped", true, true, false, "t/rig.yaml", nil, "rig daemon start"},
		{"team ready, daemon stopped, no claude", false, true, false, "t/rig.yaml", nil, "rig daemon start"},
		{"team ready, daemon up", true, true, true, "t/rig.yaml", nil, "Start the rig"},
		{"team ready, daemon up, no claude", false, true, true, "t/rig.yaml", nil, "Start the rig"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			set(t, &claudeInstalled, func() bool { return c.claude })
			set(t, &rigInstalled, func() bool { return c.rigIn })
			setDaemon(t, c.daemon)
			set(t, &rigStatus, func() (string, []string) { return c.spec, c.missing })
			menu := renderMenu()
			shown := 0
			for _, s := range steps {
				if strings.Contains(menu, s) {
					shown++
				}
			}
			if c.want == "" {
				if shown != 0 {
					t.Errorf("a setup step showed:\n%s", menu)
				}
				return
			}
			if shown != 1 || !strings.Contains(menu, c.want) {
				t.Errorf("want only %q, got:\n%s", c.want, menu)
			}
		})
	}
}

func TestDaemonStepRunsRigDaemonStart(t *testing.T) {
	record := ready(t)
	setDaemon(t, false)
	tty(t)
	set(t, &stdinIsTTY, func() bool { return true })
	if code, _, errOut := runCLI(t, "4\n"); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if got := strings.TrimSpace(read(t, record)); got != "daemon start" {
		t.Errorf("rig got %q", got)
	}
}

func TestDaemonProbeReadsRigDaemonStatus(t *testing.T) {
	status := func(t *testing.T, script string) daemonState {
		dir := t.TempDir()
		write(t, filepath.Join(dir, "rig"), "#!/bin/sh\n"+script)
		if err := os.Chmod(filepath.Join(dir, "rig"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir)
		return realDaemonProbe()
	}
	cases := []struct {
		name, script string
		want         daemonState
	}{
		{"running", "echo 'Daemon running on port 7433'\necho '  Bind plan'\n", daemonUp},
		{"running on stderr", "echo 'Daemon running on port 1' >&2\n", daemonUp},
		// What `rig daemon status` really prints, with exit 0, when the daemon is stopped.
		{"stopped", "echo 'Daemon stopped'\n", daemonStopped},
		{"unhealthy", "echo 'Daemon running on port 1 (pid 1) — process present but UNHEALTHY: healthz failed'\n", daemonUnconfirmed},
		{"unknown wording", "echo 'Daemon starting: launch reserved'\n", daemonUnconfirmed},
		{"running line with a failing exit", "echo 'Daemon running on port 1'\nexit 1\n", daemonUnconfirmed},
	}
	for _, c := range cases {
		if got := status(t, c.script); got != c.want {
			t.Errorf("%s: state %d, want %d", c.name, got, c.want)
		}
	}
	t.Setenv("PATH", t.TempDir())
	if realDaemonProbe() != daemonUnconfirmed {
		t.Error("confirmed without rig")
	}
}

func TestRigRefusesToStartWithoutTheDaemon(t *testing.T) {
	record := ready(t)
	setDaemon(t, false)
	code, out, errOut := runCLI(t, "", "rig")
	if code != 1 || out != "" {
		t.Errorf("exit %d, output %q", code, out)
	}
	contains(t, errOut, "Start the daemon first: rig daemon start")
	if _, err := os.Stat(record); err == nil {
		t.Error("rig up ran without the daemon")
	}
	// The command is listed only where it can run, daemon included.
	lacks(t, mainHelp(), "  rig ")
	_, _, errOut = runCLI(t, "", "bogus")
	lacks(t, errOut, ", rig,")
}

func TestMenuNamesWhatIsMissingWhenNoStepFits(t *testing.T) {
	set(t, &rigInstalled, func() bool { return true })
	setDaemon(t, true)
	set(t, &rigStatus, func() (string, []string) { return "t/rig.yaml", []string{"tmux is not installed"} })
	contains(t, renderMenu(), "tmux is not installed")
	set(t, &rigStatus, func() (string, []string) { return "", []string{"no configured team"} })
	contains(t, renderMenu(), "Creating the team needs Claude Code")
	set(t, &rigInstalled, func() bool { return false })
	contains(t, renderMenu(), "needs Claude Code")
}

func TestMenuChecksTheDaemonOnce(t *testing.T) {
	set(t, &rigInstalled, func() bool { return true })
	set(t, &rigStatus, func() (string, []string) { return "t/rig.yaml", nil })
	calls := 0
	set(t, &daemonProbe, func() daemonState { calls++; return daemonUp })
	chooseFromMenu(func(string) (string, error) { return "4", nil }, func(string) {})
	if calls != 1 {
		t.Errorf("daemon asked %d times", calls)
	}
}

func TestSlowRigIsUnconfirmedNotRunning(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rig"), "#!/bin/sh\nexec sleep 5\n")
	if err := os.Chmod(filepath.Join(dir, "rig"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	set(t, &daemonTimeout, 100*time.Millisecond)
	if realDaemonProbe() != daemonUnconfirmed {
		t.Error("an unanswered status was trusted")
	}
}

func TestTimeoutHoldsEvenIfAChildKeepsThePipe(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rig"), "#!/bin/sh\nsleep 4 &\nexec sleep 4\n")
	if err := os.Chmod(filepath.Join(dir, "rig"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	set(t, &daemonTimeout, 100*time.Millisecond)
	start := time.Now()
	if realDaemonProbe() != daemonUnconfirmed {
		t.Error("an unanswered status was trusted")
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("waited %v for a child holding the pipe", took)
	}
}

func TestRigRefusesWhenTheDaemonIsUnconfirmed(t *testing.T) {
	record := ready(t)
	set(t, &daemonProbe, func() daemonState { return daemonUnconfirmed })
	code, out, errOut := runCLI(t, "", "rig")
	if code != 1 || out != "" {
		t.Errorf("exit %d, output %q", code, out)
	}
	contains(t, errOut, "Could not confirm the daemon is running. Check with: rig daemon status")
	if _, err := os.Stat(record); err == nil {
		t.Error("rig up ran with the daemon unconfirmed")
	}
	// The menu offers the daemon step, never the start.
	menu := renderMenu()
	contains(t, menu, "rig daemon start")
	lacks(t, menu, "Start the rig")
}

// running makes the team configured, the daemon up and the rig started, with a fake `rig` recording its arguments.
func running(t *testing.T) string {
	t.Helper()
	record := ready(t)
	set(t, &claudeInstalled, func() bool { return true })
	set(t, &rigPs, func(string) (rigFacts, error) {
		return rigFacts{found: true, status: "running", running: 4, nodes: 4, uptime: "2h 9m"}, nil
	})
	set(t, &toolVersion, func(tool string) string {
		return map[string]string{"claude": "2.1.358 (Claude Code)", "rig": "0.7.32 (1b01bc72)"}[tool]
	})
	set(t, &daemonPort, func() string { return "7433" })
	return record
}

func TestEverythingConfiguredShowsOnlyTheStop(t *testing.T) {
	running(t)
	menu := renderMenu()
	contains(t, menu, "Everything is configured and the rig is running", "Claude Code", "2.1.358 (Claude Code)",
		"0.7.32 (1b01bc72)", "running on port 7433", "t (miniverse/.local/teams/t/rig.yaml)", "running, 4 of 4 seats running, up 2h 9m",
		"4) Stop the team (rig down)")
	lacks(t, menu, "Install and configure", "Create the team", "Finish setting up", "rig daemon start", "Start the rig")
}

func TestConfiguredButNotStartedOffersTheStart(t *testing.T) {
	running(t)
	for name, facts := range map[string]rigFacts{"absent": {}, "recoverable": {found: true, status: "stopped", nodes: 6}} {
		set(t, &rigPs, func(string) (rigFacts, error) { return facts, nil })
		menu := renderMenu()
		contains(t, menu, "Everything is configured; the rig is not running", "4) Start the rig (OpenRig)", "2.1.358")
		lacks(t, menu, "Stop the team", "Install and configure", "Create the team", "rig daemon start")
		if name == "absent" {
			contains(t, menu, "not started")
		}
	}
}

func TestUnreadableRigStateOffersNeitherStartNorStop(t *testing.T) {
	running(t)
	set(t, &rigPs, func(string) (rigFacts, error) { return rigFacts{}, os.ErrDeadlineExceeded })
	menu := renderMenu()
	contains(t, menu, "Could not read the state of the rig. Check with: rig ps")
	lacks(t, menu, "Stop the team", "Start the rig", "✔")
}

func TestConfiguredBlockLeavesOutWhatItCouldNotRead(t *testing.T) {
	running(t)
	set(t, &toolVersion, func(string) string { return "" })
	set(t, &daemonPort, func() string { return "" })
	menu := renderMenu()
	lacks(t, menu, "2.1.358", "0.7.32", "port")
	contains(t, menu, "Daemon")
}

func TestNoBlockBeforeEverythingIsConfigured(t *testing.T) {
	running(t)
	setDaemon(t, false)
	lacks(t, renderMenu(), "✔", "Stop the team")
	setDaemon(t, true)
	set(t, &rigStatus, func() (string, []string) { return "", []string{"no configured team"} })
	lacks(t, renderMenu(), "✔", "Stop the team")
}

func TestDownAsksAndStopsNothingWithoutAYes(t *testing.T) {
	record := running(t)
	tty(t)
	set(t, &stdinIsTTY, func() bool { return true })
	for _, answers := range []string{"4\n", "4\nn\n", "4\n\n", "4\nmaybe\n"} {
		code, out, _ := runCLI(t, answers)
		if code != 0 {
			t.Errorf("%q: exit %d", answers, code)
		}
		contains(t, out, "confirm? [y/N]", "Nothing was stopped")
		if _, err := os.Stat(record); err == nil {
			t.Fatalf("%q: rig ran", answers)
		}
	}
}

func TestDownRunsRigDownAfterYes(t *testing.T) {
	record := running(t)
	tty(t)
	set(t, &stdinIsTTY, func() bool { return true })
	for _, yes := range []string{"y", "YES"} {
		os.Remove(record)
		if code, _, errOut := runCLI(t, "4\n"+yes+"\n"); code != 0 {
			t.Fatalf("exit %d: %s", code, errOut)
		}
		if got := strings.TrimSpace(read(t, record)); got != "down t" {
			t.Errorf("rig got %q", got)
		}
	}
}

func TestRealChecksReadWhatRigAndClaudePrint(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rig"), `#!/bin/sh
case "$1" in
--version) echo "0.7.32 (abc)";;
daemon) echo "Daemon running on port 7433"; echo "  more";;
ps) echo '[{"name":"kernel","status":"running","nodeCount":4,"runningCount":4,"uptime":"2h"},{"name":"t","status":"running","nodeCount":3,"runningCount":2,"uptime":null},{"name":"web","status":"stopped","nodeCount":6,"runningCount":0,"uptime":null}]';;
esac
`)
	if err := os.Chmod(filepath.Join(dir, "rig"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if got := realToolVersion("rig"); got != "0.7.32 (abc)" {
		t.Errorf("version %q", got)
	}
	if got := realDaemonPort(); got != "7433" {
		t.Errorf("port %q", got)
	}
	f, err := realRigPs("t")
	if err != nil || !f.found || f.status != "running" || f.running != 2 || f.nodes != 3 || f.uptime != "" {
		t.Errorf("facts %+v, err %v", f, err)
	}
	if f, err = realRigPs("nope"); err != nil || f.found {
		t.Errorf("absent rig: %+v, %v", f, err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err = realRigPs("t"); err == nil {
		t.Error("no rig, no error")
	}
	if realToolVersion("claude") != "" || realDaemonPort() != "" {
		t.Error("values from nowhere")
	}
}

func TestRigNameIsReadFromTheSpec(t *testing.T) {
	spec := filepath.Join(t.TempDir(), "rig.yaml")
	write(t, spec, "# c\nversion: \"0.2\"\nname: spacekid\nsummary: x\n  name: nested\n")
	if got := realRigName(spec); got != "spacekid" {
		t.Errorf("name %q", got)
	}
	if realRigName(filepath.Join(t.TempDir(), "none.yaml")) != "" {
		t.Error("name from a missing file")
	}
}
