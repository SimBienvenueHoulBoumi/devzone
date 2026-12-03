package gitlab

import (
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// TestGitOpsWriteProvider checks that gitopsWriteFile sends the file through the
// GitLab files endpoint when the provider is gitlab and through gh otherwise.
func TestGitOpsWriteProvider(t *testing.T) {
	t.Run("gitlab", func(t *testing.T) {
		f := newFixture(t)
		f.writeFile(".devzone/config/argocd.conf", "[argocd]\nrepo = https://gitlab.example.com/devzone/devzone-argocd.git\nprovider = gitlab\n")
		f.writeFile(".devzone/secrets/gitlab/root-token", "token-root-secret\n")
		testBaseURL = serverOf(t, nil).URL
		t.Cleanup(func() { testBaseURL = "" })
		r := newRun(nil, f.opts())
		if err := r.gitopsWriteFile("values/gitlab.yaml", "key: value\n", "update values"); err != nil {
			t.Fatalf("gitopsWriteFile: %v", err)
		}
		for _, c := range f.r.Calls() {
			if c.Name == "gh" {
				t.Fatalf("gh call for a gitlab provider: %v", f.calls())
			}
		}
	})

	t.Run("github", func(t *testing.T) {
		f := newFixture(t)
		f.writeFile(".devzone/config/argocd.conf", "[argocd]\nrepo = https://github.com/x/devzone-argocd.git\nprovider = github\n")
		f.r.On("gh", nil, exec.Result{})
		r := newRun(nil, f.opts())
		if err := r.gitopsWriteFile("values/gitlab.yaml", "key: value\n", "update values"); err != nil {
			t.Fatalf("gitopsWriteFile: %v", err)
		}
		gh := 0
		for _, c := range f.r.Calls() {
			if c.Name == "gh" {
				gh++
			}
		}
		if gh == 0 {
			t.Fatalf("no gh call for a github provider: %v", f.calls())
		}
	})
}
