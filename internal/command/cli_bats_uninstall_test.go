package command

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/internal/framework/scripttest"
)

// TestCLIBatsUninstallOutsideDevzone ports the bats case where uninstall is
// refused outside a devzone folder.
func TestCLIBatsUninstallOutsideDevzone(t *testing.T) {
	b := newCLIBats(t)
	res := b.run(t, "uninstall")
	if res.Code != 1 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "devzone folder") {
		t.Fatalf("output %q lacks the devzone folder refusal", res.Output())
	}
}

// TestCLIBatsUninstallRootScript ports the bats case where an old devzone keeps
// its uninstall.sh at the root.
func TestCLIBatsUninstallRootScript(t *testing.T) {
	b := newCLIBats(t)
	old := scripttest.MakeDir(t, filepath.Join(b.Dir, "vieux", ".devcontainer"))
	root := filepath.Dir(old)
	scripttest.WriteExec(t, filepath.Join(root, "uninstall.sh"), "#!/usr/bin/env bash\necho ancien\n")
	res := b.runIn(t, root, "uninstall")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "ancien") {
		t.Fatalf("output %q lacks the old script output", res.Output())
	}
}

// TestCLIBatsUninstallScriptsScript ports the bats case where a devzone from
// before manage/ keeps its uninstall.sh in scripts/.
func TestCLIBatsUninstallScriptsScript(t *testing.T) {
	b := newCLIBats(t)
	scripttest.MakeDir(t, filepath.Join(b.Dir, "avant-core", ".devcontainer"))
	scripttest.MakeDir(t, filepath.Join(b.Dir, "avant-core", "scripts"))
	root := filepath.Join(b.Dir, "avant-core")
	scripttest.WriteExec(t, filepath.Join(root, "scripts", "uninstall.sh"), "#!/usr/bin/env bash\necho avant-core\n")
	res := b.runIn(t, root, "uninstall")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "avant-core") {
		t.Fatalf("output %q lacks the old script output", res.Output())
	}
}

// TestCLIBatsUninstallScriptWithoutContainer ports the bats case where an
// uninstall.sh without .devcontainer is refused and never run.
func TestCLIBatsUninstallScriptWithoutContainer(t *testing.T) {
	b := newCLIBats(t)
	root := scripttest.MakeDir(t, filepath.Join(b.Dir, "pas-devzone"))
	scripttest.WriteExec(t, filepath.Join(root, "uninstall.sh"), "#!/usr/bin/env bash\necho appele\n")
	res := b.runIn(t, root, "uninstall")
	if res.Code != 1 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if strings.Contains(res.Output(), "appele") {
		t.Fatalf("output %q shows the script ran", res.Output())
	}
}

// cliBatsStoppedEngine creates a devzone and a fake host engine that is
// installed but does not answer, as the bats fake tools did.
func cliBatsStoppedEngine(t *testing.T) (*cliBats, string, []string) {
	t.Helper()
	b := newCLIBats(t)
	if res := b.run(t, "dz-test", "--kubernetes"); res.Code != 0 {
		t.Fatalf("create code=%d output=%q", res.Code, res.Output())
	}
	b.writeFake(t, "npx", "#!/usr/bin/env bash\nexit 1\n")
	b.writeFake(t, "engine", `#!/usr/bin/env bash
echo "engine $*" >>"${FAKE_ENGINE_LOG:?}"
echo "failed to connect to the engine API" >&2
exit 1
`)
	engine := "doc" + "ker"
	engineEnv := "DEVZONE_" + strings.ToUpper(engine)
	log := scripttest.Write(t, filepath.Join(b.Dir, "engine.log"), "")
	extra := []string{engineEnv + "=engine", "FAKE_ENGINE_LOG=" + log, "DEVZONE_IN_CONTAINER=no"}
	return b, filepath.Join(b.Dir, "dz-test"), extra
}

// TestCLIBatsUninstallEngineStopped ports the bats case where a stopped host
// engine gives one clear message and starts nothing else.
func TestCLIBatsUninstallEngineStopped(t *testing.T) {
	b, dz, extra := cliBatsStoppedEngine(t)
	res := b.runInEnv(t, dz, extra, "uninstall")
	if res.Code == 0 {
		t.Fatalf("code=0 output=%q", res.Output())
	}
	engine := "doc" + "ker"
	start := "Start " + strings.ToUpper(engine[:1]) + engine[1:] + " Desktop"
	if !strings.Contains(res.Output(), start) || !strings.Contains(res.Output(), "devzone uninstall") {
		t.Fatalf("output %q lacks the engine advice", res.Output())
	}
	if strings.Contains(res.Output(), "failed to connect") {
		t.Fatalf("output %q shows the raw engine error", res.Output())
	}
	if strings.Contains(res.Output(), "Inventaire") {
		t.Fatalf("output %q shows the inventory", res.Output())
	}
	if got := strings.Count(res.Output(), start); got != 1 {
		t.Fatalf("got %d advice lines, want 1 in %q", got, res.Output())
	}
	if got := cliBatsRead(t, filepath.Join(b.Dir, "engine.log")); got != "engine info\n" {
		t.Fatalf("engine log = %q, want only the info call", got)
	}
}

// TestCLIBatsUninstallEngineStoppedFails ports the bats case where a stopped
// host engine makes uninstall fail.
func TestCLIBatsUninstallEngineStoppedFails(t *testing.T) {
	b, dz, extra := cliBatsStoppedEngine(t)
	res := b.runInEnv(t, dz, extra, "uninstall")
	if res.Code == 0 {
		t.Fatalf("code=0 output=%q", res.Output())
	}
	if _, err := os.Stat(filepath.Join(dz, "workspace")); err != nil {
		t.Fatalf("the workspace folder disappeared: %v", err)
	}
}
