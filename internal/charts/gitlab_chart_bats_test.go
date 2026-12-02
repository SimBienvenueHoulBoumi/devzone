//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitlabChartSetup copies the GitLab chart to a temp folder, points helm at a
// test-only repository configuration and registers the official repository. It
// skips the test when helm or the network is unavailable, as the bats file did.
func gitlabChartSetup(t *testing.T) (string, []string) {
	t.Helper()
	if _, err := exec.Command("helm", "version").Output(); err != nil {
		t.Skip("helm missing")
	}
	tmp := t.TempDir()
	helmDir := filepath.Join(tmp, "helm")
	if err := os.MkdirAll(helmDir, 0o755); err != nil {
		t.Fatal(err)
	}
	env := append(os.Environ(),
		"HELM_REPOSITORY_CONFIG="+filepath.Join(helmDir, "repositories.yaml"),
		"HELM_REPOSITORY_CACHE="+filepath.Join(helmDir, "cache"),
	)
	repo := exec.Command("helm", "repo", "add", "gitlab", "https://charts.gitlab.io")
	repo.Env = env
	if out, err := repo.CombinedOutput(); err != nil {
		t.Skipf("helm repo add gitlab failed (network unavailable?): %v: %s", err, out)
	}
	chartDir := filepath.Join(tmp, "devzone-gitlab")
	if err := copyDir(filepath.Join(repoRoot(), "charts", "devzone-gitlab"), chartDir); err != nil {
		t.Fatalf("copy chart: %v", err)
	}
	return chartDir, env
}

// gitlabHelm runs helm with the test repository environment and returns its
// combined output and exit code.
func gitlabHelm(t *testing.T, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("helm", args...)
	cmd.Env = env
	cmd.Dir = repoRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return string(out), exitErr.ExitCode()
		}
		t.Fatalf("helm %v: %v", args, err)
	}
	return string(out), 0
}

// gitlabDependencyBuild builds the pinned dependencies and fails the test when
// helm refuses the chart.
func gitlabDependencyBuild(t *testing.T, chartDir string, env []string) {
	t.Helper()
	out, code := gitlabHelm(t, env, "dependency", "build", chartDir)
	if code != 0 {
		t.Fatalf("helm dependency build failed (code %d): %s", code, out)
	}
}

// TestGitlabChartBats ports every case of manage/test/chart-gitlab.bats.
func TestGitlabChartBats(t *testing.T) {
	t.Run("dependencies pinned in Chart.yaml", func(t *testing.T) {
		chartYaml, err := os.ReadFile(filepath.Join(repoRoot(), "charts", "devzone-gitlab", "Chart.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(chartYaml)
		for _, want := range []string{
			"name: gitlab",
			"version: 9.11.16",
			"name: gitlab-runner",
			"version: 0.88.2",
			"repository: https://charts.gitlab.io",
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("expected %q in Chart.yaml", want)
			}
		}
	})

	chartDir, env := gitlabChartSetup(t)
	gitlabDependencyBuild(t, chartDir, env)

	t.Run("dependency build before the render, lint", func(t *testing.T) {
		for _, name := range []string{
			"gitlab-9.11.16.tgz",
			"gitlab-runner-0.88.2.tgz",
			"Chart.lock",
		} {
			if _, err := os.Stat(filepath.Join(chartDir, "charts", name)); err != nil && name != "Chart.lock" {
				t.Fatalf("expected charts/%s: %v", name, err)
			}
			if name == "Chart.lock" {
				if _, err := os.Stat(filepath.Join(chartDir, name)); err != nil {
					t.Fatalf("expected %s: %v", name, err)
				}
			}
		}
		out, code := gitlabHelm(t, env, "lint", chartDir)
		if code != 0 {
			t.Fatalf("helm lint failed (code %d): %s", code, out)
		}
	})

	rendered, code := gitlabHelm(t, env, "template", "gitlab", chartDir, "--namespace", "devzone-gitlab")
	if code != 0 {
		t.Fatalf("helm template failed (code %d): %s", code, rendered)
	}

	t.Run("renders GitLab with the devzone values (ClusterIP, port 8929, no ingress)", func(t *testing.T) {
		for _, want := range []string{"gitlab-webservice-default", "ClusterIP", "8929"} {
			if !strings.Contains(rendered, want) {
				t.Fatalf("expected %q in render", want)
			}
		}
		for _, line := range strings.Split(rendered, "\n") {
			if strings.HasSuffix(line, "kind: Ingress") {
				t.Fatal("expected no Ingress in render")
			}
		}
	})

	t.Run("runner uses the secret and the internal service URL", func(t *testing.T) {
		for _, want := range []string{
			"gitlab-runner-secret",
			"http://gitlab-webservice-default.devzone-gitlab.svc:8181",
		} {
			if !strings.Contains(rendered, want) {
				t.Fatalf("expected %q in render", want)
			}
		}
	})
}
