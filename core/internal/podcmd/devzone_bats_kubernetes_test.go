package podcmd

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestDevzoneBatsDisableKubernetesRemovesHostConfig ports the first case: the
// host kubeconfig copy is removed and the command reports the disable.
func TestDevzoneBatsDisableKubernetesRemovesHostConfig(t *testing.T) {
	d := newDevzoneBats(t)
	host := filepath.Join(d.Home, ".kube", "hote.config")
	d.write(host, "")

	res := d.run("disable", "kubernetes")
	batsCode(t, res, 0)
	if batsExists(host) {
		t.Fatalf("host config still present: %s", host)
	}
	batsContains(t, res, "kubernetes disabled")
}

// TestDevzoneBatsDisableKubernetesRemovesMarkedMetricsOnly ports the second
// case: metrics-server is deleted from the marked context only, the other
// context is reported as left untouched.
func TestDevzoneBatsDisableKubernetesRemovesMarkedMetricsOnly(t *testing.T) {
	d := newDevzoneBats(t)
	contexts := filepath.Join(d.Tmp, "kube-contexts")
	marked := filepath.Join(d.Tmp, "kube-marcus")
	deleteLog := filepath.Join(d.Tmp, "kube-delete.log")
	d.write(contexts, "kind-dev\nkind-staging\n")
	d.write(marked, "kind-dev\n")
	d.write(deleteLog, "")
	d.writeExec(filepath.Join(d.Bin, "kubectl"), devzoneBatsKubectlMetrics)
	d.set(
		"KUBE_CONTEXTS_FILE="+contexts,
		"KUBE_MARKED_FILE="+marked,
		"KUBE_DELETE_LOG="+deleteLog,
	)

	res := d.run("disable", "kubernetes")
	batsCode(t, res, 0)
	if got := strings.TrimRight(d.read(deleteLog), "\n"); got != "delete -f kind-dev" {
		t.Fatalf("delete log = %q, want %q", got, "delete -f kind-dev")
	}
	batsContains(t, res, "metrics-server present without a devzone mark, left: kind-staging")
}

// TestDevzoneBatsEnableDisableKubernetesKeepsKube ports the third case: an
// enable then disable cycle leaves the ~/.kube files identical.
func TestDevzoneBatsEnableDisableKubernetesKeepsKube(t *testing.T) {
	d := newDevzoneBats(t)
	d.write(filepath.Join(d.Home, ".kube", "config"), "")
	d.writeExec(filepath.Join(d.Bin, "kind"), "#!/usr/bin/env bash\nexit 0\n")
	d.writeExec(filepath.Join(d.Bin, "kubectl"), "#!/usr/bin/env bash\nexit 0\n")
	before := devzoneBatsKubeFingerprint(t, d.Home)

	res := d.run("enable", "kubernetes")
	batsCode(t, res, 0)
	res = d.run("disable", "kubernetes")
	batsCode(t, res, 0)

	after := devzoneBatsKubeFingerprint(t, d.Home)
	if before != after {
		t.Fatalf("~/.kube changed: %s -> %s", before, after)
	}
}
