//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"strings"
	"testing"
)

// TestWorkspaceBuildkitBats ports the BuildKit sidecar cases of the former
// workspace chart suite without an engine sidecar.
func TestWorkspaceBuildkitBats(t *testing.T) {
	buildkit := func(t *testing.T, args ...string) string {
		t.Helper()
		return wsSidecarBlock(wsInitBlock(wsRenderOf(t, "templates/statefulset.yaml", args...)), "        - name: buildkitd")
	}

	t.Run("buildkit: rootless native sidecar, image pinned to rootless version", func(t *testing.T) {
		bk := buildkit(t)
		for _, want := range []string{
			"image: moby/buildkit:v0.34.2-rootless",
			"restartPolicy: Always",
			"runAsUser: 1000",
			"runAsGroup: 1000",
		} {
			if !strings.Contains(bk, want) {
				t.Fatalf("expected %q in buildkitd", want)
			}
		}
	})

	t.Run("buildkit: rootless args (no process sandbox, listens on 127.0.0.1:1234)", func(t *testing.T) {
		bk := buildkit(t)
		for _, want := range []string{
			"- --oci-worker-no-process-sandbox",
			"- --addr=tcp://127.0.0.1:1234",
		} {
			if !strings.Contains(bk, want) {
				t.Fatalf("expected %q in buildkitd", want)
			}
		}
		if strings.Contains(wsRender(t), "0.0.0.0") {
			t.Fatal("expected no 0.0.0.0 in render")
		}
	})

	t.Run("buildkit: seccomp and AppArmor Unconfined by default, removed if unconfined=false", func(t *testing.T) {
		bk := buildkit(t)
		if !strings.Contains(bk, "seccompProfile:") {
			t.Fatal("expected seccompProfile")
		}
		if !strings.Contains(bk, "appArmorProfile:") {
			t.Fatal("expected appArmorProfile")
		}
		if got := strings.Count(bk, "type: Unconfined"); got != 2 {
			t.Fatalf("expected 2 Unconfined profiles, got %d", got)
		}
		bk = buildkit(t, "--set", "buildkit.unconfined=false")
		if strings.Contains(bk, "Unconfined") {
			t.Fatal("expected no Unconfined with unconfined=false")
		}
	})

	t.Run("buildkit: waits for buildctl debug workers (startupProbe)", func(t *testing.T) {
		bk := buildkit(t)
		want := `command: ["buildctl", "--addr", "tcp://127.0.0.1:1234", "debug", "workers"]`
		if !strings.Contains(bk, want) {
			t.Fatalf("expected %q in buildkitd", want)
		}
	})
}
