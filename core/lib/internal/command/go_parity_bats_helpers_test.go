package command

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/testkit"
)

// parityBinaryOnce guards the single build of the host binary shared by every
// ported go-parity case, as the bats file built it once for the whole file.
var (
	parityBinaryOnce sync.Once
	parityBinaryPath string
	parityBinaryErr  error
)

// parityBinary builds ./cmd/devzone once into a temporary folder and returns
// its path, so a case can compare the bash entry point with the real Go
// program; it skips when Go is unavailable and fails when the build fails.
func parityBinary(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go is not installed")
	}
	parityBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "devzone-go-parity-")
		if err != nil {
			parityBinaryErr = err
			return
		}
		out := filepath.Join(dir, "devzone")
		if runtime.GOOS == "windows" {
			out += ".exe"
		}
		cmd := exec.Command("go", "build", "-o", out, "./cmd/devzone")
		cmd.Dir = scripttest.Root(t)
		if combined, err := cmd.CombinedOutput(); err != nil {
			parityBinaryErr = fmt.Errorf("go build ./cmd/devzone: %v: %s", err, combined)
			return
		}
		parityBinaryPath = out
	})
	if parityBinaryErr != nil {
		t.Fatal(parityBinaryErr)
	}
	return parityBinaryPath
}

// parityDrop lists the inherited variables that would leak a real instance, a
// real cluster or a previous case into the temporary HOME of a parity case.
var parityDrop = []string{
	"DEVZONE_ROOT", "DEVZONE_WORKSPACE", "DEVZONE_INSTANCE", "DEVZONE_STATE",
	"DEVZONE_HOST_BIN", "DEVZONE_BASH_ENTRY", "DEVZONE_NO_GO", "DEVZONE_FROM_GO",
	"DEVZONE_PORTS_WORKSPACE_DIR", "DEVZONE_KUBE_HOST", "KUBECONFIG",
	"XDG_CACHE_HOME", "PWD", "FAKE_NO_POD", "FAKE_LEGACY", "FAKE_KUBE_DOWN",
	"FAKE_NO_RELEASE", "FAKE_ARGO", "FAKE_DEVZONE", "FAKE_SHELL_STATUS",
	"FAKE_OTHER_REMOTE", "FAKE_CLONE_STATUS",
}

// parityFixture holds the temporary folders and the environment of one ported
// case: the bash entry point, the Go binary and a fake tools folder.
type parityFixture struct {
	t     *testing.T
	tmp   string
	bin   string
	cli   string
	goBin string
	vars  map[string]string
}

// newParityFixture creates the isolated folders and environment of a case: a
// temporary HOME and kubeconfig, no real cluster, and the fake tools folder
// first on PATH.
func newParityFixture(t *testing.T) *parityFixture {
	t.Helper()
	tmp := t.TempDir()
	home := scripttest.MakeDir(t, filepath.Join(tmp, "home"))
	bin := scripttest.MakeDir(t, filepath.Join(tmp, "bin"))
	cli := filepath.Join(scripttest.Root(t), "manage", "devzone")
	f := &parityFixture{t: t, tmp: tmp, bin: bin, cli: cli, goBin: parityBinary(t)}
	f.vars = map[string]string{
		"HOME":                        home,
		"KUBECONFIG":                  filepath.Join(tmp, "kubeconfig"),
		"DEVZONE_KUBE_HOST":           filepath.Join(tmp, "hote.config"),
		"DEVZONE_BASH_ENTRY":          cli,
		"DEVZONE_HOST_BIN":            f.goBin,
		"DEVZONE_NO_GO":               "1",
		"DEVZONE_WORKSPACE":           "",
		"DEVZONE_ROOT":                "",
		"DEVZONE_INSTANCE":            "",
		"DEVZONE_PORTS_WORKSPACE_DIR": "",
		"PWD":                         tmp,
		"PATH":                        bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"GIT_CONFIG_NOSYSTEM":         "1",
		"FAKE_NO_POD":                 "",
		"FAKE_LEGACY":                 "",
		"FAKE_KUBE_DOWN":              "",
		"FAKE_NO_RELEASE":             "",
		"FAKE_ARGO":                   "",
		"FAKE_DEVZONE":                "",
		"FAKE_SHELL_STATUS":           "",
		"FAKE_OTHER_REMOTE":           "",
		"FAKE_CLONE_STATUS":           "",
	}
	return f
}

// set adds or replaces environment entries for the following runs of the case.
func (f *parityFixture) set(pairs ...string) {
	for _, pair := range pairs {
		name, value, _ := strings.Cut(pair, "=")
		f.vars[name] = value
	}
}

// env builds the process environment: inherited entries are filtered before
// the case overrides are appended, so no duplicate variable reaches a run.
func (f *parityFixture) env() []string {
	keys := make([]string, 0, len(f.vars))
	for key := range f.vars {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	drop := append(append([]string{}, parityDrop...), keys...)
	base := testkit.FilterEnv(os.Environ(), drop...)
	out := make([]string, 0, len(base)+len(f.vars))
	out = append(out, base...)
	for _, key := range keys {
		out = append(out, key+"="+f.vars[key])
	}
	return out
}

// runBash starts the real bash entry point in the case folder, as the bats
// parite helper did, and returns its captured result.
func (f *parityFixture) runBash(args ...string) scripttest.Result {
	f.t.Helper()
	argv := append([]string{f.cli}, args...)
	return scripttest.Bash(f.t, f.tmp, f.env(), "", argv...)
}

// runGo starts the built Go binary in the case folder and returns its result.
func (f *parityFixture) runGo(args ...string) scripttest.Result {
	f.t.Helper()
	return scripttest.Run(f.t, f.tmp, f.env(), "", f.goBin, args...)
}

// parite runs the bash entry point, then the binary, with the same arguments
// and fails when the exit status, the standard output or the standard error
// differ, exactly like the bats parite helper.
func (f *parityFixture) parite(args ...string) {
	f.t.Helper()
	bashRes := f.runBash(args...)
	goRes := f.runGo(args...)
	if goRes.Code != bashRes.Code {
		f.t.Fatalf("status for %q: bash %d, go %d\nbash stderr:\n%s\ngo stderr:\n%s",
			args, bashRes.Code, goRes.Code, bashRes.Stderr, goRes.Stderr)
	}
	if bashRes.Stdout != goRes.Stdout {
		f.t.Fatalf("stdout for %q differs\nbash:\n%s\ngo:\n%s", args, bashRes.Stdout, goRes.Stdout)
	}
	if bashRes.Stderr != goRes.Stderr {
		f.t.Fatalf("stderr for %q differs\nbash:\n%s\ngo:\n%s", args, bashRes.Stderr, goRes.Stderr)
	}
}

// requireCode fails the case unless the result exited with want, showing the
// captured output to explain a mismatch.
func requireCode(t *testing.T, res scripttest.Result, want int) {
	t.Helper()
	if res.Code != want {
		t.Fatalf("code = %d, want %d; output:\n%s", res.Code, want, res.Output())
	}
}

// requireOutput fails the case unless the combined output holds every fragment.
func requireOutput(t *testing.T, res scripttest.Result, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(res.Output(), fragment) {
			t.Fatalf("output misses %q:\n%s", fragment, res.Output())
		}
	}
}

// parityExists reports whether path exists, file or folder.
func parityExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// parityWritten returns a result's output without its trailing newlines, as the
// bats $output does before comparing a whole line.
func parityWritten(res scripttest.Result) string {
	return strings.TrimRight(res.Output(), "\n")
}
