package gitlab

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// TestApplicationApplyReadErrorStopsWithoutWrite checks that a kubectl read
// failure other than NotFound is reported and no GitOps write is attempted.
func TestApplicationApplyReadErrorStopsWithoutWrite(t *testing.T) {
	f := newFixture(t)
	f.tb.Setenv("DEVZONE_ARGOCD_PROVIDER", "")
	f.tb.Setenv("DEVZONE_ARGOCD_REPO", gitOpsTestRepo)
	f.r.On("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-gitlab", "-o", "json"},
		exec.Result{Code: 1, Stderr: []byte("connection refused")})
	r := newRun(context.Background(), f.opts())
	if code := r.applicationApply("v1.2.3"); code != 1 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	if !strings.Contains(f.errStr(), "devzone : cannot read Application devzone-gitlab: connection refused") {
		t.Fatalf("err=%q", f.errStr())
	}
	for _, c := range f.r.Calls() {
		if c.Name == "gh" {
			t.Fatalf("unexpected GitOps write: %v", f.calls())
		}
	}
}

// TestApplicationApplyKubectlMissingIsReadError checks that a kubectl
// execution failure is a read error, never a first-install NotFound.
func TestApplicationApplyKubectlMissingIsReadError(t *testing.T) {
	f := newFixture(t)
	f.tb.Setenv("DEVZONE_ARGOCD_PROVIDER", "")
	f.tb.Setenv("DEVZONE_ARGOCD_REPO", gitOpsTestRepo)
	f.r.OnError("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-gitlab", "-o", "json"},
		exec.Result{}, errors.New("exec: \"kubectl\": executable file not found in $PATH"))
	r := newRun(context.Background(), f.opts())
	if code := r.applicationApply("v1.2.3"); code != 1 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	if !strings.Contains(f.errStr(), "cannot read Application devzone-gitlab") {
		t.Fatalf("err=%q", f.errStr())
	}
	for _, c := range f.r.Calls() {
		if c.Name == "gh" {
			t.Fatalf("unexpected GitOps write: %v", f.calls())
		}
	}
}

// TestApplicationApplyManualPolicyKept checks that an existing manual
// Application keeps manual sync after a successful single read.
func TestApplicationApplyManualPolicyKept(t *testing.T) {
	f := newFixture(t)
	f.programArgoCDApplication()
	f.r.On("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-gitlab", "-o", "json"},
		exec.Result{Stdout: []byte(`{"spec":{"source":{"helm":{"releaseName":"gitlab-adoptee"}},"syncPolicy":{"syncOptions":["PruneLast=true"]}}}`)})
	r := newRun(context.Background(), f.opts())
	if code := r.applicationApply("v1.2.3"); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	manifest := writtenApplicationManifest(t, f)
	if strings.Contains(manifest, "automated:") {
		t.Fatalf("manual policy became automated:\n%s", manifest)
	}
	if !strings.Contains(manifest, "releaseName: gitlab-adoptee") {
		t.Fatalf("release name lost:\n%s", manifest)
	}
}
