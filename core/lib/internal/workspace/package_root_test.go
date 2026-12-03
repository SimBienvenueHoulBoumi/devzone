package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

// The package root comes from DEVZONE_BASH_ENTRY when the binary runs from the
// cache, so the charts of the installed package are found.
func TestPackageRootFromBashEntry(t *testing.T) {
	pkg := t.TempDir()
	if err := os.MkdirAll(filepath.Join(pkg, "charts"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVZONE_BASH_ENTRY", filepath.Join(pkg, "lib", "manage", "devzone"))
	if got := packageRoot(); got != pkg {
		t.Fatalf("packageRoot = %s, want %s", got, pkg)
	}
}
