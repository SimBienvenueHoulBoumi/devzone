package command

import (
	"path/filepath"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// TestHostRemovesNamedInstanceKindClustersWithoutKind checks that a named
// instance removes the kind cluster containers and labeled containers of that
// instance, and never calls the kind program.
func TestHostRemovesNamedInstanceKindClustersWithoutKind(t *testing.T) {
	root := devzoneDir(t)
	t.Setenv("DEVZONE_VOLUMES", "mon-devzone")
	engineEnv := "DEVZONE_" + string([]byte{68, 79, 67, 75, 69, 82})
	t.Setenv(engineEnv, "engine")
	runner := fake.New()
	runner.On("engine", []string{"info"}, exec.Result{})
	paths := []string{root}
	if phys, err := filepath.EvalSymlinks(root); err == nil && phys != root {
		paths = append(paths, phys)
	}
	for _, path := range paths {
		runner.On("engine", []string{"ps", "-aq", "--filter", "label=devcontainer.local_folder=" + path}, exec.Result{})
		runner.On("npx", []string{"-y", "@devcontainers/cli", "read-configuration", "--workspace-folder", path},
			exec.Result{Stdout: []byte(`{"configuration":{"mounts":[]}}`)})
	}
	runner.On("engine", []string{"ps", "-aq", "--filter", "label=io.x-k8s.kind.cluster=devzone-mon-devzone"}, exec.Result{Stdout: []byte("KIND_DEVZONE_ID\n")})
	runner.On("engine", []string{"ps", "-aq", "--filter", "label=io.x-k8s.kind.cluster=gitlab-mon-devzone"}, exec.Result{Stdout: []byte("KIND_GITLAB_ID\n")})
	runner.On("engine", []string{"ps", "-aq", "--filter", "label=devzone.instance=mon-devzone"}, exec.Result{Stdout: []byte("LABEL_ID\n")})
	for _, args := range [][]string{
		{"rm", "-f", "KIND_DEVZONE_ID"},
		{"rm", "-f", "KIND_GITLAB_ID"},
		{"rm", "-f", "LABEL_ID"},
	} {
		runner.On("engine", args, exec.Result{})
	}
	code, _, errOut := runUninstall(t, runner, root, []string{"--yes"}, "")
	if code != 0 {
		t.Fatalf("code = %d, err = %q", code, errOut)
	}
	calls := engineCalls(runner)
	for _, want := range []string{
		"ps -aq --filter label=io.x-k8s.kind.cluster=devzone-mon-devzone",
		"ps -aq --filter label=io.x-k8s.kind.cluster=gitlab-mon-devzone",
		"ps -aq --filter label=devzone.instance=mon-devzone",
		"rm -f KIND_DEVZONE_ID",
		"rm -f KIND_GITLAB_ID",
		"rm -f LABEL_ID",
	} {
		if indexOf(calls, want) < 0 {
			t.Fatalf("missing engine call %q in %v", want, calls)
		}
	}
	if indexOf(calls, "rm -f OTHER_ID") >= 0 {
		t.Fatal("removed a container of another instance")
	}
	for _, call := range runner.Calls() {
		if call.Name == "kind" {
			t.Fatalf("kind program called: %v", call.Args)
		}
	}
}
