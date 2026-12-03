package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The root copies are removed after packing, and nothing else in core/ is.
func TestCleanRootFilesRemovesOnlyTheCopies(t *testing.T) {
	core := t.TempDir()
	for _, name := range []string{"README.md", "LICENSE", "Makefile", ".gitattributes"} {
		if err := os.WriteFile(filepath.Join(core, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(core, ".devcontainer"), 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(core, "lib", "main.go")
	if err := os.MkdirAll(filepath.Dir(keep), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keep, []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cleanRootFiles(core); err != nil {
		t.Fatal(err)
	}
	for _, name := range rootEntries {
		if _, err := os.Stat(filepath.Join(core, name)); !os.IsNotExist(err) {
			t.Fatalf("%s still in core/", name)
		}
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("source file removed: %v", err)
	}
}
