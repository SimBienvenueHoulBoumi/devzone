package mysql

import (
	"context"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

// TestApplyApplicationWritesGitOps checks that the MySQL Application is written
// in the GitOps repository and waited for, with no direct Application apply.
func TestApplyApplicationWritesGitOps(t *testing.T) {
	f := newFixture(t)
	f.installClock()
	f.programGitOps("kind-devzone", "v1.2.3", false, "")
	e := newEnv(context.Background(), f.opts)
	if code := e.applyApplication("data"); code != 0 {
		t.Fatalf("applyApplication: code %d, stderr %q", code, f.errOut.String())
	}
	manifest := writtenApplication(t, f.r.Calls())
	for _, want := range []string{
		"name: devzone-mysql", "targetRevision: v1.2.3", "path: charts/devzone-mysql",
		"releaseName: mysql", "name: claim", `value: "data"`,
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("Application manifest %q misses %q", manifest, want)
		}
	}
	waited := false
	for _, call := range f.r.Calls() {
		joined := strings.Join(call.Args, " ")
		if call.Name == "helm" {
			t.Fatalf("chart installed directly: %v", call)
		}
		if call.Name == "kubectl" && strings.Contains(joined, "apply") &&
			strings.Contains(joined, "application.argoproj.io") {
			t.Fatalf("Application applied directly: %v", call)
		}
		if call.Name == "kubectl" && strings.Contains(joined, config.NamespaceArgoCD) &&
			strings.Contains(joined, "jsonpath={.spec.source.targetRevision}") {
			waited = true
		}
	}
	if !waited {
		t.Fatalf("the Application revision was not waited for: %+v", f.r.Calls())
	}
}
