//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"testing"
)

func TestMysqlChartRender(t *testing.T) {
	t.Helper()
	chartDir := "charts/devzone-mysql"

	t.Run("helm lint", func(t *testing.T) {
		renderChart(t, chartDir, "mysql", "team")
	})

	t.Run("default values render a StatefulSet and a Service, no Secret", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "mysql", "team"))
		if len(docs) != 2 {
			t.Fatalf("expected 2 documents, got %d", len(docs))
		}
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("kind: StatefulSet") {
			t.Fatal("expected StatefulSet in output")
		}
		if findKind(docs, "Service") == nil {
			t.Fatal("expected Service in output")
		}
		if findKind(docs, "Secret") != nil {
			t.Fatal("expected no Secret in output")
		}
	})

	t.Run("default values give image mysql:8.4, port 3306, 1Gi, 5Gi, claim donnees", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "mysql", "team", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("image: mysql:8.4") {
			t.Fatal("expected image mysql:8.4")
		}
		if !ss.Contains("containerPort: 3306") {
			t.Fatal("expected containerPort: 3306")
		}
		if !ss.Contains("memory: 1Gi") {
			t.Fatal("expected memory: 1Gi")
		}
		if !ss.Contains("storage: 5Gi") {
			t.Fatal("expected storage: 5Gi")
		}
		if !ss.Contains("- name: donnees") {
			t.Fatal("expected name: donnees")
		}
	})

	t.Run("--set image, port, memory, size and claim (chart_install path)", func(t *testing.T) {
		args := []string{"--set", "image=mysql:9.1", "--set", "port=3307", "--set", "memory=2Gi", "--set", "size=10Gi", "--set", "claim=data"}
		docs := Documents(renderChart(t, chartDir, "mysql", "team", append(args, "--show-only", "templates/statefulset.yaml")...))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("image: mysql:9.1") {
			t.Fatal("expected image mysql:9.1")
		}
		if !ss.Contains("containerPort: 3306") {
			t.Fatal("expected containerPort: 3306")
		}
		if !ss.Contains("memory: 2Gi") {
			t.Fatal("expected memory: 2Gi")
		}
		if !ss.Contains("storage: 10Gi") {
			t.Fatal("expected storage: 10Gi")
		}
		docsSvc := Documents(renderChart(t, chartDir, "mysql", "team", append(args, "--show-only", "templates/service.yaml")...))
		svc := findKind(docsSvc, "Service")
		if svc == nil {
			t.Fatal("expected Service in output")
		}
		if !svc.Contains("port: 3307") {
			t.Fatal("expected service port: 3307")
		}
	})

	t.Run("no namespace written in the chart, the release namespace is used", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "mysql", "team"))
		for _, d := range docs {
			if d.Contains("namespace: devzone") {
				t.Fatal("expected no namespace: devzone")
			}
		}
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("namespace: team") {
			t.Fatal("expected namespace: team")
		}
	})
}
