package command

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestLauncherGoBatsNoLoopWithFromGo ports the bats case where a fake binary
// calls the launcher back with DEVZONE_FROM_GO, which must stop the relaunch.
func TestLauncherGoBatsNoLoopWithFromGo(t *testing.T) {
	p := newLauncherPackage(t)
	passFile := filepath.Join(p.root, "passes")
	scripttest.WriteExec(t, filepath.Join(p.pkg, "bin", "devzone-linux-amd64"),
		"#!/bin/sh\necho pass >>\"$PASS_FILE\"\nDEVZONE_FROM_GO=1 bash \"$DEVZONE_BASH_ENTRY\" \"$@\"\n")
	p.writeSums()
	res := p.launchWithin(t, 30, "Linux", "x86_64", []string{"PASS_FILE=" + passFile}, "--version")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
		t.Fatalf("stdout=%q want %q", got, launcherVersion)
	}
	if got := launcherLineCount(t, passFile); got != 1 {
		t.Fatalf("binary ran %d times, want 1", got)
	}
}

// TestLauncherGoBatsControlWithoutFromGo ports the control bats case: without
// DEVZONE_FROM_GO a binary that calls the launcher back is launched again until
// the fake binary itself stops the loop.
func TestLauncherGoBatsControlWithoutFromGo(t *testing.T) {
	p := newLauncherPackage(t)
	passFile := filepath.Join(p.root, "passes")
	script := `#!/bin/sh
echo pass >>"$PASS_FILE"
[ "$(wc -l <"$PASS_FILE" | tr -d ' ')" -lt 3 ] || { echo stopped-by-test; exit 0; }
bash "$DEVZONE_BASH_ENTRY" "$@"
`
	scripttest.WriteExec(t, filepath.Join(p.pkg, "bin", "devzone-linux-amd64"), script)
	p.writeSums()
	p.launchWithin(t, 30, "Linux", "x86_64", []string{"PASS_FILE=" + passFile}, "--version")
	if got := launcherLineCount(t, passFile); got != 3 {
		t.Fatalf("binary ran %d times, want 3", got)
	}
}

// TestLauncherGoBatsRealBinaryDoesNotLoop ports the bats case that builds the
// real binary and proves its delegation to bash runs the launcher exactly twice.
func TestLauncherGoBatsRealBinaryDoesNotLoop(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	osName, arch, name, ok := launcherHostPlatform()
	if !ok {
		t.Skip("no binary name for this machine")
	}
	p := newLauncherPackage(t)
	p.buildReal(t, name)
	p.writeSums()
	realBash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}
	log := filepath.Join(p.root, "bash.log")
	fakeBash := filepath.Join(p.fakebin, "bash")
	scripttest.WriteExec(t, fakeBash, fmt.Sprintf(
		"#!/bin/sh\necho \"$*\" >>\"$BASH_LOG\"\nexec \"%s\" \"$@\"\n", realBash))
	env := p.env(osName, arch, "BASH_LOG="+log)
	timeout, err := exec.LookPath("timeout")
	var res scripttest.Result
	if err == nil {
		res = scripttest.Run(t, p.root, env, "", timeout, "60", fakeBash, p.launcherPath(), "--no-such-option")
	} else {
		res = scripttest.Run(t, p.root, env, "", fakeBash, p.launcherPath(), "--no-such-option")
	}
	if res.Code != 1 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "option inconnue : --no-such-option") {
		t.Fatalf("output=%q lacks the bash refusal", res.Output())
	}
	if got := launcherLineCount(t, log); got != 2 {
		t.Fatalf("launcher ran %d times, want 2", got)
	}
	if !launcherExecutable(filepath.Join(p.versionDir(launcherVersion), launcherCachedBin())) {
		t.Fatalf("the real binary was not copied to the cache")
	}
}
