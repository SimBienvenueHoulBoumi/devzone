package checks

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/command"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/podcmd"
)

// helpWords reads the French words forbidden in the CLI help.
func helpWords() []string {
	data, err := os.ReadFile("help_words.txt")
	if err != nil {
		panic(err)
	}
	var words []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			words = append(words, line)
		}
	}
	return words
}

// helpWordPattern is the whole-word matcher built from the help data file.
var helpWordPattern = func() *regexp.Regexp {
	parts := make([]string, 0, len(helpWords()))
	for _, word := range helpWords() {
		parts = append(parts, regexp.QuoteMeta(word))
	}
	return regexp.MustCompile(`(?i)\b(?:` + strings.Join(parts, "|") + `)\b`)
}()

// frenchLines returns the lines of text that hold an accent or a forbidden
// French word, as the former bats detector did.
func frenchLines(text string) []string {
	var found []string
	for _, line := range strings.Split(text, "\n") {
		if hasAccent([]byte(line)) || helpWordPattern.MatchString(line) {
			found = append(found, line)
		}
	}
	return found
}

// runWorkstationHelp runs the workstation command with args and returns its
// standard output, after clearing the variables that identify a pod.
func runWorkstationHelp(t *testing.T, args ...string) string {
	t.Helper()
	t.Setenv("DEVZONE_WORKSPACE", "")
	t.Setenv("DEVZONE_ROOT", t.TempDir())
	var out, errOut bytes.Buffer
	if code := command.Run(args, &out, &errOut); code != 0 {
		t.Fatalf("devzone %v: code = %d, stderr = %q", args, code, errOut.String())
	}
	return out.String()
}

// runPodHelp runs the pod command with args and returns its standard output,
// with no shell entry point reachable.
func runPodHelp(t *testing.T, args ...string) string {
	t.Helper()
	t.Setenv("DEVZONE_POD_SCRIPT", filepath.Join(t.TempDir(), "absent"))
	var out, errOut bytes.Buffer
	if code := podcmd.Run(args, &out, &errOut); code != 0 {
		t.Fatalf("devzone-pod %v: code = %d, stderr = %q", args, code, errOut.String())
	}
	return out.String()
}

// TestFrenchDetectorFindsAccentsAndFrenchWords checks that the detector sees an
// accent or a forbidden word and lets a clean English sentence through.
func TestFrenchDetectorFindsAccentsAndFrenchWords(t *testing.T) {
	words := helpWords()
	cases := []struct {
		text string
		want bool
	}{
		{"cr\xc3\xa9e un devzone", true},
		{"d\xc3\xa9marrer", true},
		{"Retire le " + words[0], true},
		{"start devzone " + words[8] + " le " + words[0], true},
		{"\xc5\x92uvre", true},
		{"creates a devzone in <folder> and starts it", false},
	}
	for _, c := range cases {
		if got := len(frenchLines(c.text)) > 0; got != c.want {
			t.Errorf("frenchLines(%q) found a fault = %v, want %v", c.text, got, c.want)
		}
	}
}

// TestWorkstationHelpIsEnglish checks that devzone --help holds no accent and no
// forbidden French word.
func TestWorkstationHelpIsEnglish(t *testing.T) {
	out := runWorkstationHelp(t, "--help")
	if strings.TrimSpace(out) == "" {
		t.Fatal("empty help")
	}
	if faults := frenchLines(out); len(faults) > 0 {
		t.Fatalf("French in the workstation help:\n%s", strings.Join(faults, "\n"))
	}
}

// TestWorkspaceHelpIsEnglish checks that devzone workspace help is English.
func TestWorkspaceHelpIsEnglish(t *testing.T) {
	out := runWorkstationHelp(t, "workspace", "help")
	if strings.TrimSpace(out) == "" {
		t.Fatal("empty help")
	}
	if faults := frenchLines(out); len(faults) > 0 {
		t.Fatalf("French in the workspace help:\n%s", strings.Join(faults, "\n"))
	}
}

// TestPodHelpIsEnglish checks that the pod devzone --help is English.
func TestPodHelpIsEnglish(t *testing.T) {
	out := runPodHelp(t, "--help")
	if strings.TrimSpace(out) == "" {
		t.Fatal("empty help")
	}
	if faults := frenchLines(out); len(faults) > 0 {
		t.Fatalf("French in the pod help:\n%s", strings.Join(faults, "\n"))
	}
}
