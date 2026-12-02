package versions

import (
	"os"
	"path/filepath"
	"testing"
)

// TestPinnedEnv reads the single pin of a versions.env fixture, keeping other
// assignments and comments out of the result.
func TestPinnedEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "versions.env")
	data := "# pinned version\nREPOWARDEN_VERSION=4.12.0\n\nMETRICS_SERVER_VERSION=v0.9.0\n"
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	pins, err := Pinned(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(pins) != 1 || pins[0] != (Pin{"repowarden", "4.12.0"}) {
		t.Fatalf("pins = %v, want only the repowarden pin", pins)
	}
	if got := pins[0].String(); got != "repowarden 4.12.0" {
		t.Errorf("String() = %q, want the shell line", got)
	}
}

// TestPinnedIA follows the sed filter and the last-@ split of pinned: scoped
// and unscoped packages are kept, while array lines and malformed values go.
func TestPinnedIA(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devzone")
	data := `#!/usr/bin/env bash
# Claude Code
IA_CLAUDE=@anthropic-ai/claude-code@2.1.286
# opencode
IA_OPENCODE=opencode-ai@1.18.34
IA_PAQUETS=("$IA_CLAUDE" "$IA_OPENCODE")
IA_NOMS=("${IA_CLAUDE%@*}" "${IA_OPENCODE%@*}")
IA_SPACED=bad package@1.0.0
IA_PAREN=bad(pkg)@1.0.0
IA_QUOTE="bad@1.0.0"
IA_=noname@1.0.0
IA_EMPTY=pkg@
IA_AT=scope@name@1.2.3
`
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	pins, err := Pinned(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []Pin{
		{"@anthropic-ai/claude-code", "2.1.286"},
		{"opencode-ai", "1.18.34"},
		{"pkg", ""},
		{"scope@name", "1.2.3"},
	}
	if len(pins) != len(want) {
		t.Fatalf("pins = %v, want %v", pins, want)
	}
	for i := range want {
		if pins[i] != want[i] {
			t.Errorf("pin %d = %v, want %v", i, pins[i], want[i])
		}
	}
}

// TestPinnedMissingFile checks that a read error is reported instead of an
// empty pin list.
func TestPinnedMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent.env")
	if _, err := Pinned(path); err == nil {
		t.Fatal("Pinned on a missing file returned no error")
	}
}
