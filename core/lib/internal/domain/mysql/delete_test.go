package mysql

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// TestDeleteData checks the namespace deletion, the preserved root.env and the
// failure marker removal.
func TestDeleteData(t *testing.T) {
	f := newFixture(t)
	f.activeOn("host-cluster")
	f.onAdmin("host-cluster", []string{"delete", "namespace", ns, "--wait=true"}, exec.Result{})
	secrets := filepath.Join(f.root, ".devzone", "secrets", "mysql")
	if err := os.MkdirAll(secrets, 0o700); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(secrets, "root.env")), 0o755)
	if err := os.WriteFile(filepath.Join(secrets, "root.env"), []byte("MYSQL_PASSWORD=mdproot\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	marker := f.statePath + "-failed-mysql"
	_ = os.MkdirAll(filepath.Dir(marker), 0o755)
	if err := os.WriteFile(marker, []byte("mysql\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code := Run(nil, f.opts, []string{"delete-data", "--yes"}); code != 0 {
		t.Fatalf("delete-data: code %d, stderr %q", code, f.errOut.String())
	}
	assertCall(t, f.r.Calls(), "kubectl", f.adminArgs("host-cluster", []string{"delete", "namespace", ns, "--wait=true"}))
	if _, err := os.Stat(filepath.Join(secrets, "root.env")); err != nil {
		t.Fatalf("root.env removed: %v", err)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatalf("failure marker kept: %v", err)
	}
	if !strings.Contains(f.out.String(), "✔ namespace devzone-mysql and volume deleted; .devzone/secrets/mysql/root.env kept") {
		t.Fatalf("output = %q", f.out.String())
	}
}

// TestDeleteDataConfirmation checks the refusal outside a terminal and the
// abort on Enter before any deletion.
func TestDeleteDataConfirmation(t *testing.T) {
	f := newFixture(t)
	f.activeOn("host-cluster")
	if code := Run(nil, f.opts, []string{"delete-data"}); code != 2 ||
		!strings.Contains(f.errOut.String(), "confirmation needs a terminal: devzone mysql delete-data --yes") {
		t.Fatalf("delete-data: code %d, stderr %q", code, f.errOut.String())
	}
	for _, call := range f.r.Calls() {
		if strings.Contains(strings.Join(call.Args, " "), "delete namespace") {
			t.Fatalf("namespace deleted despite the refusal: %+v", call)
		}
	}
}

// TestDeleteDataTerminalAbort checks that Enter in a terminal aborts the
// deletion of the namespace and its volumes, as mysql.bats did.
func TestDeleteDataTerminalAbort(t *testing.T) {
	f := newFixture(t)
	f.activeOn("host-cluster")
	f.opts.Interactive = true
	f.opts.Stdin = strings.NewReader("\n")
	if code := Run(nil, f.opts, []string{"delete-data"}); code != 0 || !strings.Contains(f.out.String(), "Aborted") {
		t.Fatalf("abort: code %d, output %q", code, f.out.String())
	}
	for _, call := range f.r.Calls() {
		if strings.Contains(strings.Join(call.Args, " "), "delete namespace") {
			t.Fatalf("namespace deleted despite the abort: %+v", call)
		}
	}
}
