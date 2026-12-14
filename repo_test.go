package main

// SpaceKid follows its own workflow: its ADRs live in its miniverse.

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestNoSpecsOrPlansAreCommitted(t *testing.T) {
	for _, dir := range []string{"specs", "plans"} {
		if exists(dir) {
			t.Errorf("%s/ exists at the root", dir)
		}
	}
	for _, f := range strings.Fields(git(t, ".", "ls-files", "miniverse/sdd/specs", "miniverse/sdd/plans")) {
		if filepath.Base(f) != "AGENTS.md" {
			t.Errorf("committed draft: %s", f)
		}
	}
}

func TestEveryADRFollowsTheGuide(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("miniverse", "adrs", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	name := regexp.MustCompile(`^(\d{4})-[a-z0-9]+(-[a-z0-9]+)*\.md$`)
	header := regexp.MustCompile(`(?m)\A# (\d{4})\. .+\n\nStatus: (Proposed|Accepted|Superseded by \d{4})\nDate: \d{4}-\d{2}-\d{2}\n`)
	n := 0
	for _, p := range paths {
		base := filepath.Base(p)
		if base == "AGENTS.md" {
			continue
		}
		n++
		m := name.FindStringSubmatch(base)
		if m == nil || m[1] != fmt.Sprintf("%04d", n) {
			t.Errorf("%s: want %04d-<kebab-title>.md", base, n)
			continue
		}
		text := read(t, p)
		if h := header.FindStringSubmatch(text); h == nil || h[1] != m[1] {
			t.Errorf("%s: bad title, Status or Date", base)
		}
		contains(t, text, "\n## Context\n", "\n## Decision\n", "\n## Consequences\n")
	}
	if n == 0 {
		t.Fatal("no ADRs")
	}
}

func TestRootAgentsPointsToTheMiniverse(t *testing.T) {
	text := read(t, "AGENTS.md")
	contains(t, text, "miniverse/AGENTS.md")
	if strings.Count(text, "\n") >= 40 {
		t.Error("root AGENTS.md too long")
	}
}

func TestOwnCatalogIsCurrent(t *testing.T) {
	before := read(t, filepath.Join("miniverse", "catalog.md"))
	if out, err := exec.Command(filepath.Join("miniverse", "scripts", "scan.sh")).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if read(t, filepath.Join("miniverse", "catalog.md")) != before {
		t.Error("catalog.md is stale")
	}
}
