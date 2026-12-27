package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Terminal presentation: colors, banner, result lines, and the interactive menu.

const reset = "\033[0m"

var bannerLines = []string{
	`  ____  ____   _    ____ _____ _  _____ ____  `,
	` / ___||  _ \ / \  / ___| ____| |/ /_ _|  _ \ `,
	` \___ \| |_) / _ \| |   |  _| | ' / | || | | |`,
	`  ___) |  __/ ___ \ |___| |___| . \ | || |_| |`,
	` |____/|_| /_/   \_\____|_____|_|\_\___|____/ `,
}

var gradient = []int{51, 45, 39, 99, 135}

const tagline = "a minimalist spec kit for agentic development"

type statusStyle struct {
	icon  string
	color int
	text  string
}

var statusStyles = map[string]statusStyle{
	"created":  {"✔", 42, "created"},
	"appended": {"✚", 214, "appended to"},
	"updated":  {"↻", 39, "updated"},
	"skipped":  {"•", 244, "skipped (already exists)"},
}

// menuView is what one drawing of the menu shows and accepts.
type menuView struct {
	items [][3]string // number, label, action
	hint  string      // what is missing when no setup step can be offered
	head  []string    // block above the menu, once the team is set up
}

// menuItems lists the menu, numbered by position. The OpenRig setup shows as
// one entry at a time, the next step only (see nextStep).
func menuItems() menuView {
	items := [][2]string{{"Create a miniverse here", "init"}, {"Refresh the catalog (scan)", "scan"}, {"Update the repositories (sync)", "sync"}}
	label, action, hint, head := nextStep()
	if action != "" {
		items = append(items, [2]string{label, action})
	}
	items = append(items, [2]string{"Update SpaceKid", "update"}, [2]string{"Uninstall SpaceKid", "uninstall"},
		[2]string{"About SpaceKid", "about"}, [2]string{"Quit", "quit"})
	v := menuView{hint: hint, head: head, items: make([][3]string, len(items))}
	for i, it := range items {
		v.items[i] = [3]string{strconv.Itoa(i + 1), it[0], it[1]}
	}
	return v
}

// Swapped by tests.
var (
	stdoutIsTTY = func() bool { return isTerminal(os.Stdout) }
	stdinIsTTY  = func() bool { return isTerminal(os.Stdin) }
)

func supportsColor() bool {
	if _, set := os.LookupEnv("NO_COLOR"); set {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return stdoutIsTTY()
}

func isInteractive() bool {
	return stdinIsTTY() && supportsColor()
}

// paint styles text with a 256-color code (0 for none); identity without color.
func paint(text string, color int, bold, dim bool) string {
	if !supportsColor() {
		return text
	}
	var codes []string
	if bold {
		codes = append(codes, "1")
	}
	if dim {
		codes = append(codes, "2")
	}
	if color != 0 {
		codes = append(codes, "38;5;"+strconv.Itoa(color))
	}
	if len(codes) == 0 {
		return text
	}
	return "\033[" + strings.Join(codes, ";") + "m" + text + reset
}

func banner(version string) string {
	lines := make([]string, 0, len(bannerLines)+1)
	for i, line := range bannerLines {
		lines = append(lines, paint(line, gradient[i], true, false))
	}
	lines = append(lines, paint(fmt.Sprintf(" %s  ·  v%s", tagline, version), 245, false, true))
	return strings.Join(lines, "\n")
}

// mark is the one-line SpaceKid mark for commands other than the main one.
func mark(label string) string {
	colors := []int{51, 51, 45, 45, 39, 99, 99, 135}
	var name strings.Builder
	for i, ch := range "SPACEKID" {
		name.WriteString(paint(string(ch), colors[i], true, false))
	}
	return paint("✦", 51, true, false) + " " + name.String() + "  " + paint("·  "+label, 245, false, true)
}

func statusLine(status, relPath string) string {
	s := statusStyles[status]
	return paint(s.icon, s.color, true, false) + " " + paint(s.text, s.color, false, false) + " " + relPath
}

func renderMenu() string { return drawMenu(menuItems()) }

// drawMenu draws a menu already computed, so what is shown is what can be chosen.
func drawMenu(v menuView) string {
	rows := append([]string{}, v.head...)
	if len(rows) > 0 {
		rows = append(rows, "")
	}
	rows = append(rows, paint("What would you like to do?", 255, true, false))
	for _, item := range v.items {
		rows = append(rows, "  "+paint(item[0], 213, true, false)+") "+item[1])
	}
	if v.hint != "" {
		rows = append(rows, paint("  "+v.hint, 245, false, true))
	}
	return strings.Join(rows, "\n")
}

// chooseFromMenu shows the menu until a valid choice is made; it returns the
// action key. read returns an error at end of input, which counts as quit.
func chooseFromMenu(read func(prompt string) (string, error), write func(string)) string {
	view := menuItems()
	items := view.items
	write(drawMenu(view))
	for {
		line, err := read(paint("> ", 213, true, false))
		if err != nil {
			write("")
			return "quit"
		}
		raw := strings.TrimSpace(line)
		for _, item := range items {
			if raw == item[0] || strings.ToLower(raw) == item[2] {
				return item[2]
			}
		}
		write(paint(fmt.Sprintf("Invalid choice: '%s'. Enter a number from 1 to %d.", raw, len(items)), 203, false, false))
	}
}
