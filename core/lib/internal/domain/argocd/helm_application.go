package argocd

import (
	"fmt"
	"io"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
)

// HelmApplication is an Argo CD Application reading a chart from a chart
// repository, with values files kept in the GitOps repository. It is synchronised
// by hand and never prunes: a synchronisation deletes nothing.
type HelmApplication struct {
	Name        string
	Namespace   string
	RepoURL     string
	Chart       string
	Version     string
	ReleaseName string
	ValuesRepo  string
	ValueFiles  []string
	Params      []string
}

// RenderHelmApplication writes the manifest of app to w.
func RenderHelmApplication(w io.Writer, app HelmApplication) error {
	if app.Name == "" || app.Namespace == "" || app.RepoURL == "" || app.Chart == "" ||
		app.Version == "" || app.ReleaseName == "" {
		return fmt.Errorf("helm application %q: name, namespace, repository, chart, version and release are required", app.Name)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "apiVersion: argoproj.io/v1alpha1\nkind: Application\nmetadata:\n  name: %s\n  namespace: "+config.NamespaceArgoCD+"\n", app.Name)
	b.WriteString("  labels:\n    app.kubernetes.io/managed-by: devzone\n    devzone.io/kind: service\n")
	b.WriteString("  # Deleting this Application keeps the service and its data: no finalizer.\n")
	b.WriteString("spec:\n  project: default\n  sources:\n")
	fmt.Fprintf(&b, "    - repoURL: %s\n      chart: %s\n      targetRevision: %s\n", app.RepoURL, app.Chart, app.Version)
	fmt.Fprintf(&b, "      helm:\n        releaseName: %s\n", app.ReleaseName)
	if len(app.ValueFiles) > 0 {
		b.WriteString("        valueFiles:\n")
		for _, f := range app.ValueFiles {
			fmt.Fprintf(&b, "          - $values/%s\n", f)
		}
	}
	if len(app.Params) > 0 {
		b.WriteString("        parameters:\n")
		for _, kv := range app.Params {
			k, v, _ := strings.Cut(kv, "=")
			fmt.Fprintf(&b, "          - name: %s\n            value: \"%s\"\n", k, v)
		}
	}
	if len(app.ValueFiles) > 0 {
		fmt.Fprintf(&b, "    - repoURL: %s\n      targetRevision: HEAD\n      ref: values\n", app.ValuesRepo)
	}
	// A Job is a one-off task: only its existence matters, and a finished one is not
	// synchronised again (the chart renames its Job at each version).
	b.WriteString("  ignoreDifferences:\n    - group: batch\n      kind: Job\n      jsonPointers:\n        - /spec\n")
	fmt.Fprintf(&b, "  destination:\n    server: https://kubernetes.default.svc\n    namespace: %s\n", app.Namespace)
	b.WriteString("  syncPolicy:\n    syncOptions:\n      - CreateNamespace=true\n      - PruneLast=true\n")
	_, err := io.WriteString(w, b.String())
	return err
}
