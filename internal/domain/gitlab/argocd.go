package gitlab

import (
	"fmt"
	"os"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/internal/domain/argocd"
	"github.com/SimBienvenueHoulBoumi/devzone/internal/framework/config"
)

// repoURL is the default GitOps repository URL of the Applications
// (catalogue_argocd_load of catalog-argocd.sh, DEVZONE_REPO_URL).
func (r *run) repoURL() string {
	if url := os.Getenv("DEVZONE_REPO_URL"); url != "" {
		return url
	}
	return "https://github.com/SimBienvenueHoulBoumi/devzone.git"
}

// stateValue returns the value of key in the state of the instance
// (the last line key=... of the state file, cluster.sh cluster_saved style).
func (r *run) stateValue(key string) string {
	data, err := os.ReadFile(r.state)
	if err != nil {
		return ""
	}
	value := ""
	for _, line := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(line, key+"="); ok {
			value = v
		}
	}
	return value
}

// argocdRevision returns the revision of the devzone charts through the shared
// rule: explicit setting, package version, or newest published tag containing
// the chart. It fails instead of returning an empty revision.
func (r *run) argocdRevision() (string, error) {
	return argocd.ResolveRevision(r.ctx, argocd.RevisionInputs{
		Runner:   r.runner(),
		Root:     r.root,
		ConfPath: r.root + "/.argocd.conf",
		Repo:     r.repoURL(),
		Chart:    "devzone-gitlab",
	})
}

// argocdActive reports whether Argo CD is running in the cluster: it is true
// exactly when its namespace exists there (kubectl get namespace, code 0). The
// command runs in the pod, where the local state file and the charts folder do
// not reflect the cluster, so neither is consulted. The revision is resolved
// separately and its failure stops the installation.
func (r *run) argocdActive() bool {
	res, err := r.kubectlAdmin([]string{"get", "namespace", config.NamespaceArgoCD})
	return err == nil && res.Code == 0
}

// applicationApply writes the Application devzone-gitlab on the wrapper chart
// at the revision into the GitOps repository, as apps/devzone-gitlab.yaml. The
// internal URL of the webservice follows the namespace of the instance and
// existing Helm objects are adopted as they are: no volume, no secret and no
// namespace is deleted. Argo CD alone applies the file: a hard refresh of the
// root Application is requested, then the service Application is awaited with
// the written revision. A run without a repository is stopped by install.
func (r *run) applicationApply(revision string) int {
	fmt.Fprintf(r.out(), "▶ Application devzone-gitlab (Argo CD, charts/devzone-gitlab at %s)…\n", revision)
	repo := r.gitopsRepo()
	if repo == "" {
		return 1
	}
	present, err := r.applicationPresent()
	if err != nil {
		fmt.Fprintf(r.errOut(), "devzone : cannot read Application devzone-gitlab: %v\n", err)
		return 1
	}
	first := !present
	policy := argocd.SyncPolicy{}
	if !first {
		p, err := r.applicationSyncPolicy()
		if err != nil {
			fmt.Fprintf(r.errOut(), "devzone : cannot read Application devzone-gitlab: %v\n", err)
			return 1
		}
		policy = p
	}
	manifest := applicationManifestWithRelease(r.namespace(), r.repoURL(), revision, r.applicationReleaseName(),
		first, policy,
		"gitlab-runner.gitlabUrl=http://gitlab-webservice-default."+r.namespace()+".svc:8181")
	if err := r.gitopsWriteApp("devzone-gitlab", manifest, "devzone: application devzone-gitlab"); err != nil {
		fmt.Fprintf(r.errOut(), "devzone : application devzone-gitlab not written to the GitOps repository (%s): %v\n", repo, err)
		return 1
	}
	_, _ = r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "annotate", "application.argoproj.io",
		"devzone", "argocd.argoproj.io/refresh=hard", "--overwrite"})
	return r.waitApplicationRevision(revision)
}

// gitopsRepo returns the GitOps repository designated for this run through
// the shared resolution rule, "" when none is designated.
func (r *run) gitopsRepo() string { return config.GitOpsRepo(r.root) }

// gitopsProvider returns the provider of the GitOps repository ("gitlab" or
// empty like gitops_is_gitlab of gitops.sh) through the same shared rule.
func (r *run) gitopsProvider() string { return config.GitOpsProvider(r.root) }

// applicationExists reports whether the Application devzone-gitlab is in the
// devzone-argocd namespace (catalogue_argocd_application_exists).
func (r *run) applicationExists() bool {
	if r.stateValue("argocd") != "on" {
		return false
	}
	_, err := r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-gitlab"})
	return err == nil
}

// applicationRetirer removes the Application when GitLab is uninstalled: its
// resources leave with it (argocd.sh gitlab_application_retirer).
func (r *run) applicationRetirer() {
	if !r.applicationExists() {
		return
	}
	_, _ = r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "delete", "application.argoproj.io",
		"devzone-gitlab", "--ignore-not-found", "--wait=true"})
}

// applicationPresent reports whether the Application devzone-gitlab exists in
// the cluster. A NotFound answer means it is absent; any other error is
// returned so the caller can stop instead of guessing.
func (r *run) applicationPresent() (bool, error) {
	res, err := r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-gitlab"})
	if err != nil {
		if isNotFoundText(err.Error() + string(res.Stderr) + string(res.Stdout)) {
			return false, nil
		}
		text := strings.TrimSpace(err.Error())
		if text == "" {
			text = strings.TrimSpace(string(res.Stderr))
		}
		if text == "" {
			text = strings.TrimSpace(string(res.Stdout))
		}
		return false, fmt.Errorf("%s", text)
	}
	if res.Code == 0 {
		return true, nil
	}
	text := string(res.Stderr) + string(res.Stdout)
	if isNotFoundText(text) {
		return false, nil
	}
	errText := strings.TrimSpace(string(res.Stderr))
	if errText == "" {
		errText = strings.TrimSpace(string(res.Stdout))
	}
	if errText == "" {
		errText = fmt.Sprintf("exit status %d", res.Code)
	}
	return false, fmt.Errorf("%s", errText)
}

// applicationReleaseName reads the Helm release name of an existing
// Application so an adopted GitLab keeps its object names and its data. An
// absent or empty release name falls back to "gitlab".
func (r *run) applicationReleaseName() string {
	res, err := r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "get", "application.argoproj.io",
		"devzone-gitlab", "-o", "jsonpath={.spec.source.helm.releaseName}"})
	if err != nil || res.Code != 0 {
		return "gitlab"
	}
	name := strings.TrimSpace(string(res.Stdout))
	if name == "" {
		return "gitlab"
	}
	return name
}

// applicationManifest returns the safe Application manifest with the default
// Helm release name "gitlab".
func applicationManifest(namespace, repo, revision string, params ...string) string {
	return applicationManifestWithRelease(namespace, repo, revision, "gitlab", false, argocd.SyncPolicy{}, params...)
}

// applicationManifestWithRelease returns the Application manifest of the
// gitlab service through the shared data service renderer: releaseName is a
// field of spec.source.helm, no cascade finalizer removes data and an existing
// synchronization policy is kept.
func applicationManifestWithRelease(namespace, repo, revision, releaseName string, first bool, policy argocd.SyncPolicy, params ...string) string {
	var b strings.Builder
	if err := argocd.RenderServiceApplication(&b, argocd.ServiceApplication{
		Name:        config.NamespaceGitLab,
		Namespace:   namespace,
		Repo:        repo,
		Revision:    revision,
		Path:        "charts/devzone-gitlab",
		ReleaseName: releaseName,
		Params:      params,
		First:       first,
		Existing:    argocd.ExistingApplication{ReleaseName: releaseName, SyncPolicy: policy},
	}); err != nil {
		return ""
	}
	return b.String()
}

// applicationSyncPolicy reads the synchronization policy of the existing
// Application so a rewrite keeps it as read on the cluster. A NotFound answer
// yields the zero policy; any other error is returned.
func (r *run) applicationSyncPolicy() (argocd.SyncPolicy, error) {
	res, err := r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-gitlab", "-o", "json"})
	if err != nil {
		if isNotFoundText(err.Error() + string(res.Stderr) + string(res.Stdout)) {
			return argocd.SyncPolicy{}, nil
		}
		text := strings.TrimSpace(err.Error())
		if text == "" {
			text = strings.TrimSpace(string(res.Stderr))
		}
		if text == "" {
			text = strings.TrimSpace(string(res.Stdout))
		}
		return argocd.SyncPolicy{}, fmt.Errorf("%s", text)
	}
	if res.Code != 0 {
		text := string(res.Stderr) + string(res.Stdout)
		if isNotFoundText(text) {
			return argocd.SyncPolicy{}, nil
		}
		errText := strings.TrimSpace(string(res.Stderr))
		if errText == "" {
			errText = strings.TrimSpace(string(res.Stdout))
		}
		if errText == "" {
			errText = fmt.Sprintf("exit status %d", res.Code)
		}
		return argocd.SyncPolicy{}, fmt.Errorf("%s", errText)
	}
	return argocd.ParseExistingApplication(res.Stdout).SyncPolicy, nil
}

// isNotFoundText reports whether kubectl's answer means the Application is
// absent, reusing the NotFound/not found wording already used by the rest of
// the code.
func isNotFoundText(text string) bool {
	return strings.Contains(text, "NotFound") || strings.Contains(strings.ToLower(text), "not found")
}
