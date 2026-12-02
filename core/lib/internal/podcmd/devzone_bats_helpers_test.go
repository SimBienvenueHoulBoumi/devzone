package podcmd

import (
	"crypto/sha256"
	"fmt"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// devzoneBats wraps the shared base with the fake tools and logs of the
// devzone.bats cases, so every case starts from the same hermetic environment.
type devzoneBats struct {
	*batsBase
	NpmLog        string
	NpmInstalled  string
	RepowardenLog string
}

// newDevzoneBats builds the fake npm, repowarden, kubectl, gh, kind and curl of
// the devzone.bats setup, with their logs and the temporary HOME of the base.
func newDevzoneBats(t *testing.T) *devzoneBats {
	t.Helper()
	b := newBatsBase(t)
	d := &devzoneBats{
		batsBase:      b,
		NpmLog:        filepath.Join(b.Tmp, "npm.log"),
		NpmInstalled:  filepath.Join(b.Tmp, "installees"),
		RepowardenLog: filepath.Join(b.Tmp, "repowarden.log"),
	}
	b.set(
		"NPM_LOG="+d.NpmLog,
		"NPM_INSTALLEES="+d.NpmInstalled,
		"NPM_BIN="+b.Bin,
		"REPOWARDEN_LOG="+d.RepowardenLog,
	)
	b.write(d.NpmLog, "")
	b.write(d.NpmInstalled, "")
	b.write(d.RepowardenLog, "")
	b.writeExec(filepath.Join(b.Bin, "npm"), devzoneBatsNpmScript)
	b.writeExec(filepath.Join(b.Bin, "repowarden"), devzoneBatsRepowardenScript)
	b.writeExec(filepath.Join(b.Bin, "kubectl"), "#!/usr/bin/env bash\nexit 1\n")
	b.writeExec(filepath.Join(b.Bin, "gh"), devzoneBatsGHScript)
	b.writeExec(filepath.Join(b.Bin, "kind"), "#!/usr/bin/env bash\nexit 0\n")
	b.writeExec(filepath.Join(b.Bin, "curl"), "#!/usr/bin/env bash\nexit 1\n")
	return d
}

// devzoneBatsStatePath returns the state file of the current fake devzone root.
func (d *devzoneBats) statePath() string {
	return config.Modules(d.Root)
}

// devzoneBatsHasLine reports whether text holds line as an exact line, as the
// bats "grep -qx" checks did.
func devzoneBatsHasLine(text, line string) bool {
	for _, got := range strings.Split(text, "\n") {
		if got == line {
			return true
		}
	}
	return false
}

// devzoneBatsRepowardenPin reads the pinned repowarden version from versions.env,
// so an automatic bump never breaks the apply case.
func devzoneBatsRepowardenPin(t *testing.T) string {
	t.Helper()
	data := scripttest.Read(t, filepath.Join(scripttest.Root(t), "..", "..", ".devcontainer", "versions.env"))
	for _, line := range strings.Split(data, "\n") {
		if value, ok := strings.CutPrefix(line, "REPOWARDEN_VERSION="); ok {
			return strings.TrimSpace(value)
		}
	}
	t.Fatal("REPOWARDEN_VERSION not found in versions.env")
	return ""
}

// devzoneBatsPathWithoutDevzone drops every PATH folder holding an executable
// devzone, as the bats case does before checking the launcher calls itself by
// its own path.
func devzoneBatsPathWithoutDevzone(t *testing.T, b *batsBase) string {
	t.Helper()
	var kept []string
	for _, dir := range filepath.SplitList(b.vars["PATH"]) {
		if dir == "" {
			continue
		}
		if devzoneBatsExecutable(filepath.Join(dir, "devzone")) {
			continue
		}
		kept = append(kept, dir)
	}
	return strings.Join(kept, string(os.PathListSeparator))
}

// devzoneBatsKubeFingerprint hashes the files under ~/.kube except kubectl's own
// cache, so an enable then disable cycle can be compared without that cache.
func devzoneBatsKubeFingerprint(t *testing.T, home string) string {
	t.Helper()
	root := filepath.Join(home, ".kube")
	cache := filepath.Join(root, "cache")
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil
			}
			return walkErr
		}
		if entry.IsDir() {
			if path == cache {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type().IsRegular() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	sort.Strings(files)
	sum := sha256.New()
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(sum, "%x  %s\n", sha256.Sum256(data), file)
	}
	return fmt.Sprintf("%x", sum.Sum(nil))
}

// devzoneBatsNpmScript is the fake npm of devzone.bats: it logs its arguments,
// answers the global listing and installs fake claude and opencode binaries.
const devzoneBatsNpmScript = `#!/usr/bin/env bash
echo "npm $*" >>"$NPM_LOG"
if [ "${1:-}" = view ]; then
    sleep "${NPM_VIEW_DUREE:-0}"
    [ "${NPM_VIEW_CODE:-0}" -eq 0 ] || exit "${NPM_VIEW_CODE:-0}"
    [ -n "${NPM_PUBLIEE:-}" ] && printf '%s\n' "$NPM_PUBLIEE"
    exit 0
fi
if [ "${1:-}" = install ]; then
    sleep "${NPM_DUREE:-0}"
    if [[ " $* " == *"claude-code@"* ]]; then
        printf '#!/usr/bin/env bash\necho "2.1.0 (Claude Code)"\n' >"$NPM_BIN/claude"
        chmod +x "$NPM_BIN/claude"
    fi
    if [[ " $* " == *" opencode-ai@"* ]]; then
        n="$(grep -c "^npm install.* opencode-ai@" "$NPM_LOG")"
        if [ "${NPM_ECHEC:-0}" = 1 ] || [ "$n" -le "${NPM_IA_ECHECS:-0}" ]; then
            mkdir -p "$HOME/.npm/_logs"
            echo "error code EBADPLATFORM" >"$HOME/.npm/_logs/2026-10-24T11_46_18_245Z-debug-0.log"
            echo "npm error A complete log of this run can be found in: $HOME/.npm/_logs/2026-10-24T11_46_18_245Z-debug-0.log" >&2
            exit 1
        fi
        if [ "$n" -gt "${NPM_IA_SANS_BINAIRE:-0}" ]; then
            printf '#!/usr/bin/env bash\necho 1.0.0\n' >"$NPM_BIN/opencode"
        else
            printf '#!/usr/bin/env bash\necho "binaire absent" >&2\nexit 1\n' >"$NPM_BIN/opencode"
        fi
        chmod +x "$NPM_BIN/opencode"
    fi
fi
if [ "${1:-}" = ls ] && [ "${2:-}" = -g ]; then
    printf '{"dependencies":{'
    sep=""
    while read -r p v; do
        [ -n "$p" ] || continue
        printf '%s"%s":{"version":"%s"}' "$sep" "$p" "$v"
        sep=","
    done <"$NPM_INSTALLEES"
    printf '}}\n'
fi
`

// devzoneBatsRepowardenScript is the fake repowarden of devzone.bats: it only
// logs its arguments, so the guard setup succeeds without touching a real HOME.
const devzoneBatsRepowardenScript = `#!/usr/bin/env bash
echo "repowarden $*" >>"$REPOWARDEN_LOG"
exit 0
`

// devzoneBatsKubectlMetrics is the fake kubectl of the marked-metrics case: it
// lists the contexts, answers the devzone label and logs the delete per context.
const devzoneBatsKubectlMetrics = `#!/usr/bin/env bash
args="$*"
case "$args" in
    *"get-contexts"*)
        cat "$KUBE_CONTEXTS_FILE"
        ;;
    *"get deployment metrics-server"*)
        contexte=""
        prev=""
        for a in "$@"; do
            if [ "$prev" = "--context" ]; then contexte="$a"; fi
            prev="$a"
        done
        if [[ "$args" == *" -l "* ]]; then
            echo "error: name cannot be provided when a selector is specified" >&2
            exit 1
        fi
        if [[ "$args" == *"jsonpath"* ]] && grep -qxF "$contexte" "$KUBE_MARKED_FILE"; then
            printf 'installe'
        fi
        exit 0
        ;;
    *"config view"*)
        ctx="$(printf '%s' "$args" | sed -n 's/.*name=="\([^"]*\)".*/\1/p')"
        if [[ "$args" == *".cluster.server"* ]]; then echo "https://127.0.0.1:6443"; else echo "$ctx"; fi
        exit 0
        ;;
    *"delete -f"*)
        contexte=""
        prev=""
        for a in "$@"; do
            if [ "$prev" = "--context" ]; then contexte="$a"; fi
            prev="$a"
        done
        echo "delete -f $contexte" >>"$KUBE_DELETE_LOG"
        exit 0
        ;;
    *)
        exit 1
        ;;
esac
`
