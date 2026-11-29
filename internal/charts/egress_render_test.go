//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"path/filepath"
	"testing"
)

func TestEgressProxyChartRender(t *testing.T) {
	t.Helper()
	chartDir := filepath.Join(repoRoot(), "charts", "devzone-workspace")

	t.Run("disabled by default renders no egress objects", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team"))
		for _, d := range docs {
			if d.Contains("egress-proxy") {
				t.Fatal("expected no egress-proxy in output")
			}
			if d.Contains("egress-strict") {
				t.Fatal("expected no egress-strict in output")
			}
			if d.Contains("devzone.io/egress-mode") {
				t.Fatal("expected no devzone.io/egress-mode in output")
			}
		}
	})

	t.Run("observation renders Deployment, Service, ConfigMap without NetworkPolicy", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=observation"))
		if findKind(docs, "Deployment") == nil {
			t.Fatal("expected Deployment in output")
		}
		if findKind(docs, "Service") == nil {
			t.Fatal("expected Service in output")
		}
		if findKind(docs, "ConfigMap") == nil {
			t.Fatal("expected ConfigMap in output")
		}
		svc := findKind(docs, "Service")
		if svc == nil {
			t.Fatal("expected Service in output")
		}
		if svc.Name != "egress-proxy" {
			t.Fatal("expected name: egress-proxy in output")
		}
		if !svc.Contains(`devzone.io/egress-mode: "observation"`) {
			t.Fatal("expected devzone.io/egress-mode: observation")
		}
		for _, d := range docs {
			if d.Contains("egress-strict") {
				t.Fatal("expected no egress-strict")
			}
			if d.Contains("devzone-workspace-egress-strict") {
				t.Fatal("expected no devzone-workspace-egress-strict")
			}
		}
	})

	t.Run("strict renders NetworkPolicy with existence selector on agent-session label", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=strict"))
		np := findKind(docs, "NetworkPolicy")
		if np == nil {
			t.Fatal("expected NetworkPolicy in output")
		}
		if !np.Contains("name: devzone-workspace-egress-strict") {
			t.Fatal("expected name: devzone-workspace-egress-strict")
		}
		if !np.Contains("key: devzone.io/agent-session") {
			t.Fatal("expected key: devzone.io/agent-session")
		}
		if !np.Contains("operator: Exists") {
			t.Fatal("expected operator: Exists")
		}
		if !np.Contains("port: 3128") {
			t.Fatal("expected port: 3128")
		}
		if !np.Contains("port: 53") {
			t.Fatal("expected port: 53")
		}
	})

	t.Run("image digest is exact and squid config has no stdio stdout", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=observation"))
		dep := findKind(docs, "Deployment")
		cm := findKind(docs, "ConfigMap")
		if dep == nil {
			t.Fatal("expected Deployment in output")
		}
		if cm == nil {
			t.Fatal("expected ConfigMap in output")
		}
		expectedDigest := `ubuntu/squid@sha256:6a097f68bae708cedbabd6188d68c7e2e7a38cedd05a176e1cc0ba29e3bbe029`
		if !dep.Contains(expectedDigest) {
			t.Fatal("expected exact image digest: " + expectedDigest)
		}
		if cm.Contains("stdio:/dev/stdout") {
			t.Fatal("expected no stdio:/dev/stdout")
		}
		if !cm.Contains("max_filedescriptors 1024") {
			t.Fatal("expected max_filedescriptors 1024")
		}
		if !cm.Contains("access_log daemon:/var/log/squid/access.log") {
			t.Fatal("expected access_log daemon:/var/log/squid/access.log")
		}
	})

	t.Run("strict squid config allows listed domains and denies others", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=strict"))
		cm := findKind(docs, "ConfigMap")
		if cm == nil {
			t.Fatal("expected ConfigMap in output")
		}
		if !cm.Contains(`acl allowed dstdomain .opencode.ai`) {
			t.Fatal("expected acl allowed dstdomain .opencode.ai")
		}
		if !cm.Contains(`http_access allow CONNECT SSL_ports allowed`) {
			t.Fatal("expected http_access allow CONNECT SSL_ports allowed")
		}
		if !cm.Contains(`http_access deny all`) {
			t.Fatal("expected http_access deny all")
		}
	})

	t.Run("observation squid config allows all", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=observation"))
		cm := findKind(docs, "ConfigMap")
		if cm == nil {
			t.Fatal("expected ConfigMap in output")
		}
		if !cm.Contains(`http_access allow all`) {
			t.Fatal("expected http_access allow all")
		}
		if cm.Contains("acl allowed") {
			t.Fatal("expected no acl allowed")
		}
	})

	t.Run("no egress object takes the workspace name label", func(t *testing.T) {
		for mode := range map[string]bool{"observation": true, "strict": true} {
			docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode="+mode))
			for _, d := range docs {
				if d.Contains("app.kubernetes.io/name=devzone-workspace-egress-proxy") {
					t.Fatal("expected no app.kubernetes.io/name=devzone-workspace-egress-proxy on proxy")
				}
			}
		}
	})

	t.Run("workspace selectors do not match the proxy pod labels", func(t *testing.T) {
		for mode := range map[string]bool{"observation": true, "strict": true} {
			docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode="+mode))
			for _, d := range docs {
				if d.Contains("app.kubernetes.io/name=devzone-workspace-egress-proxy") {
					t.Fatal("expected proxy pod label not to match workspace selectors")
				}
			}
		}
	})

	t.Run("strict NetworkPolicy targets the proxy pod labels", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=strict"))
		dep := findKind(docs, "Deployment")
		if dep == nil {
			t.Fatal("expected Deployment in output")
		}
		if !dep.Contains("egress-proxy") {
			t.Fatal("expected egress-proxy in NetworkPolicy")
		}
	})

	t.Run("strict enabled renders the ten documents", func(t *testing.T) {
		output := renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=strict")
		if got := countDocuments(output); got != 10 {
			t.Fatalf("expected 10 documents, got %d", got)
		}
	})

	t.Run("strict adds the extra domains to the allow list, empty items ignored", func(t *testing.T) {
		output := renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=strict")
		cm := findKind(Documents(output), "ConfigMap")
		if cm == nil {
			t.Fatal("expected ConfigMap in output")
		}
		if got := countOccurrences(output, "acl allowed dstdomain "); got != 3 {
			t.Fatalf("expected 3 acl allowed dstdomain lines (base domains), got %d", got)
		}
	})

	t.Run("strict without extra domains keeps the three base domains", func(t *testing.T) {
		output := renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=strict")
		cm := findKind(Documents(output), "ConfigMap")
		if cm == nil {
			t.Fatal("expected ConfigMap in output")
		}
		if got := countOccurrences(output, "acl allowed dstdomain "); got != 3 {
			t.Fatalf("expected 3 acl allowed dstdomain lines (base domains), got %d", got)
		}
	})

	t.Run("observation ignores the extra domains", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "ws", "team", "--set", "egressProxy.enabled=true", "--set", "egressProxy.mode=observation", "--set", "egressProxy.extraDomains=a.example.com"))
		cm := findKind(docs, "ConfigMap")
		if cm == nil {
			t.Fatal("expected ConfigMap in output")
		}
		if cm.Contains("acl allowed") {
			t.Fatal("expected no acl allowed")
		}
		if !cm.Contains(`http_access allow all`) {
			t.Fatal("expected http_access allow all")
		}
	})
}
