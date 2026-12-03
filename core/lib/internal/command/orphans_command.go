package command

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/cli"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/platform/orphans"
)

// orphanKinds are the kinds a release creates and that a removed definition
// leaves behind in its namespace. Volumes are never listed: the claims of a
// StatefulSet come from its volumeClaimTemplates and hold the data.
const orphanKinds = "deployments,statefulsets,services,configmaps,serviceaccounts,roles,rolebindings,jobs"

// orphansCommand implements "devzone orphans <application> [--context CTX]":
// it reads only, lists the objects of the release that the Application no
// longer renders, and deletes nothing (#1134).
func orphansCommand(ctx *cli.Context) int {
	args := ctx.Args
	kubeContext := "devzone"
	var name string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--context" && i+1 < len(args):
			kubeContext = args[i+1]
			i++
		case name == "" && !strings.HasPrefix(args[i], "-"):
			name = args[i]
		default:
			fmt.Fprintln(ctx.Err, "✖ devzone orphans <application> [--context CTX]")
			return 2
		}
	}
	if name == "" {
		fmt.Fprintln(ctx.Err, "✖ devzone orphans <application> [--context CTX]")
		return 2
	}
	app, err := readOrphanApplication(ctx, kubeContext, name)
	if err != nil {
		fmt.Fprintf(ctx.Err, "✖ application %s unreadable: %v\n", name, err)
		return 1
	}
	cluster, err := readOrphanCluster(ctx, kubeContext, app)
	if err != nil {
		fmt.Fprintf(ctx.Err, "✖ objects of %s unreadable: %v\n", app.release, err)
		return 1
	}
	fmt.Fprint(ctx.Out, orphans.Report(app.release, orphans.Find(cluster, app.desired)))
	return 0
}

// orphanApplication is what the command needs from an Argo CD Application.
type orphanApplication struct {
	release   string
	namespace string
	desired   []orphans.Object
}

// readOrphanApplication reads the Application: its release name, its
// destination namespace and the objects it currently renders.
func readOrphanApplication(ctx *cli.Context, kubeContext, name string) (orphanApplication, error) {
	res, err := ctx.Runner.Run(context.Background(), "kubectl",
		[]string{"--context", kubeContext, "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", name, "-o", "json"},
		fexec.Opts{})
	if err != nil {
		return orphanApplication{}, err
	}
	if res.Code != 0 {
		return orphanApplication{}, fmt.Errorf("%s", strings.TrimSpace(string(res.Stderr)))
	}
	var app struct {
		Spec struct {
			Destination struct {
				Namespace string `json:"namespace"`
			} `json:"destination"`
			Sources []struct {
				Helm struct {
					ReleaseName string `json:"releaseName"`
				} `json:"helm"`
			} `json:"sources"`
			Source struct {
				Helm struct {
					ReleaseName string `json:"releaseName"`
				} `json:"helm"`
			} `json:"source"`
		} `json:"spec"`
		Status struct {
			Resources []struct {
				Kind string `json:"kind"`
				Name string `json:"name"`
			} `json:"resources"`
		} `json:"status"`
	}
	if err := json.Unmarshal(res.Stdout, &app); err != nil {
		return orphanApplication{}, err
	}
	release := app.Spec.Source.Helm.ReleaseName
	for _, s := range app.Spec.Sources {
		if release == "" {
			release = s.Helm.ReleaseName
		}
	}
	if release == "" {
		return orphanApplication{}, fmt.Errorf("no helm releaseName in the application")
	}
	out := orphanApplication{release: release, namespace: app.Spec.Destination.Namespace}
	for _, r := range app.Status.Resources {
		out.desired = append(out.desired, orphans.Object{Kind: r.Kind, Name: r.Name})
	}
	return out, nil
}

// readOrphanCluster lists the objects of the release in its namespace.
func readOrphanCluster(ctx *cli.Context, kubeContext string, app orphanApplication) ([]orphans.Object, error) {
	res, err := ctx.Runner.Run(context.Background(), "kubectl",
		[]string{"--context", kubeContext, "-n", app.namespace, "get", orphanKinds,
			"-l", "app.kubernetes.io/instance=" + app.release, "-o", "json"}, fexec.Opts{})
	if err != nil {
		return nil, err
	}
	if res.Code != 0 {
		return nil, fmt.Errorf("%s", strings.TrimSpace(string(res.Stderr)))
	}
	var list struct {
		Items []struct {
			Kind     string `json:"kind"`
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
		} `json:"items"`
	}
	if err := json.Unmarshal(res.Stdout, &list); err != nil {
		return nil, err
	}
	var out []orphans.Object
	for _, it := range list.Items {
		out = append(out, orphans.Object{Kind: it.Kind, Name: it.Metadata.Name})
	}
	return out, nil
}
