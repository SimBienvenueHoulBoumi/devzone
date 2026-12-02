package command

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestLauncherGoBatsEachPlatformRunsItsOwnBinary ports the bats case that tries
// every supported uname answer and checks the matching fake binary runs.
func TestLauncherGoBatsEachPlatformRunsItsOwnBinary(t *testing.T) {
	p := newLauncherPackage(t)
	cases := []struct{ osName, arch, want string }{
		{"Linux", "x86_64", "devzone-linux-amd64"},
		{"Linux", "aarch64", "devzone-linux-arm64"},
		{"Darwin", "x86_64", "devzone-darwin-amd64"},
		{"Darwin", "arm64", "devzone-darwin-arm64"},
		{"MINGW64_NT-10.0-22631", "x86_64", "devzone-windows-amd64.exe"},
		{"MSYS_NT-10.0-22631", "aarch64", "devzone-windows-arm64.exe"},
		{"CYGWIN_NT-10.0", "amd64", "devzone-windows-amd64.exe"},
	}
	for _, c := range cases {
		res := p.launch(t, c.osName, c.arch, nil, "--version")
		if res.Code != 0 {
			t.Fatalf("%s %s: code=%d output=%q", c.osName, c.arch, res.Code, res.Output())
		}
		want := fmt.Sprintf("go-binary %s args:--version entry:%s\n", c.want, p.launcherPath())
		if res.Stdout != want {
			t.Fatalf("%s %s: stdout=%q want=%q", c.osName, c.arch, res.Stdout, want)
		}
	}
}

// TestLauncherGoBatsCopiesToCache ports the bats case that checks the cache copy,
// its execute bit, its checksum file, the untouched package copy and the absence
// of a temporary file.
func TestLauncherGoBatsCopiesToCache(t *testing.T) {
	p := newLauncherPackage(t)
	res := p.launch(t, "Linux", "x86_64", nil, "workspace", "status", "two words")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.HasPrefix(res.Stdout, "go-binary devzone-linux-amd64 args:workspace status two words") {
		t.Fatalf("stdout=%q", res.Stdout)
	}
	cached := filepath.Join(p.versionDir(launcherVersion), "devzone")
	if !launcherExecutable(cached) {
		t.Fatalf("%s is not executable", cached)
	}
	packageBinary := filepath.Join(p.pkg, "bin", "devzone-linux-amd64")
	if launcherExecutable(packageBinary) {
		t.Fatalf("%s kept an execute bit", packageBinary)
	}
	gotSum := strings.TrimSpace(scripttest.Read(t, cached+".sha256"))
	if want := launcherFileSHA256(t, packageBinary); gotSum != want {
		t.Fatalf("cache sum=%q want=%q", gotSum, want)
	}
	entries, err := os.ReadDir(p.versionDir(launcherVersion))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("cache holds %d entries, want 2", len(entries))
	}
}

// TestLauncherGoBatsWindowsKeepsExe ports the bats case that the Windows copy
// keeps the .exe name in the cache.
func TestLauncherGoBatsWindowsKeepsExe(t *testing.T) {
	p := newLauncherPackage(t)
	res := p.launch(t, "MINGW64_NT-10.0", "x86_64", nil, "--version")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !launcherExecutable(filepath.Join(p.versionDir(launcherVersion), "devzone.exe")) {
		t.Fatalf("devzone.exe is not executable in %s", p.versionDir(launcherVersion))
	}
}
