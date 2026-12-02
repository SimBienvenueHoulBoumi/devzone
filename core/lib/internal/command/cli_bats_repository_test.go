package command

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCLIBatsScriptsHaveLFEol ports the bats case where every tracked file that
// starts with "#!" enforces eol=lf in the git attributes.
func TestCLIBatsScriptsHaveLFEol(t *testing.T) {
	b := newCLIBats(t)
	out := cliBatsGit(t, b.RepoRoot, "ls-files", "--eol")
	for _, line := range strings.Split(out, "\n") {
		attrs, name, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		data, err := os.ReadFile(filepath.Join(b.RepoRoot, filepath.FromSlash(name)))
		if err != nil {
			continue
		}
		if strings.HasPrefix(string(data), "#!") && !strings.Contains(attrs, "eol=lf") {
			t.Errorf("without eol=lf: %s", name)
		}
	}
}

// cliBatsMakefilePaths returns the repository paths the Makefile cites.
func cliBatsMakefilePaths(t *testing.T, root string) []string {
	t.Helper()
	content := cliBatsRead(t, filepath.Join(root, "Makefile"))
	paths := regexp.MustCompile(`manage/[A-Za-z0-9_./-]+`).FindAllString(content, -1)
	for _, match := range regexp.MustCompile(`bash ([A-Za-z0-9_./-]+)`).FindAllStringSubmatch(content, -1) {
		paths = append(paths, match[1])
	}
	return paths
}

// cliBatsPackagePaths returns the bin targets and the files of package.json.
func cliBatsPackagePaths(t *testing.T, root string) []string {
	t.Helper()
	var pkg struct {
		Bin   map[string]string `json:"bin"`
		Files []string          `json:"files"`
	}
	if err := json.Unmarshal([]byte(cliBatsRead(t, filepath.Join(root, "package.json"))), &pkg); err != nil {
		t.Fatalf("package.json: %v", err)
	}
	var paths []string
	for _, value := range pkg.Bin {
		paths = append(paths, value)
	}
	return append(paths, pkg.Files...)
}

// cliBatsAttributePaths returns the .gitattributes entries that name a path.
func cliBatsAttributePaths(t *testing.T, root string) []string {
	t.Helper()
	var paths []string
	for _, line := range strings.Split(cliBatsRead(t, filepath.Join(root, ".gitattributes")), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		field := strings.Fields(trimmed)[0]
		if strings.Contains(field, "/") && !strings.Contains(field, "*") {
			paths = append(paths, field)
		}
	}
	return paths
}

// cliBatsWorkflowPaths returns the paths cited in the functional workflow.
func cliBatsWorkflowPaths(t *testing.T, root string) []string {
	t.Helper()
	content := cliBatsRead(t, filepath.Join(root, ".github", "workflows", "fonctionnel.yml"))
	var paths []string
	bashRe := regexp.MustCompile(`(bash|run: bash) [A-Za-z0-9_.-]*/[A-Za-z0-9_./-]+`)
	for _, match := range bashRe.FindAllString(content, -1) {
		fields := strings.Fields(match)
		paths = append(paths, fields[len(fields)-1])
	}
	listRe := regexp.MustCompile(`(?m)^ +- "[^"*]+`)
	for _, match := range listRe.FindAllString(content, -1) {
		paths = append(paths, strings.TrimPrefix(strings.TrimSpace(match), `- "`))
	}
	return paths
}

// TestCLIBatsRepositoryLayout ports the bats case where every path cited by the
// Makefile, package.json, .gitattributes and the functional workflow exists.
func TestCLIBatsRepositoryLayout(t *testing.T) {
	b := newCLIBats(t)
	for _, dir := range []string{"scripts", "test"} {
		if cliBatsExists(b.RepoRoot, dir) {
			t.Fatalf("old folder back at the root: %s/", dir)
		}
	}
	if cliBatsGit(t, b.RepoRoot, "ls-files", "bin") != "" {
		t.Fatal("bin/ is tracked by git")
	}
	paths := cliBatsMakefilePaths(t, b.RepoRoot)
	paths = append(paths, cliBatsPackagePaths(t, filepath.Join(b.Root, ".."))...)
	paths = append(paths, cliBatsAttributePaths(t, b.RepoRoot)...)
	paths = append(paths, cliBatsWorkflowPaths(t, b.RepoRoot)...)
	if len(paths) == 0 {
		t.Fatal("no cited path found")
	}
	for _, path := range paths {
		if path == "" || path == "bin/" {
			continue
		}
		if !cliBatsExists(b.Root, path) && !cliBatsExists(b.RepoRoot, path) && !cliBatsExists(filepath.Join(b.Root, ".."), path) {
			t.Fatalf("cited path but missing: %s", path)
		}
	}
}
