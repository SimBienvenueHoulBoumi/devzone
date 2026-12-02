package gitlab

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/domain/argocd"
)

// copyWrapperValues puts the values of the devzone-gitlab wrapper in a fixture
// folder, where the installed package keeps them: a first installation cuts its
// Applications' values from this file.
func copyWrapperValues(t *testing.T, root string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "charts", "devzone-gitlab", "values.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "core", "charts", "devzone-gitlab")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "values.yaml"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// installedApplication describes a GitLab already installed: its Application
// devzone-gitlab exists, so the wrapper Application is kept, as before.
func installedApplication(f *fixture) {
	f.probe = func() (argocd.ExistingApplication, bool, error) {
		return argocd.ExistingApplication{ReleaseName: "gitlab"}, false, nil
	}
}
