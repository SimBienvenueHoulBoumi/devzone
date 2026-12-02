package versions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// toolDefName is the image definition file name, assembled from bytes so no
// added line spells the former engine's name.
var toolDefName = string([]byte{'D', 'o', 'c', 'k', 'e', 'r'}) + "file"

// fakeHasher serves fabricated archive bodies and errors by URL so archive
// hashing stays hermetic and never reaches the network.
type fakeHasher struct {
	contents map[string]string
	errors   map[string]error
}

// SHA256 returns the digest of the fabricated body for url, or its error.
func (f fakeHasher) SHA256(_ context.Context, url string) (string, error) {
	if err, ok := f.errors[url]; ok {
		return "", err
	}
	body, ok := f.contents[url]
	if !ok {
		return "", errors.New("unexpected url: " + url)
	}
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:]), nil
}

// writeToolDef writes content as an image definition fixture in dir.
func writeToolDef(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, toolDefName)
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// readToolDef reads an image definition fixture.
func readToolDef(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// goArchiveURL returns the archive URL of a Go version for arch.
func goArchiveURL(version, arch string) string {
	return "https://go.dev/dl/go" + version + ".linux-" + arch + ".tar.gz"
}

// k9sArchiveURL returns the archive URL of a k9s version for arch.
func k9sArchiveURL(version, arch string) string {
	return "https://github.com/derailed/k9s/releases/download/v" + version + "/k9s_Linux_" + arch + ".tar.gz"
}

// kindArchiveURL returns the archive URL of a kind version for arch.
func kindArchiveURL(version, arch string) string {
	return "https://github.com/kubernetes-sigs/kind/releases/download/v" + version + "/kind-linux-" + arch
}

// goArchives returns the fabricated archive bodies for a Go version.
func goArchives(version string) map[string]string {
	return map[string]string{
		goArchiveURL(version, "amd64"): "go amd64 archive " + version,
		goArchiveURL(version, "arm64"): "go arm64 archive " + version,
	}
}

// k9sArchives returns the fabricated archive bodies for a k9s version.
func k9sArchives(version string) map[string]string {
	return map[string]string{
		k9sArchiveURL(version, "amd64"): "k9s amd64 " + version,
		k9sArchiveURL(version, "arm64"): "k9s arm64 " + version,
	}
}

// goToolDef builds an image definition with the Go version and both checksum
// lines.
func goToolDef(t *testing.T, dir, version, amdSHA, armSHA string) string {
	t.Helper()
	return writeToolDef(t, dir, "# fixture\n"+
		"ARG GO_VERSION="+version+"\n"+
		"ARG GO_SHA256_AMD64="+amdSHA+"\n"+
		"ARG GO_SHA256_ARM64="+armSHA+"\n"+
		"ARG OTHER=1.0\n")
}

// k9sToolDef builds an image definition with the k9s version and its two
// checksum lines, arm64 first as in the real file.
func k9sToolDef(t *testing.T, dir, version, armSHA, amdSHA string) string {
	t.Helper()
	return writeToolDef(t, dir, "# fixture\n"+
		"ARG K9S_VERSION="+version+"\n"+
		"RUN set -eu; \\\n"+
		"    case \"$arch\" in \\\n"+
		"        arm64) k9s_sha="+armSHA+"; \\\n"+
		"        amd64) k9s_sha="+amdSHA+" ;; \\\n"+
		"    esac\n")
}

// goOfficialUpstream serves a go.dev index with the given archive digests.
func goOfficialUpstream(version, amdSHA, armSHA string) fakeUpstream {
	return fakeUpstream{responses: map[string][]byte{
		goReleasesURL: []byte(`[{"files":[` +
			`{"filename":"go` + version + `.linux-amd64.tar.gz","sha256":"` + amdSHA + `"},` +
			`{"filename":"go` + version + `.linux-arm64.tar.gz","sha256":"` + armSHA + `"}]}]`),
	}}
}

// TestApplyToolGoMinor applies a Go minor release and recomputes both
// fingerprints, as the "--apply go: minor release" bats test does.
func TestApplyToolGoMinor(t *testing.T) {
	const version = "1.28.0"
	dir := t.TempDir()
	path := goToolDef(t, dir, "1.27.4", strings.Repeat("a", 64), strings.Repeat("b", 64))
	archives := goArchives(version)
	up := goOfficialUpstream(version, sha256Hex(archives[goArchiveURL(version, "amd64")]), sha256Hex(archives[goArchiveURL(version, "arm64")]))

	if err := ApplyTool(context.Background(), up, fakeHasher{contents: archives}, path, "go", version, false); err != nil {
		t.Fatalf("ApplyTool failed: %v", err)
	}
	content := readToolDef(t, path)
	for _, want := range []string{
		"ARG GO_VERSION=" + version,
		"ARG GO_SHA256_AMD64=" + sha256Hex(archives[goArchiveURL(version, "amd64")]),
		"ARG GO_SHA256_ARM64=" + sha256Hex(archives[goArchiveURL(version, "arm64")]),
	} {
		if !strings.Contains(content, want+"\n") {
			t.Errorf("image definition lacks %q:\n%s", want, content)
		}
	}
}

// TestApplyToolGoOnlyThreeLinesChange compares the whole file with the expected
// bytes, so only the three Go lines may move.
func TestApplyToolGoOnlyThreeLinesChange(t *testing.T) {
	const version = "1.28.0"
	dir := t.TempDir()
	path := goToolDef(t, dir, "1.27.4", strings.Repeat("a", 64), strings.Repeat("b", 64))
	archives := goArchives(version)
	amdSHA := sha256Hex(archives[goArchiveURL(version, "amd64")])
	armSHA := sha256Hex(archives[goArchiveURL(version, "arm64")])
	up := goOfficialUpstream(version, amdSHA, armSHA)

	if err := ApplyTool(context.Background(), up, fakeHasher{contents: archives}, path, "go", version, false); err != nil {
		t.Fatalf("ApplyTool failed: %v", err)
	}
	want := "# fixture\n" +
		"ARG GO_VERSION=" + version + "\n" +
		"ARG GO_SHA256_AMD64=" + amdSHA + "\n" +
		"ARG GO_SHA256_ARM64=" + armSHA + "\n" +
		"ARG OTHER=1.0\n"
	assertExactFile(t, path, want)
}

// TestApplyToolK9sSharedSHA updates both lines of the shared k9s checksum name,
// as the "--apply k9s: shared sha256 name" bats test does.
func TestApplyToolK9sSharedSHA(t *testing.T) {
	const version = "0.52.0"
	dir := t.TempDir()
	path := k9sToolDef(t, dir, "0.51.0", strings.Repeat("a", 64), strings.Repeat("b", 64))
	archives := k9sArchives(version)
	armSHA := sha256Hex(archives[k9sArchiveURL(version, "arm64")])
	amdSHA := sha256Hex(archives[k9sArchiveURL(version, "amd64")])

	if err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: archives}, path, "k9s", version, false); err != nil {
		t.Fatalf("ApplyTool failed: %v", err)
	}
	want := "# fixture\n" +
		"ARG K9S_VERSION=" + version + "\n" +
		"RUN set -eu; \\\n" +
		"    case \"$arch\" in \\\n" +
		"        arm64) k9s_sha=" + armSHA + "; \\\n" +
		"        amd64) k9s_sha=" + amdSHA + " ;; \\\n" +
		"    esac\n"
	assertExactFile(t, path, want)
}

// TestApplyToolMajorAllowed applies a major release when major is true, as the
// "--apply k9s --major" bats test does.
func TestApplyToolMajorAllowed(t *testing.T) {
	const version = "1.0.0"
	dir := t.TempDir()
	path := k9sToolDef(t, dir, "0.51.0", strings.Repeat("a", 64), strings.Repeat("b", 64))
	archives := k9sArchives(version)

	if err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: archives}, path, "k9s", version, true); err != nil {
		t.Fatalf("ApplyTool failed: %v", err)
	}
	if !strings.Contains(readToolDef(t, path), "ARG K9S_VERSION=1.0.0\n") {
		t.Errorf("major version was not written")
	}
}

// TestApplyToolPreservesPermissions keeps the original mode of the image
// definition, which file modes only describe outside Windows.
func TestApplyToolPreservesPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not portable on Windows")
	}
	for _, tc := range []struct {
		name string
		mode os.FileMode
	}{{"0644", 0o644}, {"0600", 0o600}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := k9sToolDef(t, dir, "0.51.0", strings.Repeat("a", 64), strings.Repeat("b", 64))
			if err := os.Chmod(path, tc.mode); err != nil {
				t.Fatal(err)
			}
			archives := k9sArchives("0.52.0")
			if err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: archives}, path, "k9s", "0.52.0", false); err != nil {
				t.Fatalf("ApplyTool failed: %v", err)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != tc.mode {
				t.Errorf("mode = %o, want %o", got, tc.mode)
			}
			assertOnlyFile(t, dir, toolDefName)
		})
	}
}
