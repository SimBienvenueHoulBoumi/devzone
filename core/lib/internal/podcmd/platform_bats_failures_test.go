package podcmd

import (
	"path/filepath"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestPlatformBatsUnknownPlatform ports the refusal of an unknown platform: it
// fails, installs nothing and leaves the state intact.
func TestPlatformBatsUnknownPlatform(t *testing.T) {
	f := newPlatformBats(t)
	f.removeGlab(t)
	res := f.run("platform", "machines")
	batsCode(t, res, 1)
	batsContains(t, res, "unknown platform: machines")
	if batsExists(f.Glab) {
		t.Fatalf("glab installed at %s", f.Glab)
	}
}

// TestPlatformBatsModuleWithoutRootToken ports the active module case without
// its root token: an invitation is printed and the platform is not kept.
func TestPlatformBatsModuleWithoutRootToken(t *testing.T) {
	f := newPlatformBats(t)
	f.setState(t, "gitlab=on\n")
	res := f.run("platform", "gitlab")
	if res.Code == 0 {
		t.Fatalf("code = 0, want a failure; output:\n%s", res.Output())
	}
	batsContains(t, res, "root token", "devzone enable gitlab")
	if !batsExecutable(f.Glab) {
		t.Fatalf("glab not installed at %s", f.Glab)
	}
	state := scripttest.Result{Stdout: f.stateText()}
	batsNotContains(t, state, "platform=", "gitlab_url=")
}

// TestPlatformBatsWrongSum ports the case of a different SHA-256 sum: glab is
// refused, the platform is not chosen and the state file stays.
func TestPlatformBatsWrongSum(t *testing.T) {
	f := newPlatformBats(t)
	f.setState(t, "")
	f.removeGlab(t)
	f.set("GLAB_SOMME_FAUX=0000000000000000000000000000000000000000000000000000000000000000")
	res := f.run("platform", "gitlab", "--url", f.Instance)
	if res.Code == 0 {
		t.Fatalf("code = 0, want a failure; output:\n%s", res.Output())
	}
	batsContains(t, res, "SHA-256 sum")
	if batsExists(f.Glab) {
		t.Fatalf("glab installed at %s", f.Glab)
	}
	state := scripttest.Result{Stdout: f.stateText()}
	batsNotContains(t, state, "platform=")
	if !batsExists(f.State) {
		t.Fatalf("state file removed: %s", f.State)
	}
}

// TestPlatformBatsDownloadFailed ports the failed download: the message names
// glab, nothing is installed and the platform is not chosen.
func TestPlatformBatsDownloadFailed(t *testing.T) {
	f := newPlatformBats(t)
	f.removeGlab(t)
	f.set("FAUX_CURL_KO=1")
	res := f.run("platform", "gitlab", "--url", f.Instance)
	if res.Code == 0 {
		t.Fatalf("code = 0, want a failure; output:\n%s", res.Output())
	}
	batsContains(t, res, "glab download failed")
	if batsExists(f.Glab) {
		t.Fatalf("glab installed at %s", f.Glab)
	}
	state := scripttest.Result{Stdout: f.stateText()}
	batsNotContains(t, state, "platform=")
}

// TestPlatformBatsLoginRefused ports a login refused by glab: the failure names
// the login command, the platform is not chosen and glab stays installed.
func TestPlatformBatsLoginRefused(t *testing.T) {
	f := newPlatformBats(t)
	f.set("FAUX_GLAB_KO=1")
	res := f.run("platform", "gitlab", "--url", f.Instance)
	if res.Code == 0 {
		t.Fatalf("code = 0, want a failure; output:\n%s", res.Output())
	}
	batsNotContains(t, res, "glab connected")
	batsContains(t, res, "glab auth login --hostname example.gitlab:8443")
	state := scripttest.Result{Stdout: f.stateText()}
	batsNotContains(t, state, "platform=")
	if !batsExecutable(f.Glab) {
		t.Fatalf("glab not installed at %s", f.Glab)
	}
}

// TestPlatformBatsModuleLoginImpossible ports the active module whose login is
// impossible: the platform is kept and the summary shows glab not connected.
func TestPlatformBatsModuleLoginImpossible(t *testing.T) {
	f := newPlatformBats(t)
	f.setState(t, "gitlab=on\nplatform=gitlab\ngitlab_url=http://gitlab.localhost:8929\n")
	f.write(filepath.Join(f.Root, "workspace", ".gitlab", "root-token"), "root-token-secret")
	f.set("FAUX_GLAB_KO=1")
	res := f.run("platform", "gitlab")
	if res.Code == 0 {
		t.Fatalf("code = 0, want a failure; output:\n%s", res.Output())
	}
	batsNotContains(t, res, "glab connected")
	state := f.stateText()
	batsContains(t, scripttest.Result{Stdout: state}, "platform=gitlab")
	res = f.run("platform")
	batsCode(t, res, 0)
	batsContains(t, res, "devzone : gitlab platform: http://gitlab.localhost:8929, glab not connected: glab auth login --hostname gitlab.localhost:8929")
}

// TestPlatformBatsBackToGitHub ports the way back: glab and its configuration
// are removed, the state is unchanged and the GitHub summary comes back.
func TestPlatformBatsBackToGitHub(t *testing.T) {
	f := newPlatformBats(t)
	f.setState(t, "")
	avant := f.stateText()
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	if !batsExecutable(f.Glab) {
		t.Fatalf("glab not installed at %s", f.Glab)
	}
	config := filepath.Join(f.Home, ".config", "glab-cli")
	if !batsExists(config) {
		t.Fatalf("glab configuration missing: %s", config)
	}
	res = f.run("platform", "github")
	batsCode(t, res, 0)
	if batsExists(f.Glab) {
		t.Fatalf("glab kept at %s", f.Glab)
	}
	if batsExists(config) {
		t.Fatalf("glab configuration kept: %s", config)
	}
	if after := f.stateText(); after != avant {
		t.Fatalf("state changed: %q, want %q", after, avant)
	}
	f.set("GH_ETAT=with")
	res = f.run()
	batsCode(t, res, 0)
	batsContains(t, res, "platform       github", "GitHub          connected")
	batsNotContains(t, res, "not needed here")
}

// TestPlatformBatsGitLabChosenAgain ports the second choice of the same URL:
// glab is not downloaded again and the platform stays.
func TestPlatformBatsGitLabChosenAgain(t *testing.T) {
	f := newPlatformBats(t)
	f.removeGlab(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	if got := countLinesWith(f.log(f.CurlLog), "curl "); got != 1 {
		t.Fatalf("curl called %d times, want 1: %q", got, f.log(f.CurlLog))
	}
	res = f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	if got := countLinesWith(f.log(f.CurlLog), "curl "); got != 1 {
		t.Fatalf("curl called %d times, want 1: %q", got, f.log(f.CurlLog))
	}
}

// TestPlatformBatsHelpListsPlatform ports the help case: both platform forms
// and the --url option are listed.
func TestPlatformBatsHelpListsPlatform(t *testing.T) {
	f := newPlatformBats(t)
	res := f.run("--help")
	batsContains(t, res, "devzone platform github", "devzone platform gitlab", "[--url URL]")
}
