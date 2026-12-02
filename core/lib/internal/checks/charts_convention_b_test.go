package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChartsWrapperWithoutChartLock(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	goodWrapper(t, chartsDir)
	os.Remove(filepath.Join(chartsDir, "devzone-wrap", "Chart.lock"))
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "✖ charts/devzone-wrap : wrapper without Chart.lock") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsDependencyOutsideOCIWarning(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	goodWrapper(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-wrap", "Chart.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "oci://ghcr.io/argoproj/argo-helm", "https://argoproj.github.io/argo-helm", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 0 || !strings.Contains(out, "⚠ charts/devzone-wrap : a dependency repository is not oci://") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsCodeReferenceMissing(t *testing.T) {
	chartsDir, codeDir, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(codeDir, "appli.sh")), 0o755)
	os.WriteFile(filepath.Join(codeDir, "appli.sh"), []byte("helm install x charts/devzone-absent\n"), 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "✖ charts/devzone-absent : named in") || !strings.Contains(out, "but the folder is absent") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsCodeReferenceExistingOrVariable(t *testing.T) {
	chartsDir, codeDir, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(codeDir, "appli.sh")), 0o755)
	os.WriteFile(filepath.Join(codeDir, "appli.sh"), []byte("charts/devzone-demo\ncharts/devzone-$svc\n"), 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out)
	}
}
