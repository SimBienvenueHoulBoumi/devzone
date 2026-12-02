package gitlab

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// TestApplicationManifestFromConf checks that the Application holds the
// repository designated in .devzone/config/argocd.conf, not a repository written in the Go
// code (gitlab-argocd.bats "Application devzone-gitlab").
func TestApplicationManifestFromConf(t *testing.T) {
	f := newFixture(t)
	f.writeFile(".devzone/config/argocd.conf", "[argocd]\nrepo = https://github.com/x/devzone-argocd.git\n")
	f.writeFile("package.json", `{"version": "1.2.3"}`+"\n")
	r := newRun(nil, f.opts())
	if got := r.gitopsRepo(); got != "https://github.com/x/devzone-argocd.git" {
		t.Errorf("gitopsRepo from .devzone/config/argocd.conf = %q", got)
	}
	if got := r.repoURL(); got != "https://github.com/SimBienvenueHoulBoumi/devzone.git" {
		t.Errorf("default repoURL = %q", got)
	}
	t.Setenv("DEVZONE_REPO_URL", "https://github.com/env/devzone.git")
	if got := r.repoURL(); got != "https://github.com/env/devzone.git" {
		t.Errorf("repoURL = %q, want the environment", got)
	}
	manifest := applicationManifest("devzone-gitlab", r.repoURL(), "v1.2.3",
		"gitlab-runner.gitlabUrl=http://gitlab-webservice-default.devzone-gitlab.svc:8181")
	for _, want := range []string{
		"kind: Application", "name: devzone-gitlab", "namespace: devzone-argocd",
		"repoURL: https://github.com/env/devzone.git", "targetRevision: v1.2.3",
		"path: charts/devzone-gitlab", "namespace: devzone-gitlab",
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("manifest lacks %q:\n%s", want, manifest)
		}
	}
}

// TestGitOpsWriteUsesConfRepo checks that the GitOps write encodes the
// Application with the repository of .devzone/config/argocd.conf in the API call.
func TestGitOpsWriteUsesConfRepo(t *testing.T) {
	f := newFixture(t)
	installedApplication(f)
	f.programInstallFull()
	f.writeFile("package.json", `{"version": "1.2.3"}`+"\n")
	f.writeFile(".devzone/config/argocd.conf", "[argocd]\nrepo=https://github.com/x/devzone-argocd.git\n")
	f.r.On("gh", nil, exec.Result{})
	if code := f.run("install"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, f.errStr())
	}
	for _, call := range f.r.Calls() {
		if call.Name != "gh" {
			continue
		}
		line := strings.Join(call.Args, " ")
		if !strings.Contains(line, "repos/x/devzone-argocd/contents/apps%2Fdevzone-gitlab.yaml") {
			continue
		}
		for _, arg := range call.Args {
			if !strings.HasPrefix(arg, "content=") {
				continue
			}
			manifest, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(arg, "content="))
			if err != nil || !strings.Contains(string(manifest), "repoURL: https://github.com/SimBienvenueHoulBoumi/devzone.git") {
				t.Errorf("GitOps manifest = %q, %v", manifest, err)
			}
			return
		}
	}
	t.Errorf("no GitOps write in %v", f.calls())
}
