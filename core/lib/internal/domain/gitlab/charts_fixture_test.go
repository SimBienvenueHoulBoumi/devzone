package gitlab

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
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

func writtenApplicationManifest(t *testing.T, f *fixture) string {
	t.Helper()
	for _, c := range f.r.Calls() {
		if c.Name != "gh" || !hasArgContaining(c.Args, "devzone-gitlab.yaml") {
			continue
		}
		for _, arg := range c.Args {
			if !strings.HasPrefix(arg, "content=") {
				continue
			}
			data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(arg, "content="))
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
	}
	t.Fatalf("no Application written in %v", f.calls())
	return ""
}
