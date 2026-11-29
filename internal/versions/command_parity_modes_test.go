//go:build !windows

package versions

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// parityScriptRun runs the real script with an explicit environment and returns
// its stdout, stderr and exit code, so a parity case can add fixtures of its own.
func parityScriptRun(t *testing.T, script, bin string, extra []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = append(append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH")), extra...)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	code := 0
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return out.String(), errOut.String(), code
}

// parityToolsAvailable skips a parity case whose script side needs a missing
// host tool, without ever skipping the injected Go side of the repository tests.
func parityToolsAvailable(t *testing.T) {
	t.Helper()
	for _, name := range []string{"bash", "jq", "curl"} {
		if _, err := exec.LookPath(name); err != nil {
			t.Skip(name + " is not available")
		}
	}
}

// TestParityApplyToolRunsScriptAndGo compares the command --apply of a tool with
// the real script on two copies of the image definition and the same archives.
func TestParityApplyToolRunsScriptAndGo(t *testing.T) {
	parityToolsAvailable(t)
	root := t.TempDir()
	script, scriptDef := writeApplyRepo(t, filepath.Join(root, "script"),
		parityApplyDef(strings.Repeat("a", 64), strings.Repeat("b", 64)))
	_, goDef := writeApplyRepo(t, filepath.Join(root, "go"),
		parityApplyDef(strings.Repeat("a", 64), strings.Repeat("b", 64)))
	httpDir := fakeCurl(t, filepath.Join(root, "script"))
	archives := k9sArchives("0.52.0")
	for url, body := range archives {
		serveFixture(t, httpDir, url, body)
	}
	args := []string{"--apply", "k9s", "0.52.0"}
	scriptOut, scriptErr, scriptCode := parityScriptRun(t, script, filepath.Join(root, "script", "bin"),
		[]string{"FAKE_HTTP=" + httpDir}, args...)
	var goOut, goErr bytes.Buffer
	goCode := Run(Options{
		ImageDef: goDef,
		Out:      &goOut,
		ErrOut:   &goErr,
		Upstream: fakeUpstream{},
		Hasher:   fakeHasher{contents: archives},
	}, args)
	if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
		t.Fatalf("script = (%q, %q, %d), Go = (%q, %q, %d)",
			scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
	}
	want, err := os.ReadFile(scriptDef)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(goDef)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("image definition = %q, script left %q", got, want)
	}
	if scriptCode != 0 || scriptOut != "" || scriptErr != "" {
		t.Fatalf("script = (%q, %q, %d), want a silent success", scriptOut, scriptErr, scriptCode)
	}
}

// TestParityHelpRunsScriptAndGo compares the help text of the script and of the
// command byte for byte, including its final newline.
func TestParityHelpRunsScriptAndGo(t *testing.T) {
	root, _, _ := parityRoot(t)
	script := filepath.Join(root, "manage", "scripts", "ci", "versions.sh")
	for _, args := range [][]string{{"-h"}, {"--help"}} {
		scriptOut, scriptErr, scriptCode := parityScriptRun(t, script, filepath.Join(root, "bin"), nil, args...)
		var goOut, goErr bytes.Buffer
		goCode := Run(Options{Out: &goOut, ErrOut: &goErr}, args)
		if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
			t.Fatalf("%v: script = (%q, %q, %d), Go = (%q, %q, %d)",
				args, scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
		}
		if scriptCode != 0 || scriptErr != "" || scriptOut == "" {
			t.Fatalf("%v: script = (%q, %q, %d), want a silent success", args, scriptOut, scriptErr, scriptCode)
		}
	}
}

// TestParityInvalidArgsRunScriptAndGo compares usage and refusal cases whose
// outcome does not read the network, on identical streams and exit codes.
func TestParityInvalidArgsRunScriptAndGo(t *testing.T) {
	root, envPath, devzonePath := parityRoot(t)
	script := filepath.Join(root, "manage", "scripts", "ci", "versions.sh")
	cases := [][]string{
		{"--bogus"},
		{"--apply", "repowarden"},
		{"--apply", "opencode-ai", "1.19.0", "extra"},
		{"--existing-ticket", "repowarden"},
		{"--apply", "go", "1.28.0", "--force"},
		{"--apply", "go", "1.28;rm"},
	}
	for _, args := range cases {
		scriptOut, scriptErr, scriptCode := parityScriptRun(t, script, filepath.Join(root, "bin"), nil, args...)
		var goOut, goErr bytes.Buffer
		goCode := Run(Options{VersionsEnv: envPath, Devzone: devzonePath, Out: &goOut, ErrOut: &goErr}, args)
		if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
			t.Fatalf("%v: script = (%q, %q, %d), Go = (%q, %q, %d)",
				args, scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
		}
	}
}

// TestParityListOutdatedRunsScriptAndGo compares the default mode of the script
// and of the command with the same npm fixture, without a real network call.
func TestParityListOutdatedRunsScriptAndGo(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	root, envPath, devzonePath := parityRoot(t)
	bin := parityBinDir(t, root)
	versionsFile := filepath.Join(t.TempDir(), "versions")
	parityWriteFile(t, versionsFile, "repowarden 4.13.0\nopencode-ai 1.18.34\n")
	args := []string{}
	scriptOut, scriptErr, scriptCode := parityRunScript(t, root, args, bin, "", versionsFile, "")
	var goOut, goErr bytes.Buffer
	goCode := Run(Options{
		VersionsEnv: envPath,
		Devzone:     devzonePath,
		Out:         &goOut,
		ErrOut:      &goErr,
		Npm: fakeNpm{latest: map[string]string{
			"repowarden": "4.13.0", "opencode-ai": "1.18.34",
		}},
	}, args)
	if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
		t.Fatalf("script = (%q, %q, %d), Go = (%q, %q, %d)",
			scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
	}
	if scriptCode != 0 || scriptOut != "repowarden 4.12.0 4.13.0\n" {
		t.Fatalf("script = (%q, %q, %d), want the outdated line", scriptOut, scriptErr, scriptCode)
	}
}
