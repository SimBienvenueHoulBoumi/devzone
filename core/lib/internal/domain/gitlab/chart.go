package gitlab

// runnerAncienRetirer removes the release gitlab-runner of the installations
// before the wrapper chart (#396, chart.sh gitlab_runner_ancien_retirer). The
// installation never calls it; only the uninstallation still needs it.
func (r *run) runnerAncienRetirer() {
	_, _ = r.helmAdmin([]string{"uninstall", "gitlab-runner", "--namespace", r.namespace()})
}
