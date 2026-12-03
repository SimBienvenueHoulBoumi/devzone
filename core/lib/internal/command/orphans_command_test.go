package command

import (
	"bytes"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/cli"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

func TestOrphansListsObjectsAbsentFromTheApplication(t *testing.T) {
	r := fake.New()
	app := `{"spec":{"destination":{"namespace":"devzone-gitlab"},"sources":[{"helm":{"releaseName":"gitlab"}}]},` +
		`"status":{"resources":[{"kind":"Deployment","name":"gitlab-webservice-default"}]}}`
	r.On("kubectl", []string{"--context", "devzone", "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-gitlab", "-o", "json"},
		exec.Result{Stdout: []byte(app)})
	r.On("kubectl", []string{"--context", "devzone", "-n", "devzone-gitlab", "get", orphanKinds,
		"-l", "app.kubernetes.io/instance=gitlab", "-o", "json"},
		exec.Result{Stdout: []byte(`{"items":[{"kind":"Deployment","metadata":{"name":"gitlab-webservice-default"}},{"kind":"Deployment","metadata":{"name":"gitlab-gitlab-runner"}}]}`)})
	var out, errOut bytes.Buffer
	code := orphansCommand(&cli.Context{Args: []string{"devzone-gitlab"}, Out: &out, Err: &errOut, Runner: r})
	if code != 0 {
		t.Fatalf("code = %d, err = %q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Deployment/gitlab-gitlab-runner") || strings.Contains(out.String(), "Deployment/gitlab-webservice-default") {
		t.Fatalf("output = %q", out.String())
	}
	for _, c := range r.Calls() {
		if strings.Contains(strings.Join(c.Args, " "), "delete") {
			t.Fatalf("orphans must not delete anything: %v", c.Args)
		}
	}
}

// TestOrphansNeverListVolumes checks that the claims of a StatefulSet are not
// listed: they come from its volumeClaimTemplates and hold the data.
func TestOrphansNeverListVolumes(t *testing.T) {
	if strings.Contains(orphanKinds, "persistentvolumeclaims") {
		t.Fatal("volumes must never be proposed as orphans")
	}
}

func TestOrphansRefusesWithoutApplication(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := orphansCommand(&cli.Context{Out: &out, Err: &errOut, Runner: fake.New()}); code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
}
