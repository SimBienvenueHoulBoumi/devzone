//go:build !windows

package versions

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fixtureEnv is the versions.env content of the fabricated repository.
const fixtureEnv = "# pinned version\nREPOWARDEN_VERSION=4.12.0\n\nOTHER_VERSION=0.9.0\n"

// fixtureDevzone is the devzone content of the fabricated repository, with the
// two layouts the script reads and the array lines it must not rewrite.
const fixtureDevzone = `#!/usr/bin/env bash
# Claude Code
IA_CLAUDE=@anthropic-ai/claude-code@2.1.286
# opencode
IA_OPENCODE=opencode-ai@1.18.34
IA_PAQUETS=("$IA_CLAUDE" "$IA_OPENCODE")
IA_NOMS=("${IA_CLAUDE%@*}" "${IA_OPENCODE%@*}")
`

// ciScriptsDir locates the real CI scripts from the test source path.
func ciScriptsDir(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source")
	}
	return filepath.Join(filepath.Dir(source), "..", "..", "manage", "scripts", "ci")
}

// buildScriptRepo copies the real scripts into a disposable repository and
// writes identical fixtures on the script side and on the Go side.
func buildScriptRepo(t *testing.T, root string, noFinalNewline bool) (string, string, string, string) {
	t.Helper()
	env := fixtureEnv
	devzone := fixtureDevzone
	if noFinalNewline {
		env = strings.TrimSuffix(env, "\n")
		devzone = strings.TrimSuffix(devzone, "\n")
	}
	var scriptEnv, scriptDevzone, goEnv, goDevzone string
	for _, side := range []string{"script", "go"} {
		ciDir := filepath.Join(root, side, "manage", "scripts", "ci")
		if err := os.MkdirAll(ciDir, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"versions.sh", "tools-image.sh"} {
			data, err := os.ReadFile(filepath.Join(ciScriptsDir(t), name))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(ciDir, name), data, 0o755); err != nil {
				t.Fatal(err)
			}
		}
		containerDir := filepath.Join(root, side, ".devcontainer")
		if err := os.MkdirAll(containerDir, 0o755); err != nil {
			t.Fatal(err)
		}
		envPath := filepath.Join(containerDir, "versions.env")
		devzonePath := filepath.Join(containerDir, "devzone")
		if err := os.WriteFile(envPath, []byte(env), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(devzonePath, []byte(devzone), 0o755); err != nil {
			t.Fatal(err)
		}
		if side == "script" {
			scriptEnv, scriptDevzone = envPath, devzonePath
		} else {
			goEnv, goDevzone = envPath, devzonePath
		}
	}
	return scriptEnv, scriptDevzone, goEnv, goDevzone
}

// TestApplyPinnedMatchesVersionsScript runs the real versions.sh --apply on a
// fabricated repository and compares its output files with ApplyPinned, byte
// for byte, for successful rewrites and for refusals.
func TestApplyPinnedMatchesVersionsScript(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	cases := []struct {
		name, pkg, version, refusal string
		noFinalNewline              bool
	}{
		{"repowarden minor", "repowarden", "4.13.0", "", false},
		{"repowarden no final newline", "repowarden", "4.13.0", "", true},
		{"scoped AI package", "@anthropic-ai/claude-code", "2.2.0", "", false},
		{"unscoped AI package", "opencode-ai", "1.19.6+build.1", "", false},
		{"AI package no final newline", "opencode-ai", "1.19.6", "", true},
		{"unknown package", "notfound", "1.0.0", "unknown package", false},
		{"invalid version", "opencode-ai", "1.0;rm", "invalid version", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			scriptEnv, scriptDevzone, goEnv, goDevzone := buildScriptRepo(t, root, tc.noFinalNewline)
			script := filepath.Join(root, "script", "manage", "scripts", "ci", "versions.sh")
			out, scriptErr := exec.Command("bash", script, "--apply", tc.pkg, tc.version).CombinedOutput()
			goPath := goDevzone
			if tc.pkg == "repowarden" {
				goPath = goEnv
			}
			goErr := ApplyPinned(goPath, tc.pkg, tc.version)
			if tc.refusal == "" {
				if scriptErr != nil {
					t.Fatalf("script failed: %v, output %q", scriptErr, out)
				}
				if len(out) != 0 {
					t.Fatalf("script output = %q, want none", out)
				}
				if goErr != nil {
					t.Fatalf("ApplyPinned failed: %v", goErr)
				}
			} else {
				if scriptErr == nil {
					t.Fatalf("script accepted %q, want a refusal", tc.version)
				}
				if !strings.Contains(string(out), tc.refusal) {
					t.Errorf("script output = %q, want %q", out, tc.refusal)
				}
				if goErr == nil || !strings.Contains(goErr.Error(), tc.refusal) {
					t.Errorf("ApplyPinned error = %v, want %q", goErr, tc.refusal)
				}
			}
			for _, pair := range []struct{ script, goFile string }{
				{scriptEnv, goEnv}, {scriptDevzone, goDevzone},
			} {
				want, err := os.ReadFile(pair.script)
				if err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(pair.goFile)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, want) {
					t.Errorf("%s = %q, script left %q", pair.goFile, got, want)
				}
			}
		})
	}
}
