package ai

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestRepositoryClaudeHookIsFailClosed checks the hook committed in the
// repository, not an installer copy, so the protected workspace stays closed
// when the guard program is missing or too old.
func TestRepositoryClaudeHookIsFailClosed(t *testing.T) {
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test source")
	}
	path := filepath.Join(filepath.Dir(source), "..", "..", "..", "..", "..", ".claude", "settings.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	commands := settingsCommands(t, data)
	if len(commands) != 1 {
		t.Fatalf("hook commands = %q, want exactly one", commands)
	}
	command := commands[0]
	if command != guardHookCommand {
		t.Fatalf("hook command = %q, want %q", command, guardHookCommand)
	}
	for _, want := range []string{"devzone-guard/1 allow", "--protocol 1", "exit 2"} {
		if !strings.Contains(command, want) {
			t.Fatalf("hook command %q does not contain %q", command, want)
		}
	}
	if strings.Contains(command, guardScript) {
		t.Fatalf("hook command still calls the old guard: %q", command)
	}
}
