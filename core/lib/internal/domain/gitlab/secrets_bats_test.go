package gitlab

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// newSecretsFixture lays out the folders and fakes of gitlab-secrets.bats: an
// isolated root, the GitLab secret folder and fake cluster tools only.
func newSecretsFixture(t *testing.T) *launcherFixture {
	t.Helper()
	fx := &launcherFixture{t: t, tmp: t.TempDir()}
	copyWrapperValues(t, fx.tmp)
	fx.root = filepath.Join(fx.tmp, "racine")
	fx.state = filepath.Join(fx.tmp, "modules")
	fx.clusters = filepath.Join(fx.tmp, "clusters")
	fx.bin = filepath.Join(fx.tmp, "bin")
	scripttest.MakeDir(t, filepath.Join(fx.tmp, "home"))
	scripttest.MakeDir(t, filepath.Join(fx.root, "workspace"))
	scripttest.MakeDir(t, filepath.Join(fx.root, ".devzone", "secrets", "gitlab"))
	scripttest.MakeDir(t, fx.bin)
	scripttest.Write(t, fx.state, "")
	scripttest.Write(t, fx.clusters, "")
	scripttest.Write(t, filepath.Join(fx.tmp, "meminfo"), "MemAvailable: 16000000 kB\n")
	scripttest.Write(t, filepath.Join(fx.tmp, "hosts"), "127.0.0.1 localhost\n")
	writeSecretsFakes(t, fx)
	fx.env = launcherEnv(t, fx,
		"DEVZONE_MEMINFO="+filepath.Join(fx.tmp, "meminfo"),
		"DEVZONE_PORTS_AUTO_DIR="+filepath.Join(fx.tmp, "ports-auto"),
	)
	return fx
}

// writeSecretsFakes writes the fake tools of gitlab-secrets.bats so the summary
// never reaches a cluster and never reads a real GitLab secret.
func writeSecretsFakes(t *testing.T, fx *launcherFixture) {
	t.Helper()
	scripttest.WriteExec(t, filepath.Join(fx.bin, "kubectl"), `#!/usr/bin/env bash
echo "kubectl $*" >>"$PATH_FIXTURE/kubectl.log"
T="$PATH_FIXTURE"
case "$*" in
    *"get nodes -o jsonpath"*) printf '%s\n' "${FAKE_CLUSTER_MEMORY:-16777216Ki}" ;;
    *"create namespace"*) printf 'kind: Namespace\nmetadata:\n  name: devzone-gitlab\n' ;;
    *"apply -f -"*) tee -a "$T/apply.log" ;;
    *"apply -f "*) ;;
    *"get namespace "*) [ -f "$T/namespace" ] && exit 0 ; exit 1 ;;
    *"label namespace "*) touch "$T/namespace" ;;
    *"get secret "*"gitlab-rails-secret"*)
        [ -n "${FAKE_SECRET_ABSENT:-}" ] && exit 1
        cat <<'SECRET'
{
  "apiVersion": "v1",
  "data": {"secrets.yml": "c2VjcmV0czoK"},
  "kind": "Secret",
  "metadata": {
    "annotations": {"kubectl.kubernetes.io/last-applied-configuration": "{\"x\":1}"},
    "creationTimestamp": "2026-01-01T00:00:00Z",
    "labels": {"app": "gitlab"},
    "managedFields": [{"manager": "helm"}],
    "name": "gitlab-rails-secret",
    "namespace": "devzone-gitlab",
    "ownerReferences": [{"name": "x"}],
    "resourceVersion": "123",
    "uid": "abc"
  },
  "type": "Opaque"
}
SECRET
        ;;
    *"get secret"*) echo "cGFzc3dvcmQxMjM=" ;;
    *"get pod"*) echo "gitlab-toolbox-1" ;;
    *"gitlab-rails runner -"*)
        cat >/dev/null
        if [ -n "${FAKE_RUNNER_OK:-}" ]; then echo "OK"; else echo "false"; fi
        ;;
    *"gitlab-rails runner"*) echo "jeton-root-secret" ;;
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
	scripttest.WriteExec(t, filepath.Join(fx.bin, "curl"), `#!/usr/bin/env bash
echo "curl $*" | sed -e 's/token=[^ &]*/token=<masked>/g' -e 's/PRIVATE-TOKEN: [^ "]*/PRIVATE-TOKEN: <masked>/g' >>"$PATH_FIXTURE/curl.log"
case "$*" in
    *"api/v4/runners/verify"*) echo 200 ;;
    *"api/v4/groups/devzone"*) echo '{"id":42}' ;;
    *"--request POST"*"api/v4/user/runners"*) echo '{"token":"token-runner-secret"}' ;;
    *"api/v4/projects/devzone%2Fdemo/repository"*) [ -f "$PATH_FIXTURE/pousse" ] || exit 22 ;;
    *"--request POST"*) ;;
    *"api/v4/projects/devzone%2Fdemo"*) exit 22 ;;
    *"api/v4/users?username=dev"*) echo '[]' ;;
    *"api/v4/runners/all"*) echo "${FAKE_RUNNERS:-[]}" ;;
esac
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "git"), `#!/usr/bin/env bash
echo "git $*" >>"$PATH_FIXTURE/git.log"
case "$*" in *" push "*) touch "$PATH_FIXTURE/pousse" ;; esac
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "setsid"), `#!/usr/bin/env bash
echo "setsid $*" >>"$PATH_FIXTURE/setsid.log"
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "kill"), `#!/usr/bin/env bash
if [ "${1:-}" = "-0" ]; then
    builtin kill -0 "${2:-}" 2>/dev/null
    exit $?
fi
echo "kill $*" >>"$PATH_FIXTURE/kill.log"
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "pgrep"), `#!/usr/bin/env bash
echo "pgrep $*" >>"$PATH_FIXTURE/pgrep.log"
exit 1
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "npm"), `#!/usr/bin/env bash
echo "npm $*" >>"$PATH_FIXTURE/npm.log"
if [ "${1:-}" = view ]; then
    printf '%s\n' "${NPM_PUBLIEE:-}"
    exit 0
fi
if [ "${1:-}" = ls ]; then
    printf '{"dependencies":{}}\n'
    exit 0
fi
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "gh"), `#!/usr/bin/env bash
echo "gh $*" >>"$PATH_FIXTURE/gh.log"
exit 1
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "getent"), `#!/usr/bin/env bash
echo "getent $*" >>"$PATH_FIXTURE/getent.log"
case "$*" in
    "hosts gitlab.localhost") echo "127.0.0.1 gitlab.localhost" ;;
esac
exit 0
`)
	scripttest.WriteExec(t, filepath.Join(fx.bin, "openssl"), "#!/usr/bin/env bash\necho password-test\n")
}

// secretFile returns the GitLab Rails secret path of the fixture root.
func secretFile(fx *launcherFixture) string {
	return filepath.Join(fx.root, ".devzone", "secrets", "gitlab", "rails-secret.yaml")
}

// TestSummaryWarnsWhenGitlabRailsSecretLost ports the first gitlab-secrets.bats
// test: an active GitLab without its Rails secret warns about the 422 site.
func TestSummaryWarnsWhenGitlabRailsSecretLost(t *testing.T) {
	fx := newSecretsFixture(t)
	scripttest.Write(t, fx.state, "gitlab=on\n")
	res := runLauncher(t, fx)
	if res.Code != 0 {
		t.Fatalf("code = %d, output = %q", res.Code, res.Output())
	}
	want := "GitLab reinstalled: if the browser shows 422, delete the site data of gitlab.localhost"
	if !strings.Contains(res.Output(), want) {
		t.Errorf("output = %q, want the lost secret warning", res.Output())
	}
}

// TestSummaryWithoutGitlabRailsSecretWarning ports the second
// gitlab-secrets.bats test: a kept Rails secret silences the warning.
func TestSummaryWithoutGitlabRailsSecretWarning(t *testing.T) {
	fx := newSecretsFixture(t)
	scripttest.Write(t, fx.state, "gitlab=on\n")
	scripttest.Write(t, secretFile(fx), "{\"kind\":\"Secret\",\"metadata\":{\"name\":\"gitlab-rails-secret\"}}\n")
	res := runLauncher(t, fx)
	if res.Code != 0 {
		t.Fatalf("code = %d, output = %q", res.Code, res.Output())
	}
	if strings.Contains(res.Output(), "GitLab reinstalled") {
		t.Errorf("output = %q, want no lost secret warning", res.Output())
	}
}
