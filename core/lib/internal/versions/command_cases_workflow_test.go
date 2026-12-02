package versions

import (
	"os"
	"strings"
	"testing"
)

// TestVersionsWorkflowKeepsProposedDesignOnly checks that the workflow still
// uses the proposed design heading of the ticket protocol and never writes the
// retained one, as the versions.bats workflow case requires.
func TestVersionsWorkflowKeepsProposedDesignOnly(t *testing.T) {
	protocol := commandFile(t, repoPath(t, "core", "lib", "manage", "scripts", "ci", "ticket-protocol.txt"))
	workflow := commandFile(t, repoPath(t, ".github", "workflows", "versions.yml"))
	if !strings.Contains(protocol, "## Conception propos") {
		t.Fatal("ticket protocol no longer holds the proposed design heading")
	}
	if !strings.Contains(workflow, "$design_heading") {
		t.Fatal("workflow no longer reads the design heading from the protocol")
	}
	if strings.Contains(workflow, "## Conception retenue") {
		t.Fatal("workflow writes the retained design heading")
	}
}

// TestVersionsWorkflowHourlyCronAndConditionalRepowardenInstall checks the
// hourly schedule and the conditional install step of the versions workflow,
// as the versions.bats workflow case requires.
func TestVersionsWorkflowHourlyCronAndConditionalRepowardenInstall(t *testing.T) {
	path := repoPath(t, ".github", "workflows", "versions.yml")
	workflow := commandFile(t, path)
	if !strings.Contains(workflow, `cron: "17 * * * *"`) {
		t.Fatal("workflow no longer has the hourly cron")
	}
	const header = "- name: Repowarden at the same pinned version as the container"
	lines := strings.Split(workflow, "\n")
	step := []string{}
	inStep := false
	for _, line := range lines {
		if strings.Contains(line, header) {
			inStep = true
			continue
		}
		if inStep && strings.HasPrefix(line, "      - ") {
			break
		}
		if inStep {
			step = append(step, line)
		}
	}
	if len(step) == 0 {
		t.Fatal("workflow no longer has the repowarden install step")
	}
	body := strings.Join(step, "\n")
	for _, want := range []string{
		"if: steps.retards.outputs.present == 'true'",
		`npm install -g "repowarden`,
		`@$version"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("repowarden install step = %q, want %q", body, want)
		}
	}
}

// TestRepositoryWorkflowFilesAreReadable guards the path helper used by the
// two workflow cases: every file must still be reachable from the test source.
func TestRepositoryWorkflowFilesAreReadable(t *testing.T) {
	for _, parts := range [][]string{
		{".github", "workflows", "versions.yml"},
		{"core", "lib", "manage", "scripts", "ci", "ticket-protocol.txt"},
		{".devcontainer", "devzone"},
	} {
		path := repoPath(t, parts...)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("cannot read %s: %v", path, err)
		}
	}
}
