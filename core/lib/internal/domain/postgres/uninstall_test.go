package postgres

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// TestUninstallRemovesNamespace checks that uninstall deletes the namespace and
// the dedicated kind cluster and removes the local secrets.
func TestUninstallRemovesNamespace(t *testing.T) {
	f := newFixture(t)
	f.activeOn("kind-devzone")
	f.onAdmin("kind-devzone", []string{"delete", "namespace", ns, "--wait=true"}, exec.Result{})
	f.r.On("kind", []string{"get", "clusters"}, exec.Result{Stdout: []byte("devzone\n")})
	f.onAdmin("kind-devzone", []string{"get", "namespaces", "-l",
		"app.kubernetes.io/managed-by=devzone", "-o", "name"}, exec.Result{})
	secrets := filepath.Join(f.root, ".devzone", "secrets", "postgres")
	if err := os.MkdirAll(secrets, 0o700); err != nil {
		t.Fatal(err)
	}
	if code := Run(nil, f.opts, []string{"uninstall"}); code != 0 {
		t.Fatalf("uninstall: code %d, stderr %q", code, f.errOut.String())
	}
	assertCall(t, f.r.Calls(), "kubectl", f.adminArgs("kind-devzone", []string{"delete", "namespace", ns, "--wait=true"}))
	assertCall(t, f.r.Calls(), "kind", []string{"delete", "cluster", "--name", "devzone"})
	if _, err := os.Stat(secrets); !os.IsNotExist(err) {
		t.Fatalf("secrets still present: %v", err)
	}
	if !strings.Contains(f.out.String(), "✔ PostgreSQL uninstalled.") {
		t.Fatalf("output = %q", f.out.String())
	}
}

// TestUninstallKeepsKind checks that a shared cluster is never released, on a
// dedicated cluster with other devzone namespaces nor on a host cluster.
func TestUninstallKeepsKind(t *testing.T) {
	f := newFixture(t)
	f.activeOn("kind-devzone")
	f.r.On("kind", []string{"get", "clusters"}, exec.Result{Stdout: []byte("devzone\n")})
	f.onAdmin("kind-devzone", []string{"get", "namespaces", "-l",
		"app.kubernetes.io/managed-by=devzone", "-o", "name"},
		exec.Result{Stdout: []byte("namespace/autre\n")})
	Run(nil, f.opts, []string{"uninstall"})
	for _, call := range f.r.Calls() {
		if call.Name == "kind" && len(call.Args) > 0 && call.Args[0] == "delete" {
			t.Fatalf("kind cluster deleted: %+v", call)
		}
	}
	f.activeOn("host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.onAdmin("host-cluster", []string{"delete", "namespace", ns, "--wait=true"}, exec.Result{})
	Run(nil, f.opts, []string{"uninstall"})
	assertCall(t, f.r.Calls(), "kubectl", f.adminArgs("host-cluster",
		[]string{"delete", "namespace", ns, "--wait=true"}))
	for _, call := range f.r.Calls() {
		if call.Name == "kind" && len(call.Args) > 0 && call.Args[0] == "delete" {
			t.Fatalf("host cluster deleted: %+v", call)
		}
	}
}
