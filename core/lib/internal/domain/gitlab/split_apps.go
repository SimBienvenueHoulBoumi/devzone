package gitlab

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/domain/argocd"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

// Versions of the official charts a first installation deploys (#922): the
// GitLab chart and the runner chart, each as its own Application.
const (
	gitlabChartRepo    = "https://charts.gitlab.io"
	gitlabChartVersion = "9.11.16"
	runnerChartVersion = "0.88.2"
)

// splitGitLabFiles returns the files a first installation writes to the GitOps
// repository, path to content: the values of each official chart, cut from the
// values of the wrapper, and the two Applications. Nothing here is a chart copy.
func splitGitLabFiles(wrapperValues, namespace, valuesRepo string) (map[string]string, error) {
	gitlabValues, ok := argocd.ValuesBlock(wrapperValues, "gitlab")
	if !ok {
		return nil, fmt.Errorf("gitlab block missing in the values of devzone-gitlab")
	}
	runnerValues, ok := argocd.ValuesBlock(wrapperValues, "gitlab-runner")
	if !ok {
		return nil, fmt.Errorf("gitlab-runner block missing in the values of devzone-gitlab")
	}
	var gitlabApp, runnerApp strings.Builder
	if err := argocd.RenderHelmApplication(&gitlabApp, argocd.HelmApplication{
		Name: "devzone-gitlab", Namespace: namespace, RepoURL: gitlabChartRepo, Chart: "gitlab",
		Version: gitlabChartVersion, ReleaseName: "gitlab", ValuesRepo: valuesRepo,
		ValueFiles: []string{"values/gitlab.yaml"},
	}); err != nil {
		return nil, err
	}
	if err := argocd.RenderHelmApplication(&runnerApp, argocd.HelmApplication{
		Name: "devzone-gitlab-runner", Namespace: namespace, RepoURL: gitlabChartRepo, Chart: "gitlab-runner",
		Version: runnerChartVersion, ReleaseName: "gitlab-runner", ValuesRepo: valuesRepo,
		ValueFiles: []string{"values/gitlab-runner.yaml"},
		Params:     []string{"gitlabUrl=http://gitlab-webservice-default." + namespace + ".svc:8181"},
	}); err != nil {
		return nil, err
	}
	// The upgrade check is a pre-upgrade hook that Argo CD also runs on a first
	// installation, where the chart-info ConfigMap it needs does not exist yet.
	gitlabValues += "upgradeCheck:\n  enabled: false\n"
	return map[string]string{
		"values/gitlab.yaml":              gitlabValues,
		"values/gitlab-runner.yaml":       runnerValues,
		"apps/devzone-gitlab.yaml":        gitlabApp.String(),
		"apps/devzone-gitlab-runner.yaml": runnerApp.String(),
	}, nil
}

// applySplitApplications writes the two Applications of a first installation to
// the GitOps repository, then asks the root Application for a hard refresh. The
// existing Application of an installed GitLab is never replaced by this path.
func (r *run) applySplitApplications(repo string) int {
	wrapper, err := os.ReadFile(filepath.Join(r.root, "core", "charts", "devzone-gitlab", "values.yaml"))
	if err != nil {
		fmt.Fprintf(r.errOut(), "devzone : values of devzone-gitlab unreadable: %v\n", err)
		return 1
	}
	files, err := splitGitLabFiles(string(wrapper), r.namespace(), repo)
	if err != nil {
		fmt.Fprintf(r.errOut(), "devzone : %v\n", err)
		return 1
	}
	for _, path := range []string{"values/gitlab.yaml", "values/gitlab-runner.yaml", "apps/devzone-gitlab.yaml", "apps/devzone-gitlab-runner.yaml"} {
		if err := r.gitopsWriteFile(path, files[path], "devzone: "+path); err != nil {
			fmt.Fprintf(r.errOut(), "devzone : %s not written to the GitOps repository (%s): %v\n", path, repo, err)
			return 1
		}
	}
	_, _ = r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "annotate", "application.argoproj.io",
		"devzone", "argocd.argoproj.io/refresh=hard", "--overwrite"})
	fmt.Fprintln(r.out(), "✔ Applications devzone-gitlab and devzone-gitlab-runner written (official charts)")
	return 0
}
