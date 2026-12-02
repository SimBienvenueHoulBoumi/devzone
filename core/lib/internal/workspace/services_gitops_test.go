package workspace

import (
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// execCallOf returns the kubectl exec line of a services scenario, which is
// the only command that can carry variables to the process in the pod.
func execCallOf(t *testing.T, h *servicesHarness) string {
	t.Helper()
	for _, call := range h.env.Runner.(*fakeRunner).calls {
		if strings.Contains(call, "exec -i") {
			return call
		}
	}
	t.Fatalf("no exec call: %q", h.env.Runner.(*fakeRunner).calls)
	return ""
}

// TestServicesGitOpsEnvInPod checks that a declared repository and provider
// reach the pod on the kubectl exec line, and that the token never does.
func TestServicesGitOpsEnvInPod(t *testing.T) {
	h := newServicesHarness(t)
	root := t.TempDir()
	_ = config.EnsureDirs(root)
	const token = "glpat-secret-token-value"
	conf := "[argocd]\nrepo=https://github.com/x/devzone-argocd.git\nprovider=gitlab\ntoken=" + token + "\n"
	_ = config.EnsureDirs(root)
	_ = os.MkdirAll(filepath.Dir(config.ArgoCDConf(root)), 0o755)
	if err := os.WriteFile(config.ArgoCDConf(root), []byte(conf), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVZONE_ARGOCD_REPO", "")
	t.Setenv("DEVZONE_ARGOCD_PROVIDER", "")
	t.Setenv("DEVZONE_GITOPS_TOKEN", token)
	h.env.Root = root
	if status := h.env.Run([]string{"enable", "gitlab"}); status != 0 {
		t.Fatalf("status = %d, errOut = %q", status, h.errOut.String())
	}
	call := execCallOf(t, h)
	for _, want := range []string{
		"-- env DEVZONE_ARGOCD_REPO=https://github.com/x/devzone-argocd.git",
		"DEVZONE_ARGOCD_PROVIDER=gitlab",
		"DEVZONE_ARGOCD_PROVIDER=gitlab devzone services-admin enable gitlab",
	} {
		if !strings.Contains(call, want) {
			t.Fatalf("exec call %q does not contain %q", call, want)
		}
	}
	if strings.Contains(call, token) || strings.Contains(call, "DEVZONE_GITOPS_TOKEN") {
		t.Fatalf("token passed to the pod: %q", call)
	}
}

// TestServicesGitOpsEnvFromEnvironment checks that the workstation variable
// wins over its config file and is passed to the pod instead of the file value.
func TestServicesGitOpsEnvFromEnvironment(t *testing.T) {
	h := newServicesHarness(t)
	root := t.TempDir()
	_ = config.EnsureDirs(root)
	conf := "[argocd]\nrepo=https://github.com/x/from-file.git\nprovider=gitlab\n"
	_ = config.EnsureDirs(root)
	_ = os.MkdirAll(filepath.Dir(config.ArgoCDConf(root)), 0o755)
	if err := os.WriteFile(config.ArgoCDConf(root), []byte(conf), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVZONE_ARGOCD_REPO", "git@github.com:y/from-env.git")
	t.Setenv("DEVZONE_ARGOCD_PROVIDER", "github")
	h.env.Root = root
	if status := h.env.Run([]string{"disable", "gitlab"}); status != 0 {
		t.Fatalf("status = %d, errOut = %q", status, h.errOut.String())
	}
	call := execCallOf(t, h)
	want := "-- env DEVZONE_ARGOCD_REPO=git@github.com:y/from-env.git DEVZONE_ARGOCD_PROVIDER=github devzone services-admin disable gitlab"
	if !strings.Contains(call, want) {
		t.Fatalf("exec call %q does not contain %q", call, want)
	}
}

// TestServicesNoGitOpsEnvWithoutRepo checks that no variable at all is added
// when the workstation has no repository, including an empty provider.
func TestServicesNoGitOpsEnvWithoutRepo(t *testing.T) {
	h := newServicesHarness(t)
	root := t.TempDir()
	_ = config.EnsureDirs(root)
	_ = config.EnsureDirs(root)
	_ = os.MkdirAll(filepath.Dir(config.ArgoCDConf(root)), 0o755)
	if err := os.WriteFile(config.ArgoCDConf(root), []byte("[argocd]\nprovider=gitlab\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVZONE_ARGOCD_REPO", "")
	t.Setenv("DEVZONE_ARGOCD_PROVIDER", "")
	h.env.Root = root
	if status := h.env.Run([]string{"enable", "gitlab"}); status != 0 {
		t.Fatalf("status = %d, errOut = %q", status, h.errOut.String())
	}
	call := execCallOf(t, h)
	if strings.Contains(call, "DEVZONE_ARGOCD_") || strings.Contains(call, " env ") {
		t.Fatalf("exec call without repository carries variables: %q", call)
	}
}
