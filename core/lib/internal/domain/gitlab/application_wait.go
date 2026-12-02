package gitlab

import (
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/domain/argocd"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

// waitApplicationRevision waits for the GitLab Application through the shared
// data-service wait, named with the namespace that carries the instance.
func (r *run) waitApplicationRevision(revision string) int {
	return argocd.WaitApplicationRevision(argocd.ApplicationWaitInputs{
		Ctx:      r.ctx,
		Runner:   r.runner(),
		ErrOut:   r.errOut(),
		Now:      r.now,
		Sleep:    r.sleep,
		Timeout:  r.refreshTimeout,
		Interval: r.refreshInterval,
	}, config.NamespaceGitLab, revision)
}
