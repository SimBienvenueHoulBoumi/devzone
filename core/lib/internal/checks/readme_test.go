package checks

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// inlineCode matches one span of inline code between backticks.
var inlineCode = regexp.MustCompile("`[^`]+`")

// makeTarget matches a line that starts with a Makefile target name.
var makeTarget = regexp.MustCompile(`^[a-z-]+:`)

// addFirstWord records the first word of rest as an authorized command name.
func addFirstWord(rest string, authorized map[string]bool) {
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return
	}
	word := fields[0]
	if word == "" || strings.HasPrefix(word, "--") || strings.HasPrefix(word, "<") {
		return
	}
	authorized[word] = true
}

// addWorkstationWords records the commands cited by the workstation help: the
// first word after " devzone " on each line.
func addWorkstationWords(text string, authorized map[string]bool) {
	for _, line := range strings.Split(text, "\n") {
		index := strings.Index(line, " devzone ")
		if index < 0 {
			continue
		}
		addFirstWord(line[index+len(" devzone "):], authorized)
	}
}

// addPodWords records the commands of the pod help, whose lines begin with
// two spaces then "devzone".
func addPodWords(text string, authorized map[string]bool) {
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "  devzone") {
			continue
		}
		index := strings.Index(line, "devzone ")
		if index < 0 {
			continue
		}
		addFirstWord(line[index+len("devzone "):], authorized)
	}
}

// addMakefileWords records the targets of the Makefile.
func addMakefileWords(text string, authorized map[string]bool) {
	for _, line := range strings.Split(text, "\n") {
		target := makeTarget.FindString(line)
		if target != "" {
			authorized[strings.TrimSuffix(target, ":")] = true
		}
	}
}

// documentCommands returns the inline code spans and the lines of the sh and
// bash code blocks of a documentation file.
func documentCommands(text string) []string {
	var commands []string
	for _, line := range strings.Split(text, "\n") {
		for _, span := range inlineCode.FindAllString(line, -1) {
			commands = append(commands, strings.Trim(span, "`"))
		}
	}
	inBlock := false
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "```sh") || strings.HasPrefix(line, "```bash") {
			inBlock = true
			continue
		}
		if strings.HasPrefix(line, "```") {
			inBlock = false
			continue
		}
		if inBlock {
			commands = append(commands, line)
		}
	}
	return commands
}

// firstSpaceWord returns the text before the first space, as the former shell
// extraction did; leading spaces therefore give an empty word.
func firstSpaceWord(rest string) string {
	if index := strings.IndexByte(rest, ' '); index >= 0 {
		return rest[:index]
	}
	return rest
}

// commandWord returns the first word of a cited command and whether that word
// must be checked. A command that does not start with npx devzone, make or
// devzone, and the special words the former test allowed, are not checked.
func commandWord(cmd string) (string, bool) {
	cmd = strings.TrimLeft(cmd, " \t")
	if cmd == "" {
		return "", false
	}
	var word string
	switch {
	case strings.HasPrefix(cmd, "npx devzone"):
		rest := strings.TrimPrefix(cmd, "npx devzone")
		if strings.HasPrefix(rest, "@") {
			if index := strings.IndexByte(rest, ' '); index >= 0 {
				rest = rest[index+1:]
			} else {
				rest = ""
			}
		}
		fields := strings.Fields(rest)
		if len(fields) == 0 {
			return "", false
		}
		word = fields[0]
	case strings.HasPrefix(cmd, "make "):
		word = firstSpaceWord(strings.TrimPrefix(cmd, "make "))
	case strings.HasPrefix(cmd, "devzone "):
		word = firstSpaceWord(strings.TrimPrefix(cmd, "devzone "))
	default:
		return "", false
	}
	if word == "" || strings.HasPrefix(word, "--") || word == ":" || word == "devzone" ||
		word == "devzone.instance" || word == "mon-devzone" {
		return "", false
	}
	if strings.HasPrefix(word, "devzone-") || strings.HasPrefix(word, "<") {
		return "", false
	}
	return word, true
}

// TestDocumentationCitesKnownCLICommands checks that every command cited by
// README.md and the reference begins with a known CLI command name.
func TestDocumentationCitesKnownCLICommands(t *testing.T) {
	root, err := RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	authorized := map[string]bool{"status": true}
	addWorkstationWords(runWorkstationHelp(t, "--help"), authorized)
	addPodWords(runPodHelp(t, "--help"), authorized)
	makefile, err := os.ReadFile(filepath.Join(root, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	addMakefileWords(string(makefile), authorized)
	var unknown []string
	for _, rel := range []string{"README.md", "core/lib/manage/docs/reference.md"} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		for _, cmd := range documentCommands(string(data)) {
			word, checked := commandWord(cmd)
			if checked && !authorized[word] {
				unknown = append(unknown, rel+": unknown command: "+word+" (first word of '"+cmd+"')")
			}
		}
	}
	if len(unknown) > 0 {
		t.Fatalf("Unknown commands in documentation:\n%s", strings.Join(unknown, "\n"))
	}
}
