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

// parityRoot copies the real CI scripts into a disposable repository and writes
// the pinned files of the versions command.
func parityRoot(t *testing.T) (string, string, string) {
	t.Helper()
	root := t.TempDir()
	ciDir := filepath.Join(root, "manage", "scripts", "ci")
	if err := os.MkdirAll(ciDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"versions.sh", "tools-image.sh"} {
		data, err := os.ReadFile(filepath.Join(ciScriptsDir(t), name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(ciDir, name), data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	devDir := filepath.Join(root, ".devcontainer")
	if err := os.MkdirAll(devDir, 0o755); err != nil {
		t.Fatal(err)
	}
	envPath := filepath.Join(devDir, "versions.env")
	devzonePath := filepath.Join(devDir, "devzone")
	if err := os.WriteFile(envPath, []byte("REPOWARDEN_VERSION=4.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(devzonePath, []byte("IA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(devDir, ImageFileName), []byte("ARG GO_VERSION=1.27.4\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, envPath, devzonePath
}

// parityBinDir writes the fake npm and gh of the script side of a parity run.
func parityBinDir(t *testing.T, root string) string {
	t.Helper()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	npmScript := "#!/usr/bin/env bash\n" +
		"if [ \"${1:-}\" = \"view\" ]; then\n" +
		"    pkg=\"${2:-}\"\n" +
		"    while read -r p v; do\n" +
		"        if [ \"$p\" = \"$pkg\" ]; then echo \"$v\"; exit 0; fi\n" +
		"    done < \"$FAKE_NPM_VERSIONS\"\n" +
		"    exit 1\n" +
		"fi\n" +
		"if [ \"${1:-}\" = \"ls\" ]; then\n" +
		"    cat \"$FAKE_NPM_JSON\"\n" +
		"    exit 0\n" +
		"fi\n" +
		"exit 2\n"
	if err := os.WriteFile(filepath.Join(bin, "npm"), []byte(npmScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is not available")
	}
	ghScript := "#!/usr/bin/env bash\n" +
		"if [ \"${1:-}\" = \"issue\" ] && [ \"${2:-}\" = \"list\" ]; then\n" +
		"    jq -r '.[] | \"\\(.number)\\t\\(.title)\\t\\(.author.login)\"' \"$GH_TICKETS\"\n" +
		"else\n" +
		"    exit 2\n" +
		"fi\n"
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(ghScript), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

// parityRunScript runs the real versions.sh of the disposable repository and
// returns its stdout, stderr and exit code.
func parityRunScript(t *testing.T, root string, args []string, bin, npmJson, npmVersions, tickets string) (string, string, int) {
	t.Helper()
	script := filepath.Join(root, "manage", "scripts/ci", "versions.sh")
	cmd := exec.Command("bash", append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_NPM_JSON="+npmJson,
		"FAKE_NPM_VERSIONS="+npmVersions,
		"GH_TICKETS="+tickets,
	)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	code := 0
	err := cmd.Run()
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	}
	return out.String(), errOut.String(), code
}

// parityWriteFile writes a text file into a disposable folder.
func parityWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestParityInstalledRunsScriptAndGo checks the --installed mode of the script
// and of the Go command on the same injected sources, streams and exit codes.
func TestParityInstalledRunsScriptAndGo(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	root, envPath, devzonePath := parityRoot(t)
	bin := parityBinDir(t, root)
	installed := map[string]string{"repowarden": "4.12.0", "opencode-ai": "1.19.0"}
	tickets := filepath.Join(t.TempDir(), "tickets.json")
	parityWriteFile(t, tickets, `[{"number":42,"title":"repowarden 9.9.9 in container","author":{"login":"app/repowarden-devzone"}}]`)
	installedJson := filepath.Join(t.TempDir(), "installed.json")
	parityWriteFile(t, installedJson, `{"dependencies":{"repowarden":{"version":"4.12.0"},"opencode-ai":{"version":"1.19.0"}}}`)
	versionsFile := filepath.Join(t.TempDir(), "versions")
	parityWriteFile(t, versionsFile, "repowarden 4.12.0\nopencode-ai 1.18.34\n")
	scriptOut, scriptErr, scriptCode := parityRunScript(t, root, []string{"--installed"}, bin, installedJson, versionsFile, tickets)
	var goOut, goErr bytes.Buffer
	goCode := Run(Options{
		VersionsEnv: envPath,
		Devzone:     devzonePath,
		Out:         &goOut,
		ErrOut:      &goErr,
		Npm:         fakeNpm{installed: installed},
	}, []string{"--installed"})
	if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
		t.Fatalf("script = (%q, %q, %d), Go = (%q, %q, %d)",
			scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
	}
	if scriptCode != 0 || goCode != 0 {
		t.Fatalf("exit codes differ: script %d, Go %d", scriptCode, goCode)
	}
	if got := goOut.String(); got != "opencode-ai 1.18.34 1.19.0\n" {
		t.Fatalf("stdout = %q, want the outdated installed line", got)
	}
}

// TestParityExistingTicketRunsScriptAndGo checks the --existing-ticket mode of
// the script and of the Go command against the same fake ticket source.
func TestParityExistingTicketRunsScriptAndGo(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	root, _, _ := parityRoot(t)
	bin := parityBinDir(t, root)
	tickets := filepath.Join(t.TempDir(), "tickets.json")
	parityWriteFile(t, tickets, `[{"number":42,"title":"repowarden 9.9.9 in container","author":{"login":"app/repowarden-devzone"}}]`)
	scriptOut, scriptErr, scriptCode := parityRunScript(t, root, []string{"--existing-ticket", "repowarden", "app/repowarden-devzone"}, bin, "", "", tickets)
	ticket := newFakeTicketChecker()
	ticket.tickets["repowarden"] = "42\trepowarden 9.9.9 in container"
	var goOut, goErr bytes.Buffer
	goCode := Run(Options{Out: &goOut, ErrOut: &goErr, Ticket: ticket}, []string{"--existing-ticket", "repowarden", "app/repowarden-devzone"})
	if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
		t.Fatalf("script = (%q, %q, %d), Go = (%q, %q, %d)",
			scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
	}
	if scriptCode != 0 || goCode != 0 {
		t.Fatalf("exit codes differ: script %d, Go %d", scriptCode, goCode)
	}
	if got := goOut.String(); got != "42\trepowarden 9.9.9 in container\n" {
		t.Fatalf("stdout = %q, want the ticket line", got)
	}
}

// TestParityApplyPackageRunsScriptAndGo checks the --apply package mode of the
// script and of the Go command on the same disposable pinned files.
func TestParityApplyPackageRunsScriptAndGo(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	root, _, _ := parityRoot(t)
	bin := parityBinDir(t, root)
	devzoneCopy := filepath.Join(t.TempDir(), "devzone")
	parityWriteFile(t, devzoneCopy, "IA_OPENCODE=opencode-ai@1.18.34\n")
	versionsFile := filepath.Join(t.TempDir(), "versions")
	parityWriteFile(t, versionsFile, "repowarden 4.12.0\nopencode-ai 1.18.34\n")
	scriptOut, scriptErr, scriptCode := parityRunScript(t, root, []string{"--apply", "opencode-ai", "1.19.0"}, bin, "", versionsFile, "")
	var goOut, goErr bytes.Buffer
	goCode := Run(Options{Devzone: devzoneCopy, Out: &goOut, ErrOut: &goErr}, []string{"--apply", "opencode-ai", "1.19.0"})
	goData, err := os.ReadFile(devzoneCopy)
	if err != nil {
		t.Fatal(err)
	}
	if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
		t.Fatalf("script = (%q, %q, %d), Go = (%q, %q, %d)",
			scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
	}
	if scriptCode != 0 || goCode != 0 {
		t.Fatalf("exit codes differ: script %d, Go %d", scriptCode, goCode)
	}
	if !strings.Contains(string(goData), "IA_OPENCODE=opencode-ai@1.19.0") {
		t.Fatalf("devzone = %q, want the new version", goData)
	}
}

// TestParityUsageRunsScriptAndGo checks the usage of the script and of the Go
// command for an unknown mode, with the same streams and exit code.
func TestParityUsageRunsScriptAndGo(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}
	root, envPath, devzonePath := parityRoot(t)
	bin := parityBinDir(t, root)
	scriptOut, scriptErr, scriptCode := parityRunScript(t, root, []string{"--bogus"}, bin, "", "", "")
	var goOut, goErr bytes.Buffer
	goCode := Run(Options{VersionsEnv: envPath, Devzone: devzonePath, Out: &goOut, ErrOut: &goErr}, []string{"--bogus"})
	if scriptOut != goOut.String() || scriptErr != goErr.String() || scriptCode != goCode {
		t.Fatalf("script = (%q, %q, %d), Go = (%q, %q, %d)",
			scriptOut, scriptErr, scriptCode, goOut.String(), goErr.String(), goCode)
	}
	if scriptCode != 2 || goCode != 2 {
		t.Fatalf("exit codes differ: script %d, Go %d", scriptCode, goCode)
	}
}
