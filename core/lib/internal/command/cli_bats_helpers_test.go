package command

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/testkit"
)

// cliBatsGit is the shared hermetic git helper, kept as a value so every
// repository case runs with the same clean environment.
var cliBatsGit = testkit.Git

var (
	cliBatsBuildOnce sync.Once
	cliBatsBuiltPath string
	cliBatsBuildErr  error
)

// cliBatsHostBinary builds ./cmd/devzone once, so every ported case runs the
// real Go program through manage/devzone without touching the repository.
func cliBatsHostBinary(t *testing.T) string {
	t.Helper()
	root := scripttest.Root(t)
	cliBatsBuildOnce.Do(func() {
		if _, err := exec.LookPath("go"); err != nil {
			cliBatsBuildErr = err
			return
		}
		dir, err := os.MkdirTemp("", "devzone-cli-bats-")
		if err != nil {
			cliBatsBuildErr = err
			return
		}
		out := filepath.Join(dir, "devzone")
		cmd := exec.Command("go", "build", "-o", out, "./cmd/devzone")
		cmd.Dir = root
		if combined, err := cmd.CombinedOutput(); err != nil {
			cliBatsBuildErr = fmt.Errorf("go build: %v: %s", err, combined)
			return
		}
		cliBatsBuiltPath = out
	})
	if cliBatsBuildErr != nil {
		t.Skipf("host binary unavailable: %v", cliBatsBuildErr)
	}
	return cliBatsBuiltPath
}

// cliBatsKubectl is the fake kubectl of the bats cluster helper: it names the
// devzone context and answers every other call successfully.
const cliBatsKubectl = `#!/usr/bin/env bash
case "$*" in
    *"get-contexts"* | *"current-context"*) echo devzone ;;
esac
exit 0
`

// cliBats is the isolated repository checkout of one ported bats case: a
// temporary working folder, a fake cluster on PATH and a temporary HOME.
type cliBats struct {
	Root     string
	RepoRoot string
	Dir      string
	CLI      string
	Bin      string
	base     []string
}

// newCLIBats creates the temporary folder, the fake cluster and the hermetic
// environment that the bats setup built around each case.
func newCLIBats(t *testing.T) *cliBats {
	t.Helper()
	requireBash(t)
	root := scripttest.Root(t)
	dir := t.TempDir()
	bin := scripttest.MakeDir(t, filepath.Join(dir, "bin"))
	home := scripttest.MakeDir(t, filepath.Join(dir, "home"))
	scripttest.MakeDir(t, filepath.Join(home, ".kube"))
	scripttest.WriteExec(t, filepath.Join(bin, "kubectl"), cliBatsKubectl)
	scripttest.WriteExec(t, filepath.Join(bin, "helm"), "#!/usr/bin/env bash\nexit 1\n")
	repoRoot := filepath.Join(root, "..", "..")
	b := &cliBats{Root: root, RepoRoot: repoRoot, Dir: dir, CLI: filepath.Join(root, "manage", "devzone"), Bin: bin}
	b.base = []string{
		"HOME=" + home,
		"KUBECONFIG=" + filepath.Join(dir, "kubeconfig"),
		"DEVZONE_KUBE_HOST=" + filepath.Join(dir, "hote.config"),
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"DEVZONE_NO_START=1",
		"DEVZONE_HOST_BIN=" + cliBatsHostBinary(t),
		"DEVZONE_NO_GO=1",
		"DEVZONE_WORKSPACE=",
		"DEVZONE_FROM_GO=",
		"DEVZONE_TERMINAL=",
		"DEVZONE_CONTEXT=",
		"DEVZONE_ROOT=",
		"DEVZONE_VOLUMES=",
		"DEVZONE_GITOPS_REPO_NAME=",
		"DEVZONE_COMMAND=",
		"DEVZONE_IN_CONTAINER=no",
		"KEEP=",
		"GARDER=",
		"CONFIRM=",
		"GIT_CONFIG_NOSYSTEM=1",
		"PWD=" + dir,
	}
	return b
}

// env returns the base environment with the given NAME=value pairs added or
// replaced, as the bats case did with export.
func (b *cliBats) env(extra ...string) []string {
	return scripttest.Env(append(append([]string{}, b.base...), extra...)...)
}

// run calls the real bash launcher in the case folder with the given arguments.
func (b *cliBats) run(t *testing.T, args ...string) scripttest.Result {
	t.Helper()
	return b.runIn(t, b.Dir, args...)
}

// runIn calls the real bash launcher in dir, so a case can enter a created
// devzone before running uninstall.
func (b *cliBats) runIn(t *testing.T, dir string, args ...string) scripttest.Result {
	t.Helper()
	return b.runInEnv(t, dir, nil, args...)
}

// runInEnv calls the real bash launcher in dir with extra NAME=value pairs,
// used by the host engine cases that fake the stopped engine.
func (b *cliBats) runInEnv(t *testing.T, dir string, extra []string, args ...string) scripttest.Result {
	t.Helper()
	command := append([]string{b.CLI}, args...)
	return scripttest.Bash(t, dir, b.env(extra...), "", command...)
}

// writeFake writes an executable fake tool in the case bin folder, so PATH
// finds it before the real programs.
func (b *cliBats) writeFake(t *testing.T, name, body string) string {
	t.Helper()
	return scripttest.WriteExec(t, filepath.Join(b.Bin, name), body)
}

// cliBatsExists reports whether path exists under root, with a trailing slash
// accepted as the Makefile and package.json cite folder paths.
func cliBatsExists(root, path string) bool {
	path = strings.TrimSuffix(path, "/")
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(path)))
	return err == nil
}

// cliBatsContainsLine reports whether text holds want as a complete line.
func cliBatsContainsLine(text, want string) bool {
	for _, line := range strings.Split(text, "\n") {
		if line == want {
			return true
		}
	}
	return false
}

// cliBatsHasSuffixLine reports whether one line of text ends with suffix.
func cliBatsHasSuffixLine(text, suffix string) bool {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasSuffix(line, suffix) {
			return true
		}
	}
	return false
}

// cliBatsRead returns the whole content of path, failing the test when the
// file cannot be read.
func cliBatsRead(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// cliBatsChecksum returns the SHA-256 hex digest of a file, as the node snippet
// of the bats case did.
func cliBatsChecksum(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
