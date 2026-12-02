package command

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLauncherGoBatsNoGoForcesBash ports the bats case where DEVZONE_NO_GO makes
// the launcher skip the binary entirely.
func TestLauncherGoBatsNoGoForcesBash(t *testing.T) {
	p := newLauncherPackage(t)
	res := p.launch(t, "Linux", "x86_64", []string{"DEVZONE_NO_GO=1"}, "--version")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
		t.Fatalf("stdout=%q want %q", got, launcherVersion)
	}
	if launcherExists(p.cacheDir()) {
		t.Fatalf("cache %s was created", p.cacheDir())
	}
}

// TestLauncherGoBatsNoBinaryForPlatform ports the bats case where the platform
// has no packaged binary or the package has no bin folder, so bash answers.
func TestLauncherGoBatsNoBinaryForPlatform(t *testing.T) {
	p := newLauncherPackage(t)
	if err := os.Remove(filepath.Join(p.pkg, "bin", "devzone-linux-arm64")); err != nil {
		t.Fatal(err)
	}
	for _, platform := range []struct{ osName, arch string }{
		{"Linux", "aarch64"},
		{"FreeBSD", "amd64"},
		{"Linux", "riscv64"},
	} {
		res := p.launch(t, platform.osName, platform.arch, nil, "--version")
		if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
			t.Fatalf("%s %s: stdout=%q want %q", platform.osName, platform.arch, got, launcherVersion)
		}
	}
	if err := os.RemoveAll(filepath.Join(p.pkg, "bin")); err != nil {
		t.Fatal(err)
	}
	res := p.launch(t, "Linux", "x86_64", nil, "--version")
	if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
		t.Fatalf("without bin: stdout=%q want %q", got, launcherVersion)
	}
	if launcherExists(p.cacheDir()) {
		t.Fatalf("cache %s was created", p.cacheDir())
	}
}

// TestLauncherGoBatsBashWithoutBinFolder ports the bats case where the package
// has no bin folder: --version and --help stay the bash command's answers.
func TestLauncherGoBatsBashWithoutBinFolder(t *testing.T) {
	p := newLauncherPackage(t)
	if err := os.RemoveAll(filepath.Join(p.pkg, "bin")); err != nil {
		t.Fatal(err)
	}
	res := p.launch(t, "Linux", "x86_64", nil, "--version")
	if got := strings.TrimSpace(res.Stdout); got != launcherVersion {
		t.Fatalf("--version stdout=%q want %q", got, launcherVersion)
	}
	res = p.launch(t, "Linux", "x86_64", nil, "--help")
	if res.Code != 0 {
		t.Fatalf("--help code=%d output=%q", res.Code, res.Output())
	}
	firstLine := strings.SplitN(res.Stdout, "\n", 2)[0]
	if !strings.HasPrefix(firstLine, "devzone "+launcherVersion+": ") {
		t.Fatalf("help first line=%q", firstLine)
	}
}
