// Command spacekid creates and maintains a miniverse: `spacekid init`.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// version is set at release time with -ldflags "-X main.version=<version>".
var version = "dev"

var statusLabel = map[string]string{
	"created":  "created",
	"appended": "appended to",
	"updated":  "updated",
	"skipped":  "skipped (already exists)",
}

const mainUsage = `SpaceKid creates a miniverse: contexts, ADRs and a spec-driven workflow for AI agents.

Usage:
  spacekid <command> [options]

Commands:
  init      Create a miniverse here, or update its scripts and guides. Keeps your files.
  scan      Refresh miniverse/catalog.md (the projects and nested miniverses).
  sync      Pull the latest commits into every repository (git pull --ff-only).
  prompt    Print a prompt for your AI agent: team (create seats) or openrig.
  openrig   Set up OpenRig with Claude, from this miniverse's seats (needs Claude Code).
  update    Update SpaceKid itself to the latest release.
  uninstall Remove SpaceKid from this computer. Keeps your miniverses.
  help      Show help for a command, like: spacekid help init
  version   Show the installed version.

Examples:
  spacekid init                    create a miniverse in the current folder
  spacekid init --path ~/my-app    create it in another folder
  spacekid sync --main             switch every repository to main, then pull

Run spacekid with no command in a terminal to pick from a menu; it also tells
you when a newer release is out.
Install: https://github.com/victorradael/spacekid#install-update-and-uninstall
`

type command struct {
	usage string
	args  bool // takes positional arguments
	run   func(c *cli, fs *flag.FlagSet) int
	flags func(fs *flag.FlagSet)
}

var commands = map[string]command{
	"init": {
		usage: `Usage:
  spacekid init [--path PATH] [--name NAME]

Create a miniverse: the miniverse/ folder and a short AGENTS.md pointing to it.
Run it again to update a miniverse: the scripts and the AGENTS.md guides inside
miniverse/ are replaced with this version's; every other file is kept.

Options:
  --path PATH   folder to create it in (default: the current folder; created if missing)
  --name NAME   name written into the guides (default: from pyproject.toml, else the folder name)
  -h, --help    show this help

Example:
  spacekid init --name "My App"
`,
		flags: func(fs *flag.FlagSet) {
			fs.String("path", ".", "")
			fs.String("name", "", "")
		},
		run: func(c *cli, fs *flag.FlagSet) int {
			return c.init(lookup(fs, "path"), lookup(fs, "name"), true)
		},
	},
	"scan": {
		usage: `Usage:
  spacekid scan [--path PATH]

Refresh miniverse/catalog.md: the projects this miniverse covers and the
miniverses nested below it. Runs the miniverse's own scripts/scan.sh.

Options:
  --path PATH   project or miniverse folder (default: the current folder)
  -h, --help    show this help
`,
		flags: func(fs *flag.FlagSet) { fs.String("path", ".", "") },
		run: func(c *cli, fs *flag.FlagSet) int {
			return c.runScript(lookup(fs, "path"), "scripts/scan.sh")
		},
	},
	"sync": {
		usage: `Usage:
  spacekid sync [--path PATH] [--main]

Update every repository the miniverse covers with git pull --ff-only and log
each branch. Repositories with uncommitted changes are never moved. Runs the
miniverse's own scripts/sync.sh.

Options:
  --path PATH   project or miniverse folder (default: the current folder)
  --main        switch every repository to main before pulling
  -h, --help    show this help
`,
		flags: func(fs *flag.FlagSet) {
			fs.String("path", ".", "")
			fs.Bool("main", false, "")
		},
		run: func(c *cli, fs *flag.FlagSet) int {
			if lookup(fs, "main") == "true" {
				return c.runScript(lookup(fs, "path"), "scripts/sync.sh", "--main")
			}
			return c.runScript(lookup(fs, "path"), "scripts/sync.sh")
		},
	},
	"prompt": {
		args: true,
		usage: `Usage:
  spacekid prompt <team|openrig>

Print a prompt to paste into any AI agent, run from the folder of your project.
  team     create a team of seats from the repository in the current folder
  openrig  set up OpenRig for this miniverse (creates the team first if missing)

Options:
  -h, --help    show this help
`,
		flags: func(*flag.FlagSet) {},
		run:   func(c *cli, fs *flag.FlagSet) int { return c.prompt(fs.Args()) },
	},
	"openrig": {
		usage: `Usage:
  spacekid openrig

Open an interactive Claude Code session in the current folder that sets up
OpenRig for this miniverse: it creates the team of seats if there is none,
asks before installing anything, and turns the seats into an OpenRig topology.
You follow and approve each action. Needs the claude command; to use another
agent, paste the output of spacekid prompt openrig into it.

Options:
  -h, --help    show this help
`,
		flags: func(*flag.FlagSet) {},
		run:   func(c *cli, _ *flag.FlagSet) int { return c.openrig() },
	},
	"rig": {
		usage: `Usage:
  spacekid rig

Start this miniverse's team in OpenRig (rig up on the team's rig.yaml, with the
current folder as the working directory). It needs OpenRig, tmux and a
configured team, and it installs nothing: when one is missing it says which
and points to spacekid openrig. Permissions stay at OpenRig's default.

Options:
  -h, --help    show this help
`,
		flags: func(*flag.FlagSet) {},
		run:   func(c *cli, _ *flag.FlagSet) int { return c.rig() },
	},
	"update": {
		usage: `Usage:
  spacekid update

Update SpaceKid itself to the latest release, in place. The download is checked
against the release's SHA256SUMS before it is used; nothing changes if it fails.
To update a miniverse afterwards, run spacekid init in it.

Options:
  -h, --help    show this help
`,
		flags: func(*flag.FlagSet) {},
		run:   func(c *cli, _ *flag.FlagSet) int { return c.update() },
	},
	"uninstall": {
		usage: `Usage:
  spacekid uninstall [--yes]

Remove SpaceKid from this computer, after a yes on the terminal. SpaceKid
writes nothing else; the miniverses you created stay where they are.

Options:
  --yes         remove without asking (needed when there is no terminal)
  -h, --help    show this help
`,
		flags: func(fs *flag.FlagSet) { fs.Bool("yes", false, "") },
		run: func(c *cli, fs *flag.FlagSet) int {
			return c.uninstall(lookup(fs, "yes") == "true")
		},
	},
}

func lookup(fs *flag.FlagSet, name string) string { return fs.Lookup(name).Value.String() }

type cli struct {
	stdin          *bufio.Reader
	stdout, stderr io.Writer
}

func (c *cli) println(a ...any) { fmt.Fprintln(c.stdout, a...) }

// help prints usage, with the big logo on the main command and a one-line
// mark on subcommands, on a color terminal only.
func (c *cli) help(label, usage string) {
	if supportsColor() {
		if label == "" {
			c.println(banner(version))
		} else {
			c.println(mark(label))
		}
		c.println()
	}
	fmt.Fprint(c.stdout, usage)
}

func (c *cli) fail(err error) int {
	fmt.Fprintf(c.stderr, "spacekid: %v\n", err)
	return 1
}

func (c *cli) init(path, name string, withMark bool) int {
	root, err := resolve(path)
	if err != nil {
		return c.fail(err)
	}
	colored := supportsColor()
	if colored && withMark {
		c.println(mark("init"))
		c.println()
	}
	results, err := scaffold(root, name)
	for _, r := range results {
		rel, _ := filepath.Rel(root, r.Path)
		rel = filepath.ToSlash(rel)
		if colored {
			c.println(statusLine(r.Status, rel))
		} else {
			fmt.Fprintf(c.stdout, "%s: %s\n", statusLabel[r.Status], rel)
		}
	}
	if err != nil {
		return c.fail(err)
	}
	return 0
}

func resolve(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	return abs, nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// findMiniverse returns the miniverse folder: path itself, or path/miniverse.
func findMiniverse(path string) string {
	for _, candidate := range []string{path, filepath.Join(path, "miniverse")} {
		if isFile(filepath.Join(candidate, ".miniverse")) {
			return candidate
		}
	}
	return ""
}

// runScript runs a miniverse script as-is: same output, colors and exit status.
func (c *cli) runScript(path, script string, extra ...string) int {
	root, err := resolve(path)
	if err != nil {
		return c.fail(err)
	}
	mv := findMiniverse(root)
	if mv == "" || !isFile(filepath.Join(mv, script)) {
		fmt.Fprintf(c.stderr, "spacekid: no %s found in %s: run `spacekid init` there first\n", script, root)
		return 1
	}
	cmd := exec.Command("sh", append([]string{filepath.Join(mv, script)}, extra...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, c.stdout, c.stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if status, ok := exit.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal()) // the shell's convention
		}
		return exit.ExitCode()
	}
	if err != nil {
		return c.fail(err)
	}
	return 0
}

// claudeInstalled says whether Claude Code is available; swapped by tests.
var claudeInstalled = func() bool { _, err := exec.LookPath("claude"); return err == nil }

var prompts = map[string]string{"team": "prompt_team.md", "openrig": "prompt_openrig.md"}

func (c *cli) prompt(args []string) int {
	if len(args) != 1 || prompts[args[0]] == "" {
		return c.usageError("spacekid help prompt", "prompt: choose one: team or openrig")
	}
	fmt.Fprint(c.stdout, loadTemplate(prompts[args[0]]))
	return 0
}

// openrig hands the terminal to an interactive Claude session that starts with the OpenRig prompt.
func (c *cli) openrig() int {
	path, err := exec.LookPath("claude")
	if err != nil {
		fmt.Fprintln(c.stderr, "spacekid: Claude Code (the claude command) was not found. Install it, or paste the output of `spacekid prompt openrig` into your agent.")
		return 1
	}
	return c.handOver(path, loadTemplate(prompts["openrig"]))
}

func (c *cli) about() {
	c.println("SpaceKid creates a miniverse: a self-contained world of contexts, ADRs,")
	c.println("artifacts and a spec-driven workflow. The flow: context -> spec -> plan ->")
	c.println("implementation -> close the loop with an ADR. Run `spacekid --help` for the")
	c.println("commands: init, scan (refresh the catalog), sync (update the repositories),")
	c.println("prompt and openrig (agent prompts), update and uninstall (SpaceKid itself).")
}

func (c *cli) menu() int {
	c.println(banner(version))
	c.println()
	if notice := updateNotice(); notice != "" {
		c.println(notice)
		c.println()
	}
	read := func(prompt string) (string, error) {
		fmt.Fprint(c.stdout, prompt)
		line, err := c.stdin.ReadString('\n')
		if err != nil && line == "" {
			return "", err
		}
		return line, nil
	}
	switch chooseFromMenu(read, func(s string) { c.println(s) }) {
	case "quit":
		return 0
	case "about":
		c.about()
		return 0
	case "scan":
		return c.runScript(".", "scripts/scan.sh")
	case "sync":
		return c.runScript(".", "scripts/sync.sh")
	case "openrig":
		return c.openrig()
	case "rig":
		return c.rig()
	case "daemon":
		return c.daemon()
	case "down":
		return c.down(read)
	case "update":
		return c.update()
	case "uninstall":
		return c.uninstall(false)
	}
	return c.init(".", "", false)
}

func isHelp(arg string) bool { return arg == "-h" || arg == "--help" || arg == "-help" }

// usageError reports a mistyped command line in one line plus where to look.
func (c *cli) usageError(helpCmd, format string, a ...any) int {
	fmt.Fprintf(c.stderr, "spacekid: "+format+"\n", a...)
	fmt.Fprintf(c.stderr, "Run '%s --help' to see what you can type.\n", helpCmd)
	return 2
}

func (c *cli) unknownCommand(name string) int {
	names := "init, scan, sync, prompt, openrig, update, uninstall, help, version"
	if rigReady() {
		names = "init, scan, sync, prompt, openrig, rig, update, uninstall, help, version"
	}
	return c.usageError("spacekid", "unknown command %q. Commands: %s.", name, names)
}

// optionError rewords the flag package's errors; it names options with "--", as the help does.
func optionError(err error) string {
	msg := err.Error()
	for from, to := range map[string]string{
		"flag provided but not defined: ": "unknown option -",
		"flag needs an argument: ":        "missing value for option -",
	} {
		if rest, ok := strings.CutPrefix(msg, from); ok {
			return to + rest
		}
	}
	return msg
}

func (c *cli) main(args []string) int {
	if len(args) == 0 {
		if isInteractive() {
			return c.menu()
		}
		c.help("", mainHelp())
		return 0
	}
	switch arg := args[0]; {
	case isHelp(arg) || arg == "help" && (len(args) == 1 || isHelp(args[1]) || args[1] == "help"):
		c.help("", mainHelp())
		return 0
	case arg == "help":
		if cmd, ok := commands[args[1]]; ok && len(args) == 2 {
			c.help(args[1], cmd.usage)
			return 0
		}
		if len(args) > 2 {
			return c.usageError("spacekid", "help takes one command, like: spacekid help init")
		}
		if args[1] == "version" {
			c.println("Usage:\n  spacekid version\n\nShow the installed version. Same as --version.")
			return 0
		}
		return c.unknownCommand(args[1])
	case arg == "--version" || arg == "-version" || arg == "version":
		c.println("spacekid " + version)
		return 0
	}
	cmd, ok := commands[args[0]]
	if !ok {
		return c.unknownCommand(args[0])
	}
	fs := flag.NewFlagSet("spacekid "+args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cmd.flags(fs)
	for _, a := range args[1:] {
		if isHelp(a) {
			c.help(args[0], cmd.usage)
			return 0
		}
	}
	if err := fs.Parse(args[1:]); err != nil {
		return c.usageError("spacekid "+args[0], "%s: %s", args[0], optionError(err))
	}
	if fs.NArg() > 0 && !cmd.args {
		return c.usageError("spacekid "+args[0], "%s: unexpected argument %q", args[0], fs.Arg(0))
	}
	return cmd.run(c, fs)
}

func main() {
	c := &cli{stdin: bufio.NewReader(os.Stdin), stdout: os.Stdout, stderr: os.Stderr}
	os.Exit(c.main(os.Args[1:]))
}
