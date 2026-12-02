package podcmd

import (
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestDevzoneBatsAIPodBinaryAbsent ports the missing pod binary case: the shell
// answers with the Go-binary message, exit 1, and no loop.
func TestDevzoneBatsAIPodBinaryAbsent(t *testing.T) {
	d := newDevzoneBats(t)
	d.set("DEVZONE_NO_GO=1")

	res := d.run("ai")
	batsCode(t, res, 1)
	want := "devzone ai: Go binary of the pod unavailable (.devcontainer/bin)"
	if got := strings.TrimRight(res.Output(), "\n"); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// TestDevzoneBatsEnableAIWithoutDevzoneOnPath ports the launcher-by-path case:
// enable ai works when no devzone is reachable on PATH.
func TestDevzoneBatsEnableAIWithoutDevzoneOnPath(t *testing.T) {
	d := newDevzoneBats(t)
	d.set("PATH=" + devzoneBatsPathWithoutDevzone(t, d.batsBase))

	check := scripttest.Run(t, d.Tmp, d.env(), "", "bash", "-c", "command -v devzone")
	if check.Code == 0 {
		t.Fatalf("devzone still reachable on PATH: %q", check.Output())
	}

	res := d.run("enable", "ai")
	batsCode(t, res, 0)
	batsNotContains(t, res, "command not found")
	if !devzoneBatsHasLine(d.read(d.statePath()), "ai=on") {
		t.Fatalf("state = %q", d.read(d.statePath()))
	}
}

// TestDevzoneBatsApplyRepowardenPinned ports the apply case: an outdated
// repowarden is reinstalled at the pinned version and its hooks are refreshed.
func TestDevzoneBatsApplyRepowardenPinned(t *testing.T) {
	d := newDevzoneBats(t)
	d.write(d.NpmInstalled, "repowarden 4.9.2\n")
	pin := devzoneBatsRepowardenPin(t)

	res := d.run("apply")
	batsCode(t, res, 0)

	if !devzoneBatsHasLine(d.read(d.NpmLog), "npm install -g repowarden@"+pin) {
		t.Fatalf("npm log = %q", d.read(d.NpmLog))
	}
	if !devzoneBatsHasLine(d.read(d.RepowardenLog), "repowarden install --global --lang fr") {
		t.Fatalf("repowarden log = %q", d.read(d.RepowardenLog))
	}
	batsContains(t, res, "repowarden 4.9.2 → "+pin)
}
