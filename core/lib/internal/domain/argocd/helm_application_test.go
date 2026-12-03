package argocd

import (
	"strings"
	"testing"
)

func TestRenderHelmApplicationNeverPrunes(t *testing.T) {
	var b strings.Builder
	err := RenderHelmApplication(&b, HelmApplication{Name: "devzone-gitlab", Namespace: "devzone-gitlab",
		RepoURL: "https://charts.gitlab.io", Chart: "gitlab", Version: "9.11.16", ReleaseName: "gitlab",
		ValuesRepo: "https://github.com/tester/devzone-argocd.git", ValueFiles: []string{"values/gitlab.yaml"}})
	if err != nil {
		t.Fatal(err)
	}
	out := b.String()
	for _, want := range []string{"namespace: devzone-argocd", "chart: gitlab", "targetRevision: 9.11.16", "releaseName: gitlab",
		"- $values/values/gitlab.yaml", "ref: values", "PruneLast=true"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q:\n%s", want, out)
		}
	}
	if !strings.Contains(out, "ignoreDifferences:\n    - group: batch\n      kind: Job\n      jsonPointers:\n        - /spec\n") {
		t.Fatalf("finished jobs must be ignored:\n%s", out)
	}
	for _, forbidden := range []string{"automated:", "finalizers:", "prune: true"} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("forbidden %q:\n%s", forbidden, out)
		}
	}
}

func TestValuesBlockExtractsAndDedents(t *testing.T) {
	values := "# header\ngitlab:\n  global:\n    edition: ce\ngitlab-runner:\n  gitlabUrl: http://x\n  runners:\n    secret: s\n"
	got, ok := ValuesBlock(values, "gitlab")
	if !ok || got != "global:\n  edition: ce\n" {
		t.Fatalf("gitlab block = %q, %v", got, ok)
	}
	got, ok = ValuesBlock(values, "gitlab-runner")
	if !ok || got != "gitlabUrl: http://x\nrunners:\n  secret: s\n" {
		t.Fatalf("runner block = %q, %v", got, ok)
	}
	if _, ok := ValuesBlock(values, "absent"); ok {
		t.Fatal("absent key reported present")
	}
}
