package command

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// launcherVersion is the package version of the rebuilt npm package, as the
// bats setup wrote it into package.json.
const launcherVersion = "1.2.3"

// launcherBinaryNames lists the fake platform binaries the setup writes into
// bin/, one for each target the launcher may choose.
var launcherBinaryNames = []string{
	"devzone-linux-amd64",
	"devzone-linux-arm64",
	"devzone-darwin-amd64",
	"devzone-darwin-arm64",
	"devzone-windows-amd64.exe",
	"devzone-windows-arm64.exe",
}

// launcherFakeUname is the fake uname script: FAKE_OS and FAKE_ARCH answer -s
// and -m so a case can choose the platform without touching the host.
const launcherFakeUname = `#!/bin/sh
case "$1" in
    -s) echo "$FAKE_OS" ;;
    -m) echo "$FAKE_ARCH" ;;
    *) echo "$FAKE_OS" ;;
esac
`

// launcherFakeNode is the fake node script: it prints the version field of the
// package.json given as its last argument, so the package stays hermetic and a
// case can rewrite the version without a real Node runtime.
const launcherFakeNode = `#!/bin/sh
for last in "$@"; do :; done
sed -n 's/.*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$last"
`

// launcherPackage is the disposable npm package of one ported case: the
// launcher, its package.json, the fake binaries and the fake tools.
type launcherPackage struct {
	t       *testing.T
	root    string
	pkg     string
	fakebin string
	cache   string
}

// newLauncherPackage rebuilds the package of the bats setup in a temporary
// folder, with a fake uname, a fake node, the six platform binaries and their
// SHA256SUMS.
func newLauncherPackage(t *testing.T) *launcherPackage {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("launcher tests require bash: skip on Windows")
	}
	root := t.TempDir()
	p := &launcherPackage{
		t:       t,
		root:    root,
		pkg:     filepath.Join(root, "pkg"),
		fakebin: filepath.Join(root, "fakebin"),
		cache:   filepath.Join(root, "cache"),
	}
	launcherDir := scripttest.MakeDir(t, filepath.Join(p.pkg, "lib", "manage"))
	scripttest.MakeDir(t, filepath.Join(p.pkg, "bin"))
	scripttest.MakeDir(t, p.fakebin)
	scripttest.MakeDir(t, filepath.Join(root, "home"))
	scripttest.MakeDir(t, filepath.Join(root, "tmp"))
	source := scripttest.Read(t, filepath.Join(scripttest.Root(t), "manage", "devzone"))
	scripttest.Write(t, filepath.Join(launcherDir, "devzone"), source)
	p.setVersion(launcherVersion)
	scripttest.WriteExec(t, filepath.Join(p.fakebin, "uname"), launcherFakeUname)
	scripttest.WriteExec(t, filepath.Join(p.fakebin, "node"), launcherFakeNode)
	for _, name := range launcherBinaryNames {
		scripttest.Write(t, filepath.Join(p.pkg, "bin", name), launcherFakeBinary(name))
	}
	p.writeSums()
	return p
}

// launcherPath returns the path of the launcher copied into the package.
func (p *launcherPackage) launcherPath() string {
	return filepath.Join(p.pkg, "lib", "manage", "devzone")
}

// launcherFakeBinary returns the body of a fake platform binary: it prints the
// binary name, its arguments and the bash entry point the launcher exported.
func launcherFakeBinary(name string) string {
	return fmt.Sprintf("#!/bin/sh\necho \"go-binary %s args:$* entry:$DEVZONE_BASH_ENTRY\"\n", name)
}

// setVersion rewrites package.json with the given version, as a case that moves
// to another package version does.
func (p *launcherPackage) setVersion(version string) {
	scripttest.Write(p.t, filepath.Join(p.pkg, "package.json"),
		fmt.Sprintf("{\"name\":\"devzone\",\"version\":\"%s\"}\n", version))
}

// versionDir returns the cache folder of one version, under the temporary
// cache root, exactly as the launcher computes it.
func (p *launcherPackage) versionDir(version string) string {
	return filepath.Join(p.cache, "devzone", "bin", version)
}

// cacheDir returns the cache root the launcher checks before creating it.
func (p *launcherPackage) cacheDir() string {
	return filepath.Join(p.cache, "devzone", "bin")
}

// writeSums rewrites bin/SHA256SUMS with the SHA-256 of every devzone-* file,
// like the bats write_sums helper.
func (p *launcherPackage) writeSums() {
	t := p.t
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(p.pkg, "bin"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "devzone-") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	var b strings.Builder
	for _, name := range names {
		path := filepath.Join(p.pkg, "bin", name)
		b.WriteString(launcherFileSHA256(t, path))
		b.WriteString("  ")
		b.WriteString(name)
		b.WriteString("\n")
	}
	scripttest.Write(t, filepath.Join(p.pkg, "bin", "SHA256SUMS"), b.String())
}

// launcherFileSHA256 returns the SHA-256 of a file in lowercase hexadecimal, as
// go_sha256 computes it in the launcher.
func launcherFileSHA256(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// env returns the filtered environment of a launch: temporary HOME, cache and
// tools first on PATH, the platform for the fake uname and the case overrides.
func (p *launcherPackage) env(osName, arch string, extra ...string) []string {
	vars := map[string]string{
		"PATH":           p.fakebin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME":           filepath.Join(p.root, "home"),
		"XDG_CACHE_HOME": p.cache,
		"TMPDIR":         filepath.Join(p.root, "tmp"),
		"FAKE_OS":        osName,
		"FAKE_ARCH":      arch,
	}
	for _, pair := range extra {
		name, value, _ := strings.Cut(pair, "=")
		vars[name] = value
	}
	out := make([]string, 0, len(os.Environ())+len(vars))
	for _, entry := range os.Environ() {
		name, _, ok := strings.Cut(entry, "=")
		if !ok || strings.HasPrefix(name, "DEVZONE_") {
			continue
		}
		if _, replaced := vars[name]; replaced {
			continue
		}
		out = append(out, entry)
	}
	for name, value := range vars {
		out = append(out, name+"="+value)
	}
	return out
}

// launch runs the package launcher as the given platform, as the bats launch
// helper did with FAKE_OS and FAKE_ARCH.
func (p *launcherPackage) launch(t *testing.T, osName, arch string, extra []string, args ...string) scripttest.Result {
	t.Helper()
	command := append([]string{p.launcherPath()}, args...)
	return scripttest.Bash(t, p.root, p.env(osName, arch, extra...), "", command...)
}

// launchWithin runs the launcher under a timeout so a regression that loops
// fails the case instead of hanging the suite; without timeout it still runs.
func (p *launcherPackage) launchWithin(t *testing.T, seconds int, osName, arch string, extra []string, args ...string) scripttest.Result {
	t.Helper()
	env := p.env(osName, arch, extra...)
	timeout, err := exec.LookPath("timeout")
	if err != nil {
		return p.launch(t, osName, arch, extra, args...)
	}
	command := append([]string{strconv.Itoa(seconds), "bash", p.launcherPath()}, args...)
	return scripttest.Run(t, p.root, env, "", timeout, command...)
}

// launcherCachedBin returns the name of the binary the launcher stores in its
// cache: "devzone.exe" on Windows (uname returns MINGW), "devzone" elsewhere.
func launcherCachedBin() string {
	if runtime.GOOS == "windows" {
		return "devzone.exe"
	}
	return "devzone"
}
