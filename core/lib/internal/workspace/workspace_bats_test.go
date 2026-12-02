package workspace

import (
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestWorkspaceBatsStartClusterStopped ports the bats case where the desktop
// cluster is stopped: one message, no helm and no workspace call.
func TestWorkspaceBatsStartClusterStopped(t *testing.T) {
	f := newFakeWorkspace(t)
	extra := []string{
		"FAKE_KUBE_CLUSTER_INFO=fail",
		"FAKE_ENGINE_STATE=down",
		"FAKE_CONTEXTS=" + f.engineDesktop,
		"FAKE_CURRENT_CONTEXT=" + f.engineDesktop,
	}
	res := f.run(t, extra, "workspace", "start")
	if res.Code != 1 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	for _, want := range []string{"✖ Kubernetes cluster", "unreachable", "Check the contexts: kubectl config get-contexts"} {
		if !strings.Contains(res.Output(), want) {
			t.Fatalf("output %q lacks %q", res.Output(), want)
		}
	}
	count := 0
	for _, line := range strings.Split(res.Output(), "\n") {
		if strings.HasPrefix(line, "✖") {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("got %d error lines in %q", count, res.Output())
	}
	if strings.Contains(res.Output(), "helm directly") {
		t.Fatalf("output mentions the helm fallback: %q", res.Output())
	}
	if got := scripttest.Read(t, f.helmLog); got != "" {
		t.Fatalf("helm was called: %q", got)
	}
	log := scripttest.Read(t, f.kubectlLog)
	for _, forbidden := range []string{"namespace", "get pod", "apply", "get statefulset"} {
		if strings.Contains(log, forbidden) {
			t.Fatalf("kubectl log contains %q: %q", forbidden, log)
		}
	}
}

// TestWorkspaceBatsStartArgoCDRequired ports the bats case where Argo CD is off:
// the exact refusal is printed and helm is never called.
func TestWorkspaceBatsStartArgoCDRequired(t *testing.T) {
	f := newFakeWorkspace(t)
	scripttest.Write(t, config.Modules(f.dir), "workspace=kubernetes\nargocd=off\n")
	res := f.run(t, nil, "workspace", "start")
	if res.Code != 1 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	want := "devzone : workspace : Argo CD is required but not running,\nplease run: devzone enable argocd\n"
	if res.Output() != want {
		t.Fatalf("output=%q want=%q", res.Output(), want)
	}
	if got := scripttest.Read(t, f.helmLog); got != "" {
		t.Fatalf("helm was called: %q", got)
	}
}

// TestWorkspaceBatsStopUninstalls ports the bats case where stop removes the
// release through helm with the devzone context.
func TestWorkspaceBatsStopUninstalls(t *testing.T) {
	f := newFakeWorkspace(t)
	res := f.run(t, []string{"FAKE_CONTEXTS=devzone " + f.engineDesktop}, "workspace", "stop")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	log := scripttest.Read(t, f.helmLog)
	for _, want := range []string{"--kube-context devzone", "uninstall devzone-workspace"} {
		if !strings.Contains(log, want) {
			t.Fatalf("helm log lacks %q: %q", want, log)
		}
	}
}

// TestWorkspaceBatsStatusGetsPods ports the bats case where status lists the
// pods of the workspace namespace.
func TestWorkspaceBatsStatusGetsPods(t *testing.T) {
	f := newFakeWorkspace(t)
	extra := []string{"FAKE_CONTEXTS=" + f.engineDesktop, "FAKE_CURRENT_CONTEXT=" + f.engineDesktop}
	res := f.run(t, extra, "workspace", "status")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	log := scripttest.Read(t, f.kubectlLog)
	for _, want := range []string{"get pods", "--namespace devzone-workspace"} {
		if !strings.Contains(log, want) {
			t.Fatalf("kubectl log lacks %q: %q", want, log)
		}
	}
}

// TestWorkspaceBatsShellExecsWorkspaceContainer ports the bats case where shell
// opens an interactive exec in the workspace container.
func TestWorkspaceBatsShellExecsWorkspaceContainer(t *testing.T) {
	f := newFakeWorkspace(t)
	res := f.run(t, []string{"FAKE_CONTEXTS=devzone " + f.engineDesktop}, "workspace", "shell")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	log := scripttest.Read(t, f.kubectlLog)
	for _, want := range []string{"exec -it devzone-workspace-0", "-c workspace"} {
		if !strings.Contains(log, want) {
			t.Fatalf("kubectl log lacks %q: %q", want, log)
		}
	}
}

// TestWorkspaceBatsHelpListsSubcommands ports the bats case where the bare
// workspace command lists every subcommand.
func TestWorkspaceBatsHelpListsSubcommands(t *testing.T) {
	f := newFakeWorkspace(t)
	res := f.run(t, nil, "workspace")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "start|stop|status|shell|ports") {
		t.Fatalf("help lacks the subcommand list: %q", res.Output())
	}
}

// TestWorkspaceBatsStartImageWithoutValue ports the bats case where --image
// without a value fails and helm is not upgraded.
func TestWorkspaceBatsStartImageWithoutValue(t *testing.T) {
	f := newFakeWorkspace(t)
	res := f.run(t, []string{"FAKE_CONTEXTS=" + f.engineDesktop}, "workspace", "start", "--image")
	if res.Code != 1 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if strings.Contains(scripttest.Read(t, f.helmLog), "upgrade") {
		t.Fatalf("helm was upgraded: %q", scripttest.Read(t, f.helmLog))
	}
}

// TestWorkspaceBatsChartLintAndTemplate ports the bats case that lints and
// renders the workspace chart with the real helm.
func TestWorkspaceBatsChartLintAndTemplate(t *testing.T) {
	requireHelm(t)
	root := scripttest.Root(t)
	chart := filepath.Join(root, "..", "charts", "devzone-workspace")
	if res := runHelm(t, root, "lint", chart); res.Code != 0 {
		t.Fatalf("helm lint: code=%d output=%q", res.Code, res.Output())
	}
	res := runHelm(t, root, "template", "devzone-workspace", chart, "--namespace", "devzone-workspace")
	if res.Code != 0 {
		t.Fatalf("helm template: code=%d output=%q", res.Code, res.Output())
	}
}
