package gitlab

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// podBinaryOnce guards the one build of the pod binary shared by the tests that
// run the real launcher, so the temporary folder is built only once per suite.
var (
	podBinaryOnce sync.Once
	podBinaryPath string
	podBinaryErr  error
)

// podBinary builds ./cmd/devzone-pod once and returns its path, so a test can
// exercise the real launcher without depending on the image binary; without Go
// the test is skipped.
func podBinary(t *testing.T) string {
	t.Helper()
	root := scripttest.Root(t)
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	podBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "devzone-pod-bin-")
		if err != nil {
			podBinaryErr = err
			return
		}
		bin := filepath.Join(dir, "devzone-pod")
		cmd := exec.Command("go", "build", "-o", bin, "./cmd/devzone-pod")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			podBinaryErr = fmt.Errorf("go build ./cmd/devzone-pod: %v: %s", err, out)
			return
		}
		podBinaryPath = bin
	})
	if podBinaryErr != nil {
		t.Fatal(podBinaryErr)
	}
	return podBinaryPath
}

// launcherFixture holds the isolated folders and environment of one summary
// test: the temporary root, the fake tools folder and the kind cluster list.
type launcherFixture struct {
	t        *testing.T
	root     string
	tmp      string
	bin      string
	clusters string
	state    string
	env      []string
}

// launcherEnv builds the environment shared by both bats ports: a temporary
// HOME, repository root and state, plus the pod binary the launcher executes.
// Extra entries let one port add the variables its own bats setup exported.
func launcherEnv(t *testing.T, fx *launcherFixture, extra ...string) []string {
	t.Helper()
	pairs := []string{
		"HOME=" + filepath.Join(fx.tmp, "home"),
		"KUBECONFIG=" + filepath.Join(fx.tmp, "kubeconfig"),
		"DEVZONE_KUBE_HOST=" + filepath.Join(fx.tmp, "hote.config"),
		"DEVZONE_ROOT=" + fx.root,
		"DEVZONE_STATE=" + fx.state,
		"DEVZONE_HOSTS=" + filepath.Join(fx.tmp, "hosts"),
		"KIND_CLUSTERS=" + fx.clusters,
		"DEVZONE_HOST_BIN=" + podBinary(t),
		"DEVZONE_INSTANCE=",
		"DEVZONE_WORKSPACE=",
		"DEVZONE_NO_GO=",
		"GIT_CONFIG_NOSYSTEM=1",
		"PATH=" + fx.bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"PATH_FIXTURE=" + fx.tmp,
	}
	pairs = append(pairs, extra...)
	return scripttest.Env(pairs...)
}

// runLauncher runs the real .devcontainer/devzone script in the temporary
// folder, as the bats tests did, and returns its combined output and code.
func runLauncher(t *testing.T, fx *launcherFixture, args ...string) scripttest.Result {
	t.Helper()
	script := filepath.Join(scripttest.Root(t), "..", "..", ".devcontainer", "devzone")
	argv := append([]string{script}, args...)
	return scripttest.Bash(t, fx.tmp, fx.env, "", argv...)
}

// newClusterFixture lays out the folders and fakes of gitlab-cluster.bats: the
// state is empty and the kind list is controlled by each test.
func newClusterFixture(t *testing.T) *launcherFixture {
	t.Helper()
	fx := &launcherFixture{t: t, tmp: t.TempDir()}
	copyWrapperValues(t, fx.tmp)
	fx.root = filepath.Join(fx.tmp, "racine")
	fx.state = filepath.Join(fx.tmp, "modules")
	fx.clusters = filepath.Join(fx.tmp, "clusters")
	fx.bin = filepath.Join(fx.tmp, "bin")
	scripttest.MakeDir(t, filepath.Join(fx.tmp, "home"))
	scripttest.MakeDir(t, filepath.Join(fx.root, "workspace"))
	scripttest.MakeDir(t, fx.bin)
	scripttest.Write(t, fx.state, "")
	scripttest.Write(t, fx.clusters, "")
	scripttest.Write(t, filepath.Join(fx.tmp, "hosts"), "127.0.0.1 localhost\n")
	writeClusterFakes(t, fx)
	fx.env = launcherEnv(t, fx)
	return fx
}

// writeClusterFakes writes the fake tools of gitlab-cluster.bats so the summary
// can run without touching a cluster or a real GitLab.
func writeClusterFakes(t *testing.T, fx *launcherFixture) {
	t.Helper()
	scripttest.WriteExec(t, filepath.Join(fx.bin, "kubectl"), `#!/usr/bin/env bash
echo "kubectl $*" >>"$PATH_FIXTURE/kubectl.log"
T="$PATH_FIXTURE"
case "$*" in
    *"get nodes -o jsonpath"*) printf '%s\n' "${FAKE_MEMORY_CLUSTER:-16777216Ki}" ;;
    *"create namespace"*) printf 'kind: Namespace\nmetadata:\n  name: devzone-gitlab\n' ;;
    *"apply -f -"*) tee -a "$T/apply.log" ;;
    *"get namespace "*) [ -f "$T/namespace" ] && exit 0 ; exit 1 ;;
    *"label namespace "*) touch "$T/namespace" ;;
    *"get secret"*) echo "cGFzc3dvcmQxMjM=" ;;
    *"get pod"*) echo "gitlab-toolbox-1" ;;
    *"gitlab-rails runner"*) echo "jeton-root-secret" ;;
    *"config delete-"*) ;;
esac
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "helm"), `#!/usr/bin/env bash
echo "helm $*" >>"$PATH_FIXTURE/helm.log"
precedent=""
for a in "$@"; do
    if [ "$precedent" = -f ] && [ -f "$a" ]; then cat "$a" >>"$PATH_FIXTURE/helm.log"; fi
    precedent="$a"
done
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "kind"), `#!/usr/bin/env bash
echo "kind $*" >>"$PATH_FIXTURE/kind.log"
sous="$1 $2"
name=""
while [ "$#" -gt 0 ]; do
    case "$1" in --name) name="$2"; shift ;; esac
    shift
done
case "$sous" in
    "get clusters") cat "$KIND_CLUSTERS" ;;
    "delete cluster")
        grep -vx "$name" "$KIND_CLUSTERS" >"$KIND_CLUSTERS.tmp" || true
        mv "$KIND_CLUSTERS.tmp" "$KIND_CLUSTERS"
        ;;
esac
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "curl"), `#!/usr/bin/env bash
case "$*" in
    *"api/v4/runners/verify"*) echo 200 ;;
    *"api/v4/groups/devzone"*) echo '{"id":42}' ;;
    *"--request POST"*"api/v4/user/runners"*) echo '{"token":"jeton-runner"}' ;;
    *"api/v4/projects/devzone%2Fdemo/repository"*) [ -f "$PATH_FIXTURE/pushed" ] || exit 22 ;;
    *"--request POST"*) ;;
    *"api/v4/projects/devzone%2Fdemo"*) exit 22 ;;
    *"api/v4/users?username=dev"*) echo '[]' ;;
    *"api/v4/runners/all"*) echo '[]' ;;
esac
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "git"), `#!/usr/bin/env bash
echo "git $*" >>"$PATH_FIXTURE/git.log"
case "$*" in *" push "*) touch "$PATH_FIXTURE/pushed" ;; esac
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "setsid"), `#!/usr/bin/env bash
echo "setsid $*" >>"$PATH_FIXTURE/setsid.log"
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "openssl"), "#!/usr/bin/env bash\necho password-test\n")
}

// TestSummaryReportsOldKindGitlabCluster ports the first gitlab-cluster.bats
// test: an old gitlab kind cluster makes the summary point at the migration.
func TestSummaryReportsOldKindGitlabCluster(t *testing.T) {
	fx := newClusterFixture(t)
	scripttest.Write(t, fx.clusters, "gitlab\n")
	res := runLauncher(t, fx)
	if res.Code != 0 {
		t.Fatalf("code = %d, output = %q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "⚠ old kind-gitlab cluster: devzone gitlab migrate") {
		t.Errorf("output = %q, want the old cluster warning", res.Output())
	}
}

// TestSummaryWithoutOldKindGitlabCluster ports the second gitlab-cluster.bats
// test: without the old cluster the summary stays silent about migration.
func TestSummaryWithoutOldKindGitlabCluster(t *testing.T) {
	fx := newClusterFixture(t)
	res := runLauncher(t, fx)
	if res.Code != 0 {
		t.Fatalf("code = %d, output = %q", res.Code, res.Output())
	}
	if strings.Contains(res.Output(), "old kind-gitlab cluster") {
		t.Errorf("output = %q, want no old cluster warning", res.Output())
	}
}
