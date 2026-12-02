package versions

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// toolFixture writes a small image definition file holding the five pinned tools and
// their two checksum lines, in the layout read by cmd/devzone-versions.
func toolFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image-def")
	arm := strings.Repeat("a", 64)
	amd := strings.Repeat("b", 64)
	karm := strings.Repeat("c", 64)
	kamd := strings.Repeat("d", 64)
	data := fmt.Sprintf(`# pinned image tools
ARG GO_VERSION=1.27.4
ARG GO_SHA256_AMD64=%s
ARG GO_SHA256_ARM64=%s
ARG K9S_VERSION=0.51.0
ARG ACTIONLINT_VERSION=1.7.12
ARG GITLEAKS_VERSION=8.30.1
ARG KIND_VERSION=0.33.0
RUN set -eu; \
    case "$arch" in \
        arm64) k9s_sha=%s; al_sha=%s; gl_sha=%s; kind_sha=%s ;; \
        amd64) k9s_sha=%s; al_sha=%s; gl_sha=%s; kind_sha=%s ;; \
    esac
`, amd, arm, karm, strings.Repeat("e", 64), strings.Repeat("f", 64),
		strings.Repeat("1", 64), kamd, strings.Repeat("2", 64),
		strings.Repeat("3", 64), strings.Repeat("4", 64))
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestToolVariables follows the case tables of tool_version_var,
// tool_sha_var and tool_sha_occurrence for every pinned tool.
func TestToolVariables(t *testing.T) {
	versions := map[string]string{
		"go": "GO_VERSION", "k9s": "K9S_VERSION", "actionlint": "ACTIONLINT_VERSION",
		"gitleaks": "GITLEAKS_VERSION", "kind": "KIND_VERSION",
	}
	for tool, want := range versions {
		if !ToolKnown(tool) {
			t.Errorf("ToolKnown(%q) = false", tool)
		}
		got, err := ToolVersionVar(tool)
		if err != nil || got != want {
			t.Errorf("ToolVersionVar(%q) = %q, %v, want %q", tool, got, err, want)
		}
	}
	if ToolKnown("ruff") {
		t.Error("ToolKnown accepted an unpinned tool")
	}
	if _, err := ToolVersionVar("ruff"); err == nil {
		t.Error("ToolVersionVar accepted an unpinned tool")
	}
	shaCases := []struct {
		tool, arch, want string
		occurrence       int
	}{
		{"go", "arm64", "GO_SHA256_ARM64", 1},
		{"go", "amd64", "GO_SHA256_AMD64", 1},
		{"k9s", "arm64", "k9s_sha", 1},
		{"k9s", "amd64", "k9s_sha", 2},
		{"actionlint", "amd64", "al_sha", 2},
		{"gitleaks", "arm64", "gl_sha", 1},
		{"kind", "amd64", "kind_sha", 2},
	}
	for _, tc := range shaCases {
		got, err := ToolSHAVar(tc.tool, tc.arch)
		if err != nil || got != tc.want {
			t.Errorf("ToolSHAVar(%q, %q) = %q, %v, want %q", tc.tool, tc.arch, got, err, tc.want)
		}
		occurrence, err := ToolSHAOccurrence(tc.tool, tc.arch)
		if err != nil || occurrence != tc.occurrence {
			t.Errorf("ToolSHAOccurrence(%q, %q) = %d, %v, want %d", tc.tool, tc.arch, occurrence, err, tc.occurrence)
		}
	}
	if _, err := ToolSHAVar("go", "386"); err == nil {
		t.Error("ToolSHAVar accepted an unknown architecture")
	}
}

// TestToolPinnedAndSHAs reads the exact version and checksum values of a
// Image definition file fixture, including the second occurrence of a shared name.
func TestToolPinnedAndSHAs(t *testing.T) {
	path := toolFixture(t)
	for _, tc := range []struct{ tool, want string }{
		{"go", "1.27.4"}, {"k9s", "0.51.0"}, {"kind", "0.33.0"},
	} {
		got, err := ToolPinned(path, tc.tool)
		if err != nil || got != tc.want {
			t.Errorf("ToolPinned(%q) = %q, %v, want %q", tc.tool, got, err, tc.want)
		}
	}
	arm, amd, err := ToolSHAs(path, "go")
	if err != nil || arm != strings.Repeat("a", 64) || amd != strings.Repeat("b", 64) {
		t.Fatalf("ToolSHAs(go) = %q, %q, %v", arm, amd, err)
	}
	arm, amd, err = ToolSHAs(path, "k9s")
	if err != nil || arm != strings.Repeat("c", 64) || amd != strings.Repeat("d", 64) {
		t.Fatalf("ToolSHAs(k9s) = %q, %q, %v", arm, amd, err)
	}
}

// TestToolReadErrors refuses missing, duplicated and malformed lines instead
// of returning a partial value.
func TestToolReadErrors(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty")
	_ = os.MkdirAll(filepath.Dir(empty), 0o755)
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ToolPinned(empty, "go"); err == nil {
		t.Error("ToolPinned accepted an image definition file without ARG GO_VERSION")
	}
	if _, err := ToolSHA(empty, "k9s", "arm64"); err == nil {
		t.Error("ToolSHA accepted an image definition file without a checksum")
	}
	duplicated := filepath.Join(dir, "duplicated")
	data := "ARG GO_VERSION=1.27.4\nARG GO_VERSION=1.28.0\n"
	_ = os.MkdirAll(filepath.Dir(duplicated), 0o755)
	if err := os.WriteFile(duplicated, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ToolPinned(duplicated, "go"); err == nil {
		t.Error("ToolPinned accepted two ARG lines")
	}
	short := filepath.Join(dir, "short")
	_ = os.MkdirAll(filepath.Dir(short), 0o755)
	if err := os.WriteFile(short, []byte("ARG GO_VERSION=1.27.4\nGO_SHA256_AMD64=abc\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ToolSHA(short, "go", "amd64"); err == nil {
		t.Error("ToolSHA accepted a short checksum")
	}
}
