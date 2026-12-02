package versions

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeApplyFixture writes a disposable fixture with exact bytes.
func writeApplyFixture(t *testing.T, dir, name, data string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// assertExactFile checks the full content of path, byte for byte.
func assertExactFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte(want)) {
		t.Errorf("%s = %q, want %q", path, got, want)
	}
}

// assertOnlyFile checks that a failed write left no temporary file beside the
// destination.
func assertOnlyFile(t *testing.T, dir, name string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != name {
		t.Errorf("entries = %v, want only %s", entries, name)
	}
}

// TestApplyPinnedEnvPreservesBytes checks that only the REPOWARDEN_VERSION
// value moves: comments, other assignments, CRLF and a missing final newline
// keep their exact bytes.
func TestApplyPinnedEnvPreservesBytes(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			"comments and other assignments",
			"# REPOWARDEN_VERSION=9.9.9 note\nREPOWARDEN_VERSION=4.12.0\nOTHER=4.12.0\n",
			"# REPOWARDEN_VERSION=9.9.9 note\nREPOWARDEN_VERSION=4.13.0\nOTHER=4.12.0\n",
		},
		{
			"no final newline",
			"# pin\nREPOWARDEN_VERSION=4.12.0",
			"# pin\nREPOWARDEN_VERSION=4.13.0",
		},
		{
			"mixed line endings",
			"# note\r\nREPOWARDEN_VERSION=4.12.0\nOTHER=1.0\r\n",
			"# note\r\nREPOWARDEN_VERSION=4.13.0\nOTHER=1.0\r\n",
		},
		{
			"two pin lines",
			"REPOWARDEN_VERSION=4.12.0\nREPOWARDEN_VERSION=4.11.0\n",
			"REPOWARDEN_VERSION=4.13.0\nREPOWARDEN_VERSION=4.13.0\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeApplyFixture(t, t.TempDir(), "versions.env", tc.input)
			if err := ApplyPinned(path, "repowarden", "4.13.0"); err != nil {
				t.Fatal(err)
			}
			assertExactFile(t, path, tc.want)
		})
	}
}

// TestApplyPinnedIAOnlyTargetLine checks a scoped and an unscoped package on
// the layout of the real devzone file, leaving the other lines untouched.
func TestApplyPinnedIAOnlyTargetLine(t *testing.T) {
	input := `#!/usr/bin/env bash
# Claude Code
IA_CLAUDE=@anthropic-ai/claude-code@2.1.286
# opencode
IA_OPENCODE=opencode-ai@1.18.34
IA_PAQUETS=("$IA_CLAUDE" "$IA_OPENCODE")
IA_NOMS=("${IA_CLAUDE%@*}" "${IA_OPENCODE%@*}")
`
	for _, tc := range []struct{ pkg, version, want string }{
		{"@anthropic-ai/claude-code", "2.2.0", strings.Replace(input, "claude-code@2.1.286", "claude-code@2.2.0", 1)},
		{"opencode-ai", "1.19.6+build.1", strings.Replace(input, "opencode-ai@1.18.34", "opencode-ai@1.19.6+build.1", 1)},
	} {
		t.Run(tc.pkg, func(t *testing.T) {
			path := writeApplyFixture(t, t.TempDir(), "devzone", input)
			if err := ApplyPinned(path, tc.pkg, tc.version); err != nil {
				t.Fatal(err)
			}
			assertExactFile(t, path, tc.want)
		})
	}
}

// TestEscapeSedMatchesScript checks the exact escape set of escape_sed,
// including the characters its shell command substitution dropped.
func TestEscapeSedMatchesScript(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"@anthropic-ai/claude-code", "@anthropic-ai/claude-code"},
		{`a.b+c[d]{e}|f\g^h*i?j`, `a\.b\+c\[d\]\{e\}\|f\\g\^h\*i\?j`},
		{"a(b)$c", "a(b)$c"},
	} {
		if got := EscapeSed(tc.input); got != tc.want {
			t.Errorf("EscapeSed(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

// TestApplyPinnedSpecialPackage rewrites a name made of characters escaped by
// EscapeSed, keeping the version guard permissive for plus and dot.
func TestApplyPinnedSpecialPackage(t *testing.T) {
	input := "IA_TOOL=foo.bar+baz@1.0.0\nIA_OTHER=plain@1.0.0\n"
	path := writeApplyFixture(t, t.TempDir(), "devzone", input)
	if err := ApplyPinned(path, "foo.bar+baz", "2.0.0+build.1"); err != nil {
		t.Fatal(err)
	}
	assertExactFile(t, path, "IA_TOOL=foo.bar+baz@2.0.0+build.1\nIA_OTHER=plain@1.0.0\n")
}

// TestApplyPinnedRefuses checks that an unknown package or a bad version
// leaves both content and folder unchanged.
func TestApplyPinnedRefuses(t *testing.T) {
	input := "REPOWARDEN_VERSION=4.12.0\nIA_OPENCODE=opencode-ai@1.18.34\n"
	for _, tc := range []struct {
		name, pkg, version, message string
	}{
		{"unknown package", "notfound", "1.0.0", "unknown package"},
		{"invalid version", "opencode-ai", "1.0;rm", "invalid version"},
		{"empty version", "repowarden", "", "invalid version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeApplyFixture(t, dir, "versions.env", input)
			err := ApplyPinned(path, tc.pkg, tc.version)
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("error = %v, want %q", err, tc.message)
			}
			assertExactFile(t, path, input)
			assertOnlyFile(t, dir, "versions.env")
		})
	}
}

// TestReplaceFileLeavesNoTempOnFailure forces a rename error after the
// temporary file exists, checking that cleanup and the original file survive.
func TestReplaceFileLeavesNoTempOnFailure(t *testing.T) {
	dir := t.TempDir()
	path := writeApplyFixture(t, dir, "versions.env", "REPOWARDEN_VERSION=4.12.0\n")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	err = replaceFile(path, []byte("new content\n"), info.Mode(), func(old, new string) error {
		return errors.New("forced rename failure")
	})
	if err == nil {
		t.Fatal("replaceFile ignored the rename failure")
	}
	assertExactFile(t, path, "REPOWARDEN_VERSION=4.12.0\n")
	assertOnlyFile(t, dir, "versions.env")
}
