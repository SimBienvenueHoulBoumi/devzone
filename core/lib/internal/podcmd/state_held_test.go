package podcmd

import (
	"bytes"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"os"
	"path/filepath"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/cli"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/state"
)

// heldLine runs "state held <module>" on a state file holding text, and
// returns what it printed.
func heldLine(t *testing.T, text, module string) string {
	t.Helper()
	return heldLineIn(t, text, module, true)
}

// heldLineIn runs the held check against a fake cluster where the Application
// devzone-<module> exists or not: the decision reads the cluster, not the state.
func heldLineIn(t *testing.T, text, module string, applicationExists bool) string {
	t.Helper()
	runner := fake.New()
	code := 0
	var stderr []byte
	if !applicationExists {
		code, stderr = 1, []byte("Error from server (NotFound): not found")
	}
	runner.On("kubectl", []string{"-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-" + module},
		exec.Result{Code: code, Stderr: stderr})
	path := config.Modules(tempDevzone(t))
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	out := &bytes.Buffer{}
	ctx := &cli.Context{Args: []string{"held", module}, Out: out, Err: &bytes.Buffer{}, Runner: runner}
	if code := runStateHeld(ctx, state.At(path)); code != 0 {
		t.Fatalf("held %s: code %d", module, code)
	}
	return out.String()
}

// TestStateHeldByArgoCD checks that a service on with Argo CD on is reported
// as held by an Application, for each service that Argo CD drives.
func TestStateHeldByArgoCD(t *testing.T) {
	for _, module := range []string{"gitlab", "postgres", "mysql"} {
		got := heldLine(t, module+"=on\nargocd=on\n", module)
		if got != "tenu par Argo CD : Application devzone-"+module+"\n" {
			t.Fatalf("%s: line = %q", module, got)
		}
	}
}

// TestStateHeldNothingElse checks that no line is printed when Argo CD is off,
// the module is off, or the module is not a service held by Argo CD.
func TestStateHeldNothingElse(t *testing.T) {
	cases := map[string]struct{ text, module string }{
		"module off":    {"gitlab=off\nargocd=on\n", "gitlab"},
		"not a service": {"kubernetes=on\nargocd=on\n", "kubernetes"},
	}
	for name, c := range cases {
		if got := heldLine(t, c.text, c.module); got != "" {
			t.Fatalf("%s: printed %q", name, got)
		}
	}
}

// TestStateHeldFollowsTheCluster checks that the line depends on the Application
// in the cluster, not on the argocd line of the state file.
func TestStateHeldFollowsTheCluster(t *testing.T) {
	if got := heldLineIn(t, "gitlab=on\nargocd=off\n", "gitlab", true); got == "" {
		t.Fatal("an Application in the cluster must be reported even when the state says argocd off")
	}
	if got := heldLineIn(t, "gitlab=on\nargocd=on\n", "gitlab", false); got != "" {
		t.Fatalf("no Application in the cluster must print nothing, printed %q", got)
	}
}
