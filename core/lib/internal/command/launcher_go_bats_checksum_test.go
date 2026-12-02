package command

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestLauncherGoBatsWrongChecksumFallsBack ports the bats case where the listed
// checksum is wrong: the launcher warns, does not cache, and the bash command
// answers.
func TestLauncherGoBatsWrongChecksumFallsBack(t *testing.T) {
	p := newLauncherPackage(t)
	p.setSum("devzone-linux-amd64", "0000")
	res := p.launch(t, "Linux", "x86_64", nil, "--version")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	for _, message := range []string{
		"checksum of devzone-linux-amd64 does not match",
		"using the bash command",
	} {
		if !strings.Contains(res.Stderr, message) {
			t.Fatalf("stderr=%q lacks %q", res.Stderr, message)
		}
	}
	if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
		t.Fatalf("stdout=%q want the bash version %q", got, launcherVersion)
	}
	if launcherExists(p.cacheDir()) {
		t.Fatalf("cache %s was created", p.cacheDir())
	}
}

// TestLauncherGoBatsTamperedBinaryRefused ports the bats case where the binary
// changes after SHA256SUMS is written, so its checksum no longer matches.
func TestLauncherGoBatsTamperedBinaryRefused(t *testing.T) {
	p := newLauncherPackage(t)
	launcherAppend(t, filepath.Join(p.pkg, "bin", "devzone-linux-amd64"), "echo tampered\n")
	res := p.launch(t, "Linux", "x86_64", nil, "--version")
	if !strings.Contains(res.Output(), "does not match") {
		t.Fatalf("output=%q lacks the checksum refusal", res.Output())
	}
	if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
		t.Fatalf("stdout=%q want %q", got, launcherVersion)
	}
	if launcherExists(p.cacheDir()) {
		t.Fatalf("cache %s was created", p.cacheDir())
	}
}

// TestLauncherGoBatsMissingSumRefused ports the bats case where SHA256SUMS has
// no line for the platform binary, so the launcher keeps the bash command.
func TestLauncherGoBatsMissingSumRefused(t *testing.T) {
	p := newLauncherPackage(t)
	p.removeSum("devzone-linux-amd64")
	res := p.launch(t, "Linux", "x86_64", nil, "--version")
	if !strings.Contains(res.Stderr, "no checksum for devzone-linux-amd64") {
		t.Fatalf("stderr=%q lacks the missing-sum message", res.Stderr)
	}
	if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
		t.Fatalf("stdout=%q want %q", got, launcherVersion)
	}
}
