package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGoModDeclaresNoDependency fails when the module declares an external
// dependency or ships a go.sum file: the project uses the standard library only.
func TestGoModDeclaresNoDependency(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "core", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "require ") {
			t.Fatal("the project has no external dependency: use the standard library")
		}
	}
	if _, err := os.Stat(filepath.Join(root, "go.sum")); err == nil {
		t.Fatal("the project has no external dependency: use the standard library")
	}
}
