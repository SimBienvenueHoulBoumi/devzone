package podcmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// platformBats carries the fake tools and the folders of one migrated
// platform.bats case: a temporary HOME, a fake devzone root and the logs.
type platformBats struct {
	*batsBase
	State    string
	Glab     string
	GlabLog  string
	CurlLog  string
	Hosts    string
	Instance string
	Sum      string
}

// newPlatformBats builds the hermetic setup of platform.bats: the fake glab
// lives outside PATH in the temporary HOME, the fake curl, sha256sum and gh are
// on PATH, and the log files stay in the case folder.
func newPlatformBats(t *testing.T) *platformBats {
	t.Helper()
	b := newBatsBase(t)
	f := &platformBats{
		batsBase: b,
		State:    filepath.Join(b.Tmp, "modules"),
		Glab:     filepath.Join(b.Home, ".local", "bin", "glab"),
		GlabLog:  filepath.Join(b.Tmp, "glab.log"),
		CurlLog:  filepath.Join(b.Tmp, "curl.log"),
		Hosts:    filepath.Join(b.Tmp, "glab-hosts"),
		Instance: "http://example.gitlab:8443",
	}
	f.Sum = glabSumAMD64
	if runtime.GOARCH == "arm64" {
		f.Sum = glabSumARM64
	}
	b.set(
		"DEVZONE_STATE="+f.State,
		"GLAB_CURL_LOG="+f.CurlLog,
		"GLAB_LOG="+f.GlabLog,
		"GLAB_HOSTS="+f.Hosts,
		"GLAB_SOMME_LOCALE="+f.Sum,
		"GLAB_FAKE_TMP="+b.Tmp,
	)
	f.installGlab(t)
	f.writeTool(t, "curl", fakeCurlScript())
	f.writeTool(t, "sha256sum", fakeSumScript())
	f.writeTool(t, "gh", fakeGHScript())
	return f
}

// writeTool creates an executable fake tool in the case bin folder.
func (f *platformBats) writeTool(t *testing.T, name, content string) {
	t.Helper()
	f.writeExec(filepath.Join(f.Bin, name), content)
}

// installGlab writes the fake glab of the bats setup at the real install path,
// outside PATH, so the login always goes through its absolute path.
func (f *platformBats) installGlab(t *testing.T) {
	t.Helper()
	f.writeExec(f.Glab, fakeGlabScript())
}

// removeGlab deletes the fake glab so a case can check the install path.
func (f *platformBats) removeGlab(t *testing.T) {
	t.Helper()
	batsRemove(t, f.Glab)
}

// setState writes the state file of the case, empty content making an empty file.
func (f *platformBats) setState(t *testing.T, content string) {
	t.Helper()
	f.write(f.State, content)
}

// stateText returns the state file content, or an empty string when it is absent.
func (f *platformBats) stateText() string {
	return f.log(f.State)
}

// fakeGlabScript returns the fake glab of platform.bats: it logs its arguments,
// keeps the connected hosts and proves the token through the journal only.
func fakeGlabScript() string {
	return `#!/usr/bin/env bash
echo "glab $*" >>"$GLAB_LOG"
prev=""
for a in "$@"; do
    if [ "$prev" = "--hostname" ]; then hote="$a"; fi
    prev="$a"
done
case "$*" in
    *"--version"*) echo "glab 1.126.0" ;;
    *"auth login"*)
        [ -n "${FAUX_GLAB_KO:-}" ] && exit 1
        mkdir -p "$HOME/.config/glab-cli"
        printf 'host: %s\n' "$hote" >"$HOME/.config/glab-cli/config.yml"
        printf '%s\n' "$hote" >>"$GLAB_HOSTS"
        ;;
    *"auth status --hostname"*)
        [ -n "${FAUX_GLAB_KO:-}" ] && exit 1
        [ -f "$GLAB_HOSTS" ] && grep -qxF "$hote" "$GLAB_HOSTS" && exit 0
        exit 1
        ;;
esac
exit 0
`
}

// fakeCurlScript returns the fake curl of platform.bats: it logs the call and
// writes a small release archive into the -o file, without any network access.
func fakeCurlScript() string {
	return `#!/usr/bin/env bash
echo "curl $*" >>"$GLAB_CURL_LOG"
[ -n "${FAUX_CURL_KO:-}" ] && exit 7
prev=""
for a in "$@"; do
    if [ "$prev" = "-o" ] && [ -n "$a" ]; then
        mkdir -p "$GLAB_FAKE_TMP/archive/bin"
        printf '#!/usr/bin/env bash\necho fake glab\n' >"$GLAB_FAKE_TMP/archive/bin/glab"
        chmod +x "$GLAB_FAKE_TMP/archive/bin/glab"
        tar -czf "$a" -C "$GLAB_FAKE_TMP/archive" bin
    fi
    prev="$a"
done
exit 0
`
}

// fakeSumScript returns the fake sha256sum of platform.bats: it reports the
// expected sum, or the forced one, so a wrong sum can be tested.
func fakeSumScript() string {
	return `#!/usr/bin/env bash
echo "${GLAB_SOMME_FAUX:-$GLAB_SOMME_LOCALE}  $*"
`
}

// fakeGHScript returns the fake gh of platform.bats: absent, connected without
// the workflow scope, or fully connected according to GH_ETAT.
func fakeGHScript() string {
	return `#!/usr/bin/env bash
case "${GH_ETAT:-absent}" in
    absent) echo "You are not logged into any GitHub hosts." >&2; exit 1 ;;
    without) echo "  - Token scopes: 'gist', 'read:org', 'repo'" ;;
    with) echo "  - Token scopes: 'gist', 'read:org', 'repo', 'workflow'" ;;
esac
`
}

// batsExecutable reports whether path is an executable file.
func batsExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().Perm()&0o111 != 0
}

// countLinesWith counts the lines of text that hold needle, like grep -c.
func countLinesWith(text, needle string) int {
	count := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, needle) {
			count++
		}
	}
	return count
}
