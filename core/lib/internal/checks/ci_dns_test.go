package checks

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// newCIDNSTestOptions builds isolated options with a disposable daemon path
// and a fake runner that answers the restart and the readiness probe.
func newCIDNSTestOptions(t *testing.T) (CIDNSOptions, *fake.Runner) {
	t.Helper()
	runner := fake.New()
	runner.On("sudo", []string{"systemctl", "restart", ciDNSService}, exec.Result{})
	runner.On(ciDNSService, []string{"info"}, exec.Result{Code: 0})
	path := filepath.Join(t.TempDir(), "etc", "daemon.json")
	return CIDNSOptions{Runner: runner, DaemonPath: path}, runner
}

// runCIDNSTest runs the setup and returns its exit code and outputs.
func runCIDNSTest(t *testing.T, opts CIDNSOptions) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := RunCIDNS(opts, &out, &errOut)
	return code, out.String(), errOut.String()
}

// callsContain reports whether the fake runner saw name with exactly args.
func callsContain(calls []fake.Call, name string, args ...string) bool {
	for _, call := range calls {
		if call.Name != name || len(call.Args) != len(args) {
			continue
		}
		matched := true
		for i := range args {
			if call.Args[i] != args[i] {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

// readCIDNSObject reads a daemon file as a JSON object.
func readCIDNSObject(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	object := map[string]any{}
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return object
}

// dnsJSON returns the compact JSON of the dns value of a daemon object.
func dnsJSON(t *testing.T, object map[string]any) string {
	t.Helper()
	data, err := json.Marshal(object["dns"])
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestCIDNSRefusesOutsideCI checks that no file is written and no command runs
// when neither CI nor GITHUB_ACTIONS is true.
func TestCIDNSRefusesOutsideCI(t *testing.T) {
	t.Setenv("CI", "")
	t.Setenv("GITHUB_ACTIONS", "")
	opts, runner := newCIDNSTestOptions(t)
	code, _, errOut := runCIDNSTest(t, opts)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if !strings.Contains(errOut, "reserved for GitHub Actions (CI and GITHUB_ACTIONS must be true)") {
		t.Errorf("stderr = %q, want the refusal message", errOut)
	}
	if _, err := os.Stat(opts.DaemonPath); !os.IsNotExist(err) {
		t.Errorf("daemon file exists, want none")
	}
	if len(runner.Calls()) != 0 {
		t.Errorf("runner calls = %v, want none", runner.Calls())
	}
}

// TestCIDNSRefusesWhenGithubActionsIsNotTrue checks every value other than the
// literal true, with CI true, as the shell guard did.
func TestCIDNSRefusesWhenGithubActionsIsNotTrue(t *testing.T) {
	for _, value := range []string{"", "false", "TRUE"} {
		t.Run("value="+value, func(t *testing.T) {
			t.Setenv("CI", "true")
			t.Setenv("GITHUB_ACTIONS", value)
			opts, runner := newCIDNSTestOptions(t)
			code, _, errOut := runCIDNSTest(t, opts)
			if code != 1 {
				t.Fatalf("exit code = %d, want 1", code)
			}
			if !strings.Contains(errOut, "reserved for GitHub Actions") {
				t.Errorf("stderr = %q, want the refusal message", errOut)
			}
			if _, err := os.Stat(opts.DaemonPath); !os.IsNotExist(err) {
				t.Errorf("daemon file exists, want none")
			}
			if len(runner.Calls()) != 0 {
				t.Errorf("runner calls = %v, want none", runner.Calls())
			}
		})
	}
}

// TestCIDNSKeepsKeysAddsDNSAndRestarts checks that existing keys survive, the
// dns key is replaced, and the restart and readiness probe are run.
func TestCIDNSKeepsKeysAddsDNSAndRestarts(t *testing.T) {
	t.Setenv("CI", "true")
	t.Setenv("GITHUB_ACTIONS", "true")
	opts, runner := newCIDNSTestOptions(t)
	if err := os.MkdirAll(filepath.Dir(opts.DaemonPath), 0o755); err != nil {
		t.Fatal(err)
	}
	original := `{"log-driver":"json-file","dns":["10.0.0.1"],"nested":{"keep":true}}`
	_ = os.MkdirAll(filepath.Dir(opts.DaemonPath), 0o755)
	if err := os.WriteFile(opts.DaemonPath, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCIDNSTest(t, opts)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr %q", code, errOut)
	}
	object := readCIDNSObject(t, opts.DaemonPath)
	if object["log-driver"] != "json-file" {
		t.Errorf("log-driver = %v, want json-file", object["log-driver"])
	}
	nested, ok := object["nested"].(map[string]any)
	if !ok || nested["keep"] != true {
		t.Errorf("nested = %v, want the keep key", object["nested"])
	}
	if got := dnsJSON(t, object); got != `["1.1.1.1","8.8.8.8"]` {
		t.Errorf("dns = %s, want the public servers", got)
	}
	calls := runner.Calls()
	if !callsContain(calls, "sudo", "systemctl", "restart", ciDNSService) {
		t.Errorf("calls = %v, want the service restart", calls)
	}
	if !callsContain(calls, ciDNSService, "info") {
		t.Errorf("calls = %v, want the readiness probe", calls)
	}
}

// TestCIDNSCreatesDaemonFile checks that a missing file is created with only
// the dns key before the restart.
func TestCIDNSCreatesDaemonFile(t *testing.T) {
	t.Setenv("CI", "true")
	t.Setenv("GITHUB_ACTIONS", "true")
	opts, runner := newCIDNSTestOptions(t)
	code, _, errOut := runCIDNSTest(t, opts)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr %q", code, errOut)
	}
	object := readCIDNSObject(t, opts.DaemonPath)
	if len(object) != 1 {
		t.Errorf("keys = %v, want only dns", object)
	}
	if got := dnsJSON(t, object); got != `["1.1.1.1","8.8.8.8"]` {
		t.Errorf("dns = %s, want the public servers", got)
	}
	if !callsContain(runner.Calls(), "sudo", "systemctl", "restart", ciDNSService) {
		t.Errorf("calls = %v, want the service restart", runner.Calls())
	}
}

// TestCIDNSKeepsInvalidFileIntact checks that invalid JSON is an error and that
// the file is neither rewritten nor followed by a restart.
func TestCIDNSKeepsInvalidFileIntact(t *testing.T) {
	t.Setenv("CI", "true")
	t.Setenv("GITHUB_ACTIONS", "true")
	opts, runner := newCIDNSTestOptions(t)
	if err := os.MkdirAll(filepath.Dir(opts.DaemonPath), 0o755); err != nil {
		t.Fatal(err)
	}
	invalid := []byte(`{"log-driver":`)
	_ = os.MkdirAll(filepath.Dir(opts.DaemonPath), 0o755)
	if err := os.WriteFile(opts.DaemonPath, invalid, 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := runCIDNSTest(t, opts)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if errOut == "" {
		t.Error("stderr is empty, want an error")
	}
	after, err := os.ReadFile(opts.DaemonPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, invalid) {
		t.Errorf("file = %q, want it intact", after)
	}
	if len(runner.Calls()) != 0 {
		t.Errorf("runner calls = %v, want none", runner.Calls())
	}
}
