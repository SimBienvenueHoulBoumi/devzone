package command

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// parityPortsState lays out the port watcher state of the bats ports_state
// helper: one live sleep process recorded as watcher and relays, one taken
// port, relayed applications, an application without a ready pod and a hidden
// relay. It returns the process id, alive until the case ends.
func parityPortsState(t *testing.T, dir string) int {
	t.Helper()
	for _, sub := range []string{"relays", "taken", "apps", "no-ready-pod", "lock"} {
		scripttest.MakeDir(t, filepath.Join(dir, sub))
	}
	pid := parityStartSleep(t)
	number := strconv.Itoa(pid)
	scripttest.Write(t, filepath.Join(dir, "pid"), number+"\n")
	scripttest.Write(t, filepath.Join(dir, "relays", "5432"), number+"\n")
	scripttest.Write(t, filepath.Join(dir, "taken", "3000"), "")
	scripttest.Write(t, filepath.Join(dir, "apps", "default.web.80"), "8080")
	scripttest.Write(t, filepath.Join(dir, "relays", "8080"), number+"\n")
	scripttest.Write(t, filepath.Join(dir, "no-ready-pod", "team.api.9000"), "")
	scripttest.Write(t, filepath.Join(dir, "apps", "team.api.9000"), "9000")
	scripttest.Write(t, filepath.Join(dir, "apps", "team.guestbook.ui.80"), "7070")
	scripttest.Write(t, filepath.Join(dir, "relays", "7070"), number+"\n")
	scripttest.Write(t, filepath.Join(dir, "relays", ".6000"), number+"\n")
	scripttest.Write(t, filepath.Join(dir, "restart"), "")
	return pid
}

// parityStartSleep starts a real sleep process that the port watcher can stop,
// reaps it in the background and stops it at the end of the case, so the state
// of the case matches the bats helper without leaving a process behind.
func parityStartSleep(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		close(done)
	}()
	pid := cmd.Process.Pid
	t.Cleanup(func() {
		if parityProcessDead(pid) {
			return
		}
		_ = cmd.Process.Kill()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Errorf("sleep process %d was not reaped", pid)
		}
	})
	return pid
}

// parityProcessDead reports whether the process is gone or a zombie not reaped
// yet, as the bats process_dead helper: a process stopped by ports stop can be
// a zombie under the test runner.
func parityProcessDead(pid int) bool {
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return true
	}
	return strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}

// seedParityStopState writes the minimal watcher state the bats cleaning case
// puts in the shell folder before calling workspace stop.
func seedParityStopState(t *testing.T, state string) {
	t.Helper()
	scripttest.MakeDir(t, filepath.Join(state, "relays"))
	scripttest.MakeDir(t, filepath.Join(state, "taken"))
	scripttest.MakeDir(t, filepath.Join(state, "lock"))
	scripttest.Write(t, filepath.Join(state, "pid"), "999999\n")
	scripttest.Write(t, filepath.Join(state, "relays", "5432"), "999998\n")
	scripttest.Write(t, filepath.Join(state, "taken", "5432"), "")
}

// requireParityStopState fails the case unless workspace stop removed the pid,
// the lock and the relay file, as the bats cleaning case checks.
func requireParityStopState(t *testing.T, state string) {
	t.Helper()
	for _, path := range []string{"pid", "lock", "relays/5432"} {
		if parityExists(filepath.Join(state, path)) {
			t.Fatalf("%s still exists after stop", path)
		}
	}
}
