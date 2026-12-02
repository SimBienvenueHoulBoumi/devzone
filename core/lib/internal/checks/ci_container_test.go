package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// workflowContent reads the functional workflow of the repository under test.
func workflowContent(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", ".github", "workflows", "fonctionnel.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// jobBlock returns the block of the workflow that starts at the given job key.
func jobBlock(content, job string) string {
	lines := strings.Split(content, "\n")
	start := -1
	for i, line := range lines {
		if strings.HasPrefix(line, "  "+job+":") {
			start = i
			break
		}
	}
	if start < 0 {
		return ""
	}
	var out []string
	for i := start; i < len(lines); i++ {
		line := lines[i]
		if i > start && len(line) >= 2 && line[0] == ' ' && line[1] == ' ' && (len(line) < 3 || line[2] != ' ') && line != "" {
			break
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// TestTesterDecidesFromTheChangedFiles checks the path decision of the CI.
func TestTesterDecidesFromTheChangedFiles(t *testing.T) {
	if Tester("README.md\nmanage/docs/reference.md\n.github/workflows/release.yml") {
		t.Fatal("a documentation only pull request runs the container tests")
	}
	if Tester("") {
		t.Fatal("an empty change set runs the container tests")
	}
	changed := ".devcontainer/devzone\ncore/manage/test/cli.bats\ncore/manage/devzone\nMakefile\n.gitattributes\n.github/workflows/fonctionnel.yml\ncore/cmd/devzone/main.go\ncore/internal/framework/cli/cli.go\ncore/go.mod\ncore/go.sum\n"
	if !Tester(changed) {
		t.Fatal("a pod or CLI change runs the container tests")
	}
	nearMiss := "manage/docs/Makefile.md\npackage.json.bak\nautre/manage/x\nworkspace/projet/internal/x.go\ngo.mod.bak\n"
	if Tester(nearMiss) {
		t.Fatal("a file name close to a followed path runs the container tests")
	}
}

// TestCiSyntheseNothingToTest checks the summary when the pull request touches
// no CI tested path.
func TestCiSyntheseNothingToTest(t *testing.T) {
	verdict, ok := CiSynthese("false", "success", "skipped", "skipped", "skipped", "skipped", "success")
	if !ok {
		t.Fatalf("verdict = %q, ok = %v", verdict, ok)
	}
	if !strings.Contains(verdict, "nothing to test") {
		t.Fatalf("verdict %q lacks the nothing to test verdict", verdict)
	}
}

// TestCiSyntheseFailingBats checks the summary when a bats job failed.
func TestCiSyntheseFailingBats(t *testing.T) {
	verdict, ok := CiSynthese("false", "success", "success", "success", "success", "success", "failure")
	if ok {
		t.Fatalf("verdict = %q, ok = %v", verdict, ok)
	}
	if !strings.Contains(verdict, "\u2716 bats : failure") {
		t.Fatalf("verdict %q lacks the bats failure", verdict)
	}
}

// TestCiSyntheseCancelledBats checks the summary when a bats job was cancelled.
func TestCiSyntheseCancelledBats(t *testing.T) {
	verdict, ok := CiSynthese("false", "success", "success", "success", "success", "success", "cancelled")
	if ok {
		t.Fatalf("verdict = %q, ok = %v", verdict, ok)
	}
	if !strings.Contains(verdict, "\u2716 bats : cancelled") {
		t.Fatalf("verdict %q lacks the bats cancellation", verdict)
	}
}

// TestCiSyntheseFailedContainerJob checks the summary when one container job
// failed while the bats passed.
func TestCiSyntheseFailedContainerJob(t *testing.T) {
	verdict, ok := CiSynthese("true", "success", "success", "failure", "success", "success", "success")
	if ok {
		t.Fatalf("verdict = %q, ok = %v", verdict, ok)
	}
	if !strings.Contains(verdict, "\u2716 cli : failure") {
		t.Fatalf("verdict %q lacks the cli failure", verdict)
	}
}

// TestCiSyntheseChangeDetection checks the summary when the change detection
// failed.
func TestCiSyntheseChangeDetection(t *testing.T) {
	verdict, ok := CiSynthese("true", "failure", "success", "success", "success", "success", "success")
	if ok {
		t.Fatalf("verdict = %q, ok = %v", verdict, ok)
	}
	if !strings.Contains(verdict, "\u2716 changes: failure") {
		t.Fatalf("verdict %q lacks the change detection failure", verdict)
	}
}

// TestFunctionalWorkflowIaArm64Job checks the ia-arm64 job block of the
// functional workflow.
func TestFunctionalWorkflowIaArm64Job(t *testing.T) {
	block := jobBlock(workflowContent(t), "ia-arm64")
	for _, want := range []string{
		"runs-on: ubuntu-24.04-arm",
		"if: needs.changements.outputs.tester == 'true'",
		"devzone enable ai",
		"claude --version",
		"opencode --version",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("the ia-arm64 job block lacks %q", want)
		}
	}
}

// TestFunctionalWorkflowBatsJob checks the bats job block of the functional
// workflow. Bats tests were ported to Go (#1084); the job is now a no-op.
func TestFunctionalWorkflowBatsJob(t *testing.T) {
	block := jobBlock(workflowContent(t), "bats")
	for _, want := range []string{
		"name: bats",
		"runs-on: ubuntu-latest",
		"Bats migrated to Go",
	} {
		if !strings.Contains(block, want) {
			t.Fatalf("the bats job block lacks %q", want)
		}
	}
	for _, unwanted := range []string{"npx --yes bats", "manage/test/shard.sh"} {
		if strings.Contains(block, unwanted) {
			t.Fatalf("the bats job block still contains %q", unwanted)
		}
	}
}
