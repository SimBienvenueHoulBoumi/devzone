package argocd

import (
	"fmt"
	"os"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

const (
	gitopsNS       = config.NamespaceArgoCD
	gitopsRootApp  = "devzone"
	gitopsRepoName = "devzone-argocd"
)

// gitopsRepoNameValue returns the name of the GitOps repository and of its
// Secret: DEVZONE_GITOPS_REPO_NAME when set, devzone-argocd otherwise. Both
// places must agree, or the Secret would point at another name than the one
// created on GitHub.
func gitopsRepoNameValue() string {
	if name := os.Getenv("DEVZONE_GITOPS_REPO_NAME"); name != "" {
		return name
	}
	return gitopsRepoName
}

// conf returns the .devzone/config/argocd.conf handle for this module.
func (m *module) conf() Conf { return Conf{Path: m.confPath()} }

// confPath returns the path to .devzone/config/argocd.conf.
func (m *module) confPath() string {
	if p := os.Getenv("DEVZONE_ARGOCD_CONF"); p != "" {
		return p
	}
	return config.ArgoCDConf(m.root)
}

// gitopsRepo returns the configured GitOps repository URL through the shared
// resolution rule (environment, then .devzone/config/argocd.conf, then empty).
func (m *module) gitopsRepo() string { return config.GitOpsRepo(m.root) }

// gitopsEnabled reports whether a GitOps repository is designated.
func (m *module) gitopsEnabled() bool {
	r := m.gitopsRepo()
	return r != "" && r != "none"
}

// gitopsIsGitLab reports whether the GitOps repository is hosted on GitLab,
// using the same shared rule as the repository address.
func (m *module) gitopsIsGitLab() bool { return config.GitOpsProvider(m.root) == "gitlab" }

// gitopsSlug returns owner/name for a GitHub repository.
func (m *module) gitopsSlug() string {
	r := m.gitopsRepo()
	r = strings.TrimPrefix(r, "https://github.com/")
	return strings.TrimSuffix(r, ".git")
}

// gitopsInit implements "init [--repo ...|--none|--gitlab]".
func (m *module) gitopsInit(args []string) int {
	repo := ""
	expect := ""
	for _, arg := range args {
		if expect == "repo" {
			repo = arg
			expect = ""
			continue
		}
		switch arg {
		case "--gitlab":
			return m.gitlabGitopsInit()
		case "--none":
			if err := m.conf().Set("argocd", "repo=none"); err != nil {
				fmt.Fprintln(m.errOut, err)
				return 1
			}
			fmt.Fprintln(m.out, "✔ no GitOps repository: the Applications are applied directly (devzone argocd init to change)")
			return 0
		case "--repo":
			expect = "repo"
		default:
			fmt.Fprintln(m.errOut, "✖ devzone argocd init [--repo https://github.com/<owner>/<name>.git] [--none]")
			return 2
		}
	}
	if expect != "" {
		fmt.Fprintln(m.errOut, "✖ --repo needs a URL")
		return 2
	}
	if repo != "" {
		return m.gitopsInitRepo(repo)
	}
	if m.gitopsEnabled() {
		return 0
	}
	if !m.ghAuthOK() {
		fmt.Fprintln(m.out, "ℹ GitHub not connected (gh auth login): no GitOps repository, the Applications are applied directly; devzone argocd init --none to stop this notice")
		return 0
	}
	login := m.ghLogin()
	if login == "" {
		fmt.Fprintln(m.errOut, "⚠ GitHub login unreadable (gh api user): Applications applied directly")
		return 0
	}
	slug := login + "/" + gitopsRepoNameValue()
	if !m.ghRepoExists(slug) {
		if !m.ghRepoCreate(slug) {
			fmt.Fprintf(m.errOut, "✖ cannot create the GitOps repository %s\n", slug)
			return 1
		}
		fmt.Fprintf(m.out, "✔ GitOps repository created: https://github.com/%s (private)\n", slug)
	}
	if err := m.conf().Set("argocd", "repo=https://github.com/"+slug+".git"); err != nil {
		fmt.Fprintln(m.errOut, err)
		return 1
	}
	m.gitopsPutText("README.md", "# devzone-argocd\n\nGitOps repository of devzone, written by the devzone commands (never by hand): the Argo CD of devzone follows the apps/ folder, one Application per file (the workspace, the services, the projects added with argocd app add). Removing a file removes the Application and its resources.\n", "devzone: GitOps repository")
	m.gitopsPutText("apps/.gitkeep", "", "devzone: apps folder")
	return 0
}

// gitopsInitRepo handles init with an explicit --repo address: any HTTPS or SSH
// repository, a browser address included. The repository is created on GitHub
// only when gh is connected and the address points at github.com.
func (m *module) gitopsInitRepo(raw string) int {
	addr, err := normalizeRepoAddress(raw)
	if err != nil {
		fmt.Fprintf(m.errOut, "✖ %v\n", err)
		return 2
	}
	slug, onGitHub := githubSlug(addr.URL)
	if onGitHub && m.ghAuthOK() && !m.ghRepoExists(slug) {
		if !m.ghRepoCreate(slug) {
			fmt.Fprintf(m.errOut, "✖ cannot create the GitOps repository %s\n", slug)
			return 1
		}
		fmt.Fprintf(m.out, "✔ GitOps repository created: https://github.com/%s (private)\n", slug)
		m.gitopsPutText("README.md", "# devzone-argocd\n\nGitOps repository of devzone, written by the devzone commands (never by hand): the Argo CD of devzone follows the apps/ folder, one Application per file (the workspace, the services, the projects added with argocd app add). Removing a file removes the Application and its resources.\n", "devzone: GitOps repository")
		m.gitopsPutText("apps/.gitkeep", "", "devzone: apps folder")
	}
	pairs := []string{"repo=" + addr.URL}
	if addr.Branch != "" {
		pairs = append(pairs, "revision="+addr.Branch)
	}
	if err := m.conf().Set("argocd", pairs...); err != nil {
		fmt.Fprintln(m.errOut, err)
		return 1
	}
	fmt.Fprintf(m.out, "✔ GitOps repository: %s (%s)\n", addr.URL, m.confPath())
	return 0
}

// githubSlug returns owner/name and true when the address is a github.com repository.
func githubSlug(url string) (string, bool) {
	rest, ok := strings.CutPrefix(url, "https://github.com/")
	if !ok {
		return "", false
	}
	return strings.TrimSuffix(rest, ".git"), true
}

// ghAuthOK reports whether gh is authenticated.
func (m *module) ghAuthOK() bool {
	res, err := m.runner.Run(m.ctx, "gh", []string{"auth", "status"}, fexec.Opts{})
	return err == nil && res.Code == 0
}

// ghLogin returns the GitHub login or empty string.
func (m *module) ghLogin() string {
	res, err := m.runner.Run(m.ctx, "gh", []string{"api", "user", "--jq", ".login"}, fexec.Opts{})
	if err != nil || res.Code != 0 {
		return ""
	}
	return strings.TrimSpace(string(res.Stdout))
}

// ghRepoExists reports whether owner/repo exists on GitHub.
func (m *module) ghRepoExists(slug string) bool {
	res, err := m.runner.Run(m.ctx, "gh", []string{"repo", "view", slug, "--json", "name"}, fexec.Opts{})
	return err == nil && res.Code == 0
}

// ghRepoCreate creates a private GitHub repository.
func (m *module) ghRepoCreate(slug string) bool {
	res, err := m.runner.Run(m.ctx, "gh", []string{"repo", "create", slug, "--private", "--description", "GitOps repository of devzone: the Applications Argo CD holds (workspace, services, projects)"}, fexec.Opts{})
	return err == nil && res.Code == 0
}
