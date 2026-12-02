package command

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// fakeParityHelm is the fake helm of the bats faux_cluster helper: it prints
// its arguments and honours the cluster-down and missing-release switches.
const fakeParityHelm = `#!/usr/bin/env bash
echo "helm $*"
if [ -n "${FAKE_KUBE_DOWN:-}" ]; then
    echo "Error: Kubernetes cluster unreachable" >&2
    exit 1
fi
if [ -n "${FAKE_NO_RELEASE:-}" ]; then
    echo "Error: uninstall: Release not loaded: devzone-workspace: release: not found" >&2
    exit 1
fi
echo 'release "devzone-workspace" uninstalled'
exit 0
`

// fakeParityKubectl is the fake kubectl of the bats faux_cluster helper: it
// answers the context, namespace, pod, copy and exec calls a parity case needs.
const fakeParityKubectl = `#!/usr/bin/env bash
case "$*" in
    "config get-contexts -o name")
        echo lab
        [ -z "${FAKE_DEVZONE:-}" ] || echo devzone
        ;;
    *"get namespace"*)
        [ -n "${FAKE_ARGO:-}" ] || exit 1
        ;;
    *"get application"*)
        [ -n "${FAKE_ARGO:-}" ] || exit 1
        ;;
    *"get pods"*)
        if [ -n "${FAKE_KUBE_DOWN:-}" ]; then
            echo "Unable to connect to the server" >&2
            exit 1
        fi
        if [ -n "${FAKE_NO_POD:-}" ]; then
            echo "No resources found in devzone-workspace namespace." >&2
            exit 0
        fi
        echo "NAME                 READY   STATUS    RESTARTS   AGE"
        echo "devzone-workspace-0  1/1     Running   0          2d"
        ;;
    "cp "* | *" cp "*)
        echo "kubectl $*"
        exit 0
        ;;
    *"exec -it"*)
        echo "kubectl $*"
        exit "${FAKE_SHELL_STATUS:-0}"
        ;;
    *"exec -i"*)
        input="$(cat)"
        case "$input" in
            *"gh auth setup-git"*)
                echo "kubectl $*"
                exit "${FAKE_CLONE_STATUS:-0}"
                ;;
            *"git -C"*)
                if [ -n "${FAKE_OTHER_REMOTE:-}" ]; then
                    echo "$FAKE_OTHER_REMOTE"
                    exit 3
                fi
                exit 0
                ;;
        esac
        if [ -n "${FAKE_NO_POD:-}" ]; then exit 1; fi
        if [ -n "${FAKE_LEGACY:-}" ]; then echo repogarde; fi
        ;;
esac
exit 0
`

// fakeParityServicesKubectl is the fake kubectl of the bats
// faux_kubectl_services helper: the postgres and argocd namespaces exist, the
// gitlab and mysql ones do not, and no context is declared.
const fakeParityServicesKubectl = `#!/usr/bin/env bash
case "$*" in
    "config get-contexts -o name")
        echo lab
        ;;
    *"get namespace devzone-gitlab"*)
        exit 1
        ;;
    *"get namespace devzone-postgres"*)
        ;;
    *"get namespace devzone-mysql"*)
        exit 1
        ;;
    *"get namespace devzone-argocd"*)
        ;;
esac
exit 0
`

// useFakeCluster installs the fake kubectl and helm of the bats faux_cluster
// helper in the case tools folder, so no real cluster is touched.
func (f *parityFixture) useFakeCluster(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires bash stubs: skip on Windows")
	}
	scripttest.WriteExec(t, filepath.Join(f.bin, "helm"), fakeParityHelm)
	scripttest.WriteExec(t, filepath.Join(f.bin, "kubectl"), fakeParityKubectl)
}

// useFakeServices installs the fake kubectl of the bats faux_kubectl_services
// helper, with the two installed services the ported cases assert.
func (f *parityFixture) useFakeServices(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires bash stubs: skip on Windows")
	}
	scripttest.WriteExec(t, filepath.Join(f.bin, "kubectl"), fakeParityServicesKubectl)
}
