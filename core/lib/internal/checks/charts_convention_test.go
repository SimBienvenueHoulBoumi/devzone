package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

func newChartsFixture(t *testing.T) (string, string, ChartsOptions) {
	t.Helper()
	root := t.TempDir()
	chartsDir := filepath.Join(root, "charts")
	codeDir := filepath.Join(root, "code")
	if err := os.MkdirAll(chartsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(codeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	opts := ChartsOptions{
		ChartsDir: chartsDir,
		CodeDirs:  codeDir,
		NoHelm:    true,
		Runner:    fake.New(),
	}
	return chartsDir, codeDir, opts
}

func goodService(t *testing.T, chartsDir string) {
	t.Helper()
	d := filepath.Join(chartsDir, "devzone-demo")
	if err := os.MkdirAll(filepath.Join(d, "templates"), 0o755); err != nil {
		t.Fatal(err)
	}
	chart := `apiVersion: v2
name: devzone-demo
description: Demo service of the convention tests (#554)
type: application
version: 0.1.0
appVersion: "1.0"
`
	values := `image: demo:1.0
size: 1Gi
memory: 256Mi
port: 8080
claim: donnees
resources:
  requests:
    cpu: 100m
`
	template := `apiVersion: v1
kind: Service
metadata:
  name: demo
  namespace: {{ .Release.Namespace }}
  labels:
    app.kubernetes.io/name: demo
    app.kubernetes.io/part-of: devzone
    app.kubernetes.io/managed-by: devzone
spec:
  ports:
    - port: {{ .Values.port }}
`
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "Chart.yaml")), 0o755)
	os.WriteFile(filepath.Join(d, "Chart.yaml"), []byte(chart), 0o644)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "values.yaml")), 0o755)
	os.WriteFile(filepath.Join(d, "values.yaml"), []byte(values), 0o644)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "templates", "service.yaml")), 0o755)
	os.WriteFile(filepath.Join(d, "templates", "service.yaml"), []byte(template), 0o644)
}

func goodWrapper(t *testing.T, chartsDir string) {
	t.Helper()
	d := filepath.Join(chartsDir, "devzone-wrap")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	chart := `apiVersion: v2
name: devzone-wrap
description: Wrapper of the convention tests (#554)
type: application
version: 0.1.0
appVersion: "3.3.0"
dependencies:
  - name: argo-cd
    version: 10.14.0
    repository: oci://ghcr.io/argoproj/argo-helm
`
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "Chart.yaml")), 0o755)
	os.WriteFile(filepath.Join(d, "Chart.yaml"), []byte(chart), 0o644)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "Chart.lock")), 0o755)
	os.WriteFile(filepath.Join(d, "Chart.lock"), []byte("dependencies: []\n"), 0o644)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "values.yaml")), 0o755)
	os.WriteFile(filepath.Join(d, "values.yaml"), []byte("argo-cd:\n  dex:\n    enabled: false\n"), 0o644)
}

func runChartsOpts(t *testing.T, opts ChartsOptions) (string, int) {
	t.Helper()
	var out, errOut strings.Builder
	code := RunCharts(opts, &out, &errOut)
	if errOut.Len() > 0 {
		t.Fatalf("unexpected stderr: %s", errOut.String())
	}
	return out.String(), code
}

func TestChartsConformingPass(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	goodWrapper(t, chartsDir)
	out, code := runChartsOpts(t, opts)
	if code != 0 {
		t.Fatalf("exit=%d output=%q", code, out)
	}
	if !strings.Contains(out, "✔ charts : 2 charts conformes") {
		t.Fatalf("output=%q", out)
	}
}

func TestChartsNameDifferentFromFolder(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "Chart.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "name: devzone-demo", "name: demo", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, `✖ charts/devzone-demo : Chart.yaml name must be "devzone-demo"`) {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsFolderOutsidePattern(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	os.Rename(filepath.Join(chartsDir, "devzone-demo"), filepath.Join(chartsDir, "devzone_demo"))
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "✖ charts/devzone_demo : folder name must match devzone-[a-z0-9-]+") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsTypeOtherThanApplication(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "Chart.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "type: application", "type: library", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "Chart.yaml type must be application") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsVersionNotSemver(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "Chart.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "version: 0.1.0", "version: one", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "Chart.yaml version must be semver") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsEmptyAppVersionOrDescription(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "Chart.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), `appVersion: "1.0"`, `appVersion: ""`, 1))
	data = []byte(strings.Replace(string(data), "description: Demo service of the convention tests (#554)\n", "", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "appVersion must not be empty") || !strings.Contains(out, "description must not be empty") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsLabelMissing(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "templates", "service.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "    app.kubernetes.io/part-of: devzone\n", "", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "templates/service.yaml: label app.kubernetes.io/part-of: devzone missing") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsHardcodedNamespace(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "templates", "service.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "namespace: {{ .Release.Namespace }}", "namespace: devzone-demo", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "namespace must be {{ .Release.Namespace }}, not hard-coded") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsSecretInTemplate(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "templates", "secret.yaml")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("apiVersion: v1\nkind: Secret\nmetadata:\n  name: demo-admin\n"), 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "templates/secret.yaml: no Secret in a chart") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsIngressOrLoadBalancer(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "templates", "service.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "spec:", "spec:\n  type: LoadBalancer", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(chartsDir, "devzone-demo", "templates", "ingress.yaml")), 0o755)
	os.WriteFile(filepath.Join(chartsDir, "devzone-demo", "templates", "ingress.yaml"),
		[]byte("apiVersion: networking.k8s.io/v1\nkind: Ingress\nmetadata:\n  name: demo\n"), 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "no LoadBalancer in a chart") || !strings.Contains(out, "templates/ingress.yaml: no Ingress in a chart") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestChartsCommonKeyMissing(t *testing.T) {
	chartsDir, _, opts := newChartsFixture(t)
	goodService(t, chartsDir)
	p := filepath.Join(chartsDir, "devzone-demo", "values.yaml")
	data, _ := os.ReadFile(p)
	data = []byte(strings.Replace(string(data), "claim: donnees\n", "", 1))
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, data, 0o644)
	out, code := runChartsOpts(t, opts)
	if code != 1 || !strings.Contains(out, "values.yaml lacks the common key claim") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}
