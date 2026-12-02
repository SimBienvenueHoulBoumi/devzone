//go:build !windows

package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeGuardProgram is the stand-in used by DEVZONE_BIN in the plugin tests. It
// checks the JSON payload on stdin and then imitates one guard outcome.
const fakeGuardProgram = `#!/usr/bin/env bash
payload=$(cat)
case "${FAKE_GUARD_MODE:-allow}" in
  unreadable) printf '%s\n' '` + UnreadableCallMessage + `' >&2 ; exit 2 ;;
esac
if [[ "$payload" != *'"tool":"bash"'* || "$payload" != *'"command":"kubectl get pods"'* ]]; then
  printf '%s\n' 'bad tool call payload' >&2
  exit 3
fi
case "${FAKE_GUARD_MODE:-allow}" in
  allow) printf '%s\n' '` + AllowLine + `' ; exit 0 ;;
  models) printf '%s\n' 'model one' 'model two' ; exit 0 ;;
  empty) exit 0 ;;
  refused) printf '%s\n' 'guard refused the command' >&2 ; exit 2 ;;
  extra) printf '%s\n' '` + AllowLine + ` extra' ; exit 0 ;;
  slow) sleep 1 >/dev/null 2>&1 ; printf '%s\n' '` + AllowLine + `' ; exit 0 ;;
esac
exit 4
`

// pluginHarness loads a plugin as an ES module and reports whether its guard
// allowed the call or which error it raised.
const pluginHarness = `const pluginPath = process.argv[2]
let run
const mod = await import(pluginPath)
if (typeof mod.DevzoneGarde === "function") {
  const set = await mod.DevzoneGarde({ directory: process.cwd(), location: { directory: process.cwd() } })
  run = () => set["tool.execute.before"]({ tool: "bash" }, { args: { command: "kubectl get pods" } })
} else if (mod.default && typeof mod.default.setup === "function") {
  let callback
  mod.default.setup({
    tool: { hook: (_event, fn) => { callback = fn } },
    location: { directory: process.cwd() },
  })
  run = () => callback({ tool: "bash", input: { command: "kubectl get pods" } })
} else {
  console.log("REFUSED:no hook")
  process.exit(0)
}
try {
  await run()
  console.log("ALLOWED")
} catch (err) {
  console.log("REFUSED:" + String(err && err.message ? err.message : err))
}
`

// pluginEnv builds a clean environment with the fake guard, its mode and a
// short guard deadline, overriding any host value of those variables.
func pluginEnv(bin, mode string) []string {
	env := make([]string, 0, len(hookEnv())+3)
	for _, item := range hookEnv() {
		key := strings.SplitN(item, "=", 2)[0]
		if key == "DEVZONE_BIN" || key == "FAKE_GUARD_MODE" || key == "DEVZONE_GUARD_TIMEOUT_MS" {
			continue
		}
		env = append(env, item)
	}
	return append(env, "DEVZONE_BIN="+bin, "FAKE_GUARD_MODE="+mode, "DEVZONE_GUARD_TIMEOUT_MS=200")
}

// TestPluginTimeoutDefaultIsTenSeconds checks that the two plugins keep a
// ten-second guard deadline while accepting the short test override.
func TestPluginTimeoutDefaultIsTenSeconds(t *testing.T) {
	sourceDir := filepath.Join("..", "..", "..", "..", "..", "..", ".devcontainer", "ai", "plugins")
	for _, name := range []string{"devzone-guard.js", "devzone-guard-v2.js"} {
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join(sourceDir, name))
			if err != nil {
				t.Fatal(err)
			}
			text := string(source)
			for _, fragment := range []string{"DEVZONE_GUARD_TIMEOUT_MS", "10000", "guardTimeoutMs()"} {
				if !strings.Contains(text, fragment) {
					t.Fatalf("%s does not mention %q", name, fragment)
				}
			}
		})
	}
}

// TestOpencodePluginsFailClosed loads both plugins with a fake program and
// proves that only the exact announcement allows a call, while a missing,
// old, empty, refusing, altered or slow guard raises an error.
func TestOpencodePluginsFailClosed(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not on PATH")
	}
	sourceDir := filepath.Join("..", "..", "..", "..", "..", "..", ".devcontainer", "ai", "plugins")
	refusal := "devzone guard unavailable: command refused"
	cases := []struct {
		name    string
		mode    string
		missing bool
		want    string
	}{
		{name: "allow exact", mode: "allow"},
		{name: "missing program", missing: true, want: refusal},
		{name: "old program", mode: "models", want: refusal},
		{name: "empty output", mode: "empty", want: refusal},
		{name: "code 2 with message", mode: "refused", want: "guard refused the command"},
		{name: "unreadable input", mode: "unreadable", want: UnreadableCallMessage},
		{name: "allow with extra text", mode: "extra", want: refusal},
		{name: "timeout", mode: "slow", want: refusal},
	}
	for _, name := range []string{"devzone-guard.js", "devzone-guard-v2.js"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			source, err := os.ReadFile(filepath.Join(sourceDir, name))
			if err != nil {
				t.Fatal(err)
			}
			plugin := filepath.Join(dir, strings.TrimSuffix(name, ".js")+".mjs")
			_ = os.MkdirAll(filepath.Dir(plugin), 0o755)
			if err := os.WriteFile(plugin, source, 0o644); err != nil {
				t.Fatal(err)
			}
			harness := filepath.Join(dir, "harness.mjs")
			_ = os.MkdirAll(filepath.Dir(harness), 0o755)
			if err := os.WriteFile(harness, []byte(pluginHarness), 0o644); err != nil {
				t.Fatal(err)
			}
			program := filepath.Join(dir, "devzone")
			_ = os.MkdirAll(filepath.Dir(program), 0o755)
			if err := os.WriteFile(program, []byte(fakeGuardProgram), 0o755); err != nil {
				t.Fatal(err)
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					bin := program
					if tc.missing {
						bin = filepath.Join(dir, "absent-program")
					}
					cmd := exec.Command("node", "--no-warnings", harness, "file://"+plugin)
					cmd.Env = pluginEnv(bin, tc.mode)
					output, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("run plugin: %v\n%s", err, output)
					}
					result := strings.TrimSpace(string(output))
					if tc.want == "" {
						if result != "ALLOWED" {
							t.Fatalf("result = %q, want ALLOWED", result)
						}
						return
					}
					if !strings.HasPrefix(result, "REFUSED:") || !strings.Contains(result, tc.want) {
						t.Fatalf("result = %q, want a refusal containing %q", result, tc.want)
					}
				})
			}
		})
	}
}
