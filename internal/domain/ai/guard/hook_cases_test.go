//go:build !windows

package guard

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestClaudeHookFailsClosedOnUnusablePrograms checks that an old program, a
// missing program, empty output, odd statuses and altered lines all refuse a
// permitted call because the exact announcement is never read.
func TestClaudeHookFailsClosedOnUnusablePrograms(t *testing.T) {
	allowed := callInput(t, "claude", "kubectl get pods")
	refusal := "devzone guard unavailable: command refused"

	missing := filepath.Join(t.TempDir(), "no-such-program")
	code, _, errOut := runHook(t, missing, allowed)
	if code != 2 || !strings.Contains(errOut, refusal) {
		t.Fatalf("missing program: code %d, stderr %q; want 2 and the refusal", code, errOut)
	}

	programs := []struct {
		name string
		body string
	}{
		{"old", "printf '%s\\n' 'model one' 'model two'\nexit 0\n"},
		{"empty", "exit 0\n"},
		{"status 1", "exit 1\n"},
		{"status 3", "exit 3\n"},
		{"status 127", "exit 127\n"},
		{"trailing space", "printf '%s\\n' '" + AllowLine + " '\nexit 0\n"},
		{"extra text", "printf '%s\\n' '" + AllowLine + " extra'\nexit 0\n"},
		{"extra line", "printf '%s\\n' '" + AllowLine + "' 'unexpected'\nexit 0\n"},
	}
	for _, tc := range programs {
		t.Run(tc.name, func(t *testing.T) {
			program := writeProgram(t, strings.ReplaceAll(tc.name, " ", "-"), tc.body)
			code, out, errOut := runHook(t, program, allowed)
			if code != 2 || out != "" || !strings.Contains(errOut, refusal) {
				t.Fatalf("code %d, stdout %q, stderr %q; want 2, no stdout and the refusal",
					code, out, errOut)
			}
		})
	}
}

// TestClaudeHookRefusesUnreadableInput checks that the real hook refuses an
// unreadable tool call when built programs report a protocol refusal.
func TestClaudeHookRefusesUnreadableInput(t *testing.T) {
	refusal := "devzone guard unavailable: command refused"
	programs := []struct {
		name  string
		build func(*testing.T) string
	}{
		{"pod", buildPodProgram},
		{"host", buildHostProgram},
	}
	for _, source := range programs {
		t.Run(source.name, func(t *testing.T) {
			program := source.build(t)
			for _, input := range []string{"", "plain text", "{"} {
				code, out, errOut := runHook(t, program, input)
				if code != 2 || out != "" || !strings.Contains(errOut, refusal) {
					t.Fatalf("input %q: code %d, stdout %q, stderr %q", input, code, out, errOut)
				}
			}
		})
	}
}

// TestClaudeHookWithBuiltPrograms checks the hook end to end against both
// built programs: only an announced allowed call passes on either side.
func TestClaudeHookWithBuiltPrograms(t *testing.T) {
	programs := []struct {
		name  string
		build func(*testing.T) string
	}{
		{"pod", buildPodProgram},
		{"host", buildHostProgram},
	}
	forbidden := "\x64\x6f\x63\x6b\x65\x72" + " ps"
	refusal := "devzone guard unavailable: command refused"
	cases := []struct {
		name string
		cmd  string
		code int
	}{
		{"forbidden", forbidden, 2},
		{"allowed", "kubectl get pods", 0},
	}
	for _, source := range programs {
		t.Run(source.name, func(t *testing.T) {
			program := source.build(t)
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					code, out, errOut := runHook(t, program, callInput(t, "claude", tc.cmd))
					if code != tc.code || out != "" {
						t.Fatalf("code %d, stdout %q; want %d and no stdout", code, out, tc.code)
					}
					if tc.code == 2 && !strings.Contains(errOut, refusal) {
						t.Fatalf("stderr %q does not contain the hook refusal", errOut)
					}
					if tc.code == 0 && errOut != "" {
						t.Fatalf("allowed call wrote stderr %q", errOut)
					}
				})
			}
		})
	}
}

// buildPodProgram builds the pod CLI into a temporary directory for the hook
// test, without depending on a program installed in the environment.
func buildPodProgram(t *testing.T) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "devzone-pod")
	build := exec.Command("go", "build", "-o", program, "../../../../cmd/devzone-pod")
	build.Env = hookEnv()
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build pod program: %v\n%s", err, output)
	}
	return program
}

// buildHostProgram builds the workstation CLI into a temporary directory so
// the hook matrix also proves the host program guards tool calls.
func buildHostProgram(t *testing.T) string {
	t.Helper()
	program := filepath.Join(t.TempDir(), "devzone-host")
	build := exec.Command("go", "build", "-o", program, "../../../../cmd/devzone")
	build.Env = hookEnv()
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build host program: %v\n%s", err, output)
	}
	return program
}
