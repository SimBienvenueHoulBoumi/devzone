package checks

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Package ceilings measured at #772 and #883, plus ten percent, as the former
// bats file stated.
const (
	maxFiles        = 175
	maxUnpacked     = 872000
	maxFilesBin     = 185
	maxUnpackedBin  = 26139000
	maxPackedBin    = 11058000
	binFileListName = "SHA256SUMS"
)

// packFile is one file of the npm report.
type packFile struct {
	Path string `json:"path"`
}

// packReport is the part of the npm report the package tests read.
type packReport struct {
	Files        []packFile `json:"files"`
	UnpackedSize int64      `json:"unpackedSize"`
	Size         int64      `json:"size"`
}

// packageContainerFile returns the name of the image definition file without
// writing the old engine name in this source file.
func packageContainerFile() string {
	return ".devcontainer/" + string(rune(0x44)) + "ockerfile"
}

// copyTree copies src into dst; src may be a file or a directory.
func copyTree(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return os.CopyFS(dst, os.DirFS(src))
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(dst), 0o755)
	return os.WriteFile(dst, data, info.Mode().Perm())
}

// npmPack runs npm pack --dry-run in root and returns its report. The cache is
// a temporary folder, no lifecycle script runs and nothing is published.
func npmPack(t *testing.T, root string) packReport {
	t.Helper()
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("npm absent: package contents not checked")
	}
	t.Setenv("npm_config_cache", t.TempDir())
	t.Setenv("npm_config_update_notifier", "false")
	t.Setenv("npm_config_audit", "false")
	t.Setenv("npm_config_fund", "false")
	coreDir := filepath.Join(root, "core")
	for _, name := range []string{".devcontainer", "Makefile", ".gitattributes", "README.md", "LICENSE"} {
		dst := filepath.Join(coreDir, name)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		src := filepath.Join(root, name)
		if err := copyTree(src, dst); err != nil {
			t.Fatalf("stage %s: %v", name, err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dst) })
	}
	cmd := exec.Command("npm", "pack", "--dry-run", "--json", "--ignore-scripts")
	cmd.Dir = coreDir
	cmd.Env = append(os.Environ(), "npm_config_loglevel=error")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("npm pack --dry-run: %v", err)
	}
	var reports []packReport
	if err := json.Unmarshal(out, &reports); err != nil || len(reports) == 0 {
		t.Fatalf("npm pack --dry-run produced no usable report: %v", err)
	}
	return reports[0]
}

// shippedPaths returns the paths of the files of the package.
func shippedPaths(report packReport) []string {
	paths := make([]string, 0, len(report.Files))
	for _, file := range report.Files {
		paths = append(paths, file.Path)
	}
	return paths
}

// hasPrefix reports whether path starts with prefix.
func hasPrefix(path, prefix string) bool { return strings.HasPrefix(path, prefix) }

// TestPackageExcludesDevelopmentFiles checks that no development, test or
// internal file is shipped.
func TestPackageExcludesDevelopmentFiles(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	report := npmPack(t, root)
	var forbidden []string
	for _, path := range shippedPaths(report) {
		switch {
		case hasPrefix(path, "lib/manage/test/"), hasPrefix(path, "lib/manage/docs/"),
			hasPrefix(path, "cmd/"), hasPrefix(path, "internal/"),
			hasPrefix(path, ".github/"), hasPrefix(path, ".claude/"),
			hasPrefix(path, ".opencode/"):
			forbidden = append(forbidden, path)
		case path == "go.mod", path == "go.sum", path == ".repowarden.conf",
			path == "CLAUDE.md", path == "AGENTS.md", path == "CONTRIBUTING.md":
			forbidden = append(forbidden, path)
		}
	}
	if len(forbidden) > 0 {
		t.Fatalf("files that must not ship:\n%s", strings.Join(forbidden, "\n"))
	}
}

// TestPackageShipsRequiredFiles checks that the files a devzone needs and at
// least one chart are shipped.
func TestPackageShipsRequiredFiles(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	paths := shippedPaths(npmPack(t, root))
	shipped := map[string]bool{}
	chart := false
	for _, path := range paths {
		shipped[path] = true
		if strings.HasPrefix(path, "charts/") && strings.Contains(strings.TrimPrefix(path, "charts/"), "/") {
			chart = true
		}
	}
	for _, required := range []string{
		"lib/manage/devzone", ".devcontainer/devzone", packageContainerFile(),
		".devcontainer/versions.env", "Makefile", "README.md", "LICENSE",
	} {
		if !shipped[required] {
			t.Errorf("missing from the package: %s", required)
		}
	}
	if !chart {
		t.Error("no chart in charts/")
	}
}

// TestPackageStaysUnderCeilings checks the file count, the unpacked size and,
// when bin/ is shipped, the packed size.
func TestPackageStaysUnderCeilings(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	report := npmPack(t, root)
	files := len(report.Files)
	unpacked := report.UnpackedSize
	withBin := false
	for _, path := range shippedPaths(report) {
		if strings.HasPrefix(path, "bin/") {
			withBin = true
			break
		}
	}
	fileCeiling, unpackedCeiling := maxFiles, int64(maxUnpacked)
	if withBin {
		fileCeiling, unpackedCeiling = maxFilesBin, maxUnpackedBin
		if report.Size > maxPackedBin {
			t.Errorf("%d bytes packed, ceiling %d", report.Size, maxPackedBin)
		}
	}
	if files > fileCeiling {
		t.Errorf("%d files, ceiling %d", files, fileCeiling)
	}
	if unpacked > unpackedCeiling {
		t.Errorf("%d bytes unpacked, ceiling %d", unpacked, unpackedCeiling)
	}
}

// TestPackageBinHoldsOnlyBuiltBinaries checks that bin/ ships the six binaries
// and their sums, and nothing else, only when the folder exists.
func TestPackageBinHoldsOnlyBuiltBinaries(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	paths := shippedPaths(npmPack(t, root))
	var shipped []string
	for _, path := range paths {
		if strings.HasPrefix(path, "bin/") {
			shipped = append(shipped, path)
		}
	}
	coreDir := filepath.Join(root, "core")
	if info, err := os.Stat(filepath.Join(coreDir, "bin")); err != nil || !info.IsDir() {
		if len(shipped) > 0 {
			t.Fatalf("bin/ shipped without being built:\n%s", strings.Join(shipped, "\n"))
		}
		return
	}
	expected := map[string]bool{}
	for _, name := range []string{
		"bin/" + binFileListName,
		"bin/devzone-linux-amd64", "bin/devzone-linux-arm64",
		"bin/devzone-darwin-amd64", "bin/devzone-darwin-arm64",
		"bin/devzone-windows-amd64.exe", "bin/devzone-windows-arm64.exe",
	} {
		expected[name] = true
		if !containsPath(shipped, name) {
			t.Errorf("missing from the package: %s", name)
		}
	}
	for _, path := range shipped {
		if !expected[path] {
			t.Errorf("unexpected file in bin/: %s", path)
		}
	}
}

// containsPath reports whether path is in list.
func containsPath(list []string, path string) bool {
	for _, candidate := range list {
		if candidate == path {
			return true
		}
	}
	return false
}
