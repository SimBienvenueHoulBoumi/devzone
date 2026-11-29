package versions

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// sedEscaped is the character set escaped by escape_sed in versions.sh. The
// shell removed the $() part of its sed class before sed saw it, so $, ( and )
// are deliberately not escaped here either.
const sedEscaped = `\[]\\.+?{}|*^`

// EscapeSed escapes a literal package name for the sed pattern used by the
// shell script. It reproduces escape_sed, including its three unescaped
// characters, so the same names lead to the same rewrites.
func EscapeSed(value string) string {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		if strings.IndexByte(sedEscaped, value[i]) >= 0 {
			out.WriteByte('\\')
		}
		out.WriteByte(value[i])
	}
	return out.String()
}

// ApplyPinned replaces the version of package in file and nothing else. It
// keeps every other byte, including comments, line endings and a missing
// final newline. A package that is not pinned is an error and file is intact.
func ApplyPinned(file, pkg, version string) error {
	if !validVersion(version) {
		name := version
		if name == "" {
			name = "(none)"
		}
		return fmt.Errorf("versions: invalid version: %s", name)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	pattern, err := rewritePattern(file, pkg)
	if err != nil {
		return err
	}
	next := replaceLine(string(data), pattern, version)
	if next == string(data) {
		return nil
	}
	info, err := os.Stat(file)
	if err != nil {
		return fmt.Errorf("stat %s: %w", file, err)
	}
	return replaceFile(file, []byte(next), info.Mode(), os.Rename)
}

// rewritePattern builds the whole-line expression for a pinned package, after
// checking that the package is pinned in this file. The two expressions are
// the sed expressions used by apply for versions.env and the devzone lines.
func rewritePattern(file, pkg string) (*regexp.Regexp, error) {
	if pkg == "repowarden" {
		if !hasEnvPin(file) {
			return nil, fmt.Errorf("versions: unknown package: %s", pkg)
		}
		return regexp.Compile(`^(REPOWARDEN_VERSION=)([^[:space:]]+)$`)
	}
	pins, err := Pinned(file)
	if err != nil {
		return nil, err
	}
	for _, pin := range pins {
		if pin.Package == pkg {
			return regexp.Compile(`^(IA_[A-Z0-9_]+=` + EscapeSed(pkg) + `@)([^[:space:]]+)$`)
		}
	}
	return nil, fmt.Errorf("versions: unknown package: %s", pkg)
}

// hasEnvPin reports whether file holds a REPOWARDEN_VERSION assignment, as the
// grep guard of apply did before its sed rewrite.
func hasEnvPin(file string) bool {
	data, err := os.ReadFile(file)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "REPOWARDEN_VERSION=") {
			return true
		}
	}
	return false
}

// replaceLine replaces the pinned version on every matching line by version,
// leaving the prefix captured by the shell rewrite in place.
func replaceLine(data string, pattern *regexp.Regexp, version string) string {
	lines := strings.Split(data, "\n")
	for i, line := range lines {
		match := pattern.FindStringSubmatchIndex(line)
		if match == nil {
			continue
		}
		lines[i] = line[:match[3]] + version
	}
	return strings.Join(lines, "\n")
}

// validVersion accepts exactly the characters allowed by the shell version
// guard: digits, ASCII letters, dot, plus and hyphen.
func validVersion(version string) bool {
	if version == "" {
		return false
	}
	for i := 0; i < len(version); i++ {
		c := version[i]
		switch {
		case c >= '0' && c <= '9', c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z':
		case c == '.' || c == '+' || c == '-':
		default:
			return false
		}
	}
	return true
}

// renameFunc is the operation that installs a temporary file at its final
// path. Tests replace it to check that a late failure leaves no temporary file.
type renameFunc func(old, new string) error

// replaceFile computes the new content before replacing path: it writes a
// temporary file in the same folder, sets the original permissions and then
// renames it. The temporary file is removed on every error path.
func replaceFile(path string, data []byte, mode os.FileMode, rename renameFunc) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(mode.Perm()); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return rename(name, path)
}
