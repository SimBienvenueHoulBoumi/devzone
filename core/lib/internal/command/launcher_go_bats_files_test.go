package command

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// launcherSumLines splits a SHA256SUMS file into its non-empty lines.
func launcherSumLines(content string) []string {
	trimmed := strings.TrimRight(content, "\n")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

// setSum replaces the checksum of name with sum in bin/SHA256SUMS, keeping the
// other lines unchanged, as a wrong-checksum case needs.
func (p *launcherPackage) setSum(name, sum string) {
	t := p.t
	t.Helper()
	path := filepath.Join(p.pkg, "bin", "SHA256SUMS")
	var out []string
	for _, line := range launcherSumLines(scripttest.Read(t, path)) {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			out = append(out, sum+"  "+name)
			continue
		}
		out = append(out, line)
	}
	scripttest.Write(t, path, strings.Join(out, "\n")+"\n")
}

// removeSum drops the line of name from bin/SHA256SUMS, as the missing-checksum
// case does with grep -v.
func (p *launcherPackage) removeSum(name string) {
	t := p.t
	t.Helper()
	path := filepath.Join(p.pkg, "bin", "SHA256SUMS")
	var out []string
	for _, line := range launcherSumLines(scripttest.Read(t, path)) {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == name {
			continue
		}
		out = append(out, line)
	}
	scripttest.Write(t, path, strings.Join(out, "\n")+"\n")
}

// launcherAppend appends content to path without touching its mode, as the bats
// cases that append a line to a binary or a cached copy do.
func launcherAppend(t *testing.T, path, content string) {
	t.Helper()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	if _, err := file.WriteString(content); err != nil {
		file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

// launcherExists reports whether a path exists, file or folder.
func launcherExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// launcherExecutable reports whether path exists and has an execute bit, as the
// bats -x test does.
func launcherExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().Perm()&0o111 != 0
}

// launcherLineCount returns the number of newline-terminated lines in a file,
// failing when the file cannot be read.
func launcherLineCount(t *testing.T, path string) int {
	t.Helper()
	return strings.Count(scripttest.Read(t, path), "\n")
}

// launcherHostPlatform maps the running Go platform to the uname answers and
// binary name the launcher would choose, or reports that no case applies.
func launcherHostPlatform() (osName, arch, name string, ok bool) {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64":
		return "Linux", "x86_64", "devzone-linux-amd64", true
	case "linux/arm64":
		return "Linux", "aarch64", "devzone-linux-arm64", true
	case "darwin/amd64":
		return "Darwin", "x86_64", "devzone-darwin-amd64", true
	case "darwin/arm64":
		return "Darwin", "arm64", "devzone-darwin-arm64", true
	}
	return "", "", "", false
}

// buildReal builds the real ./cmd/devzone into the package bin folder under
// name, as the bats test built it from the checkout.
func (p *launcherPackage) buildReal(t *testing.T, name string) {
	t.Helper()
	out := filepath.Join(p.pkg, "bin", name)
	if err := os.RemoveAll(out); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "build", "-o", out, "./cmd/devzone")
	cmd.Dir = scripttest.Root(t)
	if combined, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build ./cmd/devzone: %v: %s", err, combined)
	}
}
