package gitlab

import (
	"fmt"
	"strings"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/internal/framework/config"
)

const (
	// applicationRefreshTimeout is the maximum time Argo CD gets to apply the
	// Application written in the GitOps repository.
	applicationRefreshTimeout = 300 * time.Second
	// applicationRefreshInterval is the delay between two reads of the cluster
	// while waiting for that Application.
	applicationRefreshInterval = 5 * time.Second
)

// waitApplicationRevision polls the cluster until devzone-gitlab declares the
// revision written in the repository, then returns 0. It stops with a clear
// error at the end of the bounded delay so the following steps never start
// against an Application Argo CD has not applied yet.
func (r *run) waitApplicationRevision(revision string) int {
	deadline := r.now().Add(r.refreshTimeout)
	for {
		res, err := r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD,
			"get", "application.argoproj.io", "devzone-gitlab",
			"-o", "jsonpath={.spec.source.targetRevision}"})
		if err == nil && res.Code == 0 && strings.TrimSpace(string(res.Stdout)) == revision {
			return 0
		}
		if !r.now().Before(deadline) {
			fmt.Fprintf(r.errOut(), "Argo CD did not apply devzone-gitlab at %s within %ds: check devzone argocd status\n",
				revision, r.refreshTimeout/time.Second)
			return 1
		}
		r.sleep(r.refreshInterval)
	}
}
