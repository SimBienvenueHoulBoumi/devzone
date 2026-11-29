package gitlab

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/internal/platform/kube"
)

// writtenApplicationManifest returns the manifest that install wrote into the
// GitOps repository, failing the test when no write was recorded.
func writtenApplicationManifest(t *testing.T, f *fixture) string {
	t.Helper()
	for _, c := range f.r.Calls() {
		if c.Name != "gh" {
			continue
		}
		for _, arg := range c.Args {
			if !strings.HasPrefix(arg, "content=") {
				continue
			}
			data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(arg, "content="))
			if err != nil {
				t.Fatal(err)
			}
			return string(data)
		}
	}
	t.Fatalf("no Application written in %v", f.calls())
	return ""
}

// assertNoApplicationApply checks that no test wrote the service Application
// straight into the cluster: Argo CD must apply the file from the repository.
func assertNoApplicationApply(t *testing.T, f *fixture) {
	t.Helper()
	for _, c := range f.calls() {
		if strings.Contains(c, "--context devzone -n devzone-argocd apply -f -") {
			t.Errorf("Application applied directly: %s", c)
		}
	}
}

// assertNoProgramCalls checks that the fake runner never launched a program.
func assertNoProgramCalls(t *testing.T, f *fixture, program string) {
	t.Helper()
	for _, c := range f.r.Calls() {
		if c.Name == program {
			t.Errorf("%s launched although only Argo CD may install: %v", program, f.calls())
		}
	}
}

// assertNoKubectlWrites checks that no kubectl call changed the cluster.
func assertNoKubectlWrites(t *testing.T, f *fixture) {
	t.Helper()
	for _, c := range f.r.Calls() {
		if c.Name != "kubectl" {
			continue
		}
		for _, arg := range c.Args {
			switch arg {
			case "apply", "annotate", "create", "delete", "patch":
				t.Errorf("kubectl %s before the Argo CD check: %v", arg, f.calls())
			}
		}
	}
}

// TestInstallFromClusterWithoutLocalState replays the real trial: the local
// state has no Argo CD line, no charts folder exists, but the namespace is in
// the cluster and an Application already holds the adopted GitLab.
func TestInstallFromClusterWithoutLocalState(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	f.writeFile(".devzone.modules", "gitlab=on\n")
	if _, err := os.Stat(f.root + "/charts"); !os.IsNotExist(err) {
		t.Fatalf("a local charts folder exists: %v", err)
	}
	f.r.On("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd",
		"get", "application.argoproj.io", "devzone-gitlab"}, exec.Result{})
	f.r.On("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd",
		"get", "application.argoproj.io", "devzone-gitlab", "-o", "jsonpath={.spec.source.helm.releaseName}"},
		exec.Result{Stdout: []byte("gitlab-adoptee\n")})
	if code := f.run("install"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, f.errStr())
	}
	assertNoApplicationApply(t, f)
	manifest := writtenApplicationManifest(t, f)
	if !strings.Contains(manifest, "      releaseName: gitlab-adoptee") {
		t.Errorf("existing release name not reused:\n%s", manifest)
	}
	for _, want := range []string{
		"- name: gitlab-runner.gitlabUrl",
		`value: "http://gitlab-webservice-default.devzone-gitlab.svc:8181"`,
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("runner URL missing (%q):\n%s", want, manifest)
		}
	}
	assertNoProgramCalls(t, f, "helm")
}

// TestInstallArgoCDAbsentStopsBeforeWrites checks the Argo CD-required message
// and that a missing namespace prevents every write and every install program.
func TestInstallArgoCDAbsentStopsBeforeWrites(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	f.writeFile(".devzone.modules", "argocd=on\n")
	f.r.On("kubectl", []string{"--kubeconfig=" + kube.AdminKubeconfig("devzone-services"),
		"--context", "devzone-services", "get", "namespace", "devzone-argocd"}, exec.Result{Code: 1})
	if code := f.run("install"); code != 1 {
		t.Fatalf("code = %d, want 1; stderr = %q", code, f.errStr())
	}
	want := "devzone : gitlab : Argo CD is required but not running,\nplease run: devzone enable argocd\n"
	if f.errStr() != want {
		t.Errorf("stderr = %q, want %q", f.errStr(), want)
	}
	assertNoProgramCalls(t, f, "helm")
	assertNoKubectlWrites(t, f)
}

// TestInstallClusterOverridesLocalStateOff checks that a local argocd=off
// cannot suppress the Application when the namespace exists in the cluster.
func TestInstallClusterOverridesLocalStateOff(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	f.writeFile(".devzone.modules", "argocd=off\n")
	if code := f.run("install"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, f.errStr())
	}
	assertNoApplicationApply(t, f)
	if manifest := writtenApplicationManifest(t, f); !strings.Contains(manifest, "name: devzone-gitlab") {
		t.Errorf("Application not written: %s", manifest)
	}
	assertNoProgramCalls(t, f, "helm")
}

// TestInstallFirstApplicationAutomatedWithoutPruning checks that a first
// deployment declares the Application with automated sync, without prune and
// without self-heal, as before.
func TestInstallFirstApplicationAutomatedWithoutPruning(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	f.r.On("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd",
		"get", "application.argoproj.io", "devzone-gitlab"}, exec.Result{Code: 1, Stderr: []byte("Error from server (NotFound): not found")})
	if code := f.run("install"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, f.errStr())
	}
	manifest := writtenApplicationManifest(t, f)
	for _, want := range []string{"    automated:\n      prune: false\n      selfHeal: false\n", "      - PruneLast=true"} {
		if !strings.Contains(manifest, want) {
			t.Errorf("first install lacks %q:\n%s", want, manifest)
		}
	}
	for _, forbidden := range []string{"prune: true", "selfHeal: true"} {
		if strings.Contains(manifest, forbidden) {
			t.Errorf("first install must not prune or self-heal:\n%s", manifest)
		}
	}
}

// TestInstallGitOpsWriteFailureStops checks that a refused repository write
// stops the installation and names the Application and the repository.
func TestInstallGitOpsWriteFailureStops(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	f.r.OnError("gh", nil, exec.Result{}, errors.New("repository write refused"))
	if code := f.run("install"); code == 0 {
		t.Fatal("code = 0, want failure")
	}
	if !strings.Contains(f.errStr(), "application devzone-gitlab not written to the GitOps repository") {
		t.Errorf("stderr = %q", f.errStr())
	}
	assertNoApplicationApply(t, f)
}

// TestInstallUsesEnvRepoWithoutConfigFile checks that the repository address
// alone is enough: install writes the Application to that repository, asks for
// a hard refresh and waits for the revision without applying anything itself.
func TestInstallUsesEnvRepoWithoutConfigFile(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	if _, err := os.Stat(f.root + "/.argocd.conf"); !os.IsNotExist(err) {
		t.Fatalf("an Argo CD config file exists: %v", err)
	}
	if code := f.run("install"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, f.errStr())
	}
	assertNoApplicationApply(t, f)
	if !f.hasCall("repos/x/devzone-argocd/contents/apps%2Fdevzone-gitlab.yaml") {
		t.Errorf("the environment repository was not used: %v", f.calls())
	}
	if !f.hasCall("annotate application.argoproj.io devzone argocd.argoproj.io/refresh=hard --overwrite") {
		t.Errorf("the root Application was not hard-refreshed: %v", f.calls())
	}
	if !f.hasCall("get application.argoproj.io devzone-gitlab -o jsonpath={.spec.source.targetRevision}") {
		t.Errorf("the applied revision was not awaited: %v", f.calls())
	}
}

// TestWaitApplicationRevisionTimeout reports the exact bounded-wait message
// after the injected refresh timeout, without depending on the wall clock.
func TestWaitApplicationRevisionTimeout(t *testing.T) {
	f := newFixture(t)
	f.r.On("kubectl", nil, exec.Result{Stdout: []byte("v0.0.0\n")})
	opts := f.opts()
	opts.RefreshTimeout = 10 * time.Second
	opts.RefreshInterval = 2 * time.Second
	r := newRun(context.Background(), opts)
	if code := r.waitApplicationRevision("v1.2.3"); code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	want := "Argo CD did not apply devzone-gitlab at v1.2.3 within 10s: check devzone argocd status\n"
	if got := f.errStr(); got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
}

// TestInstallWithoutGitOpsRepoStopsBeforeWrites checks that the missing
// repository is reported right after the memory check, before any write to
// the cluster or to a repository.
func TestInstallWithoutGitOpsRepoStopsBeforeWrites(t *testing.T) {
	f := newFixture(t)
	f.tb.Setenv("DEVZONE_ARGOCD_REPO", "")
	f.programCurrentContext("devzone-services")
	f.programMemory("16777216Ki\n")
	if code := f.run("install"); code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	want := "devzone : gitlab : no GitOps repository declared,\ndeclare one first: devzone argocd init\n"
	if got := f.errStr(); got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
	assertNoKubectlWrites(t, f)
	for _, c := range f.r.Calls() {
		if c.Name == "gh" {
			t.Errorf("repository called without an address: %v", f.calls())
		}
	}
}
