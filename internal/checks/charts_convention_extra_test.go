package checks

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestChartsMissingChartsFolder(t *testing.T) {
	_, _, opts := newChartsFixture(t)
	opts.ChartsDir = filepath.Join(t.TempDir(), "absent")
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "folder not found") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsRepositoryRealCharts(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	opts := ChartsOptions{Root: root, NoHelm: true}
	out, code := runChartsOpts(t, opts)
	if code != 0 || !strings.Contains(out, "✔ charts : 5 charts conformes") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}
