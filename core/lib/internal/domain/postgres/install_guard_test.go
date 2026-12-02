package postgres

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// TestInstallWithoutGitOpsRepoStopsBeforeWrites checks the refusal of an
// installation whose process does not know any GitOps repository, before any
// write to the cluster or to a repository.
func TestInstallWithoutGitOpsRepoStopsBeforeWrites(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.onAdmin("host-cluster", []string{"get", "namespace", config.NamespaceArgoCD}, exec.Result{})
	f.t.Setenv("DEVZONE_ARGOCD_REPO", "")
	if code := Run(nil, f.opts, []string{"install"}); code != 1 {
		t.Fatalf("install: code %d, want 1", code)
	}
	want := "devzone : postgres : no GitOps repository declared,\ndeclare one first: devzone argocd init\n"
	if got := f.errOut.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	for _, call := range f.r.Calls() {
		if call.Name == "gh" {
			t.Fatalf("repository called without a declared address: %v", f.r.Calls())
		}
	}
}

// TestInstallArgoCDAbsentStopsBeforeWrites checks the refusal of an
// installation whose cluster does not run Argo CD, before any write.
func TestInstallArgoCDAbsentStopsBeforeWrites(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.onAdmin("host-cluster", []string{"get", "namespace", config.NamespaceArgoCD}, exec.Result{Code: 1})
	f.t.Setenv("DEVZONE_ARGOCD_REPO", gitOpsRepo)
	f.t.Setenv("DEVZONE_ARGOCD_REVISION", "v1.2.3")
	if code := Run(nil, f.opts, []string{"install"}); code != 1 {
		t.Fatalf("install: code %d, want 1", code)
	}
	want := "devzone : postgres : Argo CD is required but not running,\nplease run: devzone enable argocd\n"
	if got := f.errOut.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	for _, call := range f.r.Calls() {
		if call.Name == "gh" {
			t.Fatalf("repository called although Argo CD is not running: %v", f.r.Calls())
		}
	}
}

// TestInstallWaitTimeout checks the bounded wait of the shared Argo CD wait
// with an injected short timeout, before the rollout of any StatefulSet.
func TestInstallWaitTimeout(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=kind-devzone")
	f.contextReady("kind-devzone", "kind-devzone", "kind-devzone")
	f.noSecret()
	f.installClock()
	f.opts.RefreshTimeout = 10 * time.Second
	f.opts.RefreshInterval = 2 * time.Second
	f.programGitOps("kind-devzone", "v1.2.3", false, "")
	f.r.On("kubectl", []string{"--context", "devzone", "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-postgres", "-o", "jsonpath={.spec.source.targetRevision}"},
		exec.Result{Stdout: []byte("v0.0.0\n")})
	if code := Run(nil, f.opts, []string{"install"}); code != 1 {
		t.Fatalf("install: code %d, want 1", code)
	}
	want := "Argo CD did not apply devzone-postgres at v1.2.3 within 10s: check devzone argocd status\n"
	if got := f.errOut.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
	for _, call := range f.r.Calls() {
		if strings.Contains(strings.Join(call.Args, " "), "rollout status") {
			t.Fatalf("rollout started after a failed wait: %+v", call)
		}
	}
}

// TestInstallExistingSecret checks that an existing secret is never
// regenerated, and is copied to a 600 file without being displayed.
func TestInstallExistingSecret(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.on([]string{"get", "secret", "postgres-admin"}, exec.Result{})
	f.on([]string{"get", "secret", "postgres-admin", "-o", "jsonpath={.data.password}"},
		exec.Result{Stdout: []byte("YWRtaW4tZXhpc3RhbnQ=")})
	f.installClock()
	f.programGitOps("host-cluster", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	path := filepath.Join(f.root, ".devzone", "secrets", "postgres", "admin-password")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "admin-existant" {
		t.Fatalf("admin-password = %q, err %v", data, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v, err %v", info, err)
	}
	if strings.Contains(f.out.String()+f.errOut.String(), "admin-existant") {
		t.Fatal("the secret was displayed")
	}
	for _, call := range f.r.Calls() {
		if strings.Contains(strings.Join(call.Args, " "), "create secret") {
			t.Fatalf("secret recreated: %+v", call)
		}
		if strings.Contains(strings.Join(call.Args, " "), "admin-existant") {
			t.Fatalf("secret passed in call arguments: %+v", call)
		}
	}
}

// TestInstallUnreachableCluster checks that an unreachable chosen cluster
// stops the install before any resource is created.
func TestInstallUnreachableCluster(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=remote")
	f.t.Setenv("DEVZONE_ARGOCD_REPO", gitOpsRepo)
	f.t.Setenv("DEVZONE_ARGOCD_REVISION", "v1.2.3")
	f.onAdmin("remote", []string{"get", "namespace", config.NamespaceArgoCD}, exec.Result{})
	f.onRaw([]string{"--context", "remote", "--request-timeout=3s", "get", "--raw", "/readyz"}, exec.Result{Code: 1})
	if code := Run(nil, f.opts, []string{"install"}); code != 1 {
		t.Fatalf("install: code %d, want 1", code)
	}
	if !strings.Contains(f.errOut.String(), "cluster remote unreachable") {
		t.Fatalf("stderr = %q", f.errOut.String())
	}
	for _, call := range f.r.Calls() {
		if call.Name == "helm" {
			t.Fatalf("unexpected helm call: %+v", call)
		}
	}
}
