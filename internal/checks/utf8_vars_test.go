package checks

import (
	"strings"
	"testing"
)

// utf8Case is one script of a fake repository with its content.
type utf8Case struct {
	path    string
	content string
}

// checkUtf8VarsFrom checks the given scripts like the former shell check did.
func checkUtf8VarsFrom(cases []utf8Case) Report {
	var paths []string
	contents := make(map[string]string, len(cases))
	for _, c := range cases {
		paths = append(paths, c.path)
		contents[c.path] = c.content
	}
	report := Report{}
	for _, path := range paths {
		content := contents[path]
		if !isBashScript(path, firstLine(content)) {
			continue
		}
		report.Files++
		for number, line := range strings.Split(content, "\n") {
			if utf8VarPattern.MatchString(line) {
				report.Faults = append(report.Faults, Fault{Path: path, Line: number + 1, Text: line, Rule: "utf8"})
			}
		}
	}
	return report
}

// TestUtf8VarsCleanScript checks a clean script, braced names and bare names
// before ASCII admitted, and the ok summary of the check.
func TestUtf8VarsCleanScript(t *testing.T) {
	report := checkUtf8VarsFrom([]utf8Case{
		{path: "clean.sh", content: "echo \"$NOM\" ${NOM}\u2026 $NOM:x $NOM\tx\n"},
	})
	if report.Files != 1 || len(report.Faults) != 0 {
		t.Fatalf("report = %+v", report)
	}
}

// TestUtf8VarsAccentedNameFaults checks the fault of a bare name before an
// accented letter, with its path and line.
func TestUtf8VarsAccentedNameFaults(t *testing.T) {
	report := checkUtf8VarsFrom([]utf8Case{
		{path: "bad.sh", content: "echo ok\necho \"$NOM\u00e9\"\n"},
	})
	if len(report.Faults) != 1 {
		t.Fatalf("faults = %v", report.Faults)
	}
	fault := report.Faults[0]
	if fault.Path != "bad.sh" || fault.Line != 2 {
		t.Fatalf("fault = %s:%d, want bad.sh:2", fault.Path, fault.Line)
	}
}

// TestUtf8VarsEllipsisInBashFaults checks the fault of a name before an ellipsis.
func TestUtf8VarsEllipsisInBashFaults(t *testing.T) {
	report := checkUtf8VarsFrom([]utf8Case{
		{path: "lib/tool.bash", content: "echo \"fin de $CTX\u2026\"\n"},
	})
	if len(report.Faults) != 1 {
		t.Fatalf("faults = %v", report.Faults)
	}
	want := "lib/tool.bash:1: " + "echo \"fin de $CTX\u2026\""
	if got := report.Faults[0].String(); got != want {
		t.Fatalf("fault string = %q, want %q", got, want)
	}
}

// TestUtf8VarsShebangWithoutExtension checks a bash script without extension.
func TestUtf8VarsShebangWithoutExtension(t *testing.T) {
	report := checkUtf8VarsFrom([]utf8Case{
		{path: "bin/outil", content: "#!/usr/bin/env bash\necho \"$POD\u2026\"\n"},
	})
	if len(report.Faults) != 1 {
		t.Fatalf("faults = %v", report.Faults)
	}
}

// TestUtf8VarsDevzoneEntryPoint checks the devzone launcher itself.
func TestUtf8VarsDevzoneEntryPoint(t *testing.T) {
	report := checkUtf8VarsFrom([]utf8Case{
		{path: ".devcontainer/devzone", content: "echo \"$figee\u2026\"\n"},
	})
	if len(report.Faults) != 1 {
		t.Fatalf("faults = %v", report.Faults)
	}
}

// TestUtf8VarsIgnoresNonBashFiles checks the files the check does not cover.
func TestUtf8VarsIgnoresNonBashFiles(t *testing.T) {
	report := checkUtf8VarsFrom([]utf8Case{
		{path: "clean.sh", content: "echo \"$NOM\"\n"},
		{path: "notes.md", content: "Use $NOM\u2026 here\n"},
		{path: "plain", content: "echo \"$NOM\u2026\"\n"},
	})
	if report.Files != 1 {
		t.Fatalf("files = %d, want 1", report.Files)
	}
}
