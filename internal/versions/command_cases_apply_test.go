package versions

import (
	"os"
	"strings"
	"testing"
)

// commandApplyOptions writes the two pin files of an apply case and returns the
// options of one run, with no upstream or hash source needed.
func commandApplyOptions(t *testing.T, envData, devzoneData string) Options {
	t.Helper()
	return commandOptions(t, t.TempDir(), envData, devzoneData, fakeNpm{})
}

// TestRunApplyPackageRepowardenOnlyEnv checks that applying repowarden changes
// only the versions.env pin and leaves devzone byte for byte intact.
func TestRunApplyPackageRepowardenOnlyEnv(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	out, errOut, code := runCommand(opts, "--apply", "repowarden", "4.13.0")
	assertCommandResult(t, out, errOut, code, "", "", 0)
	if got := commandFile(t, opts.VersionsEnv); got != "REPOWARDEN_VERSION=4.13.0\n" {
		t.Fatalf("versions.env = %q, want the new pin", got)
	}
	if got := commandFile(t, opts.Devzone); got != fixtureDevzonePins {
		t.Fatalf("devzone = %q, want the file unchanged", got)
	}
}

// TestRunApplyPackageAlias checks that --appliquer rewrites the same AI pin as
// --apply.
func TestRunApplyPackageAlias(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	out, errOut, code := runCommand(opts, "--appliquer", "opencode-ai", "1.19.0")
	assertCommandResult(t, out, errOut, code, "", "", 0)
	if got := commandFile(t, opts.Devzone); !strings.Contains(got, "IA_OPENCODE=opencode-ai@1.19.0\n") {
		t.Fatalf("devzone = %q, want the new AI pin", got)
	}
}

// TestRunApplyPackageAIScopedOnlyTargetLine checks that a scoped assistant
// rewrite touches its line only, keeping the other AI and array lines intact.
func TestRunApplyPackageAIScopedOnlyTargetLine(t *testing.T) {
	input := fixtureDevzonePins + `IA_PAQUETS=("$IA_CLAUDE" "$IA_OPENCODE")` + "\n"
	opts := commandApplyOptions(t, fixtureEnvPin, input)
	out, errOut, code := runCommand(opts, "--apply", "@anthropic-ai/claude-code", "2.2.0")
	assertCommandResult(t, out, errOut, code, "", "", 0)
	want := strings.Replace(input, "claude-code@2.1.286", "claude-code@2.2.0", 1)
	if got := commandFile(t, opts.Devzone); got != want {
		t.Fatalf("devzone = %q, want %q", got, want)
	}
	if got := commandFile(t, opts.VersionsEnv); got != fixtureEnvPin {
		t.Fatalf("versions.env = %q, want the file unchanged", got)
	}
}

// TestRunApplyPackageUnscopedKeepsScoped checks that applying opencode-ai
// leaves the scoped assistant pin intact.
func TestRunApplyPackageUnscopedKeepsScoped(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	out, errOut, code := runCommand(opts, "--apply", "opencode-ai", "1.19.0")
	assertCommandResult(t, out, errOut, code, "", "", 0)
	want := strings.Replace(fixtureDevzonePins, "opencode-ai@1.18.34", "opencode-ai@1.19.0", 1)
	if got := commandFile(t, opts.Devzone); got != want {
		t.Fatalf("devzone = %q, want %q", got, want)
	}
}

// TestRunApplyPackageSequential applies two AI upgrades in turn on the same
// files and checks that both rewrites survive, as in a merged branch.
func TestRunApplyPackageSequential(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	for _, args := range [][]string{
		{"--apply", "@anthropic-ai/claude-code", "999.0.0"},
		{"--apply", "opencode-ai", "999.1.0"},
	} {
		out, errOut, code := runCommand(opts, args...)
		assertCommandResult(t, out, errOut, code, "", "", 0)
	}
	want := "IA_CLAUDE=@anthropic-ai/claude-code@999.0.0\n" +
		"IA_OPENCODE=opencode-ai@999.1.0\n"
	if got := commandFile(t, opts.Devzone); got != want {
		t.Fatalf("devzone = %q, want %q", got, want)
	}
}

// TestRunApplyPackageKeepsExecutableBit checks that the rewrite writes back
// into the existing devzone file, keeping its execute permission.
func TestRunApplyPackageKeepsExecutableBit(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	info, err := os.Stat(opts.Devzone)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatal("fixture devzone is not executable")
	}
	out, errOut, code := runCommand(opts, "--apply", "opencode-ai", "1.19.0")
	assertCommandResult(t, out, errOut, code, "", "", 0)
	info, err = os.Stat(opts.Devzone)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatal("apply removed the execute bit of devzone")
	}
}

// TestRunApplyPackageUnknownRefused checks that an unknown package is refused
// with the script error, leaving both pin files unchanged.
func TestRunApplyPackageUnknownRefused(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	out, errOut, code := runCommand(opts, "--apply", "notfound", "1.0.0")
	assertCommandResult(t, out, errOut, code, "", "versions: unknown package: notfound\n", 1)
	if got := commandFile(t, opts.VersionsEnv); got != fixtureEnvPin {
		t.Fatalf("versions.env = %q, want the file unchanged", got)
	}
	if got := commandFile(t, opts.Devzone); got != fixtureDevzonePins {
		t.Fatalf("devzone = %q, want the file unchanged", got)
	}
}

// TestRunApplyPackageWithoutVersionUsage checks that an --apply mode without a
// version prints the exact usage line and returns the usage code.
func TestRunApplyPackageWithoutVersionUsage(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	out, errOut, code := runCommand(opts, "--apply", "repowarden")
	assertCommandResult(t, out, errOut, code, "", UsageVersions+"\n", 2)
	if !strings.Contains(errOut, "--apply") {
		t.Fatalf("stderr = %q, want the --apply mode in the usage", errOut)
	}
}

// TestRunApplyToolUnknownOptionUsage checks that an unknown option of a tool
// rewrite prints the tool usage line and returns the usage code.
func TestRunApplyToolUnknownOptionUsage(t *testing.T) {
	opts := commandApplyOptions(t, fixtureEnvPin, fixtureDevzonePins)
	out, errOut, code := runCommand(opts, "--apply", "go", "1.28.0", "--force")
	assertCommandResult(t, out, errOut, code, "", ApplyToolUsage+"\n", 2)
}
