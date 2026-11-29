package versions

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// toolVersionVars mirrors the case table of tool_version_var in tools-image.sh.
var toolVersionVars = map[string]string{
	"go":         "GO_VERSION",
	"k9s":        "K9S_VERSION",
	"actionlint": "ACTIONLINT_VERSION",
	"gitleaks":   "GITLEAKS_VERSION",
	"kind":       "KIND_VERSION",
}

// goSHAVars holds the two distinct Go checksum variables.
var goSHAVars = map[string]string{
	"arm64": "GO_SHA256_ARM64",
	"amd64": "GO_SHA256_AMD64",
}

// sharedSHAVars holds the single checksum variable used by both architectures
// of these tools.
var sharedSHAVars = map[string]string{
	"k9s":        "k9s_sha",
	"actionlint": "al_sha",
	"gitleaks":   "gl_sha",
	"kind":       "kind_sha",
}

// ToolKnown reports whether tool is one of the pinned image tools.
func ToolKnown(tool string) bool {
	_, ok := toolVersionVars[tool]
	return ok
}

// ToolVersionVar returns the image definition file ARG variable holding the version of
// tool, or an error when tool is not a pinned image tool.
func ToolVersionVar(tool string) (string, error) {
	variable, ok := toolVersionVars[tool]
	if !ok {
		return "", fmt.Errorf("versions: unknown tool: %s", tool)
	}
	return variable, nil
}

// ToolSHAVar returns the image definition file variable holding the sha256 of tool for
// arm64 or amd64, as selected by tool_sha_var.
func ToolSHAVar(tool, arch string) (string, error) {
	if !ToolKnown(tool) {
		return "", fmt.Errorf("versions: unknown tool: %s", tool)
	}
	if tool == "go" {
		variable, ok := goSHAVars[arch]
		if !ok {
			return "", fmt.Errorf("versions: unsupported architecture: %s", arch)
		}
		return variable, nil
	}
	variable, ok := sharedSHAVars[tool]
	if !ok {
		return "", fmt.Errorf("versions: unknown tool: %s", tool)
	}
	if arch != "arm64" && arch != "amd64" {
		return "", fmt.Errorf("versions: unsupported architecture: %s", arch)
	}
	return variable, nil
}

// ToolSHAOccurrence returns the line occurrence to read for tool and arch. A
// shared checksum name puts amd64 on the second line, as in the shell helper.
func ToolSHAOccurrence(tool, arch string) (int, error) {
	arm, err := ToolSHAVar(tool, "arm64")
	if err != nil {
		return 0, err
	}
	other, err := ToolSHAVar(tool, arch)
	if err != nil {
		return 0, err
	}
	if arch == "amd64" && arm == other {
		return 2, nil
	}
	return 1, nil
}

// ToolPinned reads the version pinned for tool in the ARG line of file. A
// missing or duplicated ARG line is an error rather than a guessed version.
func ToolPinned(file, tool string) (string, error) {
	variable, err := ToolVersionVar(tool)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", file, err)
	}
	pattern := regexp.MustCompile(`^ARG ` + regexp.QuoteMeta(variable) + `=([^[:space:]]+)$`)
	var found []string
	for _, line := range strings.Split(string(data), "\n") {
		if match := pattern.FindStringSubmatch(line); match != nil {
			found = append(found, match[1])
		}
	}
	if len(found) == 0 {
		return "", fmt.Errorf("versions: no pinned version of %s in %s", tool, file)
	}
	if len(found) > 1 {
		return "", fmt.Errorf("versions: %s: expected one ARG line, found %d", variable, len(found))
	}
	return found[0], nil
}

// ToolSHA reads the checksum of tool for one architecture from file, choosing
// the arm64 or amd64 occurrence of its variable as the shell helper did.
func ToolSHA(file, tool, arch string) (string, error) {
	variable, err := ToolSHAVar(tool, arch)
	if err != nil {
		return "", err
	}
	occurrence, err := ToolSHAOccurrence(tool, arch)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", file, err)
	}
	pattern := regexp.MustCompile(`(?:^|[^A-Za-z0-9_])(` + regexp.QuoteMeta(variable) + `)=([0-9a-f]{64})(?:[^0-9a-f]|$)`)
	var found []string
	for _, line := range strings.Split(string(data), "\n") {
		if match := pattern.FindStringSubmatch(line); match != nil {
			found = append(found, match[2])
		}
	}
	if occurrence > len(found) {
		return "", fmt.Errorf("versions: %s: sha256 line not found in %s", variable, file)
	}
	return found[occurrence-1], nil
}

// ToolSHAs reads both checksums of tool from file, returning the arm64 value
// first and the amd64 value second.
func ToolSHAs(file, tool string) (arm64, amd64 string, err error) {
	arm64, err = ToolSHA(file, tool, "arm64")
	if err != nil {
		return "", "", err
	}
	amd64, err = ToolSHA(file, tool, "amd64")
	if err != nil {
		return "", "", err
	}
	return arm64, amd64, nil
}
