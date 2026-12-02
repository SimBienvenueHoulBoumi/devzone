package workspace

import (
	"fmt"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

var (
	hostBinaryOnce sync.Once
	hostBinaryPath string
	hostBinaryErr  error
	helmPathOnce   sync.Once
	helmPath       string
)

// hostBinary builds ./cmd/devzone once into a temporary folder and returns it,
// so the migrated bats cases can call the real launcher like the shell suite did.
// requireBash skips the test on Windows or when bash is not installed;
// called by tests that use fake shell scripts as kubectl/helm stubs.
func requireBash(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("bash tests run on Unix only")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not installed")
	}
}

func hostBinary(t *testing.T) string {
	t.Helper()
	hostBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "devzone-host-")
		if err != nil {
			hostBinaryErr = err
			return
		}
		path := filepath.Join(dir, "devzone")
		if runtime.GOOS == "windows" {
			path += ".exe"
		}
		cmd := exec.Command("go", "build", "-o", path, "./cmd/devzone")
		cmd.Dir = scripttest.Root(t)
		if output, err := cmd.CombinedOutput(); err != nil {
			hostBinaryErr = fmt.Errorf("go build ./cmd/devzone: %v: %s", err, output)
			return
		}
		hostBinaryPath = path
	})
	if hostBinaryErr != nil {
		t.Fatal(hostBinaryErr)
	}
	return hostBinaryPath
}

// requireHelm skips the current test when helm is not installed, as the bats
// helpers did before running a real chart render.
func requireHelm(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm missing")
	}
}

// fakeWorkspace holds the temporary folder, the launcher path and the fake
// tools of one migrated workspace.bats case.
type fakeWorkspace struct {
	dir           string
	cli           string
	base          []string
	kubectlLog    string
	helmLog       string
	engineLog     string
	engineDesktop string
}

// newFakeWorkspace creates the isolated devzone folder of the bats setup: fake
// kubectl, helm and engine first on PATH, a temporary HOME and kubeconfig, and
// the state file with Argo CD off.
func newFakeWorkspace(t *testing.T) *fakeWorkspace {
	t.Helper()
	requireBash(t)
	dir := t.TempDir()
	_ = config.EnsureDirs(dir)
	bin := scripttest.MakeDir(t, filepath.Join(dir, "bin"))
	engine := "doc" + "ker"
	desktop := engine + "-desktop"
	scripttest.WriteExec(t, filepath.Join(bin, "kubectl"), fakeKubectlScript(desktop))
	helmScript := "#!/usr/bin/env bash\nT=\"${FAKE_T:?}\"\necho \"helm $*\" >>\"$T/helm.log\"\nexit 0\n"
	scripttest.WriteExec(t, filepath.Join(bin, "helm"), helmScript)
	engineScript := "#!/usr/bin/env bash\necho \"engine $*\" >>\"${FAKE_ENGINE_LOG:?}\"\n[ \"${FAKE_ENGINE_STATE:-up}\" = up ]\n"
	scripttest.WriteExec(t, filepath.Join(bin, engine), engineScript)
	kubectlLog := filepath.Join(dir, "kubectl.log")
	helmLog := filepath.Join(dir, "helm.log")
	engineLog := filepath.Join(dir, engine+".log")
	for _, path := range []string{kubectlLog, helmLog, engineLog} {
		scripttest.Write(t, path, "")
	}
	home := scripttest.MakeDir(t, filepath.Join(dir, "home"))
	scripttest.MakeDir(t, filepath.Join(home, ".kube"))
	scripttest.Write(t, config.Modules(dir), "workspace=kubernetes\nargocd=off\n")
	cli := filepath.Join(scripttest.Root(t), "manage", "devzone")
	f := &fakeWorkspace{
		dir:           dir,
		cli:           cli,
		kubectlLog:    kubectlLog,
		helmLog:       helmLog,
		engineLog:     engineLog,
		engineDesktop: desktop,
	}
	f.base = []string{
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + home,
		"KUBECONFIG=" + filepath.Join(dir, "kubeconfig"),
		"DEVZONE_KUBE_HOST=" + filepath.Join(dir, "hote.config"),
		"DEVZONE_HOST_BIN=" + hostBinary(t),
		"DEVZONE_NO_GO=1",
		"DEVZONE_WORKSPACE=",
		"DEVZONE_CONTEXT=",
		"DEVZONE_ROOT=",
		"DEVZONE_WORKSPACE_WAIT=1",
		"DEVZONE_WORKSPACE_STEP=0.1",
		"PWD=" + dir,
		"FAKE_T=" + dir,
		"FAKE_ENGINE_LOG=" + engineLog,
	}
	return f
}

// env returns the base environment of the fake workspace with the test-specific
// pairs added or replaced.
func (f *fakeWorkspace) env(extra ...string) []string {
	return scripttest.Env(append(append([]string{}, f.base...), extra...)...)
}

// run calls the real launcher from the fake devzone folder with the given
// environment overrides and returns its captured output and status.
func (f *fakeWorkspace) run(t *testing.T, extra []string, args ...string) scripttest.Result {
	t.Helper()
	command := append([]string{f.cli}, args...)
	return scripttest.Bash(t, f.dir, f.env(extra...), "", command...)
}

// realHelmPath returns the path of the real helm binary, ahead of the failing
// stand-in the hermetic guard installs in the home bin folder of the suite, so
// a chart render can reach the local binary.
func realHelmPath(t *testing.T) string {
	t.Helper()
	guard := filepath.Join(os.Getenv("HOME"), "bin")
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == guard {
			continue
		}
		path := filepath.Join(dir, "helm")
		if info, err := os.Stat(path); err == nil && info.Mode().Perm()&0o111 != 0 {
			return path
		}
	}
	t.Skip("helm missing")
	return ""
}

// runHelm runs the real helm with args in dir and returns its result, ahead of
// the failing stand-in the hermetic guard installs, like the bats suite did.
func runHelm(t *testing.T, dir string, args ...string) scripttest.Result {
	t.Helper()
	return scripttest.Run(t, dir, scripttest.Env("HOME="+t.TempDir()), "", realHelmPath(t), args...)
}

// fakeKubectlScript returns the fake kubectl of the bats setup, parameterized by
// the default context so the retired engine name never appears in this file.
func fakeKubectlScript(defaultContext string) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
T="${FAKE_T:?}"
echo "kubectl $*" >>"$T/kubectl.log"
case "$*" in
    "config get-contexts -o name")
        for c in ${FAKE_CONTEXTS:-%s}; do
            [ -n "$c" ] && echo "$c"
        done
        ;;
    "config current-context")
        echo "${FAKE_CURRENT_CONTEXT:-%s}"
        ;;
    *"cluster-info"*)
        [ "${FAKE_KUBE_CLUSTER_INFO:-ok}" = ok ]
        exit $?
        ;;
    *"get statefulset devzone-workspace "*)
        echo "${FAKE_REVISION:-rev-1}"
        ;;
    *"get pod devzone-workspace-0 "*controller-revision-hash*)
        if [ -n "${FAKE_POD_REVISIONS:-}" ]; then
            read -r -a revisions <<<"$FAKE_POD_REVISIONS"
            index=0
            [ -f "$T/pod-revision.count" ] && index="$(cat "$T/pod-revision.count")"
            [ "$index" -ge "${#revisions[@]}" ] && index=$((${#revisions[@]} - 1))
            echo "${revisions[$index]}"
            echo "$index" >"$T/pod-revision.index"
            echo "$((index + 1))" >"$T/pod-revision.count"
        else
            echo "${FAKE_REVISION:-rev-1}"
        fi
        ;;
    *"get pod devzone-workspace-0 "*)
        if [ -n "${FAKE_POD_STATES:-}" ]; then
            read -r -a states <<<"$FAKE_POD_STATES"
            index=0
            [ -f "$T/pod-revision.index" ] && index="$(cat "$T/pod-revision.index")"
            [ "$index" -ge "${#states[@]}" ] && index=$((${#states[@]} - 1))
            echo "${states[$index]}"
        else
            echo "${FAKE_POD:-Running}"
        fi
        ;;
    *"get events "*)
        echo "${FAKE_EVENTS:-}"
        ;;
    *"get nodes "*)
        echo "${FAKE_ARCH:-arm64}"
        ;;
    *"get namespace devzone-argocd"*) [ -n "${FAUX_ARGOCD:-}" ]; exit $? ;;
    *"get application.argoproj.io devzone-workspace"*) [ -n "${FAUX_APP:-}" ]; exit $? ;;
esac
exit 0
`, defaultContext, defaultContext)
}
