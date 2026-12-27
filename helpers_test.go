package main

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	// `go test` may hand the binary a terminal; tests opt into one explicitly.
	stdoutIsTTY = func() bool { return false }
	stdinIsTTY = func() bool { return false }
	claudeInstalled = func() bool { return false }
	rigName = func(string) string { return "t" }
	rigPs = func(string) (rigFacts, error) { return rigFacts{}, nil }
	daemonPort = func() string { return "" }
	toolVersion = func(string) string { return "" }
	rigInstalled = func() bool { return false }
	daemonProbe = func() daemonState { return daemonStopped }
	rigStatus = func() (string, []string) { return "", []string{"not ready"} }
	os.Unsetenv("NO_COLOR")
	os.Exit(m.Run())
}

// tty makes the CLI see a color terminal for the rest of the test.
func tty(t *testing.T) {
	t.Helper()
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	os.Unsetenv("NO_COLOR")
	set(t, &stdoutIsTTY, func() bool { return true })
}

func set[T any](t *testing.T, target *T, value T) {
	t.Helper()
	old := *target
	*target = value
	t.Cleanup(func() { *target = old })
}

// runCLI runs the CLI in-process with stdin; it returns exit code, stdout, stderr.
func runCLI(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	c := &cli{stdin: bufio.NewReader(strings.NewReader(stdin)), stdout: &out, stderr: &errOut}
	code := c.main(args)
	return code, out.String(), errOut.String()
}

func mustScaffold(t *testing.T, root, name string) []FileResult {
	t.Helper()
	results, err := scaffold(root, name)
	if err != nil {
		t.Fatal(err)
	}
	return results
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mkdir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func contains(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
}

func lacks(t *testing.T, text string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(text, u) {
			t.Errorf("unexpected %q in:\n%s", u, text)
		}
	}
}

// onTerminal runs `sh script` on a pseudo-terminal through script(1).
func onTerminal(t *testing.T, script string, env ...string) string {
	t.Helper()
	if _, err := exec.LookPath("script"); err != nil {
		t.Skip("script(1) not available")
	}
	var cmd *exec.Cmd
	if runtime.GOOS == "linux" {
		cmd = exec.Command("script", "-qec", "sh "+script, "/dev/null")
	} else {
		cmd = exec.Command("script", "-q", "/dev/null", "sh", script)
	}
	cmd.Dir = filepath.Dir(script)
	cmd.Env = append(append(gitEnv(), "TERM=xterm-256color"), env...)
	out, _ := cmd.CombinedOutput()
	return string(out)
}

// setDaemon makes the daemon look up or stopped for the rest of the test.
func setDaemon(t *testing.T, up bool) {
	t.Helper()
	state := daemonStopped
	if up {
		state = daemonUp
	}
	set(t, &daemonProbe, func() daemonState { return state })
}
