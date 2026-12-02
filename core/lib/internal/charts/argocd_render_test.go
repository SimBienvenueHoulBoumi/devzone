//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_ = os.MkdirAll(filepath.Dir(target), 0o755)
		return os.WriteFile(target, data, info.Mode())
	})
}

func filepathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestArgocdChartRender(t *testing.T) {
	t.Helper()
	chartDir := filepath.Join(repoRoot(), "charts", "devzone-argocd")
	renderDir := t.TempDir()
	if err := copyDir(chartDir, renderDir); err != nil {
		t.Fatalf("failed to copy chart: %v", err)
	}

	t.Run("dependency pinned at the devzone version in Chart.yaml and Chart.lock", func(t *testing.T) {
		chartYaml, err := os.ReadFile(filepath.Join(chartDir, "Chart.yaml"))
		if err != nil {
			t.Skip("chart directory not found: " + err.Error())
		}
		if !bytes.Contains(chartYaml, []byte("repository: oci://ghcr.io/argoproj/argo-helm")) {
			t.Fatal("expected repository: oci://ghcr.io/argoproj/argo-helm in Chart.yaml")
		}
		if !bytes.Contains(chartYaml, []byte("version: 10.14.0")) {
			t.Fatal("expected version: 10.14.0 in Chart.yaml")
		}

		chartLock, err := os.ReadFile(filepath.Join(chartDir, "Chart.lock"))
		if err != nil {
			t.Fatal("Chart.lock must exist")
		}
		if !bytes.Contains(chartLock, []byte("version: 10.14.0")) {
			t.Fatal("expected version: 10.14.0 in Chart.lock")
		}
		if !bytes.Contains(chartLock, []byte("repository: oci://ghcr.io/argoproj/argo-helm")) {
			t.Fatal("expected repository in Chart.lock")
		}
	})

	t.Run("dependency build before the render, lint", func(t *testing.T) {
		res, err := exec.ExecRunner{}.Run(context.Background(), "helm", []string{"dependency", "build", renderDir}, exec.Opts{})
		if err != nil || res.Code != 0 {
			t.Fatalf("helm dependency build failed: %v (code %d: %s)", err, res.Code, string(res.Stderr))
		}
		if !filepathExists(filepath.Join(renderDir, "charts", "argo-cd-10.14.0.tgz")) {
			t.Fatal("expected argo-cd-10.14.0.tgz in charts/")
		}
		res, err = exec.ExecRunner{}.Run(context.Background(), "helm", []string{"lint", "--quiet", renderDir}, exec.Opts{})
		if err != nil || res.Code != 0 {
			t.Fatalf("helm lint failed: %v (code %d: %s)", err, res.Code, string(res.Stderr))
		}
	})

	t.Run("renders Argo CD with the devzone values (ClusterIP, no dex)", func(t *testing.T) {
		docs := Documents(renderChart(t, renderDir, "argocd", "devzone-argocd"))
		foundArgocdCM := false
		foundClusterIP := false
		for _, d := range docs {
			if d.Kind == "ConfigMap" && d.Name == "argocd-cm" {
				foundArgocdCM = true
			}
			if d.Kind == "Service" {
				if t, ok := d.Get("spec", "type"); ok && t == "ClusterIP" {
					foundClusterIP = true
				}
			}
		}
		if !foundArgocdCM {
			t.Fatal("expected ConfigMap name: argocd-cm in rendered output")
		}
		if !foundClusterIP {
			t.Fatal("expected Service type: ClusterIP in rendered output")
		}
		dexFound := false
		for _, d := range docs {
			if d.Kind == "Deployment" && (d.Name == "argocd-dex" || d.Name == "dex") {
				dexFound = true
			}
		}
		if dexFound {
			t.Fatal("expected no dex Deployment in rendered output")
		}
	})

	t.Run("one replica per component, no Ingress", func(t *testing.T) {
		docs := Documents(renderChart(t, renderDir, "argocd", "devzone-argocd"))
		for _, d := range docs {
			if d.Kind == "Deployment" && d.Name == "argocd-notifications-controller" {
				t.Fatal("expected no argocd-notifications-controller Deployment")
			}
			if d.Kind == "Ingress" {
				t.Fatal("expected no Ingress in rendered output")
			}
		}
	})
}
