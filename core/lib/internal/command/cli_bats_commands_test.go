package command

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

// TestCLIBatsVersionAndHelp ports the bats case for --version, --help and an
// unknown option.
func TestCLIBatsVersionAndHelp(t *testing.T) {
	b := newCLIBats(t)
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal([]byte(cliBatsRead(t, filepath.Join(b.Root, "..", "package.json"))), &pkg); err != nil {
		t.Fatalf("package.json: %v", err)
	}
	version := b.run(t, "--version")
	if version.Code != 0 {
		t.Fatalf("--version code=%d output=%q", version.Code, version.Output())
	}
	if version.Output() != pkg.Version+"\n" {
		t.Fatalf("--version output=%q, want %q", version.Output(), pkg.Version+"\n")
	}
	help := b.run(t, "--help")
	if help.Code != 0 {
		t.Fatalf("--help code=%d output=%q", help.Code, help.Output())
	}
	if !strings.Contains(help.Output(), "devzone <folder>") {
		t.Fatalf("--help output %q lacks the folder usage", help.Output())
	}
	bad := b.run(t, "--truc")
	if bad.Code != 1 {
		t.Fatalf("--truc code=%d output=%q", bad.Code, bad.Output())
	}
}

// TestCLIBatsModulesRefusedOnWorkstation ports the bats case where a pod command
// is refused on the workstation and no folder is created.
func TestCLIBatsModulesRefusedOnWorkstation(t *testing.T) {
	b := newCLIBats(t)
	res := b.run(t, "modules")
	if res.Code != 2 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "devzone modules: pod command") {
		t.Fatalf("output %q lacks the pod command refusal", res.Output())
	}
	if cliBatsExists(b.Dir, "modules") {
		t.Error("the modules folder was created")
	}
}

// cliBatsLauncherCommands returns the command names listed by the first case of
// the launcher, as the bats sed and tr pipeline did.
func cliBatsLauncherCommands(script string) []string {
	var names []string
	inside := false
	for _, line := range strings.Split(script, "\n") {
		if strings.HasPrefix(line, `case "${1:-}" in`) {
			inside = true
			continue
		}
		if inside && line == "esac" {
			break
		}
		if !inside || !strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "     ") {
			continue
		}
		rest := strings.TrimPrefix(line, "    ")
		close := strings.Index(rest, ")")
		if close < 0 {
			continue
		}
		for _, part := range strings.Split(rest[:close], "|") {
			if name := strings.Trim(part, " \""); name != "" {
				names = append(names, name)
			}
		}
	}
	return names
}

// TestCLIBatsLauncherListsContainerCommands ports the bats case where every
// container command of the launcher is refused with the pod command status and
// no folder is created.
func TestCLIBatsLauncherListsContainerCommands(t *testing.T) {
	b := newCLIBats(t)
	names := cliBatsLauncherCommands(cliBatsRead(t, filepath.Join(b.RepoRoot, ".devcontainer", "devzone")))
	if len(names) == 0 {
		t.Fatal("no command name found in the launcher")
	}
	skip := map[string]bool{
		"workspace": true, "uninstall": true, "update": true,
		"-h": true, "--help": true, "-v": true, "--version": true,
		"help": true, "*": true,
	}
	for _, cmd := range names {
		if skip[cmd] {
			continue
		}
		res := b.run(t, cmd)
		if res.Code != 2 {
			t.Fatalf("%s: code=%d output=%q, want 2", cmd, res.Code, res.Output())
		}
		if cliBatsExists(b.Dir, cmd) {
			t.Fatalf("%s: folder created", cmd)
		}
	}
}
