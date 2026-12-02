//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"strings"
	"testing"
)

// TestWorkspaceChartBats ports the lint, security, volume and kubedock cases of
// the workspace chart bats file.
func TestWorkspaceChartBats(t *testing.T) {
	t.Run("no engine: helm lint of chart", func(t *testing.T) {
		wsHelm(t, "lint", wsChartDir())
	})

	t.Run("security: no privileged container in render (default values)", func(t *testing.T) {
		if strings.Contains(wsRender(t), "privileged") {
			t.Fatal("expected no privileged in render")
		}
	})

	t.Run("security: no privileged container with buildkit.unconfined=false", func(t *testing.T) {
		if strings.Contains(wsRender(t, "--set", "buildkit.unconfined=false"), "privileged") {
			t.Fatal("expected no privileged in render")
		}
	})

	t.Run("no engine: no sidecar engine image, no engine volume", func(t *testing.T) {
		engine := "doc" + "ker"
		dind := "di" + "nd"
		rendered := wsRender(t)
		for _, unwanted := range []string{
			dind,
			engine + ":27",
			"/var/lib/" + engine,
			"name: " + engine,
		} {
			if strings.Contains(rendered, unwanted) {
				t.Fatalf("expected no %q in render", unwanted)
			}
		}
	})

	t.Run("no engine: StatefulSet has only workspace and state PVCs", func(t *testing.T) {
		output := wsRenderOf(t, "templates/statefulset.yaml")
		block := wsBlock(output, "  volumeClaimTemplates:", "")
		lines := strings.Split(block, "\n")
		var names []string
		for i, line := range lines {
			if strings.HasPrefix(line, "    - metadata:") && i+1 < len(lines) {
				names = append(names, strings.TrimSpace(lines[i+1]))
			}
		}
		if len(names) != 2 {
			t.Fatalf("expected 2 PVCs, got %d: %v", len(names), names)
		}
		joined := strings.Join(names, "\n")
		if !strings.Contains(joined, "name: workspace") {
			t.Fatalf("expected workspace PVC, got %v", names)
		}
		if !strings.Contains(joined, "name: etat") {
			t.Fatalf("expected etat PVC, got %v", names)
		}
	})

	t.Run("kubedock: native sidecar, before workspace container, image 0.23.0", func(t *testing.T) {
		output := wsRenderOf(t, "templates/statefulset.yaml")
		kd := wsSidecarBlock(wsInitBlock(output), "        - name: kubedock")
		if !strings.Contains(kd, "image: joyrex2001/kubedock:0.23.0") {
			t.Fatal("expected kubedock image 0.23.0")
		}
		if !strings.Contains(kd, "restartPolicy: Always") {
			t.Fatal("expected restartPolicy: Always")
		}
		if strings.Contains(wsContainersBlock(output), "- name: kubedock") {
			t.Fatal("expected kubedock not in containers")
		}
	})

	t.Run("kubedock: trial args (server --port-forward --reverse-proxy --timeout)", func(t *testing.T) {
		kd := wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml")), "        - name: kubedock")
		for _, want := range []string{
			"- server",
			"- --port-forward",
			"- --reverse-proxy",
			"- --timeout",
			`- "5m"`,
		} {
			if !strings.Contains(kd, want) {
				t.Fatalf("expected %q in kubedock args", want)
			}
		}
	})

	t.Run("kubedock: --timeout from kubedock.timeout (5m by default, first image pull)", func(t *testing.T) {
		kd := wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml")), "        - name: kubedock")
		want := `server --port-forward --reverse-proxy --timeout "5m" --reapmax "30m" --prune-start`
		if got := wsSidecarArgs(kd); got != want {
			t.Fatalf("args = %q, want %q", got, want)
		}
		kd = wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml", "--set", "kubedock.timeout=10m")), "        - name: kubedock")
		if !strings.Contains(kd, `- "10m"`) {
			t.Fatal("expected --timeout 10m")
		}
	})

	t.Run("kubedock: reapmax and prune-start configurable (#514)", func(t *testing.T) {
		kd := wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml")), "        - name: kubedock")
		for _, want := range []string{"- --reapmax", `- "30m"`, "- --prune-start"} {
			if !strings.Contains(kd, want) {
				t.Fatalf("expected %q in kubedock args", want)
			}
		}
		kd = wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml",
			"--set", "kubedock.reapmax=0", "--set", "kubedock.pruneStart=false")), "        - name: kubedock")
		if !strings.Contains(kd, "- --reapmax") {
			t.Fatal("expected --reapmax")
		}
		if !strings.Contains(kd, `- "0"`) {
			t.Fatal("expected --reapmax 0")
		}
		if strings.Contains(kd, "- --prune-start") {
			t.Fatal("expected no --prune-start")
		}
	})

	t.Run("kubedock: NAMESPACE comes from pod metadata.namespace", func(t *testing.T) {
		kd := wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml")), "        - name: kubedock")
		if !strings.Contains(kd, "name: NAMESPACE") {
			t.Fatal("expected name: NAMESPACE")
		}
		if !strings.Contains(kd, "fieldPath: metadata.namespace") {
			t.Fatal("expected fieldPath: metadata.namespace")
		}
	})

	t.Run("kubedock: waits for port 2475 (startupProbe tcpSocket)", func(t *testing.T) {
		kd := wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml")), "        - name: kubedock")
		if !strings.Contains(kd, "tcpSocket:") {
			t.Fatal("expected tcpSocket")
		}
		if !strings.Contains(kd, "port: 2475") {
			t.Fatal("expected port: 2475")
		}
	})
}
