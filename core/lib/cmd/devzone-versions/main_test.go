package main

import (
	"bytes"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/versions"
)

// TestRunUsageUnknownMode checks the thin main of the versions command: an
// unknown mode is refused with the usage.
func TestRunUsageUnknownMode(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--bogus"}, &out, &errOut, versions.Options{}); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if got := errOut.String(); got != versions.UsageVersions+"\n" {
		t.Fatalf("stderr = %q, want %q", got, versions.UsageVersions+"\n")
	}
}

// TestRunHelp checks the thin main of the versions command: the help mode
// prints the help text and succeeds.
func TestRunHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-h"}, &out, &errOut, versions.Options{}); code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if got := out.String(); got != versions.HelpText() {
		t.Fatalf("stdout = %q, want %q", got, versions.HelpText())
	}
}

// TestRunApplyToolBadOption checks the thin main of the versions command: a bad
// option of --apply is refused with the usage.
func TestRunApplyToolBadOption(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--apply", "go", "1.28.0", "--force"}, &out, &errOut, versions.Options{}); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if got := errOut.String(); got != versions.ApplyToolUsage+"\n" {
		t.Fatalf("stderr = %q, want %q", got, versions.ApplyToolUsage+"\n")
	}
}

// TestRunExistingTicketArgCount checks the thin main of the versions command: a
// wrong arity of --existing-ticket is refused with the usage.
func TestRunExistingTicketArgCount(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--existing-ticket", "repowarden"}, &out, &errOut, versions.Options{}); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if got := errOut.String(); got != versions.UsageVersions+"\n" {
		t.Fatalf("stderr = %q, want %q", got, versions.UsageVersions+"\n")
	}
}
