package versions

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRunListOutdatedNoArg checks the no-argument mode of the versions command:
// the list of outdated packages, through the injected npm source.
func TestRunListOutdatedNoArg(t *testing.T) {
	var out, errOut bytes.Buffer
	opts := Options{
		VersionsEnv: filepath.Join(t.TempDir(), "versions.env"),
		Devzone:     filepath.Join(t.TempDir(), "devzone"),
		Out:         &out,
		ErrOut:      &errOut,
		Npm: fakeNpm{latest: map[string]string{
			"repowarden": "4.13.0", "opencode-ai": "1.18.34",
		}},
	}
	_ = os.MkdirAll(filepath.Dir(opts.VersionsEnv), 0o755)
	if err := os.WriteFile(opts.VersionsEnv, []byte("REPOWARDEN_VERSION=4.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(opts.Devzone), 0o755)
	if err := os.WriteFile(opts.Devzone, []byte("IA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code := Run(opts, nil); code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if got := out.String(); got != "repowarden 4.12.0 4.13.0\n" {
		t.Fatalf("stdout = %q, want the outdated line", got)
	}
	if got := errOut.String(); got != "" {
		t.Fatalf("stderr = %q, want none", got)
	}
}

// TestRunUsageUnknownMode checks an unknown mode of the versions command: the
// usage line on stderr and the usage exit code.
func TestRunUsageUnknownMode(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run(Options{Out: &out, ErrOut: &errOut}, []string{"--bogus"}); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if got := errOut.String(); got != UsageVersions+"\n" {
		t.Fatalf("stderr = %q, want %q", got, UsageVersions+"\n")
	}
}

// TestRunHelp checks the help mode prints the help text and succeeds.
func TestRunHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run(Options{Out: &out, ErrOut: &errOut}, []string{"-h"}); code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if got := out.String(); got != HelpText() {
		t.Fatalf("stdout = %q, want %q", got, HelpText())
	}
	if got := errOut.String(); got != "" {
		t.Fatalf("stderr = %q, want none", got)
	}
}

// TestRunApplyPackageUnknown checks the unknown package refusal of the
// --apply package rewrite, without touching the pinned files.
func TestRunApplyPackageUnknown(t *testing.T) {
	dir := t.TempDir()
	devzone := filepath.Join(dir, "devzone")
	_ = os.MkdirAll(filepath.Dir(devzone), 0o755)
	if err := os.WriteFile(devzone, []byte("IA_OPENCODE=opencode-ai@1.18.34\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	opts := Options{VersionsEnv: filepath.Join(dir, "versions.env"), Devzone: devzone, Out: &out, ErrOut: &errOut}
	if code := Run(opts, []string{"--apply", "notfound", "1.0.0"}); code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if got := errOut.String(); got != "versions: unknown package: notfound\n" {
		t.Fatalf("stderr = %q, want the unknown package error", got)
	}
}

// TestRunApplyToolBadOption checks the bad option of the --apply tool rewrite:
// the usage line and the usage exit code.
func TestRunApplyToolBadOption(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := Run(Options{Out: &out, ErrOut: &errOut}, []string{"--apply", "go", "1.28.0", "--force"}); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if got := errOut.String(); got != ApplyToolUsage+"\n" {
		t.Fatalf("stderr = %q, want %q", got, ApplyToolUsage+"\n")
	}
}

// TestRunApplyToolMajorRefused checks the major version refusal of the
// --apply tool rewrite, before any archive is fetched.
func TestRunApplyToolMajorRefused(t *testing.T) {
	dir := t.TempDir()
	imageDef := filepath.Join(dir, "image")
	_ = os.MkdirAll(filepath.Dir(imageDef), 0o755)
	if err := os.WriteFile(imageDef, []byte("ARG K9S_VERSION=0.51.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	opts := Options{
		ImageDef: imageDef,
		Out:      &out,
		ErrOut:   &errOut,
		Upstream: fakeUpstream{},
		Hasher:   fakeHasher{},
	}
	if code := Run(opts, []string{"--apply", "k9s", "1.0.0"}); code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if got := errOut.String(); !strings.Contains(got, "major") {
		t.Fatalf("stderr = %q, want the major refusal", got)
	}
}

// TestRunExistingTicketFound checks the --existing-ticket mode with an open
// ticket of the author.
func TestRunExistingTicketFound(t *testing.T) {
	ticket := newFakeTicketChecker()
	ticket.tickets["repowarden"] = "42\trepowarden 9.9.9 in container"
	var out, errOut bytes.Buffer
	opts := Options{Out: &out, ErrOut: &errOut, Ticket: ticket}
	if code := Run(opts, []string{"--existing-ticket", "repowarden", "app/repowarden-devzone"}); code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if got := out.String(); got != "42\trepowarden 9.9.9 in container\n" {
		t.Fatalf("stdout = %q, want the ticket line", got)
	}
}

// TestRunExistingTicketArgCount checks the --existing-ticket mode argument
// count.
func TestRunExistingTicketArgCount(t *testing.T) {
	var out, errOut bytes.Buffer
	opts := Options{Out: &out, ErrOut: &errOut, Ticket: newFakeTicketChecker()}
	if code := Run(opts, []string{"--existing-ticket", "repowarden"}); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if got := errOut.String(); got != UsageVersions+"\n" {
		t.Fatalf("stderr = %q, want %q", got, UsageVersions+"\n")
	}
}

// TestRunToolsOutdatedUpstreamError checks the --tools mode refusal when an
// upstream version cannot be read.
func TestRunToolsOutdatedUpstreamError(t *testing.T) {
	dir := t.TempDir()
	imageDef := filepath.Join(dir, "image")
	_ = os.MkdirAll(filepath.Dir(imageDef), 0o755)
	if err := os.WriteFile(imageDef, []byte("ARG GO_VERSION=1.27.4\nARG K9S_VERSION=0.51.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	opts := Options{
		ImageDef: imageDef,
		Out:      &out,
		ErrOut:   &errOut,
		Upstream: fakeUpstream{errors: map[string]error{
			goReleasesURL: errors.New("boom"),
		}},
	}
	if code := Run(opts, []string{"--tools"}); code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	if got := errOut.String(); !strings.Contains(got, "cannot read upstream version for go") {
		t.Fatalf("stderr = %q, want the upstream error", got)
	}
}
