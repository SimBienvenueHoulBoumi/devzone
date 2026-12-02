package argocd

import (
	"strings"
	"testing"

	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// assertSafeDataServiceManifest checks the fields that protect the data of a
// service at its first installation.
func assertSafeDataServiceManifest(t *testing.T, manifest string) {
	t.Helper()
	for _, forbidden := range []string{
		"finalizers:", "resources-finalizer.argocd.argoproj.io",
		"prune: true", "selfHeal: true",
	} {
		if strings.Contains(manifest, forbidden) {
			t.Fatalf("unsafe data service Application contains %q:\n%s", forbidden, manifest)
		}
	}
	for _, want := range []string{
		"    automated:\n      prune: false\n      selfHeal: false\n",
		"      - PruneLast=true",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("first install lacks %q:\n%s", want, manifest)
		}
	}
}

// TestServicesDeclarationFirstInstallIsSafe checks that a first postgres and
// mysql Application carries neither the cascade finalizer nor a pruning
// automated policy, while keeping PruneLast.
func TestServicesDeclarationFirstInstallIsSafe(t *testing.T) {
	for _, svc := range []string{"postgres", "mysql"} {
		t.Run(svc, func(t *testing.T) {
			f := declareFixture(t, svc, "devzone-"+svc)
			f.r.On("kubectl", devzoneKubectl("-n", "devzone-argocd", "get",
				"application.argoproj.io", "devzone-"+svc, "-o", "json"), fexec.Result{Code: 1, Stderr: []byte("NotFound")})
			allowChartAt(f, "devzone-"+svc, "v2.0.0", true)
			if code := newFixtureModule(t, f).servicesApplicationApply(svc); code != 0 {
				t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
			}
			assertSafeDataServiceManifest(t, appliedManifest(t, f))
		})
	}
}

// TestServicesDeclarationKeepsExistingPolicy checks that rewriting an existing
// postgres Application keeps the synchronization policy read on the cluster.
func TestServicesDeclarationKeepsExistingPolicy(t *testing.T) {
	f := declareFixture(t, "postgres", "devzone-postgres")
	f.r.On("kubectl", devzoneKubectl("-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-postgres", "-o", "json"),
		fexec.Result{Stdout: []byte(`{"spec":{"source":{"helm":{"releaseName":"adopte"}},"syncPolicy":{"automated":{"prune":true,"selfHeal":true},"syncOptions":["ServerSideApply=true"]}}}`)})
	allowChartAt(f, "devzone-postgres", "v2.0.0", true)
	if code := newFixtureModule(t, f).servicesApplicationApply("postgres"); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	manifest := appliedManifest(t, f)
	for _, want := range []string{
		"      releaseName: adopte",
		"    automated:\n      prune: true\n      selfHeal: true\n",
		"      - ServerSideApply=true", "      - PruneLast=true",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("manifest lacks %q:\n%s", want, manifest)
		}
	}
	if strings.Contains(manifest, "resources-finalizer.argocd.argoproj.io") {
		t.Fatalf("existing Application carries the cascade finalizer:\n%s", manifest)
	}
}

// TestCatalogApplyFirstInstallIsSafe checks that the catalog path used by the
// postgres and mysql commands also goes through the shared safe renderer.
func TestCatalogApplyFirstInstallIsSafe(t *testing.T) {
	f := declareFixture(t, "mysql", "devzone-mysql")
	f.r.On("kubectl", devzoneKubectl("-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-mysql", "-o", "json"), fexec.Result{Code: 1, Stderr: []byte("NotFound")})
	allowChartAt(f, "devzone-mysql", "v2.0.0", true)
	code := f.run("catalog-apply", "mysql", "devzone-mysql", "mysql:8.4", "3306", "1Gi", "5Gi")
	if code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	assertSafeDataServiceManifest(t, appliedManifest(t, f))
}
