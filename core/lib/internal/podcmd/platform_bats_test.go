package podcmd

import (
	"path/filepath"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestPlatformBatsDefaultGitHubChecks ports the default case: no argument shows
// the GitHub platform and the current gh checks.
func TestPlatformBatsDefaultGitHubChecks(t *testing.T) {
	f := newPlatformBats(t)
	f.set("GH_ETAT=with")
	res := f.run()
	batsCode(t, res, 0)
	batsContains(t, res, "platform       github", "GitHub          connected")
	batsNotContains(t, res, "gitlab :")
}

// TestPlatformBatsSummaryGitHubDefault ports the summary case: the platform
// alone reports GitHub as the default.
func TestPlatformBatsSummaryGitHubDefault(t *testing.T) {
	f := newPlatformBats(t)
	res := f.run("platform")
	batsCode(t, res, 0)
	batsContains(t, res, "devzone : github platform (default)")
}

// TestPlatformBatsSummaryGitLabChosen ports the case where GitLab is chosen
// with its URL, then shown as connected by the summary.
func TestPlatformBatsSummaryGitLabChosen(t *testing.T) {
	f := newPlatformBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	res = f.run("platform")
	batsCode(t, res, 0)
	batsContains(t, res, "devzone : gitlab platform: "+f.Instance+", glab connected")
}

// TestPlatformBatsInstallGlabFromRelease ports the case where glab is missing:
// it comes from the official release and its checksum is verified.
func TestPlatformBatsInstallGlabFromRelease(t *testing.T) {
	f := newPlatformBats(t)
	f.removeGlab(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	curl := scripttest.Result{Stdout: f.log(f.CurlLog)}
	batsContains(t, curl, "gitlab.com/gitlab-org/cli/-/releases/v1.126.0/downloads/glab_1.126.0_linux")
	if got := countLinesWith(curl.Stdout, "glab_1.126.0_linux_"); got != 1 {
		t.Fatalf("glab archive downloaded %d times: %q", got, curl.Stdout)
	}
	if !batsExecutable(f.Glab) {
		t.Fatalf("glab not installed at %s", f.Glab)
	}
}

// TestPlatformBatsOtherInstanceInteractive ports the case of another instance:
// the login is interactive, without token or protocol flags, and the state is kept.
func TestPlatformBatsOtherInstanceInteractive(t *testing.T) {
	f := newPlatformBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	glabLog := scripttest.Result{Stdout: f.log(f.GlabLog)}
	batsContains(t, glabLog, "auth login --hostname example.gitlab:8443")
	batsNotContains(t, glabLog, "--token", "--git-protocol")
	f.set("GH_ETAT=with")
	res = f.run()
	batsCode(t, res, 0)
	batsContains(t, res,
		"platform       gitlab: "+f.Instance+", glab connected",
		"GitHub          not needed here",
		"gitlab platform chosen",
		"repowarden      stays on GitHub")
	batsNotContains(t, res, "GitHub          connected")
}

// TestPlatformBatsModuleLoginRootToken ports the case of the default module URL:
// the login uses the root token, which is never printed.
func TestPlatformBatsModuleLoginRootToken(t *testing.T) {
	f := newPlatformBats(t)
	f.setState(t, "gitlab=on\n")
	token := "root-token-secret"
	f.write(filepath.Join(f.Root, ".devzone", "secrets", "gitlab", "root-token"), token)
	res := f.run("platform", "gitlab")
	batsCode(t, res, 0)
	batsContains(t, res, "gitlab platform: http://gitlab.localhost:8929, glab connected")
	batsNotContains(t, res, token)
	glabLog := scripttest.Result{Stdout: f.log(f.GlabLog)}
	batsContains(t, glabLog,
		"auth login --hostname gitlab.localhost:8929",
		"--api-protocol http",
		"--git-protocol http",
		"--token "+token)
}

// TestPlatformBatsMissingURLRefused ports the case without URL and without an
// active gitlab module: the command refuses and installs nothing.
func TestPlatformBatsMissingURLRefused(t *testing.T) {
	f := newPlatformBats(t)
	f.removeGlab(t)
	res := f.run("platform", "gitlab")
	batsCode(t, res, 1)
	batsContains(t, res, "missing URL")
	if batsExists(f.Glab) {
		t.Fatalf("glab installed at %s", f.Glab)
	}
	state := scripttest.Result{Stdout: f.stateText()}
	batsNotContains(t, state, "gitlab_url=", "platform=")
}

// TestPlatformBatsURLWithoutValue ports the refusal when --url has no value.
func TestPlatformBatsURLWithoutValue(t *testing.T) {
	f := newPlatformBats(t)
	res := f.run("platform", "gitlab", "--url")
	batsCode(t, res, 1)
	batsContains(t, res, "--url expects a URL")
}
