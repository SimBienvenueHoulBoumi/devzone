package versions

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// fixtureEnvPin is the repowarden pin used by the command cases.
const fixtureEnvPin = "REPOWARDEN_VERSION=4.12.0\n"

// fixtureDevzonePins holds a scoped and an unscoped AI assistant pin, as the
// devzone file does.
const fixtureDevzonePins = "IA_CLAUDE=@anthropic-ai/claude-code@2.1.286\n" +
	"IA_OPENCODE=opencode-ai@1.18.34\n"

// commandOptions writes pin fixtures into dir and returns the options of one
// command run with injected sources, so no case needs a process or the network.
func commandOptions(t *testing.T, dir, envData, devzoneData string, npm NpmSource) Options {
	t.Helper()
	envPath := filepath.Join(dir, "versions.env")
	devzonePath := filepath.Join(dir, "devzone")
	_ = os.MkdirAll(filepath.Dir(envPath), 0o755)
	if err := os.WriteFile(envPath, []byte(envData), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(devzonePath), 0o755)
	if err := os.WriteFile(devzonePath, []byte(devzoneData), 0o755); err != nil {
		t.Fatal(err)
	}
	return Options{VersionsEnv: envPath, Devzone: devzonePath, ImageDef: filepath.Join(dir, ImageFileName), Npm: npm}
}

// runCommand runs one mode with injected writers and returns its streams and
// exit code.
func runCommand(opts Options, args ...string) (string, string, int) {
	var out, errOut bytes.Buffer
	opts.Out = &out
	opts.ErrOut = &errOut
	code := Run(opts, args)
	return out.String(), errOut.String(), code
}

// assertCommandResult checks stdout, stderr and the exit code of one mode
// against the exact values printed by the script.
func assertCommandResult(t *testing.T, out, errOut string, code int, wantOut, wantErr string, wantCode int) {
	t.Helper()
	if out != wantOut || errOut != wantErr || code != wantCode {
		t.Fatalf("stdout = %q, stderr = %q, code = %d; want %q, %q, %d",
			out, errOut, code, wantOut, wantErr, wantCode)
	}
}

// commandFile returns the content of path for a command case.
func commandFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// repoPath returns an absolute path under the repository holding this test,
// without assuming the directory from which the tests are started.
func repoPath(t *testing.T, parts ...string) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source")
	}
	return filepath.Join(append([]string{filepath.Dir(source), "..", "..", "..", ".."}, parts...)...)
}

// TestRunListOutdatedAllUpToDate checks that no argument prints nothing when
// every pinned package is at its latest npm version.
func TestRunListOutdatedAllUpToDate(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{latest: map[string]string{
		"repowarden": "4.12.0", "@anthropic-ai/claude-code": "2.1.286", "opencode-ai": "1.18.34",
	}})
	out, errOut, code := runCommand(opts)
	assertCommandResult(t, out, errOut, code, "", "", 0)
}

// TestRunCompareInstalledAllUpToDate checks that --installed prints nothing
// when every pinned package is installed at its pinned version.
func TestRunCompareInstalledAllUpToDate(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{installed: map[string]string{
		"repowarden": "4.12.0", "@anthropic-ai/claude-code": "2.1.286", "opencode-ai": "1.18.34",
	}})
	out, errOut, code := runCommand(opts, "--installed")
	assertCommandResult(t, out, errOut, code, "", "", 0)
}

// TestRunCompareInstalledAlias checks that the French alias of --installed
// prints the same line as the English mode.
func TestRunCompareInstalledAlias(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{installed: map[string]string{
		"repowarden": "4.9.2", "@anthropic-ai/claude-code": "2.1.286", "opencode-ai": "1.18.34",
	}})
	out, errOut, code := runCommand(opts, "--installed")
	aliasOut, aliasErr, aliasCode := runCommand(opts, "--installees")
	assertCommandResult(t, out, errOut, code, "repowarden 4.12.0 4.9.2\n", "", 0)
	assertCommandResult(t, aliasOut, aliasErr, aliasCode, out, errOut, code)
}

// TestRunCompareInstalledSkipsMissing checks that an AI tool absent from the
// installed packages is not listed by --installed.
func TestRunCompareInstalledSkipsMissing(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{installed: map[string]string{
		"repowarden": "4.12.0",
	}})
	out, errOut, code := runCommand(opts, "--installed")
	assertCommandResult(t, out, errOut, code, "", "", 0)
}

// TestRunListOutdatedOneLine checks the single "package old new" line of a
// pinned package behind its latest npm version.
func TestRunListOutdatedOneLine(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{latest: map[string]string{
		"repowarden": "4.13.0", "@anthropic-ai/claude-code": "2.1.286", "opencode-ai": "1.18.34",
	}})
	out, errOut, code := runCommand(opts)
	assertCommandResult(t, out, errOut, code, "repowarden 4.12.0 4.13.0\n", "", 0)
}

// TestRunListOutdatedScopedPackage checks that a scoped assistant is read from
// its IA_CLAUDE line and listed when its npm version is newer.
func TestRunListOutdatedScopedPackage(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{latest: map[string]string{
		"repowarden": "4.12.0", "@anthropic-ai/claude-code": "2.2.0", "opencode-ai": "1.18.34",
	}})
	out, errOut, code := runCommand(opts)
	assertCommandResult(t, out, errOut, code, "@anthropic-ai/claude-code 2.1.286 2.2.0\n", "", 0)
}

// TestRunListOutdatedUnscopedPackage checks that an unscoped assistant is read
// from its IA_OPENCODE line and listed when its npm version is newer.
func TestRunListOutdatedUnscopedPackage(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{latest: map[string]string{
		"repowarden": "4.12.0", "@anthropic-ai/claude-code": "2.1.286", "opencode-ai": "1.19.0",
	}})
	out, errOut, code := runCommand(opts)
	assertCommandResult(t, out, errOut, code, "opencode-ai 1.18.34 1.19.0\n", "", 0)
}

// TestRunListOutdatedNoDowngrade checks that an npm version older than the pin
// is never reported as an upgrade.
func TestRunListOutdatedNoDowngrade(t *testing.T) {
	opts := commandOptions(t, t.TempDir(), fixtureEnvPin, fixtureDevzonePins, fakeNpm{latest: map[string]string{
		"repowarden": "4.11.0", "@anthropic-ai/claude-code": "2.1.286", "opencode-ai": "1.18.34",
	}})
	out, errOut, code := runCommand(opts)
	assertCommandResult(t, out, errOut, code, "", "", 0)
}

// TestRunListOutdatedRealDevzone reads the repository devzone through a path
// derived from the test source and checks that both of its assistants are
// compared with the injected npm source.
func TestRunListOutdatedRealDevzone(t *testing.T) {
	devzone := repoPath(t, ".devcontainer", "devzone")
	envPath := filepath.Join(t.TempDir(), "versions.env")
	_ = os.MkdirAll(filepath.Dir(envPath), 0o755)
	if err := os.WriteFile(envPath, []byte(fixtureEnvPin), 0o644); err != nil {
		t.Fatal(err)
	}
	latest := map[string]string{"repowarden": "4.12.0"}
	pins, err := Pinned(devzone)
	if err != nil {
		t.Fatal(err)
	}
	for _, pin := range pins {
		latest[pin.Package] = "999.0.0"
	}
	opts := Options{VersionsEnv: envPath, Devzone: devzone, Npm: fakeNpm{latest: latest}}
	out, errOut, code := runCommand(opts)
	if errOut != "" || code != 0 {
		t.Fatalf("stderr = %q, code = %d, want no error", errOut, code)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	found := map[string]bool{}
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 3 && fields[2] == "999.0.0" {
			found[fields[0]] = true
		}
	}
	if !found["@anthropic-ai/claude-code"] || !found["opencode-ai"] {
		t.Fatalf("stdout = %q, want both assistants of the real devzone", out)
	}
}
