package create

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestWriteManifest checks .devzone/state/version: `version`, then `<sha256>  <rel>`
// per package file, sorted, checksums of the copied files in the folder; the
// package command is not a package item and is never listed.
func TestWriteManifest(t *testing.T) {
	pkg := fakePackage(t)
	if err := os.MkdirAll(filepath.Join(pkg, "manage"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, "manage", "devzone")), 0o755)
	if err := os.WriteFile(filepath.Join(pkg, "manage", "devzone"), []byte("#!/usr/bin/env bash\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	_ = config.EnsureDirs(folder)
	// copy first so checksums are of the copied files
	if err := copyPackage(pkg, folder); err != nil {
		t.Fatal(err)
	}
	if err := writeManifest(pkg, folder, "9.9.9"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(config.Version(folder))
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if lines[0] != "version 9.9.9" {
		t.Fatalf("first line %q", lines[0])
	}
	var rels []string
	for _, line := range lines[1:] {
		parts := strings.SplitN(line, "  ", 2)
		if len(parts) != 2 {
			t.Fatalf("line %q", line)
		}
		body, err := os.ReadFile(filepath.Join(folder, filepath.FromSlash(parts[1])))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(body)
		if hex.EncodeToString(sum[:]) != parts[0] {
			t.Fatalf("checksum mismatch on %s", parts[1])
		}
		rels = append(rels, parts[1])
	}
	if !sortedCopy(rels) {
		t.Fatalf("not sorted: %v", rels)
	}
	for _, want := range []string{"Makefile", "README.md", "LICENSE", ".gitattributes",
		".devcontainer/devzone", "core/lib/manage/scripts/uninstall.sh"} {
		if !strings.Contains(string(data), "  "+want+"\n") {
			t.Fatalf("%s not listed:\n%s", want, data)
		}
	}
	if strings.Contains(string(data), "  manage/devzone\n") {
		t.Fatalf("manage/devzone listed:\n%s", data)
	}
}

// sortedCopy tells whether s is sorted in C order.
func sortedCopy(s []string) bool {
	for i := 1; i < len(s); i++ {
		if s[i-1] > s[i] {
			return false
		}
	}
	return true
}

// TestCopyPackage checks a recursive copy of the package items, permissions
// kept, into target.
func TestCopyPackage(t *testing.T) {
	pkg := fakePackage(t)
	_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, ".devcontainer", "bin", "x")), 0o755)
	if err := os.WriteFile(filepath.Join(pkg, ".devcontainer", "bin", "x"), []byte("x"), 0o755); err != nil {
		_ = os.MkdirAll(filepath.Join(pkg, ".devcontainer", "bin"), 0o755)
		_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, ".devcontainer", "bin", "x")), 0o755)
		if err := os.WriteFile(filepath.Join(pkg, ".devcontainer", "bin", "x"), []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	target := t.TempDir()
	_ = config.EnsureDirs(target)
	if err := copyPackage(pkg, target); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(target, "core", "lib", "manage", "scripts", "uninstall.sh"))
	if err != nil || string(data) != "#!/usr/bin/env bash\n" {
		t.Fatalf("uninstall.sh %q %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(target, "package.json")); err == nil {
		t.Fatal("package.json copied; it is not a package item")
	}
	info, err := os.Stat(filepath.Join(target, ".devcontainer", "bin", "x"))
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Fatalf("executable bit lost: %v %v", info, err)
	}
}
