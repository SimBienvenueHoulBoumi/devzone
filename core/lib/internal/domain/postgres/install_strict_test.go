package postgres

import (
	"errors"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// errNetworkUnavailable simulates a git ls-remote failure.
var errNetworkUnavailable = errors.New("network unavailable")

// TestInstallUnknownRevisionFails checks that postgres does not fall back to a
// direct chart installation when Argo CD is on without a usable revision. The
// recorded calls prove that no data was touched after the failure.
func TestInstallUnknownRevisionFails(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=kind-devzone")
	f.contextReady("kind-devzone", "kind-devzone", "kind-devzone")
	f.onAdmin("kind-devzone", []string{"get", "namespace", config.NamespaceArgoCD}, exec.Result{})
	f.t.Setenv("DEVZONE_ARGOCD_REPO", gitOpsRepo)
	f.t.Setenv("DEVZONE_REPO_URL", "https://github.com/x/devzone.git")
	f.r.OnError("git", []string{"ls-remote", "--tags", "--refs", "https://github.com/x/devzone.git"}, exec.Result{}, errNetworkUnavailable)
	if code := Run(nil, f.opts, []string{"install"}); code == 0 {
		t.Fatalf("install: code 0, want a failure (output %q)", f.out.String())
	}
	if !strings.Contains(f.errOut.String(), "cannot resolve the chart revision") {
		t.Fatalf("unclear failure: %q", f.errOut.String())
	}
	for _, call := range f.r.Calls() {
		if call.Name == "helm" {
			t.Fatalf("installation continued after the revision failure: %v", f.r.Calls())
		}
		if call.Name == "kubectl" && strings.Contains(strings.Join(call.Args, " "), "create secret") {
			t.Fatalf("a secret was created after the revision failure: %v", f.r.Calls())
		}
	}
}
