package workspace

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// projetsChart returns the path of the workspace chart used by the migrated
// workspace-projets.bats cases.
func projetsChart(t *testing.T) string {
	t.Helper()
	return filepath.Join(scripttest.Root(t), "..", "charts", "devzone-workspace")
}

// renderProjets renders the chart with the real helm and the given extra
// options, as the render helper of workspace-projets.bats did.
func renderProjets(t *testing.T, extra ...string) scripttest.Result {
	t.Helper()
	args := append([]string{"template", "t", projetsChart(t), "--namespace", "devzone-workspace"}, extra...)
	return runHelm(t, scripttest.Root(t), args...)
}

// pvcBlock returns the volumeClaimTemplates block of a render, from its keyword
// to the end, as the awk helper of workspace-projets.bats did.
func pvcBlock(rendered string) string {
	lines := strings.Split(rendered, "\n")
	for index, line := range lines {
		if strings.HasPrefix(line, "  volumeClaimTemplates:") {
			return strings.Join(lines[index:], "\n")
		}
	}
	return ""
}

// TestWorkspaceProjetsBatsLint ports the bats case that lints the chart with the
// real helm.
func TestWorkspaceProjetsBatsLint(t *testing.T) {
	requireHelm(t)
	res := runHelm(t, scripttest.Root(t), "lint", projetsChart(t))
	if res.Code != 0 {
		t.Fatalf("helm lint: code=%d output=%q", res.Code, res.Output())
	}
}

// TestWorkspaceProjetsBatsMount ports the bats case where the workspace PVC is
// mounted on /workspaces/projets and the old /workspace mount is gone.
func TestWorkspaceProjetsBatsMount(t *testing.T) {
	requireHelm(t)
	res := renderProjets(t)
	if res.Code != 0 {
		t.Fatalf("render: code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "mountPath: /workspaces/projets") {
		t.Fatalf("render lacks the projects mount: %q", res.Output())
	}
	for _, line := range strings.Split(res.Output(), "\n") {
		if strings.HasSuffix(line, "mountPath: /workspace") {
			t.Fatalf("render still has the old mount: %q", line)
		}
	}
}

// TestWorkspaceProjetsBatsWorkingDir ports the bats case where the container
// starts in /workspaces/projets.
func TestWorkspaceProjetsBatsWorkingDir(t *testing.T) {
	requireHelm(t)
	res := renderProjets(t, "--show-only", "templates/statefulset.yaml")
	if res.Code != 0 {
		t.Fatalf("render: code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "workingDir: /workspaces/projets") {
		t.Fatalf("render lacks the working folder: %q", res.Output())
	}
}

// TestWorkspaceProjetsBatsKeep ports the bats case where the workspace PVC
// carries the keep resource policy.
func TestWorkspaceProjetsBatsKeep(t *testing.T) {
	requireHelm(t)
	res := renderProjets(t, "--show-only", "templates/statefulset.yaml")
	if res.Code != 0 {
		t.Fatalf("render: code=%d output=%q", res.Code, res.Output())
	}
	pvc := pvcBlock(res.Output())
	for _, want := range []string{"name: workspace", "helm.sh/resource-policy: keep"} {
		if !strings.Contains(pvc, want) {
			t.Fatalf("PVC block lacks %q: %q", want, pvc)
		}
	}
}

// TestWorkspaceProjetsBatsSize ports the bats case where the workspace volume
// defaults to 20Gi and follows workspace.size.
func TestWorkspaceProjetsBatsSize(t *testing.T) {
	requireHelm(t)
	res := renderProjets(t, "--show-only", "templates/statefulset.yaml")
	if res.Code != 0 {
		t.Fatalf("render: code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "storage: 20Gi") {
		t.Fatalf("default size missing: %q", res.Output())
	}
	res = renderProjets(t, "--show-only", "templates/statefulset.yaml", "--set", "workspace.size=50Gi")
	if res.Code != 0 {
		t.Fatalf("render with size: code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "storage: 50Gi") {
		t.Fatalf("configured size missing: %q", res.Output())
	}
}

// TestWorkspaceProjetsBatsFullTemplate ports the bats case where the full helm
// template of the chart passes.
func TestWorkspaceProjetsBatsFullTemplate(t *testing.T) {
	requireHelm(t)
	res := runHelm(t, scripttest.Root(t), "template", "devzone-workspace", projetsChart(t), "--namespace", "devzone-workspace")
	if res.Code != 0 {
		t.Fatalf("helm template: code=%d output=%q", res.Code, res.Output())
	}
}
