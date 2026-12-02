package argocd

import (
	"os"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

func TestNormalizeRepoAddress(t *testing.T) {
	cases := []struct {
		in, url, branch string
	}{
		{"https://github.com/tester/devzone-argocd.git", "https://github.com/tester/devzone-argocd.git", ""},
		{"https://github.com/tester/devzone-argocd", "https://github.com/tester/devzone-argocd.git", ""},
		{"https://github.com/tester/devzone-argocd/tree/develop/apps", "https://github.com/tester/devzone-argocd.git", "develop"},
		{"https://gitlab.example.org/team/gitops/blob/main/apps/app.yaml", "https://gitlab.example.org/team/gitops.git", "main"},
		{"  https://github.com/tester/x.git  ", "https://github.com/tester/x.git", ""},
		{"git@gitlab.example.org:team/gitops.git", "git@gitlab.example.org:team/gitops.git", ""},
	}
	for _, c := range cases {
		got, err := normalizeRepoAddress(c.in)
		if err != nil {
			t.Fatalf("%q: %v", c.in, err)
		}
		if got.URL != c.url || got.Branch != c.branch {
			t.Fatalf("%q = %+v, want url %q branch %q", c.in, got, c.url, c.branch)
		}
	}
}

func TestNormalizeRepoAddressRefuses(t *testing.T) {
	for _, in := range []string{"", "none", "http://github.com/a/b.git", "https://github.com/", "https://github.com/a", "a b", "git@host"} {
		if _, err := normalizeRepoAddress(in); err == nil {
			t.Fatalf("%q accepted", in)
		}
	}
}

// TestGitopsInitBrowserAddressKeepsRepoAndBranch checks that a pasted browser
// address is stored as the repository address and its branch as the revision.
func TestGitopsInitBrowserAddressKeepsRepoAndBranch(t *testing.T) {
	f := gitopsFixture(t, "")
	if code := newFixtureModule(t, f).gitopsInit([]string{"--repo", "https://github.com/tester/devzone-argocd/tree/develop/apps"}); code != 0 {
		t.Fatalf("init: code=%d err=%q", code, f.err.String())
	}
	data, err := os.ReadFile(config.ArgoCDConf(f.root))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"repo = https://github.com/tester/devzone-argocd.git", "revision = develop"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("conf lacks %q:\n%s", want, data)
		}
	}
}
