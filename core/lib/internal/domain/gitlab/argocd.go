package gitlab

import (
	"fmt"
	"os"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/domain/argocd"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/platform/kube"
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
		ConfPath: r.root + "/.devzone/config/argocd.conf",
		Repo:     r.repoURL(),
		Chart:    "devzone-gitlab",
	})
}

// argocdActive reports whether Argo CD is running in the cluster through the
// shared namespace check. The command runs in the pod, where the local state
// file and the charts folder do not reflect the cluster, so neither is used.
func (r *run) argocdActive() bool {
	return kube.Kube{Runner: r.runner()}.ArgoCDActive(r.ctx, r.accountContext())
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
	existing, first, err := r.readApplication()
	if err != nil {
		fmt.Fprintf(r.errOut(), "devzone : cannot read Application devzone-gitlab: %v\n", err)
		return 1
	}
	if first {
		return r.applySplitApplications(repo)
	}
	releaseName := existing.ReleaseName
	if releaseName == "" {
		releaseName = "gitlab"
	}
	manifest := applicationManifestWithRelease(r.namespace(), r.repoURL(), revision, releaseName,
		first, existing.SyncPolicy,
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

// readApplication reads devzone-gitlab once with -o json and takes its
// release name and synchronization policy from that same answer. A NotFound
// answer means a first installation; any other read error is returned so no
// policy is guessed.
func (r *run) readApplication() (argocd.ExistingApplication, bool, error) {
	if r.opts.applicationProbe != nil {
		return r.opts.applicationProbe()
	}
	res, err := r.kubectlDevzone([]string{"-n", config.NamespaceArgoCD, "get", "application.argoproj.io",
		config.NamespaceGitLab, "-o", "json"})
	found, readErr := argocd.ClassifyApplicationRead(res, err)
	if readErr != nil {
		return argocd.ExistingApplication{}, false, readErr
	}
	if !found {
		return argocd.ExistingApplication{}, true, nil
	}
	return argocd.ParseExistingApplication(res.Stdout), false, nil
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
