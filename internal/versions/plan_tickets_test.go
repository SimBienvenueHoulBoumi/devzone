package versions

import (
	"bytes"
	"strings"
	"testing"
)

func TestOpenTicketSameTitleNotPlanned(t *testing.T) {
	tc := newFakeTicketChecker()
	tc.tickets["go"] = "50\tgo 1.27.1 → 1.28.0 in the image\tapp/repowarden-devzone"
	input := "go 1.27.1 1.28.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, tc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out) != "" {
		t.Fatalf("expected empty output, got: %s", out)
	}
}

func TestOpenTicketAnotherTitleExistant(t *testing.T) {
	tc := newFakeTicketChecker()
	tc.tickets["go"] = "51\tgo 1.26.0 → 1.27.1 in the image\tapp/repowarden-devzone"
	input := "go 1.27.1 1.28.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, tc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if countKind(out, "plan") != 0 {
		t.Fatalf("expected 0 plan lines, got %d", countKind(out, "plan"))
	}
	lines := splitLines([]byte(out))
	if len(lines) == 0 {
		t.Fatalf("expected an existant line, got none")
	}
	fields := splitTab(lines[0], 7)
	if string(fields[0]) != "existant" {
		t.Fatalf("kind = %q, want %q", string(fields[0]), "existant")
	}
	if string(fields[6]) != "51" {
		t.Fatalf("ticket = %q, want %q", string(fields[6]), "51")
	}
	if string(fields[4]) != "go 1.27.1 → 1.28.0 in the image" {
		t.Fatalf("title = %q, want %q", string(fields[4]), "go 1.27.1 → 1.28.0 in the image")
	}
}

func TestSameTitleAnotherAuthorIgnored(t *testing.T) {
	tc := newFakeTicketChecker()
	tc.tickets["go"] = "52\tgo 1.27.1 → 1.28.0 in the image\tintruder"
	input := "go 1.27.1 1.28.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, tc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if countKind(out, "plan") != 1 {
		t.Fatalf("expected 1 plan line, got %d", countKind(out, "plan"))
	}
}

func TestUnknownToolRefused(t *testing.T) {
	input := "foo 1.0.0 2.0.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err == nil {
		t.Fatalf("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "unknown tool") {
		t.Fatalf("error = %q, want to contain %q", err.Error(), "unknown tool")
	}
	if strings.TrimSpace(out) != "" {
		t.Fatalf("expected empty output, got: %s", out)
	}
}

func TestLineWithoutUpstreamRefused(t *testing.T) {
	input := "go 1.27.1"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err == nil {
		t.Fatalf("expected an error, got nil")
	}
	if !strings.Contains(err.Error(), "invalid line") {
		t.Fatalf("error = %q, want to contain %q", err.Error(), "invalid line")
	}
	if strings.TrimSpace(out) != "" {
		t.Fatalf("expected empty output, got: %s", out)
	}
}

func TestMissingAuthorUsage(t *testing.T) {
	var out, errOut bytes.Buffer
	err := Plan(bytes.NewReader([]byte("")), &out, &errOut, "", 3, newFakeTicketChecker())
	if err == nil {
		t.Fatalf("expected an error, got nil")
	}
	if err.Error() != UsageMessage {
		t.Fatalf("error = %q, want %q", err.Error(), UsageMessage)
	}
	if out.String() != "" || errOut.String() != "" {
		t.Fatalf("expected no output, got stdout %q and stderr %q", out.String(), errOut.String())
	}
}
