//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"testing"
)

func TestPostgresChartRender(t *testing.T) {
	t.Helper()
	chartDir := "charts/devzone-postgres"

	t.Run("helm lint", func(t *testing.T) {
		renderChart(t, chartDir, "postgres", "team")
	})

	t.Run("default values render a StatefulSet and a Service, no Secret", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "postgres", "team"))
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

	t.Run("default values give image postgres:16.15-alpine, port 5432, 256Mi, 5Gi, claim donnees", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "postgres", "team", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("image: postgres:16.15-alpine") {
			t.Fatal("expected image postgres:16.15-alpine")
		}
		if !ss.Contains("containerPort: 5432") {
			t.Fatal("expected containerPort: 5432")
		}
		if !ss.Contains("memory: 256Mi") {
			t.Fatal("expected memory: 256Mi")
		}
		if !ss.Contains("storage: 5Gi") {
			t.Fatal("expected storage: 5Gi")
		}
		if !ss.Contains("- name: donnees") {
			t.Fatal("expected name: donnees")
		}
		docsSvc := Documents(renderChart(t, chartDir, "postgres", "team", "--show-only", "templates/service.yaml"))
		svc := findKind(docsSvc, "Service")
		if svc == nil {
			t.Fatal("expected Service in output")
		}
		if !svc.Contains("port: 5432") {
			t.Fatal("expected service port: 5432")
		}
		if !svc.Contains("targetPort: 5432") {
			t.Fatal("expected service targetPort: 5432")
		}
	})

	t.Run("--set size gives the volume size, the rest unchanged", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "postgres", "team", "--set", "size=20Gi", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("storage: 20Gi") {
			t.Fatal("expected storage: 20Gi")
		}
		if !ss.Contains("image: postgres:16.15-alpine") {
			t.Fatal("expected image unchanged")
		}
		if !ss.Contains("memory: 256Mi") {
			t.Fatal("expected memory unchanged")
		}
	})

	t.Run("--set image, port, memory and claim come from the values", func(t *testing.T) {
		args := []string{"--set", "image=postgres:17-alpine", "--set", "port=5433", "--set", "memory=512Mi", "--set", "claim=data"}
		docs := Documents(renderChart(t, chartDir, "postgres", "team", append(args, "--show-only", "templates/statefulset.yaml")...))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("image: postgres:17-alpine") {
			t.Fatal("expected image postgres:17-alpine")
		}
		if !ss.Contains("containerPort: 5432") {
			t.Fatal("expected containerPort: 5432")
		}
		if !ss.Contains("memory: 512Mi") {
			t.Fatal("expected memory: 512Mi")
		}
		if !ss.Contains("- name: data") {
			t.Fatal("expected name: data")
		}
		docsSvc := Documents(renderChart(t, chartDir, "postgres", "team", append(args, "--show-only", "templates/service.yaml")...))
		svc := findKind(docsSvc, "Service")
		if svc == nil {
			t.Fatal("expected Service in output")
		}
		if !svc.Contains("port: 5433") {
			t.Fatal("expected service port: 5433")
		}
	})

	t.Run("no namespace written in the chart, the release namespace is used", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "postgres", "team"))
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
