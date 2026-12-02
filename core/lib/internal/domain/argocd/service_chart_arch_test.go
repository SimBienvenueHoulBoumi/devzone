package argocd

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/checks"
)

// TestServiceChartNamesMatchChartFolders checks that every chart name declared
// in the single service to chart table points to a real directory under
// charts/ in this repository.
func TestServiceChartNamesMatchChartFolders(t *testing.T) {
	root, err := checks.RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	chartsDir := filepath.Join(root, "core", "charts")
	table := ServiceCharts()
	if len(table) == 0 {
		t.Fatal("service to chart table is empty")
	}
	for svc, chart := range table {
		info, err := os.Stat(filepath.Join(chartsDir, chart))
		if err != nil || !info.IsDir() {
			t.Fatalf("service %s declares chart %s, but no folder charts/%s exists", svc, chart, chart)
		}
	}
}

// TestNoDefaultDevzoneChartInProductionGo checks that no production Go file
// reintroduces the chart name "devzone" as a RevisionInputs Chart field: every
// service passes its own chart name, resolved through the single table.
func TestNoDefaultDevzoneChartInProductionGo(t *testing.T) {
	root, err := checks.RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	forbidden := []string{
		`Chart:    "devzone",`,
		`Chart:    "devzone"`,
		`Chart: "devzone",`,
		`Chart: "devzone"`,
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "vendor":
				return fs.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, bad := range forbidden {
			if strings.Contains(string(data), bad) {
				t.Errorf("%s contains forbidden %s: the chart name must come from ChartForService", path, bad)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
