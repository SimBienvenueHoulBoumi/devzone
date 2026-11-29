package gitlab

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/internal/platform/kube"
)

// appliedApplicationManifest returns the manifest sent by install to the
// Application apply call, failing the test when no such call was recorded.
func appliedApplicationManifest(t *testing.T, f *fixture) string {
	t.Helper()
	for _, c := range f.r.Calls() {
		if c.Name != "kubectl" || c.Opts.Stdin == nil ||
			strings.Join(c.Args, " ") != "--context devzone -n devzone-argocd apply -f -" {
			continue
		}
		data, err := io.ReadAll(c.Opts.Stdin)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	t.Fatalf("no Application apply in %v", f.calls())
	return ""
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
			case "apply", "create", "delete", "patch":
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
	if !f.hasCall("-n devzone-argocd apply -f -") {
		t.Fatalf("Application not declared: %v", f.calls())
	}
	manifest := appliedApplicationManifest(t, f)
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
	if !f.hasCall("-n devzone-argocd apply -f -") {
		t.Errorf("Application not declared: %v", f.calls())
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
		"get", "application.argoproj.io", "devzone-gitlab"}, exec.Result{Code: 1})
	if code := f.run("install"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, f.errStr())
	}
	manifest := appliedApplicationManifest(t, f)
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

// TestInstallCommandErrorShowsStderr checks that a failed Application apply
// reports the command's text and the name of the step, not just its status.
func TestInstallCommandErrorShowsStderr(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	reason := "admission webhook denied the request"
	f.r.On("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd", "apply", "-f", "-"},
		exec.Result{Code: 1, Stderr: []byte(reason)})
	if code := f.run("install"); code == 0 {
		t.Fatal("code = 0, want failure")
	}
	if !strings.Contains(f.errStr(), reason) || !strings.Contains(f.errStr(), "Application devzone-gitlab") {
		t.Errorf("stderr = %q, want the reason and the step", f.errStr())
	}
}
