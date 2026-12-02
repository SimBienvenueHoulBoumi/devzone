package podcmd

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// platformGlabBats carries the fake glab and the git configuration folders of
// one migrated platform-glab.bats case.
type platformGlabBats struct {
	*batsBase
	State    string
	Glab     string
	GlabLog  string
	Instance string
	Other    string
}

// newPlatformGlabBats builds the hermetic setup of platform-glab.bats: a fake
// glab at its real path and a global git configuration under the temporary HOME.
func newPlatformGlabBats(t *testing.T) *platformGlabBats {
	t.Helper()
	b := newBatsBase(t)
	f := &platformGlabBats{
		batsBase: b,
		State:    filepath.Join(b.Tmp, "modules"),
		Glab:     filepath.Join(b.Home, ".local", "bin", "glab"),
		GlabLog:  filepath.Join(b.Tmp, "glab.log"),
		Instance: "http://example.gitlab:8443",
		Other:    "https://git.other.example",
	}
	b.set(
		"DEVZONE_STATE="+f.State,
		"GLAB_LOG="+f.GlabLog,
	)
	f.writeExec(f.Glab, fakeGlabGitCredentialScript())
	return f
}

// fakeGlabGitCredentialScript returns the fake glab of platform-glab.bats: the
// version, login and auth check all succeed, so only git config is exercised.
func fakeGlabGitCredentialScript() string {
	return `#!/usr/bin/env bash
echo "glab $*" >>"$GLAB_LOG"
case "$*" in
    *"--version"*) echo "glab 1.126.0" ;;
esac
exit 0
`
}

// git runs the real git in the case folder with the temporary global config.
func (f *platformGlabBats) git(t *testing.T, args ...string) scripttest.Result {
	t.Helper()
	return scripttest.Run(t, f.Tmp, f.env(), "", "git", args...)
}

// setState writes the state file of the case, empty content making an empty file.
func (f *platformGlabBats) setState(t *testing.T, content string) {
	t.Helper()
	f.write(f.State, content)
}

// stateText returns the state file content, or an empty string when it is absent.
func (f *platformGlabBats) stateText() string {
	return f.log(f.State)
}

// reglage returns the credential helper of host, or an empty string when absent.
func (f *platformGlabBats) reglage(t *testing.T, host string) string {
	t.Helper()
	res := f.git(t, "config", "--global", "--get", "credential."+host+".helper")
	if res.Code != 0 {
		return ""
	}
	return strings.TrimRight(res.Stdout, "\n")
}

// credentialCount returns the number of credential.* settings in the global config.
func (f *platformGlabBats) credentialCount(t *testing.T) int {
	t.Helper()
	return countNonEmptyLines(f.credentialLinesRaw(t).Stdout)
}

// credentialLinesRaw runs the get-regexp command for every credential setting.
func (f *platformGlabBats) credentialLinesRaw(t *testing.T) scripttest.Result {
	t.Helper()
	return f.git(t, "config", "--global", "--get-regexp", `^credential\.`)
}

// credentialLines returns the sorted credential settings, empty when none exists.
func (f *platformGlabBats) credentialLines(t *testing.T) string {
	t.Helper()
	res := f.credentialLinesRaw(t)
	if res.Code != 0 {
		return ""
	}
	lines := nonEmptyLines(res.Stdout)
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// gitSet writes a global git setting and fails the case when git refuses it.
func (f *platformGlabBats) gitSet(t *testing.T, key, value string) {
	t.Helper()
	res := f.git(t, "config", "--global", key, value)
	if res.Code != 0 {
		t.Fatalf("git config %s: code %d output %q", key, res.Code, res.Output())
	}
}

// gitValue returns the value of a global git setting, without its newline.
func (f *platformGlabBats) gitValue(t *testing.T, key string) string {
	t.Helper()
	res := f.git(t, "config", "--global", key)
	if res.Code != 0 {
		return ""
	}
	return strings.TrimRight(res.Stdout, "\n")
}

// gitUnsetAll removes every value of a global setting, ignoring an absent key.
func (f *platformGlabBats) gitUnsetAll(t *testing.T, key string) {
	t.Helper()
	f.git(t, "config", "--global", "--unset-all", key)
}

// gitGetAllCount returns the number of values of a global setting.
func (f *platformGlabBats) gitGetAllCount(t *testing.T, key string) int {
	t.Helper()
	res := f.git(t, "config", "--global", "--get-all", key)
	if res.Code != 0 {
		return 0
	}
	return countNonEmptyLines(res.Stdout)
}

// nonEmptyLines splits text into its non-empty lines.
func nonEmptyLines(text string) []string {
	lines := make([]string, 0)
	for _, line := range strings.Split(text, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// countNonEmptyLines counts the non-empty lines of text.
func countNonEmptyLines(text string) int {
	return len(nonEmptyLines(text))
}
