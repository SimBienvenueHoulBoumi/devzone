package checks

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

func makeHelmWrapper(t *testing.T, chartsDir, deps string) {
	t.Helper()
	d := filepath.Join(chartsDir, "devzone-wrap")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	chart := `apiVersion: v2
name: devzone-wrap
description: Wrapper of the helm repositories tests (#559)
type: application
version: 0.1.0
appVersion: "1.0"
dependencies:
` + deps + `
`
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "Chart.yaml")), 0o755)
	os.WriteFile(filepath.Join(d, "Chart.yaml"), []byte(chart), 0o644)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "Chart.lock")), 0o755)
	os.WriteFile(filepath.Join(d, "Chart.lock"), []byte("dependencies: []\n"), 0o644)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(d, "values.yaml")), 0o755)
	os.WriteFile(filepath.Join(d, "values.yaml"), []byte("argo-cd: {}\n"), 0o644)
}

func newHelmFixture(t *testing.T, deps string) (string, string, *fake.Runner, ChartsOptions) {
	t.Helper()
	chartsDir, codeDir, _ := newChartsFixture(t)
	// override nohelm false
	r := fake.New()
	r.On("helm", nil, fexec.Result{Code: 0})
	makeHelmWrapper(t, chartsDir, deps)
	opts := ChartsOptions{
		ChartsDir: chartsDir,
		CodeDirs:  codeDir,
		NoHelm:    false,
		Runner:    r,
	}
	return chartsDir, codeDir, r, opts
}

func TestChartsHelmTwoDepsOneURL(t *testing.T) {
	deps := `  - name: gitlab
    version: 9.11.16
    repository: https://charts.example.test
  - name: gitlab-runner
    version: 0.88.2
    repository: "https://charts.example.test"`
	_, _, r, opts := newHelmFixture(t, deps)
	out, code := runChartsOpts(t, opts)
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out)
	}
	calls := r.Calls()
	repoAdds := []fake.Call{}
	for _, c := range calls {
		if c.Name == "helm" && len(c.Args) >= 2 && c.Args[0] == "repo" && c.Args[1] == "add" {
			repoAdds = append(repoAdds, c)
		}
	}
	if len(repoAdds) != 1 {
		t.Fatalf("repo add count=%d", len(repoAdds))
	}
	if repoAdds[0].Args[2] != "devzone-charts-example-test" || repoAdds[0].Args[3] != "https://charts.example.test" {
		t.Fatalf("repo add args=%v", repoAdds[0].Args)
	}
	// repo update
	foundUpdate := false
	for _, c := range calls {
		if c.Name == "helm" && len(c.Args) >= 2 && c.Args[0] == "repo" && c.Args[1] == "update" {
			foundUpdate = true
			if len(c.Args) < 3 || c.Args[2] != "devzone-charts-example-test" {
				t.Fatalf("repo update args=%v", c.Args)
			}
		}
	}
	if !foundUpdate {
		t.Fatal("no repo update")
	}
	// order: repo add before dependency build
	addIdx := -1
	buildIdx := -1
	for i, c := range calls {
		if c.Name == "helm" && len(c.Args) >= 2 && c.Args[0] == "repo" && c.Args[1] == "add" {
			if addIdx == -1 {
				addIdx = i
			}
		}
		if c.Name == "helm" && len(c.Args) >= 2 && c.Args[0] == "dependency" && c.Args[1] == "build" {
			if buildIdx == -1 {
				buildIdx = i
			}
		}
	}
	if addIdx >= buildIdx {
		t.Fatalf("addIdx=%d buildIdx=%d", addIdx, buildIdx)
	}
	if !strings.Contains(out, "✔ charts : 1 charts conformes") {
		t.Fatalf("out=%q", out)
	}
}

func TestChartsHelmTempConfigRemoved(t *testing.T) {
	deps := `  - name: gitlab
    version: 9.11.16
    repository: https://charts.example.test`
	_, _, r, opts := newHelmFixture(t, deps)
	out, code := runChartsOpts(t, opts)
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out)
	}
	var cfg string
	for _, c := range r.Calls() {
		if c.Name == "helm" && len(c.Args) >= 2 && c.Args[0] == "repo" && c.Args[1] == "add" {
			for _, e := range c.Opts.Env {
				if strings.HasPrefix(e, "HELM_REPOSITORY_CONFIG=") {
					cfg = strings.TrimPrefix(e, "HELM_REPOSITORY_CONFIG=")
					cfg = strings.TrimSuffix(cfg, "/repositories.yaml")
				}
			}
		}
	}
	if cfg == "" {
		t.Fatal("no cfg found")
	}
	if cfg == homeConfigDir() {
		t.Fatal("cfg is home config")
	}
	if _, err := os.Stat(cfg); err == nil {
		t.Fatalf("cfg still exists: %s", cfg)
	}
}

func homeConfigDir() string {
	if h, err := os.UserHomeDir(); err == nil {
		return filepath.Join(h, ".config", "helm")
	}
	return ""
}

func TestChartsHelmOCIOnlyNoRepo(t *testing.T) {
	deps := `  - name: argo-cd
    version: 10.14.0
    repository: oci://ghcr.io/argoproj/argo-helm`
	_, _, r, opts := newHelmFixture(t, deps)
	out, code := runChartsOpts(t, opts)
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out)
	}
	repoCalls := 0
	buildCalls := 0
	for _, c := range r.Calls() {
		if c.Name == "helm" && len(c.Args) >= 1 && c.Args[0] == "repo" {
			repoCalls++
		}
		if c.Name == "helm" && len(c.Args) >= 2 && c.Args[0] == "dependency" && c.Args[1] == "build" {
			buildCalls++
		}
	}
	if repoCalls != 0 {
		t.Fatalf("repo calls=%d", repoCalls)
	}
	if buildCalls == 0 {
		t.Fatal("no dependency build")
	}
}

func TestChartsHelmFileOnlyNoRepo(t *testing.T) {
	deps := `  - name: local
    version: 0.1.0
    repository: file://../local`
	_, _, r, opts := newHelmFixture(t, deps)
	out, code := runChartsOpts(t, opts)
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out)
	}
	repoCalls := 0
	for _, c := range r.Calls() {
		if c.Name == "helm" && len(c.Args) >= 1 && c.Args[0] == "repo" {
			repoCalls++
		}
	}
	if repoCalls != 0 {
		t.Fatalf("repo calls=%d", repoCalls)
	}
}

func TestChartsHelmTwoURLsDistinctNames(t *testing.T) {
	deps := `  - name: a
    version: 1.0.0
    repository: https://charts.example.test/one
  - name: b
    version: 1.0.0
    repository: https://charts.example.test/two`
	_, _, r, opts := newHelmFixture(t, deps)
	out, code := runChartsOpts(t, opts)
	if code != 0 {
		t.Fatalf("code=%d out=%q", code, out)
	}
	repoAdds := []fake.Call{}
	for _, c := range r.Calls() {
		if c.Name == "helm" && len(c.Args) >= 2 && c.Args[0] == "repo" && c.Args[1] == "add" {
			repoAdds = append(repoAdds, c)
		}
	}
	if len(repoAdds) != 2 {
		t.Fatalf("repo add count=%d", len(repoAdds))
	}
	names := make([]string, 0, len(repoAdds))
	for _, c := range repoAdds {
		names = append(names, c.Args[2])
	}
	sort.Strings(names)
	if names[0] != "devzone-charts-example-test-one" || names[1] != "devzone-charts-example-test-two" {
		t.Fatalf("names=%v", names)
	}
	for _, c := range repoAdds {
		if c.Args[2] == "devzone-charts-example-test-one" && c.Args[3] != "https://charts.example.test/one" {
			t.Fatalf("args=%v", c.Args)
		}
		if c.Args[2] == "devzone-charts-example-test-two" && c.Args[3] != "https://charts.example.test/two" {
			t.Fatalf("args=%v", c.Args)
		}
	}
}
