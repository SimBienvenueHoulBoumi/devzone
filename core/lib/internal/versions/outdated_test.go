package versions

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// fakeNpm answers the npm source of the versions command with in-memory data,
// so the modes that read the pinned packages stay hermetic.
type fakeNpm struct {
	latest    map[string]string
	installed map[string]string
	err       error
}

// Latest returns the version the fake npm published for pkg.
func (f fakeNpm) Latest(_ context.Context, pkg string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	version, ok := f.latest[pkg]
	if !ok {
		return "", errors.New("no version for " + pkg)
	}
	return version, nil
}

// Installed returns the versions the fake npm has installed.
func (f fakeNpm) Installed(_ context.Context) (map[string]string, error) {
	return f.installed, nil
}

// TestOutdatedAllCurrent checks the default mode with every pinned version up
// to date: no line, no error.
func TestOutdatedAllCurrent(t *testing.T) {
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
	lines, err := Outdated(context.Background(), fakeNpm{latest: map[string]string{
		"repowarden": "4.12.0", "opencode-ai": "1.18.34",
	}}, env, devzone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 0 {
		t.Fatalf("lines = %v, want none", lines)
	}
}

// TestOutdatedOneLinePerOutdatedPackage checks the default mode output: one
// "package old new" line per package behind its latest version, in pin order.
func TestOutdatedOneLinePerOutdatedPackage(t *testing.T) {
	env := filepath.Join(t.TempDir(), "versions.env")
	devzone := filepath.Join(t.TempDir(), "devzone")
	_ = os.MkdirAll(filepath.Dir(env), 0o755)
	if err := os.WriteFile(env, []byte("REPOWARDEN_VERSION=4.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(devzone), 0o755)
	if err := os.WriteFile(devzone, []byte("IA_CLAUDE=@anthropic-ai/claude-code@2.1.286\nIA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	lines, err := Outdated(context.Background(), fakeNpm{latest: map[string]string{
		"repowarden":                "4.13.0",
		"@anthropic-ai/claude-code": "2.2.0",
		"opencode-ai":               "1.18.34",
	}}, env, devzone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"repowarden 4.12.0 4.13.0", "@anthropic-ai/claude-code 2.1.286 2.2.0"}
	if len(lines) != len(want) {
		t.Fatalf("lines = %v, want %v", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, lines[i], want[i])
		}
	}
}

// TestOutdatedNoDowngrade checks the default mode refuses a version older than
// the pinned one: no line.
func TestOutdatedNoDowngrade(t *testing.T) {
	env := filepath.Join(t.TempDir(), "versions.env")
	devzone := filepath.Join(t.TempDir(), "devzone")
	_ = os.MkdirAll(filepath.Dir(env), 0o755)
	if err := os.WriteFile(env, []byte("REPOWARDEN_VERSION=4.11.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(devzone), 0o755)
	if err := os.WriteFile(devzone, []byte("IA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	lines, err := Outdated(context.Background(), fakeNpm{latest: map[string]string{
		"repowarden": "4.11.0", "opencode-ai": "1.18.34",
	}}, env, devzone)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lines) != 0 {
		t.Fatalf("lines = %v, want none", lines)
	}
}

// TestOutdatedCannotReadNpm checks the refusal of an unreadable npm version.
func TestOutdatedCannotReadNpm(t *testing.T) {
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
	_, err := Outdated(context.Background(), fakeNpm{err: errors.New("boom")}, env, devzone)
	if err == nil || err.Error() != "versions: cannot read npm version for repowarden" {
		t.Fatalf("error = %v, want the npm version error", err)
	}
}
