package main

import (
	"embed"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed templates
var templates embed.FS

const appNamePlaceholder = "{{APP_NAME}}"

// FileResult is what init did to one file: "created", "appended", "updated" or "skipped".
type FileResult struct {
	Path   string
	Status string
}

var pyprojectName = regexp.MustCompile(`(?m)^\s*name\s*=\s*["']([^"']+)["']`)

func loadTemplate(name string) string {
	data, err := templates.ReadFile("templates/" + name)
	if err != nil {
		panic(err) // embedded at build time: a missing template is a build bug
	}
	return string(data)
}

func detectAppName(root string) string {
	if data, err := os.ReadFile(filepath.Join(root, "pyproject.toml")); err == nil {
		if m := pyprojectName.FindSubmatch(data); m != nil {
			return string(m[1])
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return filepath.Base(root)
	}
	return filepath.Base(abs)
}

// create writes rel exclusively; false if anything, even a dangling link, is there.
func create(root *os.Root, rel, content string, perm fs.FileMode) (bool, error) {
	if err := root.MkdirAll(filepath.Dir(rel), 0o777); err != nil {
		return false, err
	}
	f, err := root.OpenFile(rel, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		return false, err
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	if perm != 0 {
		return true, root.Chmod(rel, perm)
	}
	return true, nil
}

func writeOrSkip(root *os.Root, rel, content string, perm fs.FileMode) (string, error) {
	// Links are never written through: they may point outside the project.
	if _, err := root.Lstat(rel); err == nil {
		return "skipped", nil
	}
	if created, err := create(root, rel, content, perm); err != nil || !created {
		return "skipped", err
	}
	return "created", nil
}

// writeOrReplace keeps a file SpaceKid owns equal to its template.
func writeOrReplace(root *os.Root, rel, content string, perm fs.FileMode) (string, error) {
	info, err := root.Lstat(rel)
	if err != nil {
		return writeOrSkip(root, rel, content, perm)
	}
	if !info.Mode().IsRegular() {
		return "skipped", nil // a link or a folder: never written through
	}
	existing, err := root.ReadFile(rel)
	if err != nil {
		return "skipped", err
	}
	if string(existing) == content && (perm == 0 || info.Mode().Perm() == perm) {
		return "skipped", nil
	}
	if err := root.WriteFile(rel, []byte(content), 0o666); err != nil {
		return "skipped", err
	}
	if perm != 0 {
		return "updated", root.Chmod(rel, perm)
	}
	return "updated", nil
}

func writeOrAppend(root *os.Root, rel, content string) (string, error) {
	info, err := root.Lstat(rel)
	if err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			return "skipped", nil
		}
		existing, err := root.ReadFile(rel)
		if err != nil {
			return "skipped", err
		}
		if strings.Contains(string(existing), strings.TrimSpace(content)) {
			return "skipped", nil
		}
		f, err := root.OpenFile(rel, os.O_WRONLY|os.O_APPEND, 0)
		if err != nil {
			return "skipped", err
		}
		_, err = f.WriteString("\n" + content)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		return "appended", err
	}
	if created, err := create(root, rel, content, 0); err != nil || !created {
		return "skipped", err
	}
	return "created", nil
}

// scaffold writes a miniverse into dir, creating dir if missing. Every write
// goes through an os.Root, so a link inside dir can never lead a write outside
// it. It stops at the first write error.
func scaffold(dir, appName string) ([]FileResult, error) {
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	name := appName
	if name == "" {
		// An update keeps the name the miniverse was created with.
		marker, _ := root.ReadFile(filepath.Join("miniverse", ".miniverse"))
		name = strings.TrimSpace(string(marker))
	}
	if name == "" {
		name = detectAppName(dir)
	}

	render := func(t string) string { return strings.ReplaceAll(loadTemplate(t), appNamePlaceholder, name) }
	type file struct {
		rel, content string
		perm         fs.FileMode
		policy       string // "replace": SpaceKid owns it; "append": add the rules when missing; else never overwrite
	}
	files := []file{
		{rel: "AGENTS.md", content: render("root_agents.md")},
		{rel: "miniverse/AGENTS.md", content: render("miniverse_agents.md"), policy: "replace"},
		{rel: "miniverse/.miniverse", content: name + "\n"},
		{rel: "miniverse/.gitignore", content: loadTemplate("miniverse_gitignore"), policy: "append"},
		{rel: "miniverse/scripts/scan.sh", content: loadTemplate("scan.sh"), perm: 0o755, policy: "replace"},
		{rel: "miniverse/scripts/sync.sh", content: loadTemplate("sync.sh"), perm: 0o755, policy: "replace"},
		{rel: "miniverse/catalog.md", content: render("miniverse_catalog.md")},
		{rel: "miniverse/ponytail.md", content: loadTemplate("ponytail.md")},
		{rel: "miniverse/adrs/AGENTS.md", content: loadTemplate("adrs_agents.md"), policy: "replace"},
		{rel: "miniverse/.local/contexts/AGENTS.md", content: loadTemplate("contexts_agents.md"), policy: "replace"},
		{rel: "miniverse/.local/artifacts/AGENTS.md", content: loadTemplate("artifacts_agents.md"), policy: "replace"},
		{rel: "miniverse/.local/specs/AGENTS.md", content: loadTemplate("specs_agents.md"), policy: "replace"},
		{rel: "miniverse/.local/plans/AGENTS.md", content: loadTemplate("plans_agents.md"), policy: "replace"},
		{rel: "miniverse/.local/teams/AGENTS.md", content: loadTemplate("teams_agents.md"), policy: "replace"},
	}
	results := make([]FileResult, 0, len(files))
	for _, f := range files {
		rel := filepath.FromSlash(f.rel)
		var status string
		switch f.policy {
		case "replace":
			status, err = writeOrReplace(root, rel, f.content, f.perm)
		case "append":
			status, err = writeOrAppend(root, rel, f.content)
		default:
			status, err = writeOrSkip(root, rel, f.content, f.perm)
		}
		if err != nil {
			return results, err
		}
		results = append(results, FileResult{filepath.Join(dir, rel), status})
	}
	return results, nil
}
