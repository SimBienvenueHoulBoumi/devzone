package command

import (
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestCLIBatsCreateCompleteFolder ports the bats case where a new folder holds
// every file a devzone needs, and neither the npm command nor the tests.
func TestCLIBatsCreateCompleteFolder(t *testing.T) {
	b := newCLIBats(t)
	res := b.run(t, "mon-devzone", "--kubernetes")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "created in") {
		t.Fatalf("output %q lacks the creation notice", res.Output())
	}
	target := filepath.Join(b.Dir, "mon-devzone")
	for _, f := range []string{
		".devcontainer/devcontainer.json", ".devcontainer/devzone", "Makefile",
		".gitattributes", "README.md", "LICENSE", "src/.gitkeep",
		".gitignore", ".devzone/state/version",
	} {
		if !cliBatsExists(target, f) {
			t.Errorf("missing: %s", f)
		}
	}
	if cliBatsExists(target, "manage/devzone") {
		t.Error("the npm command was copied")
	}
	if cliBatsExists(target, "manage/test") {
		t.Error("the tests were copied")
	}
	gitignore := cliBatsRead(t, filepath.Join(target, ".gitignore"))
	if !cliBatsContainsLine(gitignore, "src/*") {
		t.Errorf(".gitignore lacks src/*: %q", gitignore)
	}
	if !cliBatsContainsLine(gitignore, ".devzone/state/") {
		t.Errorf(".gitignore lacks .devzone/state/backup/: %q", gitignore)
	}
}

// TestCLIBatsManifestChecksums ports the bats case where .devzone/state/version holds
// the package version and one checksum per copied file.
func TestCLIBatsManifestChecksums(t *testing.T) {
	b := newCLIBats(t)
	if res := b.run(t, "mon-devzone", "--kubernetes"); res.Code != 0 {
		t.Fatalf("create code=%d output=%q", res.Code, res.Output())
	}
	target := filepath.Join(b.Dir, "mon-devzone")
	version := b.run(t, "--version")
	if version.Code != 0 {
		t.Fatalf("--version code=%d output=%q", version.Code, version.Output())
	}
	manifest := cliBatsRead(t, config.Version(target))
	wantVersion := "version " + strings.TrimSuffix(version.Output(), "\n")
	if got := strings.Split(manifest, "\n")[0]; got != wantVersion {
		t.Fatalf("first line = %q, want %q", got, wantVersion)
	}
	for _, f := range []string{
		".devcontainer/devcontainer.json", ".devcontainer/devzone", "Makefile",
		".gitattributes", "README.md", "LICENSE",
	} {
		sum := cliBatsChecksum(t, filepath.Join(target, filepath.FromSlash(f)))
		if !cliBatsContainsLine(manifest, sum+"  "+f) {
			t.Errorf("checksum absent for %s", f)
		}
	}
	if strings.Contains(manifest, "manage/devzone") {
		t.Error("the npm command is in the manifest")
	}
	if cliBatsHasSuffixLine(manifest, "  .gitignore") {
		t.Error("the local .gitignore is in the manifest")
	}
}

// TestCLIBatsCreateEmbedsNoDevelopmentFiles ports the bats case where the new
// folder holds no bin/, tests, CI or repository settings.
func TestCLIBatsCreateEmbedsNoDevelopmentFiles(t *testing.T) {
	b := newCLIBats(t)
	if res := b.run(t, "mon-devzone", "--kubernetes"); res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	target := filepath.Join(b.Dir, "mon-devzone")
	for _, f := range []string{"bin", "test", ".github", ".repowarden.conf", "package.json", ".devzone/state/log"} {
		if cliBatsExists(target, f) {
			t.Errorf("unexpected entry: %s", f)
		}
	}
}

// TestCLIBatsCreateEmptyFolder ports the bats case where an existing empty
// folder is accepted.
func TestCLIBatsCreateEmptyFolder(t *testing.T) {
	b := newCLIBats(t)
	scripttest.MakeDir(t, filepath.Join(b.Dir, "vide"))
	res := b.run(t, "vide", "--kubernetes")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !cliBatsExists(filepath.Join(b.Dir, "vide"), "Makefile") {
		t.Error("Makefile missing from the accepted empty folder")
	}
}

// TestCLIBatsCreateNonEmptyRefused ports the bats case where a non-empty folder
// is refused and nothing is overwritten.
func TestCLIBatsCreateNonEmptyRefused(t *testing.T) {
	b := newCLIBats(t)
	full := scripttest.MakeDir(t, filepath.Join(b.Dir, "plein"))
	scripttest.Write(t, filepath.Join(full, "file"), "important\n")
	res := b.run(t, "plein")
	if res.Code != 1 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "not empty") {
		t.Fatalf("output %q lacks the refusal", res.Output())
	}
	if got := cliBatsRead(t, filepath.Join(full, "file")); got != "important\n" {
		t.Errorf("file content = %q, want it untouched", got)
	}
	if cliBatsExists(full, "Makefile") {
		t.Error("Makefile was created in the refused folder")
	}
}

// TestCLIBatsGitopsNone ports the bats case where --gitops none is recorded in
// .devzone/config/argocd.conf.
func TestCLIBatsGitopsNone(t *testing.T) {
	b := newCLIBats(t)
	res := b.run(t, "mon-devzone", "--gitops", "none", "--kubernetes")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	conf := cliBatsRead(t, filepath.Join(b.Dir, "mon-devzone", ".devzone/config/argocd.conf"))
	if !cliBatsContainsLine(conf, "[argocd]") || !cliBatsContainsLine(conf, "    repo = none") {
		t.Fatalf(".devzone/config/argocd.conf = %q", conf)
	}
}

// TestCLIBatsGitopsURL ports the bats case where --gitops <url> records the URL.
func TestCLIBatsGitopsURL(t *testing.T) {
	b := newCLIBats(t)
	res := b.run(t, "mon-devzone", "--gitops", "https://github.com/x/y.git", "--kubernetes")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	conf := cliBatsRead(t, filepath.Join(b.Dir, "mon-devzone", ".devzone/config/argocd.conf"))
	if !cliBatsContainsLine(conf, "    repo = https://github.com/x/y.git") {
		t.Fatalf(".devzone/config/argocd.conf = %q", conf)
	}
}

// TestCLIBatsGitopsGitHub ports the bats case where --gitops github derives the
// repository from the gh account.
func TestCLIBatsGitopsGitHub(t *testing.T) {
	b := newCLIBats(t)
	b.writeFake(t, "gh", `#!/usr/bin/env bash
case "$*" in
    "auth status") exit 0 ;;
    "api user --jq .login") echo tester ;;
esac
exit 0
`)
	res := b.run(t, "mon-devzone", "--gitops", "github", "--kubernetes")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	conf := cliBatsRead(t, filepath.Join(b.Dir, "mon-devzone", ".devzone/config/argocd.conf"))
	if !cliBatsContainsLine(conf, "    repo = https://github.com/tester/devzone-argocd.git") {
		t.Fatalf(".devzone/config/argocd.conf = %q", conf)
	}
}

// TestCLIBatsNoGitopsNotice ports the bats case where no option and no terminal
// mean none, with a notice naming --gitops.
func TestCLIBatsNoGitopsNotice(t *testing.T) {
	b := newCLIBats(t)
	res := b.run(t, "mon-devzone", "--kubernetes")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	if !strings.Contains(res.Output(), "--gitops") {
		t.Fatalf("output %q lacks the --gitops notice", res.Output())
	}
	conf := cliBatsRead(t, filepath.Join(b.Dir, "mon-devzone", ".devzone/config/argocd.conf"))
	if !cliBatsContainsLine(conf, "    repo = none") {
		t.Fatalf(".devzone/config/argocd.conf = %q", conf)
	}
}

// TestCLIBatsFreeNameCreatesFolder ports the bats case where a free name always
// creates the folder.
func TestCLIBatsFreeNameCreatesFolder(t *testing.T) {
	b := newCLIBats(t)
	res := b.run(t, "mon-projet", "--kubernetes")
	if res.Code != 0 {
		t.Fatalf("code=%d output=%q", res.Code, res.Output())
	}
	info, err := os.Stat(filepath.Join(b.Dir, "mon-projet", ".devcontainer"))
	if err != nil || !info.IsDir() {
		t.Fatalf("mon-projet/.devcontainer missing: %v", err)
	}
}
