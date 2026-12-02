package update

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateWorkspaceMergesIntoPlaceholderSrc(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "workspace", "projet"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "workspace", "projet", "main.go"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(folder, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "src", ".gitkeep"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkspaceLayout(folder); err != nil {
		t.Fatalf("merge into placeholder src/: %v", err)
	}
	if _, err := os.Stat(filepath.Join(folder, "src", "projet", "main.go")); err != nil {
		t.Fatalf("project not merged: %v", err)
	}
	if _, err := os.Stat(filepath.Join(folder, "workspace")); !os.IsNotExist(err) {
		t.Fatalf("workspace/ left behind: %v", err)
	}
}

func TestMigrateWorkspaceRefusesNonEmptySrc(t *testing.T) {
	folder := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folder, "workspace", "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(folder, "src", "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkspaceLayout(folder); err == nil {
		t.Fatal("want refusal when src/ holds projects")
	}
	if _, err := os.Stat(filepath.Join(folder, "workspace", "a")); err != nil {
		t.Fatalf("workspace touched on refusal: %v", err)
	}
}
