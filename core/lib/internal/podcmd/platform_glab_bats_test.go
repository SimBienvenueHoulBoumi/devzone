package podcmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestPlatformGlabBatsSetsInstanceCredential ports the case where the GitLab
// platform sets the credential helper for the instance host only.
func TestPlatformGlabBatsSetsInstanceCredential(t *testing.T) {
	f := newPlatformGlabBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	want := "!" + f.Glab + " auth git-credential"
	if got := f.reglage(t, f.Instance); got != want {
		t.Fatalf("credential helper = %q, want %q", got, want)
	}
	if got := f.credentialCount(t); got != 1 {
		t.Fatalf("credential settings = %d, want 1", got)
	}
	if !batsExists(filepath.Join(f.Home, ".gitconfig")) {
		t.Fatalf("global config missing in %s", f.Home)
	}
}

// TestPlatformGlabBatsKeepsOtherHost ports the case where another host keeps its
// own credential settings, unchanged.
func TestPlatformGlabBatsKeepsOtherHost(t *testing.T) {
	f := newPlatformGlabBats(t)
	f.gitSet(t, "credential."+f.Other+".helper", "store")
	f.gitSet(t, "credential."+f.Other+".username", "bob")
	avant := f.credentialLines(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	want := "!" + f.Glab + " auth git-credential"
	if got := f.reglage(t, f.Other); got != "store" {
		t.Fatalf("other helper = %q, want store", got)
	}
	if got := f.gitValue(t, "credential."+f.Other+".username"); got != "bob" {
		t.Fatalf("other username = %q, want bob", got)
	}
	if got := f.reglage(t, f.Instance); got != want {
		t.Fatalf("instance helper = %q, want %q", got, want)
	}
	if apres := f.credentialLines(t); !strings.Contains(apres, avant) {
		t.Fatalf("earlier settings changed: %q no longer holds %q", apres, avant)
	}
	if got := f.credentialCount(t); got != 3 {
		t.Fatalf("credential settings = %d, want 3", got)
	}
}

// TestPlatformGlabBatsRepeatedSingleSetting ports the repeated choice: one
// setting remains, without a duplicate.
func TestPlatformGlabBatsRepeatedSingleSetting(t *testing.T) {
	f := newPlatformGlabBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	res = f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	if got := f.gitGetAllCount(t, "credential."+f.Instance+".helper"); got != 1 {
		t.Fatalf("instance helper values = %d, want 1", got)
	}
}

// TestPlatformGlabBatsBackToGitHubKeepsOthers ports the way back to GitHub: the
// instance setting goes, the other host stays, and glab is removed.
func TestPlatformGlabBatsBackToGitHubKeepsOthers(t *testing.T) {
	f := newPlatformGlabBats(t)
	f.gitSet(t, "credential."+f.Other+".helper", "store")
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	if f.reglage(t, f.Instance) == "" {
		t.Fatal("instance helper not set")
	}
	res = f.run("platform", "github")
	batsCode(t, res, 0)
	if got := f.reglage(t, f.Instance); got != "" {
		t.Fatalf("instance helper kept: %q", got)
	}
	if got := f.reglage(t, f.Other); got != "store" {
		t.Fatalf("other helper = %q, want store", got)
	}
	if got := f.credentialCount(t); got != 1 {
		t.Fatalf("credential settings = %d, want 1", got)
	}
	if batsExists(f.Glab) {
		t.Fatalf("glab kept at %s", f.Glab)
	}
}

// TestPlatformGlabBatsBackToGitHubWithoutSetting ports the way back when the
// setting already disappeared: no error and nothing added.
func TestPlatformGlabBatsBackToGitHubWithoutSetting(t *testing.T) {
	f := newPlatformGlabBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	f.gitUnsetAll(t, "credential."+f.Instance+".helper")
	res = f.run("platform", "github")
	batsCode(t, res, 0)
	if got := f.credentialCount(t); got != 0 {
		t.Fatalf("credential settings = %d, want 0", got)
	}
}

// TestPlatformGlabBatsSummaryGitViaGlab ports the summary once the helper is in
// place: the "git via glab" line is shown.
func TestPlatformGlabBatsSummaryGitViaGlab(t *testing.T) {
	f := newPlatformGlabBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	res = f.run()
	batsCode(t, res, 0)
	batsContains(t, res, "✔ git via glab")
	batsNotContains(t, res, "to set: devzone platform gitlab")
}

// TestPlatformGlabBatsSummaryToSet ports the summary after the helper
// disappeared: it asks to set it and keeps the GitLab platform.
func TestPlatformGlabBatsSummaryToSet(t *testing.T) {
	f := newPlatformGlabBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	f.gitUnsetAll(t, "credential."+f.Instance+".helper")
	res = f.run()
	batsCode(t, res, 0)
	batsContains(t, res, "⚠ git via glab", "to set: devzone platform gitlab")
	batsNotContains(t, res, "✔ git via glab")
}

// TestPlatformGlabBatsSummaryNoLineOnGitHub ports the GitHub summary: no
// "git via glab" line appears.
func TestPlatformGlabBatsSummaryNoLineOnGitHub(t *testing.T) {
	f := newPlatformGlabBats(t)
	res := f.run("platform", "gitlab", "--url", f.Instance)
	batsCode(t, res, 0)
	res = f.run("platform", "github")
	batsCode(t, res, 0)
	res = f.run()
	batsCode(t, res, 0)
	batsNotContains(t, res, "git via glab")
}

// TestPlatformGlabBatsCredentialImpossible ports the case where the global
// config cannot be written: the command fails and the platform is not chosen.
func TestPlatformGlabBatsCredentialImpossible(t *testing.T) {
	f := newPlatformGlabBats(t)
	scripttest.MakeDir(t, filepath.Join(f.Home, ".gitconfig"))
	res := f.run("platform", "gitlab", "--url", f.Instance)
	if res.Code == 0 {
		t.Fatalf("code = 0, want a failure; output:\n%s", res.Output())
	}
	batsContains(t, res, "cannot set the git credential")
	state := scripttest.Result{Stdout: f.stateText()}
	batsNotContains(t, state, "platform=")
}
