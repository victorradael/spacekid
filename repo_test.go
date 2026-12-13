package main

// SpaceKid follows its own workflow: its specs and plans live in its miniverse.

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const date = `\d{4}-\d{2}-\d{2}`

func docs(t *testing.T, kind string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("miniverse", "sdd", kind, "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range paths {
		if filepath.Base(p) != "AGENTS.md" {
			out = append(out, p)
		}
	}
	return out
}

func TestNoSpecsOrPlansRemainOutsideTheMiniverse(t *testing.T) {
	for _, dir := range []string{"specs", "plans"} {
		if exists(dir) {
			t.Errorf("%s/ exists at the root", dir)
		}
	}
}

func TestEverySpecHasDatesAndTraceability(t *testing.T) {
	specs := docs(t, "specs")
	if len(specs) == 0 {
		t.Fatal("no specs")
	}
	created := regexp.MustCompile(`(?m)^Created: ` + date + `$`)
	updated := regexp.MustCompile(`(?m)^Updated: ` + date + `$`)
	for _, spec := range specs {
		text := read(t, spec)
		if !created.MatchString(text) || !updated.MatchString(text) || !strings.Contains(text, "\n## Traceability\n") {
			t.Errorf("%s: missing dates or traceability", spec)
		}
	}
}

func TestTraceabilityEntriesAreDatedAndPointToExistingFiles(t *testing.T) {
	entry := regexp.MustCompile("`([^`]+)` \\(added (" + date + ")\\)")
	for _, spec := range docs(t, "specs") {
		_, section, _ := strings.Cut(read(t, spec), "## Traceability")
		for _, m := range entry.FindAllStringSubmatch(section, -1) {
			if _, err := os.Stat(filepath.Join("miniverse", m[1])); err != nil {
				t.Errorf("%s: %s", spec, m[1])
			}
		}
		for _, line := range strings.Split(section, "\n") {
			_, value, _ := strings.Cut(line, ":")
			if strings.HasPrefix(line, "- ") && !strings.HasPrefix(strings.TrimSpace(value), "—") &&
				!strings.Contains(line, "(added ") {
				t.Errorf("%s: undated entry: %s", spec, line)
			}
		}
	}
}

func TestEveryPlanHasASpecThatRegistersIt(t *testing.T) {
	for _, plan := range docs(t, "plans") {
		name := filepath.Base(plan)
		spec := filepath.Join("miniverse", "sdd", "specs", name)
		if !exists(spec) {
			t.Errorf("%s: no spec", name)
			continue
		}
		contains(t, read(t, spec), "`sdd/plans/"+name+"`")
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
	if out, err := exec.Command(filepath.Join("miniverse", "scan.sh")).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if read(t, filepath.Join("miniverse", "catalog.md")) != before {
		t.Error("catalog.md is stale")
	}
}
