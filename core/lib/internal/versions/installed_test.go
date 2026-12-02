package versions

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// TestOutdatedInstalledAllCurrent checks the installed mode with every pinned
// version installed: no line, no error.
func TestOutdatedInstalledAllCurrent(t *testing.T) {
	env := filepath.Join(t.TempDir(), "versions.env")
	devzone := filepath.Join(t.TempDir(), "devzone")
	_ = os.MkdirAll(filepath.Dir(env), 0o755)
	if err := os.WriteFile(env, []byte("REPOWARDEN_VERSION=4.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(devzone), 0o755)
	if err := os.WriteFile(devzone, []byte("IA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	lines, err := OutdatedInstalled(context.Background(), fakeNpm{installed: map[string]string{
		"repowarden": "4.12.0", "opencode-ai": "1.18.34",
	}}, env, devzone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 0 {
		t.Fatalf("lines = %v, want none", lines)
	}
}

// TestOutdatedInstalledSkipsMissingTool checks the installed mode skips a tool
// that is not installed, so it is not listed.
func TestOutdatedInstalledSkipsMissingTool(t *testing.T) {
	env := filepath.Join(t.TempDir(), "versions.env")
	devzone := filepath.Join(t.TempDir(), "devzone")
	_ = os.MkdirAll(filepath.Dir(env), 0o755)
	if err := os.WriteFile(env, []byte("REPOWARDEN_VERSION=4.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(devzone), 0o755)
	if err := os.WriteFile(devzone, []byte("IA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	lines, err := OutdatedInstalled(context.Background(), fakeNpm{installed: map[string]string{
		"repowarden": "4.12.0",
	}}, env, devzone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 0 {
		t.Fatalf("lines = %v, want none", lines)
	}
}

// TestOutdatedInstalledOneLine checks the installed mode output: one line per
// installed package behind its pin.
func TestOutdatedInstalledOneLine(t *testing.T) {
	env := filepath.Join(t.TempDir(), "versions.env")
	devzone := filepath.Join(t.TempDir(), "devzone")
	_ = os.MkdirAll(filepath.Dir(env), 0o755)
	if err := os.WriteFile(env, []byte("REPOWARDEN_VERSION=4.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(devzone), 0o755)
	if err := os.WriteFile(devzone, []byte("IA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	lines, err := OutdatedInstalled(context.Background(), fakeNpm{installed: map[string]string{
		"repowarden": "4.12.0", "opencode-ai": "1.19.0",
	}}, env, devzone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"opencode-ai 1.18.34 1.19.0"}
	if len(lines) != 1 || lines[0] != want[0] {
		t.Fatalf("lines = %v, want %v", lines, want)
	}
}
