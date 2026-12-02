// Package scripttest runs repository shell scripts from Go tests and gives
// their output back as data, so a migrated bats case can keep checking the
// real script instead of a copy of its logic.
package scripttest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Result holds the standard output, the standard error and the exit code of a
// command started by this package.
type Result struct {
	Stdout string
	Stderr string
	Code   int
}

// Output returns the standard output and the standard error together, in the
// order a terminal shows them, which is what a bats $output compares.
func (r Result) Output() string {
	return r.Stdout + r.Stderr
}

// Root returns the repository root computed from this source file, so tests in
// any package reach the real scripts without depending on the working folder.
func Root(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

// Run starts name with args in dir, writes stdin to it, uses env as the process
// environment and returns the captured result. A failing command is not a test
// failure: the caller asserts the exit code it expects.
func Run(t *testing.T, dir string, env []string, stdin string, name string, args ...string) Result {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if env != nil {
		cmd.Env = env
	}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("%s %v: %v", name, args, err)
		}
		code = exitErr.ExitCode()
	}
	return Result{Stdout: stdout.String(), Stderr: stderr.String(), Code: code}
}

// Bash runs bash with args in dir, so a test can call the repository scripts
// exactly as the workflow does, and returns the captured result.
func Bash(t *testing.T, dir string, env []string, stdin string, args ...string) Result {
	t.Helper()
	return Run(t, dir, env, stdin, "bash", args...)
}

// Env returns the current environment with the given NAME=value entries added
// or replaced, so a test can isolate HOME, PATH or a fake tool without losing
// the variables the scripts need.
func Env(pairs ...string) []string {
	replace := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		name, value, _ := strings.Cut(pair, "=")
		replace[name] = value
	}
	out := make([]string, 0, len(os.Environ())+len(pairs))
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if _, found := replace[name]; found {
			continue
		}
		out = append(out, entry)
	}
	for name, value := range replace {
		out = append(out, name+"="+value)
	}
	return out
}

// Write writes content to path, creating the parent folders, and returns the
// path; it fails the test when the write fails.
func Write(t *testing.T, path, content string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// WriteExec writes an executable script, as a fake tool on the PATH, and
// returns the path.
func WriteExec(t *testing.T, path, content string) string {
	t.Helper()
	Write(t, path, content)
	if err := os.Chmod(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// MakeDir creates a folder and returns it.
func MakeDir(t *testing.T, path string) string {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// Read reads a file and returns its content, failing the test on error.
func Read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}
