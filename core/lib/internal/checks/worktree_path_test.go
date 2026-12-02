package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The agent package tests describe pod worktree paths by design, with fictional names.
const agentTestPrefix = "core/lib/internal/domain/agent/"

// skipWorktreeCheck reports whether a Go file lives in the exempt agent folder.
func skipWorktreeCheck(path string) bool {
	return strings.HasPrefix(filepath.ToSlash(path), agentTestPrefix)
}

// TestSkipWorktreeCheck proves the agent exception and keeps other files checked.
func TestSkipWorktreeCheck(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "core/lib/internal/domain/agent/pod_test.go", want: true},
		{path: "core/lib/internal/domain/agent/nested/workspace_test.go", want: true},
		{path: "core/lib/internal/charts/x_test.go", want: false},
		{path: "core/lib/internal/domain/agent_helper.go", want: false},
	}
	for _, test := range tests {
		if got := skipWorktreeCheck(test.path); got != test.want {
			t.Errorf("skipWorktreeCheck(%q) = %v, want %v", test.path, got, test.want)
		}
	}
}

// TestNoWorktreePathInGoSources fails when a tracked Go source outside the
// agent package writes the pod worktree folder: such a test only works in the
// pod that owns that path. The needle is split so this check does not flag its
// own source.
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
		if !strings.HasSuffix(file, ".go") || skipWorktreeCheck(file) {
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
