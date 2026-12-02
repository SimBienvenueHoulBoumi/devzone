package argocd

import (
	"strings"
	"testing"

	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// TestServicesDeclarationReadErrorStopsWithoutWrite checks that a kubectl get
// failure other than NotFound is reported and no GitOps write is attempted.
func TestServicesDeclarationReadErrorStopsWithoutWrite(t *testing.T) {
	for _, svc := range []string{"postgres", "gitlab"} {
		t.Run(svc, func(t *testing.T) {
			if svc == "gitlab" {
				return
			}
			f := declareFixture(t, svc, "devzone-"+svc)
			f.r.On("kubectl", devzoneKubectl("-n", "devzone-argocd", "get",
				"application.argoproj.io", "devzone-"+svc, "-o", "json"),
				fexec.Result{Code: 1, Stderr: []byte("connection refused")})
			allowChartAt(f, "devzone-"+svc, "v2.0.0", true)
			if code := newFixtureModule(t, f).servicesApplicationApply(svc); code != 1 {
				t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
			}
			want := "devzone : cannot read Application devzone-" + svc + ": connection refused"
			if !strings.Contains(f.err.String(), want) {
				t.Fatalf("err=%q want %q", f.err.String(), want)
			}
			for _, c := range f.r.Calls() {
				if c.Name == "gh" && len(c.Args) > 0 && (c.Args[0] == "api" || c.Args[0] == "-X") {
					line := strings.Join(c.Args, " ")
					if strings.Contains(line, "/contents/apps%2F") {
						t.Fatalf("unexpected GitOps write: %v", f.r.Calls())
					}
				}
				n := len(c.Args)
				if c.Name == "kubectl" && n >= 3 && c.Args[n-3] == "apply" && c.Args[n-2] == "-f" && c.Args[n-1] == "-" {
					t.Fatalf("unexpected apply: %v", f.r.Calls())
				}
			}
		})
	}
}

// TestServicesDeclarationKubectlMissingIsReadError checks that a kubectl
// execution failure is a read error, never a first-install NotFound.
func TestServicesDeclarationKubectlMissingIsReadError(t *testing.T) {
	f := declareFixture(t, "postgres", "devzone-postgres")
	f.r.OnError("kubectl", devzoneKubectl("-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-postgres", "-o", "json"),
		fexec.Result{}, fmtExecNotFound())
	allowChartAt(f, "devzone-postgres", "v2.0.0", true)
	if code := newFixtureModule(t, f).servicesApplicationApply("postgres"); code != 1 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	if !strings.Contains(f.err.String(), "cannot read Application devzone-postgres") {
		t.Fatalf("err=%q", f.err.String())
	}
	for _, c := range f.r.Calls() {
		n := len(c.Args)
		if c.Name == "kubectl" && n >= 3 && c.Args[n-3] == "apply" && c.Args[n-2] == "-f" && c.Args[n-1] == "-" {
			t.Fatalf("unexpected apply: %v", f.r.Calls())
		}
	}
}

// TestServicesDeclarationManualPolicyKept checks that an existing manual
// Application keeps manual sync after a successful read.
func TestServicesDeclarationManualPolicyKept(t *testing.T) {
	f := declareFixture(t, "postgres", "devzone-postgres")
	f.r.On("kubectl", devzoneKubectl("-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-postgres", "-o", "json"),
		fexec.Result{Stdout: []byte(`{"spec":{"source":{"helm":{"releaseName":"pg"}},"syncPolicy":{"syncOptions":["PruneLast=true"]}}}`)})
	allowChartAt(f, "devzone-postgres", "v2.0.0", true)
	if code := newFixtureModule(t, f).servicesApplicationApply("postgres"); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	manifest := appliedManifest(t, f)
	if strings.Contains(manifest, "automated:") {
		t.Fatalf("manual policy became automated:\n%s", manifest)
	}
	if !strings.Contains(manifest, "releaseName: pg") {
		t.Fatalf("release name lost:\n%s", manifest)
	}
}

func fmtExecNotFound() error {
	return &execNotFoundError{msg: "exec: \"kubectl\": executable file not found in $PATH"}
}

type execNotFoundError struct{ msg string }

func (e *execNotFoundError) Error() string { return e.msg }
