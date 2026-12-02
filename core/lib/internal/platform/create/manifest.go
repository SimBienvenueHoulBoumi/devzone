package create

import (
	"crypto/sha256"
	"encoding/hex"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// writeManifest writes .devzone/state/version in folder: `version <version>`, then
// one `<sha256>  <relative path>` per package file, sorted, as write_manifest
// the former devzone-manifest.sh did; the checksums are of the copied files in folder.
func writeManifest(pkg, folder, version string) error {
	var b strings.Builder
	b.WriteString("version ")
	b.WriteString(version)
	b.WriteByte('\n')
	for _, rel := range relativeInstalledFiles(folder) {
		sum, err := checksum(filepath.Join(folder, filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		b.WriteString(sum)
		b.WriteString("  ")
		b.WriteString(rel)
		b.WriteByte('\n')
	}
	if err := os.MkdirAll(filepath.Dir(config.Version(folder)), 0o755); err != nil {
		return err
	}
	return os.WriteFile(config.Version(folder), []byte(b.String()), 0o644)
}

// relativePackageFiles lists the package files relative to their install
// location in a devzone, sorted in C order:
//   - PackageItems are installed at the devzone root; their rel is base/file.
//   - Core items (lib/manage/scripts, package.json) are installed under core/;
//     their rel is core/base/file regardless of whether found in pkg/core/base
//     or the fallback pkg/base.
func relativePackageFiles(pkg string) []string {
	pkgAbs, _ := filepath.Abs(pkg)
	pkgDir := filepath.Dir(pkgAbs)
	var rels []string

	// PackageItems: copied to target root
	for _, base := range PackageItems {
		root := pkgAbs
		if _, err := os.Stat(filepath.Join(pkgAbs, base)); err != nil {
			if _, err2 := os.Stat(filepath.Join(pkgDir, base)); err2 == nil {
				root = pkgDir
			}
		}
		for _, f := range filesUnder(filepath.Join(root, base)) {
			rel, err := filepath.Rel(root, f)
			if err != nil {
				continue
			}
			rels = append(rels, filepath.ToSlash(rel))
		}
	}

	// Core items: always installed at target/core/base regardless of source
	for _, base := range []string{"lib/manage/scripts", "package.json"} {
		src := filepath.Join(pkgAbs, "core", base)
		if _, err := os.Stat(src); err != nil {
			src = filepath.Join(pkgAbs, base)
			if _, err2 := os.Stat(src); err2 != nil {
				continue
			}
		}
		for _, f := range filesUnder(src) {
			rel, err := filepath.Rel(src, f)
			if err != nil {
				continue
			}
			rels = append(rels, filepath.ToSlash(filepath.Join("core", base, rel)))
		}
	}

	sort.Strings(rels)
	return rels
}

// filesUnder lists every regular file at or under root; a plain file counts
// itself, a missing path lists nothing.
func filesUnder(root string) []string {
	var files []string
	info, err := os.Stat(root)
	if err != nil {
		return nil
	}
	if !info.IsDir() {
		return []string{root}
	}
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() && d.Type().IsRegular() {
			files = append(files, path)
		}
		return nil
	})
	return files
}

// checksum returns the SHA-256 hex digest of a file, as the node checksum in
// the former devzone-manifest.sh did.
func checksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// completeGitignore adds the missing GitignoreLines to the .gitignore of
// folder, never removing anything.
func completeGitignore(folder string) error {
	path := filepath.Join(folder, ".gitignore")
	data, _ := os.ReadFile(path)
	present := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n") {
		present[line] = true
	}
	var add strings.Builder
	for _, line := range GitignoreLines {
		if !present[line] {
			add.WriteString(line)
			add.WriteByte('\n')
		}
	}
	if add.Len() == 0 {
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = f.WriteString(add.String())
	return err
}

// relativeInstalledFiles lists the files actually installed in folder
// (what copyPackage put there), sorted in C order. This avoids a mismatch
// between source enumeration and target content that causes false "file not
// found" errors when writeManifest checksums them.
func relativeInstalledFiles(folder string) []string {
	var rels []string
	for _, base := range PackageItems {
		for _, f := range filesUnder(filepath.Join(folder, base)) {
			rel, err := filepath.Rel(folder, f)
			if err != nil {
				continue
			}
			rels = append(rels, filepath.ToSlash(rel))
		}
	}
	for _, base := range []string{"lib/manage/scripts", "package.json"} {
		src := filepath.Join(folder, "core", base)
		for _, f := range filesUnder(src) {
			rel, err := filepath.Rel(folder, f)
			if err != nil {
				continue
			}
			rels = append(rels, filepath.ToSlash(rel))
		}
	}
	sort.Strings(rels)
	return rels
}
