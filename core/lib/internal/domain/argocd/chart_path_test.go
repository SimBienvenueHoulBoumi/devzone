package argocd

import (
	"os"
	"path/filepath"
	"testing"
)

// The Argo CD chart comes from the installed package, even when the user's
// folder (the code root) has no charts/ folder.
func TestChartPathUsesInstalledPackage(t *testing.T) {
	pkg := t.TempDir()
	if err := os.MkdirAll(filepath.Join(pkg, "charts", "devzone-argocd"), 0o755); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(pkg, "lib", "manage", "devzone")
	t.Setenv("DEVZONE_BASH_ENTRY", entry)
	m := &module{codeRoot: filepath.Join(t.TempDir(), "mon-devzone", ".devcontainer")}
	want := filepath.Join(pkg, "charts", "devzone-argocd")
	if got := m.chartPath("argocd"); got != want {
		t.Fatalf("chartPath = %s, want %s", got, want)
	}
}

// Without a package chart, the previous lookup next to the code root is kept.
func TestChartPathFallsBackToCodeRoot(t *testing.T) {
	t.Setenv("DEVZONE_BASH_ENTRY", filepath.Join(t.TempDir(), "lib", "manage", "devzone"))
	root := t.TempDir()
	m := &module{codeRoot: filepath.Join(root, ".devcontainer")}
	want := filepath.Join(root, "charts", "devzone-argocd")
	if got := m.chartPath("argocd"); got != want {
		t.Fatalf("chartPath = %s, want %s", got, want)
	}
}
