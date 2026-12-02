package mysql

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// noStatefulSet programs a missing StatefulSet so install creates the chart.
func (f *fixture) noStatefulSet() {
	f.on([]string{"get", "statefulset", "mysql"}, exec.Result{Code: 1})
}

// programPVCs programs the list of PVCs returned by kubectl.
func (f *fixture) programPVCs(names ...string) {
	f.on([]string{"get", "pvc", "-o", "jsonpath=" + volumeJSONPath},
		exec.Result{Stdout: []byte(strings.Join(names, "\n") + "\n")})
}

// writtenApplication decodes the manifest the install wrote in the GitOps
// repository, so a test can check what Argo CD will apply.
func writtenApplication(t *testing.T, calls []fake.Call) string {
	t.Helper()
	for _, call := range calls {
		if call.Name != "gh" {
			continue
		}
		for _, arg := range call.Args {
			if !strings.HasPrefix(arg, "content=") {
				continue
			}
			data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(arg, "content="))
			if err != nil {
				t.Fatalf("decode content: %v", err)
			}
			return string(data)
		}
	}
	t.Fatalf("no Application written in the GitOps repository: %+v", calls)
	return ""
}

// TestInstallWritesApplicationThroughGitOps checks the full install path with
// the repository given only by the environment, as in the pod: the Application
// is written in the GitOps repository, no helm program runs, no Application is
// applied directly and the wait and the rollout follow.
func TestInstallWritesApplicationThroughGitOps(t *testing.T) {
	f := newFixture(t)
	if _, err := os.Stat(filepath.Join(f.root, ".argocd.conf")); !os.IsNotExist(err) {
		t.Fatalf("the test must use the pod environment only: .argocd.conf present (%v)", err)
	}
	f.saveState("mysql=off", "cluster=kind-devzone")
	f.contextReady("kind-devzone", "kind-devzone", "kind-devzone")
	f.noSecret()
	f.noStatefulSet()
	f.installClock()
	f.programGitOps("kind-devzone", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	manifest := writtenApplication(t, f.r.Calls())
	for _, want := range []string{"name: devzone-mysql", "targetRevision: v1.2.3", "path: charts/devzone-mysql"} {
		if !strings.Contains(manifest, want) {
			t.Errorf("Application manifest %q misses %q", manifest, want)
		}
	}
	waited := false
	for _, call := range f.r.Calls() {
		joined := strings.Join(call.Args, " ")
		if call.Name == "helm" {
			t.Fatalf("install launched helm: %v", call)
		}
		if call.Name == "kubectl" && strings.Contains(joined, "apply") &&
			strings.Contains(joined, "application.argoproj.io") {
			t.Fatalf("Application applied directly: %v", call)
		}
		if call.Name == "kubectl" && strings.Contains(joined, config.NamespaceArgoCD) &&
			strings.Contains(joined, "jsonpath={.spec.source.targetRevision}") {
			waited = true
		}
	}
	if !waited {
		t.Fatalf("the Application revision was not waited for: %+v", f.r.Calls())
	}
	if !strings.Contains(f.out.String(), "✔ MySQL ready: 127.0.0.1:3306 in the container") {
		t.Fatalf("output = %q", f.out.String())
	}
	assertCall(t, f.r.Calls(), "kubectl", []string{"--context", "devzone", "-n", ns, "rollout", "status", "statefulset/mysql", "--timeout=10s"})
}

// TestInstallReusesClaim checks that an existing PVC prefix reaches the
// Application parameters, without any direct chart installation.
func TestInstallReusesClaim(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.noSecret()
	f.noStatefulSet()
	f.programPVCs("data-mysql-0")
	f.installClock()
	f.programGitOps("host-cluster", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	manifest := writtenApplication(t, f.r.Calls())
	if !strings.Contains(manifest, `name: claim`) || !strings.Contains(manifest, `value: "data"`) {
		t.Fatalf("claim data not written in the Application: %s", manifest)
	}
}

// TestInstallAdoptsExistingApplication checks that an existing Application
// keeps its release name and that nothing is deleted or installed directly.
func TestInstallAdoptsExistingApplication(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.noSecret()
	f.noStatefulSet()
	f.installClock()
	f.programGitOps("host-cluster", "v1.2.3", true, "mysql-adopte")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	if !strings.Contains(writtenApplication(t, f.r.Calls()), "releaseName: mysql-adopte") {
		t.Fatalf("the existing release was not kept: %+v", f.r.Calls())
	}
	for _, call := range f.r.Calls() {
		joined := strings.Join(call.Args, " ")
		if call.Name == "helm" || (call.Name == "kubectl" && strings.Contains(joined, "delete")) {
			t.Fatalf("existing installation touched: %+v", call)
		}
	}
}

// TestInstallOnHostCluster checks that no kind cluster is created and the
// administrator context of the chosen cluster is used.
func TestInstallOnHostCluster(t *testing.T) {
	f := newFixture(t)
	f.saveState("mysql=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.noSecret()
	f.noStatefulSet()
	f.installClock()
	f.programGitOps("host-cluster", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	for _, call := range f.r.Calls() {
		if call.Name == "kind" && len(call.Args) > 0 && call.Args[0] == "create" {
			t.Fatalf("unexpected kind creation: %+v", call)
		}
	}
}
