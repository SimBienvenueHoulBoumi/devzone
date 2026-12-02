package argocd

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// SyncPolicy is the synchronization policy of an existing Application as read
// on the cluster. The zero value describes an Application that does not exist
// yet, so a first installation deploys by itself without pruning or healing.
type SyncPolicy struct {
	Automated   bool
	Prune       bool
	SelfHeal    bool
	SyncOptions []string
}

// ExistingApplication is what an Application already in the cluster keeps when
// its manifest is rewritten: its Helm release name and its synchronization
// policy.
type ExistingApplication struct {
	ReleaseName string
	SyncPolicy  SyncPolicy
}

// ServiceApplication describes the Application of a data service (postgres,
// mysql, gitlab). First marks a first installation; Existing carries the
// fields read on the cluster for an Application that already exists.
type ServiceApplication struct {
	Name        string
	Namespace   string
	Repo        string
	Revision    string
	Path        string
	ReleaseName string
	Params      []string
	First       bool
	Existing    ExistingApplication
}

// RenderServiceApplication writes the Application of a data service with no
// cascade finalizer: a first install deploys by itself without pruning or
// self-healing, an existing Application keeps the policy read on the cluster,
// PruneLast stays on, and the existing Helm release name is kept.
func RenderServiceApplication(w io.Writer, app ServiceApplication) error {
	var b strings.Builder
	b.WriteString(`apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: ` + app.Name + `
  namespace: ` + config.NamespaceArgoCD + `
  labels:
    app.kubernetes.io/managed-by: devzone
    devzone.io/kind: service
spec:
  project: default
  source:
    repoURL: ` + app.Repo + `
    targetRevision: ` + app.Revision + `
    path: ` + app.Path)
	writeServiceHelm(&b, app)
	b.WriteString(`
  destination:
    server: https://kubernetes.default.svc
    namespace: ` + app.Namespace + `
  syncPolicy:
`)
	writeServiceSyncPolicy(&b, app)
	_, err := io.WriteString(w, b.String())
	return err
}

// writeServiceHelm writes the Helm block of the Application source, keeping
// the existing release name and the parameters in that order.
func writeServiceHelm(b *strings.Builder, app ServiceApplication) {
	if app.ReleaseName == "" && len(app.Params) == 0 {
		return
	}
	b.WriteString("\n    helm:")
	if app.ReleaseName != "" {
		b.WriteString("\n      releaseName: " + app.ReleaseName)
	}
	if len(app.Params) == 0 {
		return
	}
	b.WriteString("\n      parameters:")
	for _, p := range app.Params {
		name, value, _ := strings.Cut(p, "=")
		b.WriteString("\n        - name: " + name + "\n          value: \"" + value + "\"")
	}
}

// writeServiceSyncPolicy writes the safe synchronization policy: a first
// install is automated without prune or selfHeal, an existing Application
// keeps its automated flags, and PruneLast always stays on so data volumes
// are removed last.
func writeServiceSyncPolicy(b *strings.Builder, app ServiceApplication) {
	switch {
	case app.First:
		b.WriteString("    automated:\n      prune: false\n      selfHeal: false\n")
	case app.Existing.SyncPolicy.Automated:
		fmt.Fprintf(b, "    automated:\n      prune: %t\n      selfHeal: %t\n",
			app.Existing.SyncPolicy.Prune, app.Existing.SyncPolicy.SelfHeal)
	}
	writeSyncOptions(b, app.Existing.SyncPolicy.SyncOptions)
}

// writeSyncOptions writes the existing options first, then the two options a
// data service Application always carries, without duplicates.
func writeSyncOptions(b *strings.Builder, existing []string) {
	b.WriteString("    syncOptions:\n")
	seen := map[string]bool{}
	options := append(append([]string{}, existing...), "CreateNamespace=true", "PruneLast=true")
	for _, option := range options {
		if option == "" || seen[option] {
			continue
		}
		seen[option] = true
		b.WriteString("      - " + option + "\n")
	}
}

// ClassifyApplicationRead interprets one kubectl get -o json answer. A zero
// exit code means the Application was found; NotFound in kubectl's stderr means
// a first installation; every other answer is a read error, so no
// synchronization policy is guessed from a failed command.
func ClassifyApplicationRead(res fexec.Result, err error) (found bool, readErr error) {
	if err != nil {
		text := strings.TrimSpace(err.Error())
		if text == "" {
			text = "cannot run kubectl"
		}
		return false, fmt.Errorf("%s", text)
	}
	if res.Code == 0 {
		return true, nil
	}
	text := strings.TrimSpace(string(res.Stderr))
	lower := strings.ToLower(text)
	if strings.Contains(text, "(NotFound)") || strings.Contains(lower, "not found") || strings.Contains(lower, "notfound") {
		return false, nil
	}
	if text == "" {
		text = strings.TrimSpace(string(res.Stdout))
	}
	if text == "" {
		text = fmt.Sprintf("exit status %d", res.Code)
	}
	return false, fmt.Errorf("%s", text)
}

// ParseExistingApplication decodes the JSON of an Application read on the
// cluster. An unreadable document yields the zero value, which keeps the safe
// manual policy instead of guessing an automated one.
func ParseExistingApplication(data []byte) ExistingApplication {
	var doc struct {
		Spec struct {
			Source struct {
				Helm struct {
					ReleaseName string `json:"releaseName"`
				} `json:"helm"`
			} `json:"source"`
			SyncPolicy struct {
				Automated *struct {
					Prune    bool `json:"prune"`
					SelfHeal bool `json:"selfHeal"`
				} `json:"automated"`
				SyncOptions []string `json:"syncOptions"`
			} `json:"syncPolicy"`
		} `json:"spec"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return ExistingApplication{}
	}
	out := ExistingApplication{
		ReleaseName: doc.Spec.Source.Helm.ReleaseName,
		SyncPolicy:  SyncPolicy{SyncOptions: doc.Spec.SyncPolicy.SyncOptions},
	}
	if a := doc.Spec.SyncPolicy.Automated; a != nil {
		out.SyncPolicy.Automated = true
		out.SyncPolicy.Prune = a.Prune
		out.SyncPolicy.SelfHeal = a.SelfHeal
	}
	return out
}
