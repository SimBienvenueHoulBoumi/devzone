package command

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestGoParityPortsStatusWatcherRunning ports the bats case where a live
// watcher state makes the Go command report the pid and the relayed port.
func TestGoParityPortsStatusWatcherRunning(t *testing.T) {
	f := newParityFixture(t)
	state := filepath.Join(f.tmp, "state")
	pid := parityPortsState(t, state)
	f.set("DEVZONE_PORTS_WORKSPACE_DIR=" + state)
	res := f.runGo("workspace", "ports", "status")
	requireCode(t, res, 0)
	requireOutput(t, res,
		fmt.Sprintf("Port watcher: running (pid %d)", pid),
		"127.0.0.1:5432 relayed")
}

// TestGoParityPortsStopClearsWatcherState ports the bats case where the Go
// command stops the watcher and its relays, prints nothing, keeps the taken
// port and the hidden relay, and leaves no live process behind.
func TestGoParityPortsStopClearsWatcherState(t *testing.T) {
	f := newParityFixture(t)
	dgo := filepath.Join(f.tmp, "go-state")
	pid := parityPortsState(t, dgo)
	f.set("DEVZONE_PORTS_WORKSPACE_DIR=" + dgo)
	res := f.runGo("workspace", "ports", "stop")
	requireCode(t, res, 0)
	if res.Stdout != "" || res.Stderr != "" {
		t.Fatalf("stdout = %q, stderr = %q, want both empty", res.Stdout, res.Stderr)
	}
	for _, path := range []string{"pid", "lock", "restart", "relays/5432", "relays/8080", "relays/7070"} {
		if parityExists(filepath.Join(dgo, path)) {
			t.Fatalf("%s still exists after ports stop", path)
		}
	}
	hidden := filepath.Join(dgo, "relays", ".6000")
	if !parityExists(hidden) {
		t.Fatal("the hidden relay file must be kept")
	}
	hiddenPid, err := strconv.Atoi(strings.TrimSpace(scripttest.Read(t, hidden)))
	if err != nil || !parityProcessDead(hiddenPid) {
		t.Fatalf("the hidden relay process %d must be stopped", hiddenPid)
	}
	if !parityExists(filepath.Join(dgo, "taken", "3000")) {
		t.Fatal("the taken port marker must be kept")
	}
	if !parityProcessDead(pid) {
		t.Fatalf("the watcher process %d must be stopped", pid)
	}
}
