package gitlab

import (
	"os"
	"strings"
	"testing"
)

func TestSplitGitLabFilesUsesOfficialChartsAndCutValues(t *testing.T) {
	wrapper, err := os.ReadFile("../../../../charts/devzone-gitlab/values.yaml")
	if err != nil {
		t.Fatal(err)
	}
	files, err := splitGitLabFiles(string(wrapper), "devzone-gitlab", "https://github.com/tester/devzone-argocd.git")
	if err != nil {
		t.Fatal(err)
	}
	app := files["apps/devzone-gitlab.yaml"]
	for _, want := range []string{"chart: gitlab\n", "targetRevision: 9.11.16", "releaseName: gitlab\n", "repoURL: https://charts.gitlab.io"} {
		if !strings.Contains(app, want) {
			t.Fatalf("gitlab application lacks %q:\n%s", want, app)
		}
	}
	runner := files["apps/devzone-gitlab-runner.yaml"]
	for _, want := range []string{"chart: gitlab-runner", "targetRevision: 0.88.2", "releaseName: gitlab-runner", "gitlabUrl=", "http://gitlab-webservice-default.devzone-gitlab.svc:8181"} {
		if !strings.Contains(runner, want) && !strings.Contains(runner, strings.TrimPrefix(want, "gitlabUrl=")) {
			t.Fatalf("runner application lacks %q:\n%s", want, runner)
		}
	}
	if strings.Contains(files["values/gitlab.yaml"], "\nrunners:") {
		t.Fatal("gitlab values still carry the runner block")
	}
	if !strings.Contains(files["values/gitlab.yaml"], "gitlab-runner:\n  install: false") {
		t.Fatal("the bundled runner must stay disabled in the GitLab chart")
	}
	if !strings.Contains(files["values/gitlab.yaml"], "upgradeCheck:\n  enabled: false\n") {
		t.Fatal("first installation must disable the upgrade check hook")
	}
	if !strings.Contains(files["values/gitlab-runner.yaml"], "runners:") {
		t.Fatal("runner values lack the runners block")
	}
}

func TestSplitGitLabFilesRefusesWithoutBlocks(t *testing.T) {
	if _, err := splitGitLabFiles("other: 1\n", "devzone-gitlab", "https://github.com/a/b.git"); err == nil {
		t.Fatal("values without gitlab block accepted")
	}
}
