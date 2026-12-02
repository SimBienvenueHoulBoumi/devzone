//go:build !windows

package checks

import (
	"os"
	"strings"
	"testing"
)

// TestReleaseNpmWaitsForImage checks that the npm job in release.yml
// waits for the image job to succeed (needs contains "image") and that
// the "if" condition does not contain "always()" (which would bypass the wait).
func TestReleaseNpmWaitsForImage(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(root + "/.github/workflows/release.yml")
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(string(data), "\n")

	// Find the npm job block: from "  npm:" to just before the next job
	// (image:, tickets:) or end of file. We scan line by line.
	var needsLine string
	var ifLine string
	inNpm := false
	for _, line := range lines {
		// Check if this line starts the npm job
		if !inNpm && line == "  npm:" {
			inNpm = true
			continue
		}

		if !inNpm {
			continue
		}

		// If we hit another job start (two spaces + lowercase word + colon),
		// the npm block ends. Step lines (if:, uses:, with:, etc.) are not job starts.
		if isAnotherJob(line) {
			break
		}

		// Collect needs and if from within the npm block
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "needs:") {
			needsLine = trimmed
		}
		if strings.HasPrefix(trimmed, "if:") {
			ifLine = trimmed
		}
	}

	// Validate needs contains "image"
	if needsLine == "" {
		t.Fatal("could not find needs: line in npm job block")
	}
	needsTrimmed := strings.TrimSpace(needsLine)
	if !containsImage(needsTrimmed) {
		t.Errorf("npm job needs %q does not contain 'image'; must wait for image job", needsTrimmed)
	}

	// Validate if does not contain "always()"
	if ifLine != "" {
		if strings.Contains(ifLine, "always()") {
			t.Errorf("npm job if %q contains 'always()' which would bypass the image wait", ifLine)
		}
	}
}

// isAnotherJob reports whether line is a job definition that should end the npm block.
// A job definition starts with two spaces, a lowercase word, and a colon,
// but is NOT a step keyword (if, uses, with, run, env, name, on).
// This excludes lines like "  if:", "  uses:", "  with:", "  run:", etc.
func isAnotherJob(line string) bool {
	// Must start with exactly two spaces
	if len(line) < 3 || line[0] != ' ' || line[1] != ' ' {
		return false
	}
	rest := line[2:]
	colonIdx := strings.Index(rest, ":")
	if colonIdx < 0 {
		return false
	}
	jobName := strings.TrimSpace(rest[:colonIdx])
	if jobName == "" {
		return false
	}
	// These are step keywords, not job definitions
	stepKeywords := map[string]bool{
		"if": true, "uses": true, "with": true, "run": true,
		"env": true, "name": true, "on": true,
		"needs": true,
	}
	if stepKeywords[jobName] {
		return false
	}
	// Job names should be lowercase only
	for _, c := range jobName {
		if c < 'a' || c > 'z' {
			return false
		}
	}
	// Reasonable job name length
	if len(jobName) < 2 || len(jobName) > 30 {
		return false
	}
	return true
}

// containsImage reports whether the needs string references the "image" job.
// Accepts "needs: image", "needs: [release, image]", "needs: [image, release]", etc.
func containsImage(needs string) bool {
	if strings.Contains(needs, "image") {
		return true
	}
	return false
}
