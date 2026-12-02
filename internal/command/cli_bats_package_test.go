package command

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// cliBatsPackReport is the part of the npm report the package case reads.
type cliBatsPackReport struct {
	Files []struct {
		Path string `json:"path"`
	} `json:"files"`
}

// TestCLIBatsNPMPackageContent ports the bats case where the npm package holds
// the expected files and no local or development file.
func TestCLIBatsNPMPackageContent(t *testing.T) {
	b := newCLIBats(t)
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("npm absent")
	}
	t.Setenv("npm_config_cache", t.TempDir())
	t.Setenv("npm_config_update_notifier", "false")
	t.Setenv("npm_config_audit", "false")
	t.Setenv("npm_config_fund", "false")
	cmd := exec.Command("npm", "pack", "--dry-run", "--json", "--ignore-scripts")
	cmd.Dir = b.Root
	cmd.Env = append(os.Environ(), "npm_config_loglevel=error")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("npm pack --dry-run: %v", err)
	}
	var reports []cliBatsPackReport
	if err := json.Unmarshal(out, &reports); err != nil || len(reports) == 0 {
		t.Fatalf("npm pack produced no usable report: %v", err)
	}
	shipped := map[string]bool{}
	for _, file := range reports[0].Files {
		shipped[file.Path] = true
	}
	for _, f := range []string{
		"manage/devzone", ".devcontainer/devcontainer.json", ".devcontainer/devzone",
		"Makefile", "README.md", "LICENSE", "package.json",
	} {
		if !shipped[f] {
			t.Errorf("missing from the package: %s", f)
		}
	}
	forbidden := regexp.MustCompile(`^(manage/test/|\.github/|workspace/|\.devzone\.|\.repowarden\.conf)`)
	for path := range shipped {
		if forbidden.MatchString(path) {
			t.Errorf("unexpected file in the package: %s", path)
		}
	}
}

// cliBatsBashBlocks returns the lines inside the ```bash blocks of text.
func cliBatsBashBlocks(text string) string {
	var b strings.Builder
	inside := false
	for _, line := range strings.Split(text, "\n") {
		if line == "```bash" {
			inside = true
			continue
		}
		if line == "```" {
			inside = false
			continue
		}
		if inside {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// TestCLIBatsReadmeCitesCommands ports the bats case where the README cites the
// npm commands and every subcommand named in its bash blocks is in --help.
func TestCLIBatsReadmeCitesCommands(t *testing.T) {
	b := newCLIBats(t)
	readme := cliBatsRead(t, filepath.Join(b.Root, "README.md"))
	for _, c := range []string{"npm install -g devzone", "npm uninstall -g devzone", "devzone uninstall"} {
		if !strings.Contains(readme, c) {
			t.Fatalf("absent from the README: %s", c)
		}
	}
	help := b.run(t, "--help")
	if help.Code != 0 {
		t.Fatalf("--help code=%d output=%q", help.Code, help.Output())
	}
	citations := cliBatsBashBlocks(readme)
	if strings.TrimSpace(citations) == "" {
		t.Fatal("no bash block found in the README")
	}
	folders := map[string]bool{}
	folderRe := regexp.MustCompile(`npx devzone ([A-Za-z0-9_-]+)`)
	for _, match := range folderRe.FindAllStringSubmatch(readme, -1) {
		folders[match[1]] = true
	}
	wordRe := regexp.MustCompile(`(?m)(^|[^A-Za-z0-9_-])devzone ([A-Za-z0-9_-]+)`)
	seen := map[string]bool{}
	for _, match := range wordRe.FindAllStringSubmatch(citations, -1) {
		word := match[2]
		if word == "" || strings.HasPrefix(word, "-") || folders[word] || seen[word] {
			continue
		}
		seen[word] = true
		if !strings.Contains(help.Output(), word) {
			t.Fatalf("devzone %s absent from devzone --help", word)
		}
	}
}
