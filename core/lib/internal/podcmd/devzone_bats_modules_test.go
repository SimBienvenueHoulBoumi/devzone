package podcmd

import (
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestDevzoneBatsUnknownModule ports the unknown module case: the message names
// the module, the exit code is 1, and no state is written.
func TestDevzoneBatsUnknownModule(t *testing.T) {
	d := newDevzoneBats(t)

	res := d.run("enable", "nexistepas")
	batsCode(t, res, 1)
	batsContains(t, res, "unknown module : nexistepas")

	res = d.run("enable")
	batsCode(t, res, 1)

	res = d.run("is-enabled", "nexistepas")
	batsCode(t, res, 2)

	if batsExists(d.statePath()) {
		t.Fatalf("state written for an unknown module: %s", d.statePath())
	}
}

// TestDevzoneBatsUnknownCommand ports the unknown command case: the launcher
// refuses an unrecognized command with exit code 1.
func TestDevzoneBatsUnknownCommand(t *testing.T) {
	d := newDevzoneBats(t)

	res := d.run("truc")
	batsCode(t, res, 1)
}

// TestDevzoneBatsActiveStatus ports the active case: is-enabled is silent, off
// gives a non-zero code, and after enabling ai the code is 0.
func TestDevzoneBatsActiveStatus(t *testing.T) {
	d := newDevzoneBats(t)

	res := d.run("is-enabled", "ai")
	if res.Code == 0 {
		t.Fatalf("is-enabled ai before enable = 0, want non-zero")
	}
	if strings.TrimSpace(res.Output()) != "" {
		t.Fatalf("is-enabled ai wrote output: %q", res.Output())
	}

	_ = d.run("enable", "ai")

	res = d.run("is-enabled", "ai")
	batsCode(t, res, 0)
	if strings.TrimSpace(res.Output()) != "" {
		t.Fatalf("is-enabled ai after enable wrote output: %q", res.Output())
	}

	res = d.run("is-enabled", "kubernetes")
	if res.Code == 0 {
		t.Fatalf("is-enabled kubernetes = 0, want non-zero")
	}
	if strings.TrimSpace(res.Output()) != "" {
		t.Fatalf("is-enabled kubernetes wrote output: %q", res.Output())
	}
}

// TestDevzoneBatsSharedClaudeReportedOnce ports the shared Claude case: the
// warning appears when the state is created, then never again.
func TestDevzoneBatsSharedClaudeReportedOnce(t *testing.T) {
	d := newDevzoneBats(t)
	d.write(filepath.Join(d.Home, ".claude", ".credentials.json"), "{}\n")

	res := d.run("is-enabled", "ai")
	if res.Code == 0 {
		t.Fatalf("is-enabled ai = 0, want non-zero")
	}
	batsContains(t, res, "shared Claude Code/opencode connection found: devzone enable ai to use it here")

	res = d.run("is-enabled", "ai")
	if res.Code == 0 {
		t.Fatalf("is-enabled ai = 0, want non-zero")
	}
	if strings.TrimSpace(res.Output()) != "" {
		t.Fatalf("shared connection reported again: %q", res.Output())
	}
}

// TestDevzoneBatsSharedOpencodeReportedOnce ports the shared opencode case: the
// same warning appears once from the opencode authentication file.
func TestDevzoneBatsSharedOpencodeReportedOnce(t *testing.T) {
	d := newDevzoneBats(t)
	d.write(filepath.Join(d.Home, ".local", "share", "opencode", "auth.json"), "{}\n")

	res := d.run("is-enabled", "ai")
	if res.Code == 0 {
		t.Fatalf("is-enabled ai = 0, want non-zero")
	}
	batsContains(t, res, "shared Claude Code/opencode connection found")

	res = d.run("is-enabled", "ai")
	if res.Code == 0 {
		t.Fatalf("is-enabled ai = 0, want non-zero")
	}
	if strings.TrimSpace(res.Output()) != "" {
		t.Fatalf("shared connection reported again: %q", res.Output())
	}
}

// TestDevzoneBatsSharedConnectionNotReportedOnMigration ports the migration
// case: a taken-over state never reports a shared connection.
func TestDevzoneBatsSharedConnectionNotReportedOnMigration(t *testing.T) {
	d := newDevzoneBats(t)
	d.write(filepath.Join(d.Home, ".config", "devzone", "modules"), "ai=on\nkubernetes=on\n")
	d.write(filepath.Join(d.Home, ".claude", ".credentials.json"), "{}\n")

	res := d.run("is-enabled", "ai")
	batsCode(t, res, 0)
	if strings.TrimSpace(res.Output()) != "" {
		t.Fatalf("shared connection reported during migration: %q", res.Output())
	}
}

// TestDevzoneBatsMigrationTakesGlobalStateOnce ports the migration case: the
// former global state is moved to the instance root and its source removed.
func TestDevzoneBatsMigrationTakesGlobalStateOnce(t *testing.T) {
	d := newDevzoneBats(t)
	global := filepath.Join(d.Home, ".config", "devzone", "modules")
	d.write(global, "ai=on\nkubernetes=on\n")

	res := d.run("is-enabled", "ai")
	batsCode(t, res, 0)

	if !batsExists(d.statePath()) {
		t.Fatalf("instance state missing: %s", d.statePath())
	}
	if batsExists(global) {
		t.Fatalf("global state source still present: %s", global)
	}
	if !devzoneBatsHasLine(d.read(d.statePath()), "ai=on") {
		t.Fatalf("state = %q", d.read(d.statePath()))
	}
}

// TestDevzoneBatsMigrationSecondDevzoneGetsDefaults ports the second devzone
// case: once the source is moved, another root starts from the default values.
func TestDevzoneBatsMigrationSecondDevzoneGetsDefaults(t *testing.T) {
	d := newDevzoneBats(t)
	d.write(filepath.Join(d.Home, ".config", "devzone", "modules"), "ai=on\nkubernetes=on\n")
	_ = d.run("is-enabled", "ai")

	root2 := filepath.Join(d.Tmp, "racine2")
	scripttest.MakeDir(t, filepath.Join(root2, "workspace"))
	d.set("DEVZONE_ROOT=" + root2)

	res := d.run("is-enabled", "ai")
	if res.Code == 0 {
		t.Fatalf("is-enabled ai = 0, want non-zero")
	}
	state2 := config.Modules(root2)
	if !batsExists(state2) {
		t.Fatalf("second instance state missing: %s", state2)
	}
	content := d.read(state2)
	if !devzoneBatsHasLine(content, "ai=off") || !devzoneBatsHasLine(content, "kubernetes=off") {
		t.Fatalf("second instance state = %q", content)
	}
}
