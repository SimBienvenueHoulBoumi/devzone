package versions

import (
	"os"
	"path/filepath"
	"testing"
)

// TestDiscoverConfigWalksUp checks that the pinned files are found from a
// nested directory of a repository, without relying on the process directory.
func TestDiscoverConfigWalksUp(t *testing.T) {
	root := t.TempDir()
	devDir := filepath.Join(root, ".devcontainer")
	ciDir := filepath.Join(root, "core", "lib", "manage", "scripts", "ci")
	start := filepath.Join(root, "src", "nested")
	for _, dir := range []string{devDir, ciDir, start} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"versions.env", "devzone", ImageFileName} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(devDir, name)), 0o755)
		if err := os.WriteFile(filepath.Join(devDir, name), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(ciDir, "ticket-protocol.txt")), 0o755)
	if err := os.WriteFile(filepath.Join(ciDir, "ticket-protocol.txt"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	config, ok := DiscoverConfig(start)
	if !ok {
		t.Fatal("DiscoverConfig did not find the pinned files")
	}
	if config.VersionsEnv != filepath.Join(devDir, "versions.env") ||
		config.Devzone != filepath.Join(devDir, "devzone") ||
		config.ImageDef != filepath.Join(devDir, ImageFileName) {
		t.Fatalf("config = %+v, want the pinned files of %s", config, devDir)
	}
}

// TestDiscoverConfigWithoutRepository checks that discovery fails instead of
// inventing pinned files when no repository can be found.
func TestDiscoverConfigWithoutRepository(t *testing.T) {
	if _, ok := DiscoverConfig(t.TempDir()); ok {
		t.Fatal("DiscoverConfig found pinned files in an empty directory")
	}
}
