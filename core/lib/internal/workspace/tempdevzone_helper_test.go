package workspace

import (
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

// tempDevzone returns a temporary folder whose devzone folders exist.
func tempDevzone(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := config.EnsureDirs(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}
