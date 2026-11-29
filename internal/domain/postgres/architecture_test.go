package postgres

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// helmCallMarkers are the traces of a direct chart installation: a call to the
// platform helper or a call of the helm program through the runner.
var helmCallMarkers = []string{`"helm"`, `helm.`, `helm upgrade`, `helm install`}

// TestNoHelmCall checks that no production file of the package installs with
// helm. The exception list is empty: installation only writes an Application.
func TestNoHelmCall(t *testing.T) {
	assertNoHelmCall(t, ".")
}

// assertNoHelmCall scans every production Go file of a directory for a helm
// call, reporting each offender with its exact location.
func assertNoHelmCall(t *testing.T, dir string) {
	t.Helper()
	allowed := map[string]string{}
	var offenders []string
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, marker := range helmCallMarkers {
			if strings.Contains(string(data), marker) {
				if _, ok := allowed[filepath.ToSlash(path)]; !ok {
					offenders = append(offenders, filepath.ToSlash(path))
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(offenders)
	if len(offenders) > 0 {
		t.Fatalf("direct helm call(s): %v", offenders)
	}
}
