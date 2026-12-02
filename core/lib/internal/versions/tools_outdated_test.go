package versions

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// imageToolsDef writes an image definition fixture with the five image tool
// ARG lines required by ToolsOutdated.
func imageToolsDef(t *testing.T, versions map[string]string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image-def")
	data := "" +
		"ARG GO_VERSION=" + versions["go"] + "\n" +
		"ARG K9S_VERSION=" + versions["k9s"] + "\n" +
		"ARG ACTIONLINT_VERSION=" + versions["actionlint"] + "\n" +
		"ARG GITLEAKS_VERSION=" + versions["gitleaks"] + "\n" +
		"ARG KIND_VERSION=" + versions["kind"] + "\n"
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// currentUpstream returns an upstream where every tool is at its pinned
// version, so tests only override the cases they care about.
func currentUpstream(pinned map[string]string) fakeUpstream {
	return fakeUpstream{responses: map[string][]byte{
		goReleasesURL: []byte(`[{"version":"go` + pinned["go"] + `","stable":true}]`),
		"https://api.github.com/repos/derailed/k9s/releases/latest":         []byte(`{"tag_name":"v` + pinned["k9s"] + `"}`),
		"https://api.github.com/repos/rhysd/actionlint/releases/latest":     []byte(`{"tag_name":"v` + pinned["actionlint"] + `"}`),
		"https://api.github.com/repos/gitleaks/gitleaks/releases/latest":    []byte(`{"tag_name":"v` + pinned["gitleaks"] + `"}`),
		"https://api.github.com/repos/kubernetes-sigs/kind/releases/latest": []byte(`{"tag_name":"v` + pinned["kind"] + `"}`),
	}}
}

// TestToolsOutdated reports only outdated tools in IMAGE_TOOLS order and adds
// the major marker when the major version changes.
func TestToolsOutdated(t *testing.T) {
	pinned := map[string]string{
		"go": "1.27.4", "k9s": "0.51.0", "actionlint": "1.7.12", "gitleaks": "8.30.1", "kind": "0.33.0",
	}
	imageDef := imageToolsDef(t, pinned)

	t.Run("all current", func(t *testing.T) {
		lines, err := ToolsOutdated(context.Background(), currentUpstream(pinned), imageDef)
		if err != nil || len(lines) != 0 {
			t.Fatalf("ToolsOutdated = %v, %v, want no lines", lines, err)
		}
		if got := FormatToolsOutdated(lines); got != "" {
			t.Fatalf("FormatToolsOutdated = %q, want empty", got)
		}
	})

	t.Run("minor outdated", func(t *testing.T) {
		up := currentUpstream(pinned)
		up.responses["https://api.github.com/repos/derailed/k9s/releases/latest"] = []byte(`{"tag_name":"v0.52.0"}`)
		lines, err := ToolsOutdated(context.Background(), up, imageDef)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"k9s 0.51.0 0.52.0"}
		if strings.Join(lines, "\n") != strings.Join(want, "\n") {
			t.Fatalf("lines = %v, want %v", lines, want)
		}
	})

	t.Run("major outdated", func(t *testing.T) {
		up := currentUpstream(pinned)
		up.responses["https://api.github.com/repos/rhysd/actionlint/releases/latest"] = []byte(`{"tag_name":"v2.0.0"}`)
		lines, err := ToolsOutdated(context.Background(), up, imageDef)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"actionlint 1.7.12 2.0.0 majeure"}
		if strings.Join(lines, "\n") != strings.Join(want, "\n") {
			t.Fatalf("lines = %v, want %v", lines, want)
		}
	})

	t.Run("multiple tools keep image order", func(t *testing.T) {
		up := currentUpstream(pinned)
		up.responses[goReleasesURL] = []byte(`[{"version":"go1.28.0","stable":true}]`)
		up.responses["https://api.github.com/repos/kubernetes-sigs/kind/releases/latest"] = []byte(`{"tag_name":"v0.34.0"}`)
		lines, err := ToolsOutdated(context.Background(), up, imageDef)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"go 1.27.4 1.28.0", "kind 0.33.0 0.34.0"}
		if strings.Join(lines, "\n") != strings.Join(want, "\n") {
			t.Fatalf("lines = %v, want %v", lines, want)
		}
		if got := FormatToolsOutdated(lines); got != "go 1.27.4 1.28.0\nkind 0.33.0 0.34.0\n" {
			t.Fatalf("FormatToolsOutdated = %q", got)
		}
	})
}

// TestToolsOutdatedStopsOnError returns a global error when one upstream read
// fails, because the shell script fails instead of reporting partial data.
func TestToolsOutdatedStopsOnError(t *testing.T) {
	pinned := map[string]string{
		"go": "1.27.4", "k9s": "0.51.0", "actionlint": "1.7.12", "gitleaks": "8.30.1", "kind": "0.33.0",
	}
	imageDef := imageToolsDef(t, pinned)
	up := currentUpstream(pinned)
	up.errors = map[string]error{
		"https://api.github.com/repos/derailed/k9s/releases/latest": errors.New("boom"),
	}

	_, err := ToolsOutdated(context.Background(), up, imageDef)
	if err == nil || !strings.Contains(err.Error(), "cannot read upstream version for k9s") {
		t.Fatalf("err = %v, want k9s upstream error", err)
	}
}
