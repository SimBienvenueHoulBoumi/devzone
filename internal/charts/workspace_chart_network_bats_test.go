//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"strings"
	"testing"
)

// TestWorkspaceNetworkBats ports the network and role cases of the former
// workspace chart suite without an engine sidecar.
func TestWorkspaceNetworkBats(t *testing.T) {
	t.Run("network: no declared port (no containerPort, no hostPort) and no exposed engine API port", func(t *testing.T) {
		rendered := wsRender(t)
		for _, unwanted := range []string{"containerPort", "hostPort"} {
			if strings.Contains(rendered, unwanted) {
				t.Fatalf("expected no %q in render", unwanted)
			}
		}
		svc := wsRenderOf(t, "templates/service.yaml")
		for _, unwanted := range []string{"2475", "1234"} {
			if strings.Contains(svc, unwanted) {
				t.Fatalf("expected no %q in service", unwanted)
			}
		}
		np := wsRenderOf(t, "templates/networkpolicy.yaml")
		for _, unwanted := range []string{"2475", "1234"} {
			if strings.Contains(np, unwanted) {
				t.Fatalf("expected no %q in network policy", unwanted)
			}
		}
	})

	t.Run("network: by default NetworkPolicy limits only ingress (no Egress)", func(t *testing.T) {
		np := wsRenderOf(t, "templates/networkpolicy.yaml")
		if !strings.Contains(np, "- Ingress") {
			t.Fatal("expected - Ingress")
		}
		if strings.Contains(np, "Egress") {
			t.Fatal("expected no Egress")
		}
		if strings.Contains(np, "egress:") {
			t.Fatal("expected no egress:")
		}
	})

	t.Run("network: restrictEgress=true adds Egress rule (namespace and DNS)", func(t *testing.T) {
		np := wsRenderOf(t, "templates/networkpolicy.yaml", "--set", "networkPolicy.restrictEgress=true")
		for _, want := range []string{
			"- Egress",
			"egress:",
			"kubernetes.io/metadata.name: kube-system",
			"port: 53",
		} {
			if !strings.Contains(np, want) {
				t.Fatalf("expected %q in network policy", want)
			}
		}
	})

	t.Run("role: Role (not ClusterRole), limited to namespace, without secrets or deployments", func(t *testing.T) {
		role := wsRenderOf(t, "templates/role.yaml")
		if !strings.Contains(role, "kind: Role") {
			t.Fatal("expected kind: Role")
		}
		if strings.Contains(role, "ClusterRole") {
			t.Fatal("expected no ClusterRole")
		}
		if strings.Contains(role, `"secrets"`) {
			t.Fatal("expected no secrets permission")
		}
		if strings.Contains(role, `"deployments"`) {
			t.Fatal("expected no deployments permission")
		}
	})

	t.Run("role: kubedock permissions (pods, pods/log, pods/exec, pods/portforward, services, configmaps)", func(t *testing.T) {
		role := wsRenderOf(t, "templates/role.yaml")
		for _, want := range []string{
			`"pods/log"`,
			`"pods/exec"`,
			`"pods/portforward"`,
			`"services"`,
			`"configmaps"`,
		} {
			if !strings.Contains(role, want) {
				t.Fatalf("expected %q in role", want)
			}
		}
		if strings.Contains(role, `"*"`) {
			t.Fatal("expected no wildcard in role")
		}
	})

	t.Run("chart: helm lint and helm template", func(t *testing.T) {
		wsHelm(t, "lint", wsChartDir())
		wsRender(t)
	})
}
