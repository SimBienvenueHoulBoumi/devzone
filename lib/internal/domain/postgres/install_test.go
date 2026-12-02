package postgres

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// noSecret programs a missing postgres-admin secret so install creates one.
func (f *fixture) noSecret() {
	f.on([]string{"get", "secret", "postgres-admin"}, exec.Result{Code: 1})
}

// gitOpsRepo is the GitOps repository declared by the install tests.
const gitOpsRepo = "https://github.com/x/devzone-argocd.git"

// advancingClock is a test clock that moves forward by each injected sleep,
// so a wait can reach its deadline without waiting on the wall clock.
type advancingClock struct{ t time.Time }

// now returns the current instant of the advancing clock.
func (c *advancingClock) now() time.Time { return c.t }

// sleep moves the clock forward by d without blocking the test.
func (c *advancingClock) sleep(d time.Duration) { c.t = c.t.Add(d) }

// installClock builds the advancing clock and bounds of the Argo CD wait of an
// install: no test depends on the wall clock.
func (f *fixture) installClock() {
	clock := &advancingClock{t: time.Unix(0, 0)}
	f.opts.Sleep = clock.sleep
	f.opts.Now = clock.now
	f.opts.RefreshTimeout = 300 * time.Second
	f.opts.RefreshInterval = 5 * time.Second
}

// programGitOps answers the GitOps repository and the wait of the
// devzone-postgres Application of the installation under test. It declares the
// repository only in the environment, as the pod receives it.
func (f *fixture) programGitOps(ctxName, revision string, found bool, releaseName string) {
	f.t.Setenv("DEVZONE_ARGOCD_REPO", gitOpsRepo)
	f.t.Setenv("DEVZONE_ARGOCD_REVISION", revision)
	f.onAdmin(ctxName, []string{"get", "namespace", config.NamespaceArgoCD}, exec.Result{})
	f.r.On("gh", []string{"api", "repos/x/devzone-argocd/contents/apps/devzone-postgres.yaml", "--jq", ".sha"}, exec.Result{})
	f.r.On("gh", nil, exec.Result{})
	read := exec.Result{Stderr: []byte("Error from server (NotFound): applications.argoproj.io \"devzone-postgres\" not found"), Code: 1}
	if found {
		read = exec.Result{Stdout: []byte(`{"spec":{"source":{"helm":{"releaseName":"` + releaseName + `"}}}}`)}
	}
	f.r.On("kubectl", []string{"--context", "devzone", "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-postgres", "-o", "json"}, read)
	f.r.On("kubectl", []string{"--context", "devzone", "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-postgres", "-o", "jsonpath={.spec.source.targetRevision}"},
		exec.Result{Stdout: []byte(revision + "\n")})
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

// execResultCode returns a failed command result.
func execResultCode(code int) exec.Result { return exec.Result{Code: code} }

// TestInstallWritesApplicationThroughGitOps checks the full install path with
// the repository given only by the environment, as in the pod: the Application
// is written in the GitOps repository, no helm program runs, no Application is
// applied directly and the wait and the rollout follow.
func TestInstallWritesApplicationThroughGitOps(t *testing.T) {
	f := newFixture(t)
	if _, err := os.Stat(filepath.Join(f.root, ".argocd.conf")); !os.IsNotExist(err) {
		t.Fatalf("the test must use the pod environment only: .argocd.conf present (%v)", err)
	}
	f.saveState("postgres=off", "cluster=kind-devzone")
	f.contextReady("kind-devzone", "kind-devzone", "kind-devzone")
	f.noSecret()
	f.installClock()
	f.programGitOps("kind-devzone", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	for _, call := range f.r.Calls() {
		if call.Name == "helm" {
			t.Fatalf("install launched helm: %v", call)
		}
		if call.Name == "kubectl" && strings.Contains(strings.Join(call.Args, " "), "apply") &&
			strings.Contains(strings.Join(call.Args, " "), "application.argoproj.io") {
			t.Fatalf("Application applied directly: %v", call)
		}
	}
	manifest := writtenApplication(t, f.r.Calls())
	if !strings.Contains(manifest, "targetRevision: v1.2.3") ||
		!strings.Contains(manifest, "path: charts/devzone-postgres") {
		t.Fatalf("unexpected Application manifest: %s", manifest)
	}
	if strings.Contains(manifest, "prune: true") || strings.Contains(manifest, "selfHeal: true") {
		t.Fatalf("unsafe first installation policy: %s", manifest)
	}
	if !strings.Contains(f.out.String(), "✔ PostgreSQL ready: 127.0.0.1:5432 in the container") {
		t.Fatalf("output = %q", f.out.String())
	}
}

// TestInstallAdoptsExistingApplication checks that an existing devzone-postgres
// Application keeps its release name, so an installation posed by an older
// path is adopted without deleting anything.
func TestInstallAdoptsExistingApplication(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=kind-devzone")
	f.contextReady("kind-devzone", "kind-devzone", "kind-devzone")
	f.noSecret()
	f.installClock()
	f.programGitOps("kind-devzone", "v1.2.3", true, "postgres-adopte")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	found := false
	for _, call := range f.r.Calls() {
		if call.Name == "kubectl" && strings.Contains(strings.Join(call.Args, " "), "delete") {
			t.Fatalf("an existing installation was deleted: %v", call)
		}
		if call.Name == "kubectl" && strings.Contains(strings.Join(call.Args, " "), "application.argoproj.io") &&
			strings.Contains(strings.Join(call.Args, " "), "get") &&
			strings.Contains(strings.Join(call.Args, " "), "json") &&
			!strings.Contains(strings.Join(call.Args, " "), "jsonpath") {
			found = true
		}
	}
	if !found {
		t.Fatalf("the existing Application was not read: %v", f.r.Calls())
	}
	if !strings.Contains(writtenApplication(t, f.r.Calls()), "releaseName: postgres-adopte") {
		t.Fatalf("the existing release was not kept: %+v", f.r.Calls())
	}
	for _, call := range f.r.Calls() {
		if call.Name == "helm" {
			t.Fatalf("install launched helm: %v", call)
		}
	}
}

// TestInstallCreatesKind checks the full install path on a fresh dedicated
// kind cluster: the GitOps checks, the namespace, the secret, the Argo CD
// Application, the rollout and the relay.
func TestInstallCreatesKind(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=kind-devzone")
	f.contextReady("kind-devzone", "kind-devzone", "kind-devzone")
	f.noSecret()
	f.installClock()
	f.programGitOps("kind-devzone", "v1.2.3", false, "")
	if code := Run(nil, f.opts, []string{"install"}); code != 0 {
		t.Fatalf("install: code %d, stderr %q", code, f.errOut.String())
	}
	out := f.out.String()
	for _, want := range []string{
		"▶ Creating the kind devzone cluster (about 1 min)…",
		"▶ PostgreSQL on cluster kind-devzone (namespace devzone-postgres)…",
		"▶ Waiting for PostgreSQL (timeout 300s)…",
		"✔ PostgreSQL ready: 127.0.0.1:5432 in the container",
		"  Database for a project: devzone postgres create <project>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q misses %q", out, want)
		}
	}
	assertCall(t, f.r.Calls(), "kind", []string{"create", "cluster", "--name", "devzone", "--wait", "120s"})
	assertCall(t, f.r.Calls(), "kubectl", f.adminArgs("kind-devzone", []string{"apply", "-f", "-"}))
	for _, call := range f.r.Calls() {
		if call.Name == "helm" {
			t.Fatalf("install launched helm: %v", call)
		}
	}
	if len(f.launches) != 1 || f.launches[0].ports[0] != "5432:5432" || f.launches[0].ctxName != "kind-devzone" {
		t.Fatalf("relay launches = %+v", f.launches)
	}
}

// TestInstallOnHostCluster checks that a host cluster install never creates a
// kind cluster and uses the administrator context of that cluster.
func TestInstallOnHostCluster(t *testing.T) {
	f := newFixture(t)
	f.saveState("postgres=off", "cluster=host-cluster")
	f.contextReady("host-cluster", "host-cluster", "host-cluster")
	f.noSecret()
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
	assertCall(t, f.r.Calls(), "kubectl", f.adminArgs("host-cluster",
		[]string{"create", "namespace", ns, "--dry-run=client", "-o", "yaml"}))
}
