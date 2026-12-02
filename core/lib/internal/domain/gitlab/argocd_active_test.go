package gitlab

import (
	"context"
	"os"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/platform/kube"
)

// TestArgocdActiveUsesOnlyClusterNamespace checks that neither the local
// module state nor a local chart folder can override the cluster's answer.
func TestArgocdActiveUsesOnlyClusterNamespace(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state string
		chart bool
		code  int
		want  bool
	}{
		{"state off, namespace present", "argocd=off\n", false, 0, true},
		{"state on, local chart present, namespace absent", "argocd=on\n", true, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.writeFile(".devzone/config/modules", tc.state)
			if tc.chart {
				if err := os.MkdirAll(f.root+"/charts/devzone-gitlab", 0o755); err != nil {
					t.Fatal(err)
				}
			}
			f.programCurrentContext("devzone")
			f.r.On("kubectl", []string{"--kubeconfig=" + kube.AdminKubeconfig("devzone"),
				"--context", "devzone", "get", "namespace", "devzone-argocd"},
				exec.Result{Code: tc.code})
			r := newRun(context.Background(), f.opts())
			if got := r.argocdActive(); got != tc.want {
				t.Errorf("argocdActive() = %v, want %v", got, tc.want)
			}
		})
	}
}
