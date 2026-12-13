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
	"skipped":  "skipped (already exists)",
}

const mainUsage = `usage: spacekid [--version] [-h] {init,scan,sync} ...

commands:
  init        create a miniverse in a directory
  scan        refresh the miniverse catalog (runs the miniverse's scan.sh)
  sync        update every repository with git pull --ff-only (runs the miniverse's sync.sh)

options:
  -h, --help  show this help message and exit
  --version   show program's version number and exit
`

type command struct {
	usage string
	run   func(c *cli, fs *flag.FlagSet) int
	flags func(fs *flag.FlagSet)
}

var commands = map[string]command{
	"init": {
		usage: "usage: spacekid init [-h] [--path PATH] [--name NAME]\n\noptions:\n" +
			"  -h, --help   show this help message and exit\n" +
			"  --path PATH  directory to create the miniverse in (default: current directory)\n" +
			"  --name NAME  name for the miniverse guides (default: auto-detected)\n",
		flags: func(fs *flag.FlagSet) {
			fs.String("path", ".", "")
			fs.String("name", "", "")
		},
		run: func(c *cli, fs *flag.FlagSet) int {
			return c.init(lookup(fs, "path"), lookup(fs, "name"), true)
		},
	},
	"scan": {
		usage: "usage: spacekid scan [-h] [--path PATH]\n\noptions:\n" +
			"  -h, --help   show this help message and exit\n" +
			"  --path PATH  project or miniverse directory (default: current directory)\n",
		flags: func(fs *flag.FlagSet) { fs.String("path", ".", "") },
		run: func(c *cli, fs *flag.FlagSet) int {
			return c.runScript(lookup(fs, "path"), "scan.sh")
		},
	},
	"sync": {
		usage: "usage: spacekid sync [-h] [--path PATH] [--main]\n\noptions:\n" +
			"  -h, --help   show this help message and exit\n" +
			"  --path PATH  project or miniverse directory (default: current directory)\n" +
			"  --main       move every repository to main before updating\n",
		flags: func(fs *flag.FlagSet) {
			fs.String("path", ".", "")
			fs.Bool("main", false, "")
		},
		run: func(c *cli, fs *flag.FlagSet) int {
			if lookup(fs, "main") == "true" {
				return c.runScript(lookup(fs, "path"), "sync.sh", "--main")
			}
			return c.runScript(lookup(fs, "path"), "sync.sh")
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

func (c *cli) about() {
	c.println("SpaceKid creates a miniverse: a self-contained world of contexts, artifacts,")
	c.println("and a spec-driven workflow. The flow: context -> spec -> plan ->")
	c.println("implementation -> close the loop. Run `spacekid --help` for the commands:")
	c.println("init, scan (refresh the catalog) and sync (update the repositories).")
}

func (c *cli) menu() int {
	c.println(banner(version))
	c.println()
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
		return c.runScript(".", "scan.sh")
	case "sync":
		return c.runScript(".", "sync.sh")
	}
	return c.init(".", "", false)
}

// isHelp matches argparse: -h and --help, before any other argument is parsed.
func isHelp(arg string) bool { return arg == "-h" || arg == "--help" || arg == "-help" }

func (c *cli) main(args []string) int {
	if len(args) == 0 {
		if isInteractive() {
			return c.menu()
		}
		c.help("", mainUsage)
		return 0
	}
	switch arg := args[0]; {
	case isHelp(arg):
		c.help("", mainUsage)
		return 0
	case arg == "--version" || arg == "-version":
		c.println("spacekid " + version)
		return 0
	}
	cmd, ok := commands[args[0]]
	if !ok {
		fmt.Fprint(c.stderr, mainUsage)
		fmt.Fprintf(c.stderr, "spacekid: error: invalid choice: '%s' (choose from 'init', 'scan', 'sync')\n", args[0])
		return 2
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
	if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
		if err == nil {
			err = fmt.Errorf("unrecognized arguments: %s", strings.Join(fs.Args(), " "))
		}
		fmt.Fprint(c.stderr, cmd.usage)
		fmt.Fprintf(c.stderr, "spacekid %s: error: %v\n", args[0], err)
		return 2
	}
	return cmd.run(c, fs)
}

func main() {
	c := &cli{stdin: bufio.NewReader(os.Stdin), stdout: os.Stdout, stderr: os.Stderr}
	os.Exit(c.main(os.Args[1:]))
}
