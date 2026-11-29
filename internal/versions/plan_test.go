package versions

import (
	"bytes"
	"strings"
	"testing"
)

// runPlan runs Plan and returns its stdout, stderr and error.
func runPlan(t *testing.T, author string, max int, input string, tc TicketChecker) (string, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	err := Plan(bytes.NewReader([]byte(input)), &out, &errOut, author, max, tc)
	return out.String(), errOut.String(), err
}

func splitLines(data []byte) [][]byte {
	var lines [][]byte
	last := 0
	for i := 0; i < len(data); i++ {
		if data[i] == '\n' {
			lines = append(lines, data[last:i])
			last = i + 1
		}
	}
	if last < len(data) {
		lines = append(lines, data[last:])
	}
	return lines
}

func splitTab(data []byte, n int) [][]byte {
	return bytes.SplitN(data, []byte("\t"), n)
}

// fakeTicketChecker implements TicketChecker using an in-memory map.
type fakeTicketChecker struct {
	tickets map[string]string // tool -> "number\ttitle\tauthor"
}

func newFakeTicketChecker() *fakeTicketChecker {
	return &fakeTicketChecker{tickets: make(map[string]string)}
}

func (f *fakeTicketChecker) CheckExistingTicket(tool, author string) (string, bool) {
	ticketStr, ok := f.tickets[tool]
	if !ok {
		return "", false
	}
	parts := strings.SplitN(ticketStr, "\t", 3)
	if len(parts) < 2 {
		return "", false
	}
	var ticketAuthor string
	if len(parts) == 3 {
		ticketAuthor = parts[2]
	}
	if ticketAuthor != "" && ticketAuthor != author {
		return "", false
	}
	return ticketStr, true
}

func countKind(out, kind string) int {
	n := 0
	for _, line := range splitLines([]byte(out)) {
		if len(line) == 0 {
			continue
		}
		fields := bytes.SplitN(line, []byte("\t"), 2)
		if len(fields) > 0 && string(fields[0]) == kind {
			n++
		}
	}
	return n
}

func TestMinorUpgradeOnePlanLine(t *testing.T) {
	input := "go 1.27.1 1.28.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := splitLines([]byte(out))
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d: %v", len(lines), lines)
	}
	fields := splitTab(lines[0], 7)
	if len(fields) != 7 {
		t.Fatalf("expected 7 tab-separated fields, got %d: %v", len(fields), fields)
	}
	if string(fields[0]) != "plan" {
		t.Fatalf("kind = %q, want %q", string(fields[0]), "plan")
	}
	if string(fields[1]) != "go" {
		t.Fatalf("tool = %q, want %q", string(fields[1]), "go")
	}
	if string(fields[2]) != "1.27.1" {
		t.Fatalf("pinned = %q, want %q", string(fields[2]), "1.27.1")
	}
	if string(fields[3]) != "1.28.0" {
		t.Fatalf("upstream = %q, want %q", string(fields[3]), "1.28.0")
	}
	if string(fields[4]) != "go 1.27.1 → 1.28.0 in the image" {
		t.Fatalf("title = %q, want %q", string(fields[4]), "go 1.27.1 → 1.28.0 in the image")
	}
	if string(fields[5]) != "https://go.dev/doc/devel/release#go1.28.0" {
		t.Fatalf("notes = %q, want %q", string(fields[5]), "https://go.dev/doc/devel/release#go1.28.0")
	}
	if string(fields[6]) != "-" {
		t.Fatalf("ticket = %q, want %q", string(fields[6]), "-")
	}
}

func TestTitleHasForm(t *testing.T) {
	input := "k9s 0.51.0 0.52.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := splitLines([]byte(out))
	fields := splitTab(lines[0], 7)
	expectedTitle := "k9s 0.51.0 → 0.52.0 in the image"
	if string(fields[4]) != expectedTitle {
		t.Fatalf("title = %q, want %q", string(fields[4]), expectedTitle)
	}
}

func TestToolNotesReleaseTag(t *testing.T) {
	input := "gitleaks 8.28.0 8.29.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := splitLines([]byte(out))
	fields := splitTab(lines[0], 7)
	expectedNotes := "https://github.com/gitleaks/gitleaks/releases/tag/v8.29.0"
	if string(fields[5]) != expectedNotes {
		t.Fatalf("notes = %q, want %q", string(fields[5]), expectedNotes)
	}
}

func TestMajorVersionMaureNeverPlanned(t *testing.T) {
	input := "actionlint 1.7.7 2.0.0 majeure"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := splitLines([]byte(out))
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d: %v", len(lines), lines)
	}
	fields := splitTab(lines[0], 7)
	if string(fields[0]) != "majeure" {
		t.Fatalf("kind = %q, want %q", string(fields[0]), "majeure")
	}
	if string(fields[1]) != "actionlint" {
		t.Fatalf("tool = %q, want %q", string(fields[1]), "actionlint")
	}
	if string(fields[3]) != "2.0.0" {
		t.Fatalf("upstream = %q, want %q", string(fields[3]), "2.0.0")
	}
	if countKind(out, "plan") != 0 {
		t.Fatalf("expected 0 plan lines, got %d", countKind(out, "plan"))
	}
}

func TestMajorVersionsDontUseLimit(t *testing.T) {
	input := "actionlint 1.7.7 2.0.0 majeure\ngo 1.27.1 1.28.0\nkind 0.30.0 0.31.0\nk9s 0.51.0 0.52.0\ngitleaks 8.28.0 8.29.0"
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if countKind(out, "majeure") != 1 {
		t.Fatalf("expected 1 majeure line, got %d", countKind(out, "majeure"))
	}
	if countKind(out, "plan") != 3 {
		t.Fatalf("expected 3 plan lines, got %d", countKind(out, "plan"))
	}
}

func TestMoreThanThreeToolsDeferred(t *testing.T) {
	input := "go 1.27.1 1.28.0\nk9s 0.51.0 0.52.0\nkind 0.30.0 0.31.0\ngitleaks 8.28.0 8.29.0"
	out, errOut, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if countKind(out, "plan") != 3 {
		t.Fatalf("expected 3 plan lines, got %d", countKind(out, "plan"))
	}
	want := "versions-tools-plan: deferred to the next run (at most 3 per run): gitleaks\n"
	if errOut != want {
		t.Fatalf("stderr = %q, want %q", errOut, want)
	}
}

func TestLimitGivenAsArgument(t *testing.T) {
	input := "go 1.27.1 1.28.0\nk9s 0.51.0 0.52.0"
	out, errOut, err := runPlan(t, "app/repowarden-devzone", 1, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if countKind(out, "plan") != 1 {
		t.Fatalf("expected 1 plan line, got %d", countKind(out, "plan"))
	}
	want := "versions-tools-plan: deferred to the next run (at most 1 per run): k9s\n"
	if errOut != want {
		t.Fatalf("stderr = %q, want %q", errOut, want)
	}
}

func TestNothingToDo(t *testing.T) {
	input := ""
	out, _, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.TrimSpace(out) != "" {
		t.Fatalf("expected empty output, got: %s", out)
	}
}
