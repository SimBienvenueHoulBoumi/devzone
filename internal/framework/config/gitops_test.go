package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeGitOpsConf creates a devzone folder with one .argocd.conf content.
func writeGitOpsConf(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".argocd.conf"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVZONE_ARGOCD_REPO", "")
	t.Setenv("DEVZONE_ARGOCD_PROVIDER", "")
	return root
}

func TestGitOpsRepoFromFile(t *testing.T) {
	root := writeGitOpsConf(t, "[argocd]\nrepo=https://github.com/x/devzone-argocd.git\nprovider=gitlab\n")
	if got := GitOpsRepo(root); got != "https://github.com/x/devzone-argocd.git" {
		t.Fatalf("repository = %q", got)
	}
	if got := GitOpsProvider(root); got != "gitlab" {
		t.Fatalf("provider = %q", got)
	}
}

func TestGitOpsRepoEnvironmentWins(t *testing.T) {
	root := writeGitOpsConf(t, "[argocd]\nrepo=https://github.com/x/from-file.git\nprovider=gitlab\n")
	t.Setenv("DEVZONE_ARGOCD_REPO", "git@github.com:y/from-env.git")
	t.Setenv("DEVZONE_ARGOCD_PROVIDER", "github")
	if got := GitOpsRepo(root); got != "git@github.com:y/from-env.git" {
		t.Fatalf("repository = %q", got)
	}
	if got := GitOpsProvider(root); got != "github" {
		t.Fatalf("provider = %q", got)
	}
}

func TestGitOpsRepoEmpty(t *testing.T) {
	root := writeGitOpsConf(t, "[other]\nrepo=https://github.com/x/devzone-argocd.git\n")
	if got := GitOpsRepo(root); got != "" {
		t.Fatalf("repository = %q", got)
	}
	if got := GitOpsProvider(root); got != "" {
		t.Fatalf("provider = %q", got)
	}
}

func TestGitOpsRepoInvalidValues(t *testing.T) {
	for _, value := range []string{"none", "http://github.com/x/repo.git", "https://github.com/x/re po.git", "https://github.com/x/re\tpo.git"} {
		root := writeGitOpsConf(t, "[argocd]\nrepo="+value+"\n")
		if got := GitOpsRepo(root); got != "" {
			t.Fatalf("repository %q = %q, want empty", value, got)
		}
	}
	root := writeGitOpsConf(t, "[argocd]\nprovider=git lab\n")
	if got := GitOpsProvider(root); got != "" {
		t.Fatalf("provider with space = %q", got)
	}
}

func TestGitOpsRepoInvalidEnvironment(t *testing.T) {
	root := writeGitOpsConf(t, "[argocd]\nrepo=https://github.com/x/from-file.git\n")
	t.Setenv("DEVZONE_ARGOCD_REPO", "http://github.com/x/from-env.git")
	if got := GitOpsRepo(root); got != "" {
		t.Fatalf("invalid environment repository = %q", got)
	}
	t.Setenv("DEVZONE_ARGOCD_REPO", "https://github.com/x/from-env.git\nnext")
	if got := GitOpsRepo(root); got != "" {
		t.Fatalf("repository with newline = %q", got)
	}
}

func TestGitOpsRepoNeverReturnsToken(t *testing.T) {
	const token = "ghp_secret_token_value"
	root := writeGitOpsConf(t, "[argocd]\nrepo=https://github.com/x/devzone-argocd.git\nprovider=gitlab\ntoken="+token+"\n")
	t.Setenv("DEVZONE_GITOPS_TOKEN", token)
	repo := GitOpsRepo(root)
	provider := GitOpsProvider(root)
	if strings.Contains(repo, token) || strings.Contains(provider, token) {
		t.Fatalf("token leaked: repo %q, provider %q", repo, provider)
	}
}
