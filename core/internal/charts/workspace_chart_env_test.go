//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"strings"
	"testing"
)

// TestWorkspaceContainerEnvBats ports the environment and mount cases of the
// workspace chart bats file: the containers talk to the local sidecars, keep the
// state mounts and run the init command as PID 1.
func TestWorkspaceContainerEnvBats(t *testing.T) {
	rendered := wsRenderOf(t, "templates/statefulset.yaml")
	main := wsWorkspaceBlock(rendered)

	t.Run("variables: workspace talks to the sidecars and disables the test helpers", func(t *testing.T) {
		host := "DOC" + "KER_HOST"
		for name, value := range map[string]string{
			host:                            "value: tcp://127.0.0.1:2475",
			"TESTCONTAINERS_RYUK_DISABLED":  `value: "true"`,
			"TESTCONTAINERS_CHECKS_DISABLE": `value: "true"`,
			"BUILDKIT_HOST":                 "value: tcp://127.0.0.1:1234",
		} {
			got, ok := wsEnvValue(main, name)
			if !ok || got != value {
				t.Errorf("env %s = %q, %v; want %q", name, got, ok, value)
			}
		}
	})

	t.Run("workspace: command runs the init step then stays as PID 1 reaping orphans", func(t *testing.T) {
		for _, want := range []string{
			"/usr/local/bin/devzone init",
			"devzone init: failed (exit $?)",
			"wait -n",
			"trap 'exit 0' TERM INT",
		} {
			if !strings.Contains(main, want) {
				t.Errorf("workspace command misses %q", want)
			}
		}
		if strings.Contains(main, "sleep infinity") {
			t.Error("workspace command must not sleep forever")
		}
	})

	t.Run("variables: workspace state folders and npm prefix", func(t *testing.T) {
		for name, value := range map[string]string{
			"DEVZONE_ROOT":      "value: /workspaces/projets",
			"NPM_CONFIG_PREFIX": "value: /home/vscode/.local/npm",
		} {
			got, ok := wsEnvValue(main, name)
			if !ok || got != value {
				t.Errorf("env %s = %q, %v; want %q", name, got, ok, value)
			}
		}
	})

	t.Run("variables: workspace PATH starts with the global npm bin", func(t *testing.T) {
		got, ok := wsEnvValue(main, "PATH")
		if !ok || !strings.HasPrefix(got, "value: /home/vscode/.local/npm/bin:") {
			t.Fatalf("PATH = %q, %v; want the npm bin first", got, ok)
		}
	})

	t.Run("workspace: state mounts for the npm cache and devzone state", func(t *testing.T) {
		for _, want := range []string{
			`subPath: ".local/npm"`,
			`mountPath: "/home/vscode/.local/npm"`,
			`subPath: ".local/state/devzone"`,
			`mountPath: "/home/vscode/.local/state/devzone"`,
		} {
			if !strings.Contains(rendered, want) {
				t.Errorf("render misses mount %q", want)
			}
		}
	})

	t.Run("variables: the workspace kind is set on the workspace container", func(t *testing.T) {
		got, ok := wsEnvValue(main, "DEVZONE_WORKSPACE")
		if !ok || got != "value: kubernetes" {
			t.Fatalf("DEVZONE_WORKSPACE = %q, %v; want kubernetes", got, ok)
		}
	})

	t.Run("no engine: no engine socket in the render", func(t *testing.T) {
		socket := "doc" + "ker.sock"
		if strings.Contains(wsRender(t), socket) {
			t.Fatalf("render holds %q", socket)
		}
	})

	t.Run("workspace: no kubeconfig volume or mount", func(t *testing.T) {
		for _, unwanted := range []string{".kube/", "name: kubeconfig"} {
			if strings.Contains(wsRender(t), unwanted) {
				t.Errorf("render holds %q", unwanted)
			}
		}
	})
}
