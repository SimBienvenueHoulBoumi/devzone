package main

// CLI terminal checks (no container mode): equivalent of cli-terminal.sh.
// Tests that devzone commands complete (do not block waiting for input) and
// produce the expected output.  A timeout of 30 s per command plays the role
// of terminal.py: if a command hangs, the test fails with code 124.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type suite struct{ passed, failed int }

func (s *suite) ok(name string) {
	s.passed++
	fmt.Printf("  ✔ %s\n", name)
}

func (s *suite) ko(name, output string) {
	s.failed++
	fmt.Printf("  ✖ %s\n", name)
	if output == "" {
		return
	}
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if n := len(lines); n > 8 {
		lines = lines[n-8:]
	}
	for _, l := range lines {
		fmt.Printf("      %s\n", l)
	}
}

// humain runs the command with a 30 s deadline and returns (output, exitCode).
// Exit code 124 means the deadline was exceeded (command blocked on input).
func humain(args ...string) (string, int) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	output := strings.ReplaceAll(string(out), "\r", "")
	if ctx.Err() == context.DeadlineExceeded {
		return output, 124
	}
	if err == nil {
		return output, 0
	}
	var exitErr *exec.ExitError
	if isExitError(err, &exitErr) {
		return output, exitErr.ExitCode()
	}
	return output, 1
}

func isExitError(err error, target **exec.ExitError) bool {
	var e *exec.ExitError
	if ok := func() bool { e, ok := err.(*exec.ExitError); _ = e; return ok }(); !ok {
		return false
	}
	_ = e
	*target, _ = err.(*exec.ExitError)
	return *target != nil
}

func readVersion(coreRoot string) string {
	type pkg struct{ Version string }
	data, _ := os.ReadFile(filepath.Join(coreRoot, "package.json"))
	if data == nil {
		data, _ = os.ReadFile(filepath.Join(filepath.Dir(coreRoot), "package.json"))
	}
	var p pkg
	_ = json.Unmarshal(data, &p)
	return p.Version
}

func readRemovedOption(coreRoot string) string {
	b, _ := os.ReadFile(filepath.Join(coreRoot, "lib", "manage", "test", "removed-option.txt"))
	return strings.TrimSpace(string(b))
}

func main() {
	coreRoot, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "devzone-cli-test:", err)
		os.Exit(1)
	}
	s := &suite{}
	tmp, err := os.MkdirTemp("", "devzone-cli-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmp)

	os.Setenv("KUBECONFIG", "/nexiste/pas")
	os.Setenv("DEVZONE_VOLUMES", fmt.Sprintf("devzone-test-cli-%d", os.Getpid()))

	version := readVersion(coreRoot)
	removedOpt := readRemovedOption(coreRoot)
	repoRoot := filepath.Dir(coreRoot)
	manage := filepath.Join(coreRoot, "lib", "manage", "devzone")
	copie := filepath.Join(tmp, "mon-devzone-cli")

	fmt.Println("▶ Without a host container mode")
	testMakeHelp(s, repoRoot)
	testDevzoneVersion(s, manage, version)
	testDevzoneHelp(s, manage)

	if err := os.Chdir(tmp); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	testUninstallOutside(s, manage)
	testRemovedOption(s, manage, copie, removedOpt, tmp)
	testNonEmptyFolder(s, manage, tmp)

	fmt.Printf("\nResult: %d passed, %d failed\n", s.passed, s.failed)
	if s.failed != 0 {
		os.Exit(1)
	}
}
