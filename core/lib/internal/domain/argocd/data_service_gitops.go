package argocd

import (
	"context"
	"fmt"
	"io"
	"path/filepath"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	chartrepo "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/platform/argocd"
)

// DataServiceApplicationInput describes the Application of a data service to
// write into the GitOps repository. DefaultRelease keeps the name of a release
// installed before Argo CD owned the service.
type DataServiceApplicationInput struct {
	Name           string
	Namespace      string
	Repo           string
	Revision       string
	Path           string
	DefaultRelease string
	Params         []string
}

// WriteDataServiceApplication writes the Application with the shared data
// service renderer and asks the root Application for a hard refresh. It has no
// direct cluster fallback: without a declared repository it returns 1 before
// any write. Only Argo CD applies the manifest to the cluster.
func WriteDataServiceApplication(ctx context.Context, opts Options, in DataServiceApplicationInput, out, errOut io.Writer) int {
	if config.GitOpsRepo(opts.Root) == "" {
		if errOut != nil {
			fmt.Fprintf(errOut, "devzone : %s : no GitOps repository declared, declare one first: devzone argocd init\n", in.Name)
		}
		return 1
	}
	m, err := newModule(ctx, opts, out, errOut)
	if err != nil {
		if errOut != nil {
			fmt.Fprintln(errOut, err)
		}
		return 1
	}
	if code := m.applyDataServiceApplication(in.Name, in.Namespace, in.Repo, in.Revision,
		in.Path, in.DefaultRelease, in.Params); code != 0 {
		return code
	}
	_, _ = m.kubectl("-n", gitopsNS, "annotate", "application.argoproj.io", gitopsRootApp,
		"argocd.argoproj.io/refresh=hard", "--overwrite")
	return 0
}

// DataServiceRevision resolves the revision of the chart that carries one data
// service, through the same shared rule as the pod's argocd command.
func DataServiceRevision(ctx context.Context, runner fexec.Runner, root, codeRoot, service string) (string, error) {
	chart, err := ChartForService(service)
	if err != nil {
		return "", err
	}
	return ResolveRevision(ctx, RevisionInputs{
		Runner:   runner,
		Root:     root,
		CodeRoot: codeRoot,
		ConfPath: filepath.Join(root, ".argocd.conf"),
		Repo:     chartrepo.RepoURL(),
		Chart:    chart,
	})
}
