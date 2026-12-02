package mysql

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// assertNoRepositoryWrite fails when the calls write to the GitOps repository
// or apply, create or delete a resource in the cluster.
func assertNoRepositoryWrite(t *testing.T, calls []fake.Call) {
	t.Helper()
	for _, call := range calls {
		if call.Name == "gh" {
			t.Fatalf("repository called before the checks passed: %+v", call)
		}
		joined := strings.Join(call.Args, " ")
		for _, verb := range []string{"apply", "create", "patch", "delete"} {
			if call.Name == "kubectl" && strings.Contains(joined, verb) {
				t.Fatalf("cluster written before the checks passed: %+v", call)
			}
		}
	}
}

// TestInstallWithoutGitOpsRepoStopsBeforeWrites checks the refusal of an
// install whose process has no GitOps repository, before any write.
func TestInstallWithoutGitOpsRepoStopsBeforeWrites(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.t.Setenv("DEVZONE_ARGOCD_REPO", "")
	if code := Run(nil, f.opts, []string{"install"}); code != 1 {
		t.Fatalf("install: code %d, want 1", code)
	}
	want := "devzone : mysql : no GitOps repository declared,\ndeclare one first: devzone argocd init\n"
	if got := f.errOut.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	assertNoRepositoryWrite(t, f.r.Calls())
}

// TestInstallArgoCDAbsentStopsBeforeWrites checks the refusal when the cluster
// does not run Argo CD, decided by the namespace and not by local state.
func TestInstallArgoCDAbsentStopsBeforeWrites(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=on", "cluster=host-cluster", "argocd=on")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.t.Setenv("DEVZONE_ARGOCD_REPO", gitOpsRepo)
	f.t.Setenv("DEVZONE_ARGOCD_REVISION", "v1.2.3")
	f.onAdmin("host-cluster", []string{"get", "namespace", config.NamespaceArgoCD}, exec.Result{Code: 1})
	if code := Run(nil, f.opts, []string{"install"}); code != 1 {
		t.Fatalf("install: code %d, want 1", code)
	}
	want := "devzone : mysql : Argo CD is required but not running,\nplease run: devzone enable argocd\n"
	if got := f.errOut.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	assertNoRepositoryWrite(t, f.r.Calls())
}

// TestInstallWaitTimeout checks the bounded wait with an injected short delay,
// before the rollout of any StatefulSet.
func TestInstallWaitTimeout(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=off", "cluster=kind-devzone")
	f.contextReady("kind-devzone", "kind-devzone", "kind-devzone")
	f.noSecret()
	f.noStatefulSet()
	f.installClock()
	f.opts.RefreshTimeout = 10 * time.Second
	f.opts.RefreshInterval = 2 * time.Second
	f.programGitOps("kind-devzone", "v1.2.3", false, "")
	f.r.On("kubectl", []string{"--context", "devzone", "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-mysql", "-o", "jsonpath={.spec.source.targetRevision}"},
		exec.Result{Stdout: []byte("v0.0.0\n")})
	if code := Run(nil, f.opts, []string{"install"}); code != 1 {
		t.Fatalf("install: code %d, want 1", code)
	}
	want := "Argo CD did not apply devzone-mysql at v1.2.3 within 10s: check devzone argocd status\n"
	if got := f.errOut.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	for _, call := range f.r.Calls() {
		if strings.Contains(strings.Join(call.Args, " "), "rollout status") {
			t.Fatalf("rollout started after a failed wait: %+v", call)
		}
	}
}

// TestInstallExistingSecret checks that an existing administrator secret is
// never regenerated nor displayed, in the output or in any call argument.
func TestInstallExistingSecret(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.rootReady("mdproot")
	f.noStatefulSet()
	f.installClock()
	f.programGitOps("host-cluster", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	data, err := os.ReadFile(filepath.Join(f.root, ".devzone", "secrets", "mysql", "admin-password"))
	if err != nil || string(data) != "mdproot" {
		t.Fatalf("admin-password = %q, err %v", data, err)
	}
	if strings.Contains(f.out.String()+f.errOut.String(), "mdproot") {
		t.Fatal("the secret was displayed")
	}
	for _, call := range f.r.Calls() {
		joined := strings.Join(call.Args, " ")
		if strings.Contains(joined, "create secret") {
			t.Fatalf("secret recreated: %+v", call)
		}
		if strings.Contains(joined, "mdproot") {
			t.Fatalf("secret passed in call arguments: %+v", call)
		}
	}
}

// TestInstallSeveralVolumes checks the refusal when more than one PVC exists,
// before any Application is written.
func TestInstallSeveralVolumes(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.noSecret()
	f.noStatefulSet()
	f.programPVCs("data-mysql-0", "donnees-mysql-0")
	f.programGitOps("host-cluster", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 2 {
		t.Fatalf("install: code %d, want 2", code)
	}
	for _, want := range []string{"data-mysql-0", "donnees-mysql-0", "devzone mysql volume <name>"} {
		if !strings.Contains(f.errOut.String(), want) {
			t.Errorf("stderr %q misses %q", f.errOut.String(), want)
		}
	}
	for _, call := range f.r.Calls() {
		if call.Name == "gh" || call.Name == "helm" {
			t.Fatalf("Application written despite the ambiguous claim: %+v", call)
		}
	}
}
