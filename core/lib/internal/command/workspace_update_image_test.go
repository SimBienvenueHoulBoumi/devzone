package command

import (
	"bytes"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/cli"
)

// TestUpdateCommandSkipsUnpublishedRelease checks that without --version the
// command warns on stderr about a release whose image is missing and deploys
// the most recent release that does have one.
func TestUpdateCommandSkipsUnpublishedRelease(t *testing.T) {
	t.Chdir(t.TempDir())
	writeModules(t, "argocd=off\n")
	stubUpdate(t, false)
	updateTags = func(string) []string { return []string{"v0.2.0", "v0.1.0"} }
	var calls []string
	updateImageExists = func(tag string) bool {
		calls = append(calls, tag)
		return tag == "0.1.0"
	}
	var deployed []string
	updateDeploy = func(_ *cli.Context, repository, tag, revision string) int {
		deployed = []string{repository, tag, revision}
		return 0
	}
	var out, errOut bytes.Buffer
	ctx := &cli.Context{Args: []string{"update", "--yes"}, Out: &out, Err: &errOut}
	if code := workspaceCommand(ctx); code != 0 {
		t.Fatalf("status = %d, stderr = %q", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "⚠ v0.2.0 skipped: its image is not published") {
		t.Fatalf("stderr = %q", errOut.String())
	}
	if strings.Join(deployed, " ") != "ghcr.io/simbienvenuehoulboumi/devzone-workspace 0.1.0 v0.1.0" {
		t.Fatalf("deploy = %v", deployed)
	}
	if len(calls) != 2 || calls[0] != "0.2.0" || calls[1] != "0.1.0" {
		t.Fatalf("registry calls = %v", calls)
	}
	if !strings.Contains(out.String(), "workspace on v0.1.0") {
		t.Fatalf("stdout = %q", out.String())
	}
}

// TestUpdateCommandReportsNoPublishedRelease checks that when every recent
// release lacks an image the command names the tried versions and changes
// nothing, without presenting the failure as a skipped release.
func TestUpdateCommandReportsNoPublishedRelease(t *testing.T) {
	t.Chdir(t.TempDir())
	writeModules(t, "argocd=off\n")
	stubUpdate(t, false)
	updateTags = func(string) []string { return []string{"v0.2.0", "v0.1.0"} }
	updateImageExists = func(string) bool { return false }
	updateDeploy = func(*cli.Context, string, string, string) int { t.Fatal("deploy without an image"); return 1 }
	var out, errOut bytes.Buffer
	ctx := &cli.Context{Args: []string{"update", "--yes"}, Out: &out, Err: &errOut}
	if code := workspaceCommand(ctx); code != 1 {
		t.Fatalf("status = %d, stderr = %q", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "no recent release has a published image") ||
		!strings.Contains(errOut.String(), "0.2.0") || !strings.Contains(errOut.String(), "0.1.0") {
		t.Fatalf("stderr = %q", errOut.String())
	}
	if strings.Contains(errOut.String(), "skipped") {
		t.Fatalf("a registry outage was presented as a skipped release: %q", errOut.String())
	}
}
