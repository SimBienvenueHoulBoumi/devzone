package argocd

import (
	"strings"
	"testing"
)

// renderServiceApplication renders one data service Application and returns
// its manifest, failing the test on a renderer error.
func renderServiceApplication(t *testing.T, app ServiceApplication) string {
	t.Helper()
	var b strings.Builder
	if err := RenderServiceApplication(&b, app); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// TestRenderServiceApplicationFirstInstallIsSafe checks that a first install
// deploys by itself without pruning or self-healing and never carries the
// cascade finalizer that deletes volumes with the Application.
func TestRenderServiceApplicationFirstInstallIsSafe(t *testing.T) {
	for _, name := range []string{"devzone-postgres", "devzone-mysql", "devzone-gitlab"} {
		t.Run(name, func(t *testing.T) {
			manifest := renderServiceApplication(t, ServiceApplication{
				Name: name, Namespace: name, Repo: "https://example.invalid/devzone.git",
				Revision: "v1.2.3", Path: "charts/" + name, ReleaseName: "svc",
				Params: []string{"key=value"}, First: true,
			})
			for _, forbidden := range []string{
				"finalizers:", "resources-finalizer.argocd.argoproj.io",
				"prune: true", "selfHeal: true",
			} {
				if strings.Contains(manifest, forbidden) {
					t.Errorf("first install contains %q:\n%s", forbidden, manifest)
				}
			}
			for _, want := range []string{
				"    automated:\n      prune: false\n      selfHeal: false\n",
				"      - CreateNamespace=true", "      - PruneLast=true",
			} {
				if !strings.Contains(manifest, want) {
					t.Errorf("first install lacks %q:\n%s", want, manifest)
				}
			}
		})
	}
}

// TestRenderServiceApplicationKeepsExistingPolicy checks that rewriting an
// existing Application keeps the synchronization policy read on the cluster,
// including its automated flags and its extra sync options.
func TestRenderServiceApplicationKeepsExistingPolicy(t *testing.T) {
	manifest := renderServiceApplication(t, ServiceApplication{
		Name: "devzone-postgres", Namespace: "devzone-postgres",
		Repo: "https://example.invalid/devzone.git", Revision: "v1", Path: "charts/devzone-postgres",
		ReleaseName: "adopte", First: false,
		Existing: ExistingApplication{
			ReleaseName: "adopte",
			SyncPolicy: SyncPolicy{
				Automated: true, Prune: true, SelfHeal: false,
				SyncOptions: []string{"ServerSideApply=true", "PruneLast=true"},
			},
		},
	})
	for _, want := range []string{
		"      releaseName: adopte",
		"    automated:\n      prune: true\n      selfHeal: false\n",
		"      - ServerSideApply=true", "      - PruneLast=true",
	} {
		if !strings.Contains(manifest, want) {
			t.Errorf("manifest lacks %q:\n%s", want, manifest)
		}
	}
	if strings.Count(manifest, "- PruneLast=true") != 1 {
		t.Errorf("PruneLast is not written exactly once:\n%s", manifest)
	}
	if strings.Contains(manifest, "resources-finalizer.argocd.argoproj.io") {
		t.Errorf("existing Application carries the cascade finalizer:\n%s", manifest)
	}
}

// TestRenderServiceApplicationKeepsManualSync checks that an existing manual
// Application is not turned into an automated one.
func TestRenderServiceApplicationKeepsManualSync(t *testing.T) {
	manifest := renderServiceApplication(t, ServiceApplication{
		Name: "devzone-mysql", Namespace: "devzone-mysql",
		Repo: "https://example.invalid/devzone.git", Revision: "v1", Path: "charts/devzone-mysql",
		First: false,
	})
	if strings.Contains(manifest, "automated:") {
		t.Errorf("manual Application became automated:\n%s", manifest)
	}
	if !strings.Contains(manifest, "      - PruneLast=true") {
		t.Errorf("manual Application lost PruneLast:\n%s", manifest)
	}
}

// TestDataServiceApplicationsHaveNoCascadeFinalizer is the architecture test:
// no data service rendering may bring back the Argo CD cascade finalizer that
// deletes volumes and data with the Application.
func TestDataServiceApplicationsHaveNoCascadeFinalizer(t *testing.T) {
	for _, name := range []string{"devzone-postgres", "devzone-mysql", "devzone-gitlab"} {
		manifest := renderServiceApplication(t, ServiceApplication{
			Name: name, Namespace: name, Repo: "https://example.invalid/devzone.git",
			Revision: "v1", Path: "charts/" + name, First: true,
		})
		if strings.Contains(manifest, "resources-finalizer.argocd.argoproj.io") {
			t.Fatalf("%s brings back the cascade finalizer:\n%s", name, manifest)
		}
	}
}

// TestParseExistingApplication checks that the release name and the policy of
// an Application read on the cluster are decoded for the shared renderer.
func TestParseExistingApplication(t *testing.T) {
	data := []byte(`{"spec":{"source":{"helm":{"releaseName":"adopte"}},"syncPolicy":{"automated":{"prune":true,"selfHeal":true},"syncOptions":["ServerSideApply=true"]}}}`)
	got := ParseExistingApplication(data)
	if got.ReleaseName != "adopte" || !got.SyncPolicy.Automated || !got.SyncPolicy.Prune || !got.SyncPolicy.SelfHeal {
		t.Fatalf("parsed = %+v", got)
	}
	if len(got.SyncPolicy.SyncOptions) != 1 || got.SyncPolicy.SyncOptions[0] != "ServerSideApply=true" {
		t.Fatalf("sync options = %v", got.SyncPolicy.SyncOptions)
	}
	zero := ParseExistingApplication([]byte("not json"))
	if zero.ReleaseName != "" || zero.SyncPolicy.Automated || len(zero.SyncPolicy.SyncOptions) != 0 {
		t.Fatalf("unreadable document = %+v, want zero", zero)
	}
}
