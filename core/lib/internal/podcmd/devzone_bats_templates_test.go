package podcmd

import (
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestDevzoneBatsOpencodeTemplateHardened ports the hardened defaults case: the
// template allows the working tools and asks or denies the risky ones.
func TestDevzoneBatsOpencodeTemplateHardened(t *testing.T) {
	model := scripttest.Read(t, filepath.Join(scripttest.Root(t), "..", "..", ".devcontainer", "opencode.jsonc"))
	for _, fragment := range []string{
		`"edit": "allow"`,
		`"webfetch": "ask"`,
		`"*": "ask"`,
		`"git *": "allow"`,
		`"bats*": "allow"`,
		`"gh auth token*": "deny"`,
		`"gh auth status --show-token*": "deny"`,
		`"*hosts.yml*": "deny"`,
		`"*.credentials*": "deny"`,
		`"*auth.json*": "deny"`,
		`"*/.ssh/*": "deny"`,
		`"curl*": "deny"`,
		`"wget*": "deny"`,
	} {
		if !strings.Contains(model, fragment) {
			t.Fatalf("opencode template misses %q", fragment)
		}
	}
}

// TestDevzoneBatsOpencodeTemplateDenyAfterAllow ports the ordering case: the
// deny rules come after every allow rule, since the last matching pattern wins.
func TestDevzoneBatsOpencodeTemplateDenyAfterAllow(t *testing.T) {
	model := scripttest.Read(t, filepath.Join(scripttest.Root(t), "..", "..", ".devcontainer", "opencode.jsonc"))
	lastAllow, firstDeny := -1, -1
	for index, line := range strings.Split(model, "\n") {
		if strings.Contains(line, `": "allow"`) {
			lastAllow = index
		}
		if firstDeny < 0 && strings.Contains(line, `": "deny"`) {
			firstDeny = index
		}
	}
	if lastAllow < 0 || firstDeny < 0 {
		t.Fatalf("allow or deny rules missing: last allow %d, first deny %d", lastAllow, firstDeny)
	}
	if firstDeny <= lastAllow {
		t.Fatalf("first deny at %d, last allow at %d: deny rules must come later", firstDeny, lastAllow)
	}
}

// TestDevzoneBatsGitignoreHidesState ports the .gitignore case: the state file
// and its failure marker never show up in git status.
func TestDevzoneBatsGitignoreHidesState(t *testing.T) {
	d := newDevzoneBats(t)
	folder := filepath.Join(d.Tmp, "git")
	scripttest.MakeDir(t, folder)
	gitignore := scripttest.Read(t, filepath.Join(scripttest.Root(t), "..", "..", ".gitignore"))
	d.write(filepath.Join(folder, ".gitignore"), gitignore)
	d.write(config.Modules(folder), "ai=on\nkubernetes=on\n")
	d.write(filepath.Join(folder, ".devzone/config/modules-failed-gitlab"), "gitlab\n")

	init := scripttest.Run(t, folder, d.env(), "", "git", "init", "-q")
	batsCode(t, init, 0)

	res := scripttest.Run(t, folder, d.env(), "", "git", "status", "--porcelain")
	batsCode(t, res, 0)
	for _, line := range strings.Split(res.Output(), "\n") {
		if strings.Contains(line, ".devzone/config/modules") {
			t.Fatalf("git status shows the state file: %q", line)
		}
	}
}
