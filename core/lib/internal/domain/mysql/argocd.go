package mysql

import (
	"fmt"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/domain/argocd"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	chartrepo "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/platform/argocd"
)

// requireGitOps refuses an installation without a declared repository or a
// running Argo CD. Both checks happen before any resource is written; Argo CD
// is judged by its namespace in the cluster, never by the local module state.
func (e *env) requireGitOps(ctxName string) bool {
	if config.GitOpsRepo(e.root) == "" {
		e.lineRefusal("no GitOps repository declared,", "declare one first: devzone argocd init")
		return false
	}
	if !e.kube.ArgoCDActive(e.ctx, e.kube.AccountContext(ctxName)) {
		e.lineRefusal("Argo CD is required but not running,", "please run: devzone enable argocd")
		return false
	}
	return true
}

// lineRefusal writes the two exact lines of an installation that cannot start.
func (e *env) lineRefusal(reason, remedy string) {
	if e.opts.Err == nil {
		return
	}
	fmt.Fprintf(e.opts.Err, "devzone : mysql : %s\n%s\n", reason, remedy)
}

// applyApplication writes devzone-mysql into the GitOps repository, asks the
// root Application for a hard refresh and waits until Argo CD applies the
// written revision. The chosen claim and the older release name are kept so
// an existing volume and its data are adopted, not recreated.
func (e *env) applyApplication(claim string) int {
	revision, err := argocd.DataServiceRevision(e.ctx, e.runner(), e.root, e.codeRoot, "mysql")
	if err != nil {
		e.fail("cannot resolve the chart revision: %v", err)
		return 1
	}
	e.line("▶ Application devzone-mysql (Argo CD, charts/devzone-mysql at %s)…", revision)
	params := []string{
		"image=" + setting("MYSQL_IMAGE", "mysql:8.4"),
		"port=" + setting("MYSQL_PORT", "3306"),
		"memory=" + setting("MYSQL_MEMOIRE", "1Gi"),
		"size=" + setting("MYSQL_TAILLE", "5Gi"),
	}
	if claim != "" && claim != "donnees" {
		params = append(params, "claim="+claim)
	}
	opts := argocd.Options{
		Runner:    e.runner(),
		Out:       e.opts.Out,
		Err:       e.opts.Err,
		Root:      e.root,
		CodeRoot:  e.codeRoot,
		StatePath: e.state.Path(),
	}
	code := argocd.WriteDataServiceApplication(e.ctx, opts, argocd.DataServiceApplicationInput{
		Name:           "devzone-mysql",
		Namespace:      ns,
		Repo:           chartrepo.RepoURL(),
		Revision:       revision,
		Path:           "charts/devzone-mysql",
		DefaultRelease: "mysql",
		Params:         params,
	}, e.opts.Out, e.opts.Err)
	if code != 0 {
		return code
	}
	return argocd.WaitApplicationRevision(argocd.ApplicationWaitInputs{
		Ctx:      e.ctx,
		Runner:   e.runner(),
		ErrOut:   e.opts.Err,
		Now:      e.now,
		Sleep:    e.timing.sleep,
		Timeout:  e.refreshTimeout,
		Interval: e.refreshInterval,
	}, "devzone-mysql", revision)
}

// argocdDelete removes the Application through the Go Argo CD module; the
// namespace and the volumes stay, as in the shell module.
func (e *env) argocdDelete() error {
	opts := argocd.Options{
		Runner:    e.runner(),
		Out:       e.opts.Out,
		Err:       e.opts.Err,
		Root:      e.root,
		CodeRoot:  e.codeRoot,
		StatePath: e.state.Path(),
	}
	if code := argocd.Run(e.ctx, []string{"catalog-delete", "mysql"}, e.opts.Out, e.opts.Err, opts); code != 0 {
		return fmt.Errorf("catalog-delete: exit %d", code)
	}
	return nil
}
