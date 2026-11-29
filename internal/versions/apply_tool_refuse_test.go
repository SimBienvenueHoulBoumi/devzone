package versions

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// kindDefContent builds an image definition with the kind version and its two
// checksum lines.
func kindDefContent(version, armSHA, amdSHA string) string {
	return "# fixture\n" +
		"ARG KIND_VERSION=" + version + "\n" +
		"RUN set -eu; \\\n" +
		"    case \"$arch\" in \\\n" +
		"        arm64) kind_sha=" + armSHA + "; \\\n" +
		"        amd64) kind_sha=" + amdSHA + " ;; \\\n" +
		"    esac\n"
}

// TestApplyToolKindArchiveMissing refuses an unavailable archive and leaves the
// image definition byte for byte unchanged, as the "--apply kind" bats test.
func TestApplyToolKindArchiveMissing(t *testing.T) {
	const version = "0.34.0"
	dir := t.TempDir()
	path := writeToolDef(t, dir, kindDefContent("0.33.0", strings.Repeat("a", 64), strings.Repeat("b", 64)))
	before := readToolDef(t, path)
	archives := map[string]string{kindArchiveURL(version, "amd64"): "kind amd64"}

	err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: archives}, path, "kind", version, false)
	if err == nil || !strings.Contains(err.Error(), "archive not found") {
		t.Fatalf("error = %v, want archive not found", err)
	}
	assertExactFile(t, path, before)
	assertOnlyFile(t, dir, toolDefName)
}

// TestApplyToolGoOfficialDiffers refuses a Go archive whose digest differs from
// the one go.dev publishes, showing both values.
func TestApplyToolGoOfficialDiffers(t *testing.T) {
	const version = "1.28.0"
	dir := t.TempDir()
	path := goToolDef(t, dir, "1.27.4", strings.Repeat("a", 64), strings.Repeat("b", 64))
	before := readToolDef(t, path)
	archives := goArchives(version)
	amdSHA := sha256Hex(archives[goArchiveURL(version, "amd64")])
	officialARM := strings.Repeat("c", 64)
	up := goOfficialUpstream(version, amdSHA, officialARM)

	err := ApplyTool(context.Background(), up, fakeHasher{contents: archives}, path, "go", version, false)
	if err == nil || !strings.Contains(err.Error(), "differs from the official one") {
		t.Fatalf("error = %v, want a digest difference", err)
	}
	if !strings.Contains(err.Error(), sha256Hex(archives[goArchiveURL(version, "arm64")])) ||
		!strings.Contains(err.Error(), officialARM) {
		t.Errorf("error does not show both digests: %v", err)
	}
	assertExactFile(t, path, before)
	assertOnlyFile(t, dir, toolDefName)
}

// TestApplyToolGoOfficialMissing refuses a Go archive that the go.dev index does
// not list, because no official digest can confirm it.
func TestApplyToolGoOfficialMissing(t *testing.T) {
	const version = "1.28.0"
	dir := t.TempDir()
	path := goToolDef(t, dir, "1.27.4", strings.Repeat("a", 64), strings.Repeat("b", 64))
	before := readToolDef(t, path)
	up := fakeUpstream{responses: map[string][]byte{goReleasesURL: []byte(`[]`)}}

	err := ApplyTool(context.Background(), up, fakeHasher{contents: goArchives(version)}, path, "go", version, false)
	if err == nil || !strings.Contains(err.Error(), "no official sha256") {
		t.Fatalf("error = %v, want no official sha256", err)
	}
	assertExactFile(t, path, before)
	assertOnlyFile(t, dir, toolDefName)
}

// TestApplyToolRefusesMajor refuses another major version without major=true
// and names the tool, the version and the pinned version.
func TestApplyToolRefusesMajor(t *testing.T) {
	const version = "1.0.0"
	dir := t.TempDir()
	path := k9sToolDef(t, dir, "0.51.0", strings.Repeat("a", 64), strings.Repeat("b", 64))
	before := readToolDef(t, path)

	err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: k9sArchives(version)}, path, "k9s", version, false)
	if err == nil || !strings.Contains(err.Error(), "major") {
		t.Fatalf("error = %v, want a major version refusal", err)
	}
	for _, want := range []string{"k9s", version, "0.51.0"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	assertExactFile(t, path, before)
	assertOnlyFile(t, dir, toolDefName)
}

// TestApplyToolInvalidVersion refuses empty, spaced, newline and pre-release
// versions, leaving the image definition unchanged.
func TestApplyToolInvalidVersion(t *testing.T) {
	for _, version := range []string{"", "1.2.3 ", "1.2.3\n", "1.2.3-rc1", "1.2;rm"} {
		t.Run(fmt.Sprintf("%q", version), func(t *testing.T) {
			dir := t.TempDir()
			path := k9sToolDef(t, dir, "0.51.0", strings.Repeat("a", 64), strings.Repeat("b", 64))
			before := readToolDef(t, path)

			err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: k9sArchives("0.52.0")}, path, "k9s", version, false)
			if err == nil || !strings.Contains(err.Error(), "invalid version") {
				t.Fatalf("error = %v, want invalid version", err)
			}
			assertExactFile(t, path, before)
			assertOnlyFile(t, dir, toolDefName)
		})
	}
}

// TestApplyToolUnknownTool refuses a tool that is not one of the image tools.
func TestApplyToolUnknownTool(t *testing.T) {
	dir := t.TempDir()
	path := k9sToolDef(t, dir, "0.51.0", strings.Repeat("a", 64), strings.Repeat("b", 64))
	before := readToolDef(t, path)

	err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{}, path, "notatool", "1.2.3", false)
	if err == nil || !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("error = %v, want unknown tool", err)
	}
	assertExactFile(t, path, before)
	assertOnlyFile(t, dir, toolDefName)
}

// TestApplyToolVersionArgCount refuses zero or two version ARG lines, leaving
// the image definition unchanged.
func TestApplyToolVersionArgCount(t *testing.T) {
	for _, tc := range []struct{ name, content string }{
		{"zero", "# fixture\nRUN echo hi\n"},
		{"two", "# fixture\nARG K9S_VERSION=0.51.0\nARG K9S_VERSION=0.50.0\nRUN echo hi\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := writeToolDef(t, dir, tc.content)
			before := readToolDef(t, path)

			err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: k9sArchives("0.52.0")}, path, "k9s", "0.52.0", false)
			if err == nil || !strings.Contains(err.Error(), "expected one ARG line, found") {
				t.Fatalf("error = %v, want an ARG line count error", err)
			}
			assertExactFile(t, path, before)
			assertOnlyFile(t, dir, toolDefName)
		})
	}
}
