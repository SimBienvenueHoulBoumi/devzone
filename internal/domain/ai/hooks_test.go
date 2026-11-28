package ai

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeSettingsFile puts a settings document in the disposable home.
func writeSettingsFile(t *testing.T, f fixture, data string) {
	t.Helper()
	path := settingsFile(f.o.home())
	os.MkdirAll(path[:strings.LastIndex(path, "/")], 0o755)
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// settingsCommands reads every hook command of a settings document, both flat
// and nested, so tests compare decoded values instead of JSON escaping.
func settingsCommands(t *testing.T, data []byte) []string {
	t.Helper()
	var doc struct {
		Hooks struct {
			PreToolUse []struct {
				Command string `json:"command"`
				Hooks   []struct {
					Command string `json:"command"`
				} `json:"hooks"`
			} `json:"PreToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var commands []string
	for _, entry := range doc.Hooks.PreToolUse {
		if entry.Command != "" {
			commands = append(commands, entry.Command)
		}
		for _, hook := range entry.Hooks {
			commands = append(commands, hook.Command)
		}
	}
	return commands
}

// countCommand returns how often a command appears in decoded settings.
func countCommand(commands []string, want string) int {
	count := 0
	for _, command := range commands {
		if command == want {
			count++
		}
	}
	return count
}

// TestGuardHooksIdempotent checks that installing twice keeps one guard entry.
func TestGuardHooksIdempotent(t *testing.T) {
	f := withCode(t, newFixture(t))
	if err := InstallGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	if err := InstallGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(settingsFile(f.o.home()))
	if err != nil {
		t.Fatal(err)
	}
	if count := countCommand(settingsCommands(t, data), guardHookCommand); count != 1 {
		t.Fatalf("guard entries = %d, settings = %q", count, data)
	}
}

// TestGuardHooksMigratesOldEntry checks that a stale guard entry is replaced
// once, never duplicated, and that removal clears both generations of hooks.
func TestGuardHooksMigratesOldEntry(t *testing.T) {
	f := withCode(t, newFixture(t))
	oldCommand := "bash \"" + filepath.Join(f.o.devcontainerDir(), "ai", guardScript) + "\" --format claude"
	doc := map[string]any{
		"model": "user/model",
		"hooks": map[string]any{
			"PreToolUse": []any{map[string]any{
				"matcher": "Bash",
				"hooks": []any{
					map[string]any{"type": "command", "command": "outil-personnel"},
					map[string]any{"type": "command", "command": oldCommand},
					map[string]any{"type": "command", "command": oldCommand},
				},
			}},
		},
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	writeSettingsFile(t, f, string(data))
	if err := InstallGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	if err := InstallGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	installed, err := os.ReadFile(settingsFile(f.o.home()))
	if err != nil {
		t.Fatal(err)
	}
	commands := settingsCommands(t, installed)
	if count := countCommand(commands, guardHookCommand); count != 1 {
		t.Fatalf("guard entries = %d, settings = %q", count, installed)
	}
	for _, command := range commands {
		if command == oldCommand {
			t.Fatalf("stale guard entry remains: %q", installed)
		}
	}
	if !strings.Contains(string(installed), "outil-personnel") || !strings.Contains(string(installed), "user/model") {
		t.Fatalf("user settings were lost: %q", installed)
	}
	if err := RemoveGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	removed, err := os.ReadFile(settingsFile(f.o.home()))
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range settingsCommands(t, removed) {
		if command == guardHookCommand || command == oldCommand {
			t.Fatalf("guard entry remains after removal: %q", removed)
		}
	}
	if !strings.Contains(string(removed), "outil-personnel") || !strings.Contains(string(removed), "user/model") {
		t.Fatalf("user settings were lost on removal: %q", removed)
	}
}

// TestGuardHooksPreserveOtherSettings checks that user keys and hooks survive.
func TestGuardHooksPreserveOtherSettings(t *testing.T) {
	f := withCode(t, newFixture(t))
	writeSettingsFile(t, f, `{"model":"x/y","env":{"AUTRE":"valeur","KUBECONFIG":"ancien"},"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"outil-personnel"}]}]}}`)
	if err := InstallGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(settingsFile(f.o.home()))
	for _, want := range []string{"x/y", "valeur", "outil-personnel"} {
		if !strings.Contains(string(data), want) {
			t.Fatalf("settings = %q, want %q", data, want)
		}
	}
	if !strings.Contains(string(data), f.o.home()+"/.kube/agent.config") {
		t.Fatalf("KUBECONFIG not set: %q", data)
	}
	if err := RemoveGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(settingsFile(f.o.home()))
	if strings.Contains(string(data), "KUBECONFIG") ||
		countCommand(settingsCommands(t, data), guardHookCommand) != 0 ||
		!strings.Contains(string(data), "outil-personnel") {
		t.Fatalf("settings after removal = %q", data)
	}
}

// TestGuardHooksMissingOrInvalidSettings checks the two refusal messages.
func TestGuardHooksMissingOrInvalidSettings(t *testing.T) {
	f := newFixture(t)
	if err := InstallGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.err.String(), "missing") {
		t.Fatalf("err = %q", f.err.String())
	}
	writeSettingsFile(t, f, "{ nope")
	f.err.Reset()
	if err := InstallGuardHooks(f.o); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.err.String(), "invalid JSON") {
		t.Fatalf("err = %q", f.err.String())
	}
	data, _ := os.ReadFile(settingsFile(f.o.home()))
	if string(data) != "{ nope" {
		t.Fatalf("file = %q", data)
	}
}

// TestRepowardenHooksRemovedWithoutBinary checks the jq-equivalent removal.
func TestRepowardenHooksRemovedWithoutBinary(t *testing.T) {
	f := newFixture(t)
	writeSettingsFile(t, f, `{"model":"user","hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"repowarden guard --format claude"},{"type":"command","command":"outil-personnel"}]}]}}`)
	if err := removeRepowardenHooks(f.o); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(settingsFile(f.o.home()))
	if strings.Contains(string(data), "repowarden") || !strings.Contains(string(data), "outil-personnel") ||
		!strings.Contains(string(data), "user") {
		t.Fatalf("settings = %q", data)
	}
}
