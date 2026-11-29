package versions

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// ApplyTool replaces the version and both sha256 fingerprints of tool in
// the image definition at path with version, changing nothing else. It refuses an invalid
// version, an unknown or unpinned tool, and a major version change unless major
// is true. Both archives are fetched and checked before the file is written.
//
// The version guard is stricter than the shell one: the shell also accepts
// letters, plus and hyphen, while this port accepts only digits and dots. A
// test version such as "1.2.3-rc1" is therefore refused on purpose.
func ApplyTool(ctx context.Context, up Upstream, hasher Hasher, path, tool, version string, major bool) error {
	if !validUpstreamVersion(version) {
		name := version
		if name == "" {
			name = "(none)"
		}
		return fmt.Errorf("versions: invalid version: %s", name)
	}
	if !ToolKnown(tool) {
		return fmt.Errorf("versions: unknown tool: %s", tool)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	lines := strings.Split(string(data), "\n")
	versionLine, pinned, err := toolVersionLine(lines, path, tool)
	if err != nil {
		return err
	}
	if MajorOf(version) != MajorOf(pinned) && !major {
		return fmt.Errorf("versions: %s %s is a major version (pinned %s): refused without --major", tool, version, pinned)
	}
	shas, err := archiveSHAs(ctx, up, hasher, tool, version)
	if err != nil {
		return err
	}
	versionVar, err := ToolVersionVar(tool)
	if err != nil {
		return err
	}
	armVar, err := ToolSHAVar(tool, "arm64")
	if err != nil {
		return err
	}
	amdVar, err := ToolSHAVar(tool, "amd64")
	if err != nil {
		return err
	}
	armOcc, err := ToolSHAOccurrence(tool, "arm64")
	if err != nil {
		return err
	}
	amdOcc, err := ToolSHAOccurrence(tool, "amd64")
	if err != nil {
		return err
	}
	armLine, err := shaLineIndex(lines, path, armVar, armOcc)
	if err != nil {
		return err
	}
	amdLine, err := shaLineIndex(lines, path, amdVar, amdOcc)
	if err != nil {
		return err
	}
	lines[versionLine] = versionArgLine(lines[versionLine], versionVar, version)
	lines[armLine] = replaceSHAValue(lines[armLine], armVar, shas["arm64"])
	lines[amdLine] = replaceSHAValue(lines[amdLine], amdVar, shas["amd64"])
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	return replaceFile(path, []byte(strings.Join(lines, "\n")), info.Mode(), os.Rename)
}

// toolVersionLine returns the index and pinned value of the single "ARG
// <variable>=" line of tool. Zero or several such lines are an error, so a
// malformed image definition is never rewritten.
func toolVersionLine(lines []string, file, tool string) (int, string, error) {
	variable, err := ToolVersionVar(tool)
	if err != nil {
		return 0, "", err
	}
	prefix := "ARG " + variable + "="
	index := -1
	count := 0
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			index = i
			count++
		}
	}
	if count != 1 {
		return 0, "", fmt.Errorf("versions: %s: expected one ARG line, found %d", variable, count)
	}
	pinned := strings.TrimSpace(strings.TrimPrefix(lines[index], prefix))
	if pinned == "" || strings.ContainsAny(pinned, " \t") {
		return 0, "", fmt.Errorf("versions: no pinned version of %s in %s", tool, file)
	}
	return index, pinned, nil
}

// versionArgLine rebuilds the version ARG line with version, keeping a carriage
// return so a CRLF file stays byte-for-byte identical outside the value.
func versionArgLine(line, variable, version string) string {
	suffix := ""
	if strings.HasSuffix(line, "\r") {
		suffix = "\r"
	}
	return "ARG " + variable + "=" + version + suffix
}

// archiveSHAs downloads the amd64 then the arm64 archive and returns their
// sha256 by architecture. For Go it also checks each digest against the value
// go.dev publishes, refusing a missing or different official digest. The other
// tools have no official digest in the shell script, so their computed digest
// is the only value available: this known limit is not guessed around.
func archiveSHAs(ctx context.Context, up Upstream, hasher Hasher, tool, version string) (map[string]string, error) {
	shas := make(map[string]string, 2)
	for _, arch := range []string{"amd64", "arm64"} {
		url, err := ToolArchiveURL(tool, version, arch)
		if err != nil {
			return nil, err
		}
		sha, err := hasher.SHA256(ctx, url)
		if err != nil {
			return nil, fmt.Errorf("versions: archive not found: %s: %w", url, err)
		}
		if tool == "go" {
			official, err := GoOfficialSHA(ctx, up, version, arch)
			if err != nil {
				return nil, err
			}
			if official == "" {
				return nil, fmt.Errorf("versions: no official sha256 for %s on go.dev", url)
			}
			if official != sha {
				return nil, fmt.Errorf("versions: sha256 of %s (%s) differs from the official one (%s)", url, sha, official)
			}
		}
		shas[arch] = sha
	}
	return shas, nil
}

// shaLineIndex returns the index of the occurrence-th line naming variable with
// a 64-character hexadecimal sha256. A missing line is an error rather than a
// silent partial rewrite.
func shaLineIndex(lines []string, file, variable string, occurrence int) (int, error) {
	pattern := regexp.MustCompile(`(?:^|[^A-Za-z0-9_])` + regexp.QuoteMeta(variable) + `=[0-9a-f]{64}(?:[^0-9a-f]|$)`)
	found := 0
	for i, line := range lines {
		if !pattern.MatchString(line) {
			continue
		}
		found++
		if found == occurrence {
			return i, nil
		}
	}
	return 0, fmt.Errorf("versions: %s: sha256 line not found in %s", variable, file)
}

// replaceSHAValue replaces the first sha256 value of variable on line with hex,
// leaving every other byte of the line in place.
func replaceSHAValue(line, variable, hex string) string {
	pattern := regexp.MustCompile(`(^|[^A-Za-z0-9_])` + regexp.QuoteMeta(variable) + `=([0-9a-f]{64})([^0-9a-f]|$)`)
	loc := pattern.FindStringSubmatchIndex(line)
	if loc == nil {
		return line
	}
	return line[:loc[4]] + hex + line[loc[5]:]
}
