//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// wsChartDir returns the workspace chart directory used by the ported bats cases.
func wsChartDir() string {
	return filepath.Join(repoRoot(), "charts", "devzone-workspace")
}

// wsRender renders the whole workspace chart with the extra helm arguments.
func wsRender(t *testing.T, args ...string) string {
	t.Helper()
	return renderChart(t, wsChartDir(), "t", "devzone-workspace", args...)
}

// wsRenderOf renders one template of the workspace chart with the extra helm arguments.
func wsRenderOf(t *testing.T, template string, args ...string) string {
	t.Helper()
	all := append([]string{"--show-only", template}, args...)
	return renderChart(t, wsChartDir(), "t", "devzone-workspace", all...)
}

// wsHelm runs helm in the repository and returns its combined output, failing on
// a non-zero exit and skipping when helm is absent.
func wsHelm(t *testing.T, args ...string) string {
	t.Helper()
	if _, err := exec.Command("helm", "version").Output(); err != nil {
		t.Skip("helm missing")
	}
	cmd := exec.Command("helm", args...)
	cmd.Dir = repoRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("helm %v failed: %v\n%s", args, err, out)
	}
	return string(out)
}

// wsBlock returns the lines from the start prefix to the end prefix, keeping the
// start line and dropping the end line, as the bats awk helpers did. An empty
// end prefix means "until the end of the output".
func wsBlock(output, start, end string) string {
	var b strings.Builder
	inside := false
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, start) {
			inside = true
		}
		if end != "" && strings.HasPrefix(line, end) {
			inside = false
		}
		if inside {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// wsInitBlock returns the initContainers block of a rendered StatefulSet.
func wsInitBlock(output string) string {
	return wsBlock(output, "      initContainers:", "      containers:")
}

// wsContainersBlock returns the containers block of a rendered StatefulSet.
func wsContainersBlock(output string) string {
	return wsBlock(output, "      containers:", "  volumeClaimTemplates:")
}

// wsSidecarBlock returns one initContainer block, identified by its exact
// "- name: ..." line.
func wsSidecarBlock(initBlock, name string) string {
	var b strings.Builder
	inside := false
	for _, line := range strings.Split(initBlock, "\n") {
		if strings.HasPrefix(line, "        - name: ") {
			inside = line == name
		}
		if strings.HasPrefix(line, "      containers:") {
			inside = false
		}
		if inside {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// wsWorkspaceBlock returns the workspace container block of a rendered StatefulSet.
func wsWorkspaceBlock(output string) string {
	var b strings.Builder
	inside := false
	for _, line := range strings.Split(output, "\n") {
		if line == "        - name: workspace" {
			inside = true
		}
		if strings.HasPrefix(line, "          resources:") {
			inside = false
		}
		if inside {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// wsLivenessBlock returns the livenessProbe block of a rendered StatefulSet.
func wsLivenessBlock(output string) string {
	return wsBlock(output, "          livenessProbe:", "          volumeMounts:")
}

// wsSidecarArgs joins the args of a sidecar block into one space-separated line.
func wsSidecarArgs(sidecar string) string {
	var parts []string
	inside := false
	for _, line := range strings.Split(sidecar, "\n") {
		if strings.HasPrefix(line, "          args:") {
			inside = true
			continue
		}
		if !inside {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- ") {
			parts = append(parts, strings.TrimPrefix(trimmed, "- "))
			continue
		}
		if trimmed != "" {
			break
		}
	}
	return strings.Join(parts, " ")
}

// wsEnvValue returns the value line that follows an env var name in a rendered
// container block.
func wsEnvValue(block, name string) (string, bool) {
	lines := strings.Split(block, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "- name: "+name && i+1 < len(lines) {
			return strings.TrimSpace(lines[i+1]), true
		}
	}
	return "", false
}

// wsProbeScript extracts the rendered liveness script and removes the YAML
// block indentation.
func wsProbeScript(rendered string) string {
	var b strings.Builder
	inside := false
	for _, line := range strings.Split(rendered, "\n") {
		if strings.HasSuffix(line, "- |") {
			inside = true
			continue
		}
		if strings.HasPrefix(line, "                - liveness") {
			inside = false
		}
		if inside {
			b.WriteString(strings.TrimPrefix(line, strings.Repeat(" ", 18)))
			b.WriteString("\n")
		}
	}
	return b.String()
}

// wsRunProbe writes fake cgroup files and runs the rendered liveness script with
// the default threshold, returning its exit code.
func wsRunProbe(t *testing.T, current, max string) int {
	t.Helper()
	dir := t.TempDir()
	if current != "none" {
		scripttest.Write(t, filepath.Join(dir, "pids.current"), current+"\n")
	}
	if max != "none" {
		scripttest.Write(t, filepath.Join(dir, "pids.max"), max+"\n")
	}
	script := wsProbeScript(wsRenderOf(t, "templates/statefulset.yaml"))
	res := scripttest.Bash(t, dir, scripttest.Env("CGROUP_DIR="+dir), "", "-c", script, "liveness", "85")
	return res.Code
}
