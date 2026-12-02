package command

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestLauncherGoBatsReusesCache ports the bats case where a second launch at the
// same version keeps the cached copy, including a line appended to it.
func TestLauncherGoBatsReusesCache(t *testing.T) {
	p := newLauncherPackage(t)
	if res := p.launch(t, "Linux", "x86_64", nil, "--version"); res.Code != 0 {
		t.Fatalf("first launch: code=%d output=%q", res.Code, res.Output())
	}
	cached := filepath.Join(p.versionDir(launcherVersion), launcherCachedBin())
	launcherAppend(t, cached, "echo cached-copy-kept\n")
	res := p.launch(t, "Linux", "x86_64", nil, "--version")
	if res.Code != 0 {
		t.Fatalf("second launch: code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "cached-copy-kept") {
		t.Fatalf("output=%q does not come from the reused copy", res.Output())
	}
}

// TestLauncherGoBatsReplacesStaleCopy ports the bats case where the cached
// checksum no longer matches the package, so the copy is replaced.
func TestLauncherGoBatsReplacesStaleCopy(t *testing.T) {
	p := newLauncherPackage(t)
	if res := p.launch(t, "Linux", "x86_64", nil, "--version"); res.Code != 0 {
		t.Fatalf("first launch: code=%d output=%q", res.Code, res.Output())
	}
	cached := filepath.Join(p.versionDir(launcherVersion), launcherCachedBin())
	launcherAppend(t, cached, "echo stale\n")
	scripttest.Write(t, cached+".sha256", "other\n")
	res := p.launch(t, "Linux", "x86_64", nil, "--version")
	if strings.Contains(res.Output(), "stale") {
		t.Fatalf("stale copy was reused: %q", res.Output())
	}
	got := strings.TrimSpace(scripttest.Read(t, cached+".sha256"))
	want := launcherFileSHA256(t, filepath.Join(p.pkg, "bin", "devzone-linux-amd64"))
	if got != want {
		t.Fatalf("cache sum=%q want=%q", got, want)
	}
}

// TestLauncherGoBatsAnotherVersionFolder ports the bats case where a new package
// version gets its own cache folder without removing the previous one.
func TestLauncherGoBatsAnotherVersionFolder(t *testing.T) {
	p := newLauncherPackage(t)
	if res := p.launch(t, "Linux", "x86_64", nil, "--version"); res.Code != 0 {
		t.Fatalf("first launch: code=%d output=%q", res.Code, res.Output())
	}
	p.setVersion("1.2.4")
	if res := p.launch(t, "Linux", "x86_64", nil, "--version"); res.Code != 0 {
		t.Fatalf("second launch: code=%d output=%q", res.Code, res.Output())
	}
	for _, version := range []string{"1.2.3", "1.2.4"} {
		if !launcherExecutable(filepath.Join(p.versionDir(version), launcherCachedBin())) {
			t.Fatalf("version %s has no executable copy", version)
		}
	}
}
