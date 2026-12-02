package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/versions"
)

// emptyTicketChecker is a ticket checker that never reports an open ticket.
type emptyTicketChecker struct{}

// CheckExistingTicket reports that no open ticket exists for the given tool.
func (emptyTicketChecker) CheckExistingTicket(tool, author string) (string, bool) {
	return "", false
}

// TestRunMissingAuthor checks the exact usage message and the exit code 2.
func TestRunMissingAuthor(t *testing.T) {
	for _, args := range [][]string{nil, {""}} {
		var out, errOut bytes.Buffer
		code := run(args, strings.NewReader(""), &out, &errOut, emptyTicketChecker{})
		if code != 2 {
			t.Fatalf("args %v: code = %d, want 2", args, code)
		}
		want := versions.UsageMessage + "\n"
		if errOut.String() != want {
			t.Fatalf("args %v: stderr = %q, want %q", args, errOut.String(), want)
		}
		if out.String() != "" {
			t.Fatalf("args %v: stdout = %q, want none", args, out.String())
		}
	}
}

// TestRunInvalidMax checks that a bad limit keeps the shell code and message.
func TestRunInvalidMax(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"app/repowarden-devzone", "x"}, strings.NewReader(""), &out, &errOut, emptyTicketChecker{})
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	want := "versions-tools-plan: invalid max: x\n"
	if errOut.String() != want {
		t.Fatalf("stderr = %q, want %q", errOut.String(), want)
	}
}

// TestRunKeepsPlanLinesOnError checks that the command does not discard lines
// already written when a later input line fails.
func TestRunKeepsPlanLinesOnError(t *testing.T) {
	input := "go 1.27.1 1.28.0\nzzz 1.0.0 1.1.0\n"
	var out, errOut bytes.Buffer
	code := run([]string{"app/repowarden-devzone", "3"}, strings.NewReader(input), &out, &errOut, emptyTicketChecker{})
	if code != 1 {
		t.Fatalf("code = %d, want 1", code)
	}
	wantOut := "plan\tgo\t1.27.1\t1.28.0\tgo 1.27.1 → 1.28.0 in the image\thttps://go.dev/doc/devel/release#go1.28.0\t-\n"
	if out.String() != wantOut {
		t.Fatalf("stdout = %q, want %q", out.String(), wantOut)
	}
	wantErr := "versions-tools-plan: unknown tool: zzz\n"
	if errOut.String() != wantErr {
		t.Fatalf("stderr = %q, want %q", errOut.String(), wantErr)
	}
}

// TestRunDeferredMessageStreams checks the exact streams of the deferred
// message when five valid tools exceed the limit of three.
func TestRunDeferredMessageStreams(t *testing.T) {
	input := "go 1.27.1 1.28.0\nk9s 0.51.0 0.52.0\nkind 0.30.0 0.31.0\ngitleaks 8.28.0 8.29.0\nactionlint 1.7.7 1.8.0\n"
	var out, errOut bytes.Buffer
	code := run([]string{"app/repowarden-devzone", "3"}, strings.NewReader(input), &out, &errOut, emptyTicketChecker{})
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if countPlanLines(out.String()) != 3 {
		t.Fatalf("stdout = %q, want three plan lines", out.String())
	}
	wantErr := "versions-tools-plan: deferred to the next run (at most 3 per run): gitleaks actionlint\n"
	if errOut.String() != wantErr {
		t.Fatalf("stderr = %q, want %q", errOut.String(), wantErr)
	}
}

// countPlanLines counts the lines starting with the plan kind.
func countPlanLines(out string) int {
	count := 0
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if strings.HasPrefix(line, "plan\t") {
			count++
		}
	}
	return count
}
