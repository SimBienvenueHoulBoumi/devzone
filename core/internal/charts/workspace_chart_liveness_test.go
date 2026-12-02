//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"strings"
	"testing"
)

// TestWorkspaceLivenessRenderBats ports the liveness configuration cases of the
// workspace chart bats file: only the workspace container gets a probe and its
// tuning comes from the chart values.
func TestWorkspaceLivenessRenderBats(t *testing.T) {
	rendered := wsRenderOf(t, "templates/statefulset.yaml")

	t.Run("liveness: probe on the workspace container only, values as set", func(t *testing.T) {
		if !strings.Contains(wsContainersBlock(rendered), "livenessProbe:") {
			t.Error("workspace container must have a livenessProbe")
		}
		if strings.Contains(wsInitBlock(rendered), "livenessProbe:") {
			t.Error("init containers must not have a livenessProbe")
		}
		block := wsLivenessBlock(rendered)
		for _, want := range []string{
			`- "85"`,
			"initialDelaySeconds: 120",
			"periodSeconds: 60",
			"timeoutSeconds: 10",
			"failureThreshold: 5",
		} {
			if !strings.Contains(block, want) {
				t.Errorf("liveness block misses %q", want)
			}
		}
	})

	t.Run("liveness: thresholdPercent from values", func(t *testing.T) {
		block := wsLivenessBlock(wsRenderOf(t, "templates/statefulset.yaml",
			"--set", "livenessProbe.thresholdPercent=70"))
		if !strings.Contains(block, `- "70"`) {
			t.Error("liveness block misses the 70 percent threshold")
		}
		if strings.Contains(block, `- "85"`) {
			t.Error("liveness block still holds the default threshold")
		}
	})

	t.Run("liveness: enabled=false renders no livenessProbe", func(t *testing.T) {
		out := wsRenderOf(t, "templates/statefulset.yaml", "--set", "livenessProbe.enabled=false")
		if strings.Contains(out, "livenessProbe") {
			t.Error("render holds a livenessProbe while the probe is disabled")
		}
	})
}

// TestWorkspaceLivenessScriptBats ports the cases that run the rendered probe
// script against fake cgroup files, with the default threshold of 85 percent.
func TestWorkspaceLivenessScriptBats(t *testing.T) {
	cases := []struct {
		name    string
		current string
		max     string
		want    int
	}{
		{"under the threshold", "84", "100", 0},
		{"exactly at the threshold", "85", "100", 0},
		{"above the threshold", "90", "100", 1},
		{"no limit on the maximum", "5000", "max", 0},
		{"current file missing", "none", "100", 0},
		{"maximum file missing", "90", "none", 0},
	}
	for _, tc := range cases {
		t.Run("liveness: script exits according to "+tc.name, func(t *testing.T) {
			if got := wsRunProbe(t, tc.current, tc.max); got != tc.want {
				t.Fatalf("probe code = %d, want %d", got, tc.want)
			}
		})
	}
}
