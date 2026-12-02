package checks

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// utf8VarPattern matches a shell variable name followed by a byte that is not a
// printable ASCII character or a tab, as the former check-utf8-vars.sh did.
var utf8VarPattern = regexp.MustCompile(`\$[A-Za-z_][A-Za-z_0-9]*[^ -~\t]`)

// CheckUtf8Vars checks the tracked shell scripts of root for a variable name
// followed by a non-ASCII byte, and reports the faults with their path and line.
func CheckUtf8Vars(root string) (Report, error) {
	files, err := trackedFiles(root)
	if err != nil {
		return Report{}, err
	}
	report := Report{}
	for _, path := range files {
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return Report{}, fmt.Errorf("read %s: %w", path, err)
		}
		if !isBashScript(path, firstLine(string(data))) {
			continue
		}
		report.Files++
		for number, line := range strings.Split(string(data), "\n") {
			if utf8VarPattern.MatchString(line) {
				report.Faults = append(report.Faults, Fault{Path: path, Line: number + 1, Text: line, Rule: "utf8"})
			}
		}
	}
	return report, nil
}

// firstLine returns the first line of content, without its end of line.
func firstLine(content string) string {
	if index := strings.IndexByte(content, '\n'); index >= 0 {
		return content[:index]
	}
	return content
}

// isBashScript reports whether path is one of the shell scripts the check
// covers: the former extensions, plus any tracked file with a bash shebang.
func isBashScript(path, firstLine string) bool {
	switch path {
	case ".devcontainer/devzone", "lib/manage/devzone":
		return true
	}
	switch strings.TrimPrefix(filepath.Ext(path), ".") {
	case "sh", "bash":
		return true
	}
	return strings.HasPrefix(firstLine, "#!") && strings.Contains(firstLine, "bash")
}
