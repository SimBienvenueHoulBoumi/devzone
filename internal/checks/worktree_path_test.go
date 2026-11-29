package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoWorktreePathInGoSources fails when a tracked Go source writes the pod
// worktree folder: such a test only works in the pod that owns that path. The
// needle is split so this check does not flag its own source.
func TestNoWorktreePathInGoSources(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	files, err := trackedFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	needle := "devzone-wt" + "/"
	for _, file := range files {
		if !strings.HasSuffix(file, ".go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.Contains(line, needle) {
				t.Errorf("a pod worktree path is written in %s:%d: use repoRoot() or checks.RepoRoot()", file, i+1)
			}
		}
	}
}
