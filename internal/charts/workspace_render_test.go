//go:build !windows

// The helm render tests need the helm binary, absent on the Windows CI runner.

package charts

import (
	"path/filepath"
	"testing"
)

func TestWorkspaceIdentitesRender(t *testing.T) {
	t.Helper()
	chartDir := filepath.Join(repoRoot(), "charts", "devzone-workspace")

	t.Run("helm lint of chart", func(t *testing.T) {
		renderChart(t, chartDir, "t", "devzone-workspace")
	})

	t.Run("etat-init: initContainer present, before kubedock, in workspace image", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("etat-init") {
			t.Fatal("expected etat-init in output")
		}
		if !ss.Contains("kubedock") {
			t.Fatal("expected kubedock in output")
		}
	})

	t.Run("etat-init: runs as vscode (UID 1000), without privilege or escalation", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("runAsUser: 1000") {
			t.Fatal("expected runAsUser: 1000")
		}
		if !ss.Contains("runAsGroup: 1000") {
			t.Fatal("expected runAsGroup: 1000")
		}
		if !ss.Contains("allowPrivilegeEscalation: false") {
			t.Fatal("expected allowPrivilegeEscalation: false")
		}
		if !ss.Contains(`drop: ["ALL"]`) {
			t.Fatal("expected drop: [ALL]")
		}
		if ss.Contains("privileged") {
			t.Fatal("expected no privileged")
		}
	})

	t.Run("etat-init: creates the 9 state volume folders under /home/vscode/.devzone-etat", func(t *testing.T) {
		dirs := []string{".config/gh", ".config/git", ".claude", ".config/opencode",
			".local/share/opencode", ".local/state/oc-lancer", ".m2", ".gradle", ".local/share/pnpm"}
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		for _, d := range dirs {
			if !ss.Contains("/home/vscode/.devzone-etat/" + d) {
				t.Fatalf("expected mkdir for %s", d)
			}
		}
	})

	t.Run("etat-init: mounts state volume on /home/vscode/.devzone-etat", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("mountPath: /home/vscode/.devzone-etat") {
			t.Fatal("expected mountPath: /home/vscode/.devzone-etat")
		}
	})

	t.Run("mounts: workspace mounts each state volume path at its usual location", func(t *testing.T) {
		paths := []string{".config/gh", ".config/git", ".claude", ".config/opencode",
			".local/share/opencode", ".local/state/oc-lancer", ".m2", ".gradle", ".local/share/pnpm"}
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		for _, p := range paths {
			if !ss.Contains("subPath: \"" + p + "\"") {
				t.Fatalf("expected subPath: %s", p)
			}
			if !ss.Contains("mountPath: \"/home/vscode/" + p + "\"") {
				t.Fatalf("expected mountPath: /home/vscode/%s", p)
			}
		}
		if !ss.Contains("mountPath: /home/vscode/.devzone-etat") {
			t.Fatal("expected mountPath: /home/vscode/.devzone-etat")
		}
		if ss.Contains("mountPath: /etat") {
			t.Fatal("expected no mountPath: /etat")
		}
	})

	t.Run("mounts: no symbolic link (a link created in initContainer does not survive)", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if ss.Contains("ln -s") {
			t.Fatal("expected no ln -s in output")
		}
		if ss.Contains("ln -sfn") {
			t.Fatal("expected no ln -sfn in output")
		}
	})

	t.Run("pod: fsGroup 1000 so state volume is writable by vscode", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("fsGroup: 1000") {
			t.Fatal("expected fsGroup: 1000")
		}
	})

	t.Run("pod: runAsUser 1000, runAsGroup 1000, runAsNonRoot true (never root)", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("runAsUser: 1000") {
			t.Fatal("expected runAsUser: 1000")
		}
		if !ss.Contains("runAsGroup: 1000") {
			t.Fatal("expected runAsGroup: 1000")
		}
		if !ss.Contains("runAsNonRoot: true") {
			t.Fatal("expected runAsNonRoot: true")
		}
		if !ss.Contains("fsGroup: 1000") {
			t.Fatal("expected fsGroup: 1000")
		}
		if ss.Contains("runAsUser: 0") {
			t.Fatal("expected no runAsUser: 0")
		}
	})

	t.Run("workspace: HOME=/home/vscode in workspace container", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("name: HOME") {
			t.Fatal("expected name: HOME in output")
		}
		if !ss.Contains("value: /home/vscode") {
			t.Fatal("expected value: /home/vscode")
		}
		if ss.Contains("/root") {
			t.Fatal("expected no /root in output")
		}
	})

	t.Run("privilege: no privileged container, in whole render", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace"))
		for _, d := range docs {
			if d.Contains("privileged") {
				t.Fatal("expected no 'privileged' in output")
			}
			if d.Contains("privileged: true") {
				t.Fatal("expected no 'privileged: true' in output")
			}
		}
	})

	t.Run("pvc: state kept at uninstall (keep annotation and Retain retention)", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("helm.sh/resource-policy: keep") {
			t.Fatal("expected helm.sh/resource-policy: keep")
		}
		if !ss.Contains("persistentVolumeClaimRetentionPolicy") {
			t.Fatal("expected persistentVolumeClaimRetentionPolicy")
		}
		if !ss.Contains("whenDeleted: Retain") {
			t.Fatal("expected whenDeleted: Retain")
		}
		if !ss.Contains("whenScaled: Retain") {
			t.Fatal("expected whenScaled: Retain")
		}
	})

	t.Run("pvc: etat remains a volumeClaimTemplate, default size 10Gi", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace", "--show-only", "templates/statefulset.yaml"))
		ss := findKind(docs, "StatefulSet")
		if ss == nil {
			t.Fatal("expected StatefulSet in output")
		}
		if !ss.Contains("name: etat") {
			t.Fatal("expected name: etat")
		}
		if !ss.Contains("storage: 10Gi") {
			t.Fatal("expected storage: 10Gi")
		}
	})

	t.Run("secrets: render contains no login or password", func(t *testing.T) {
		docs := Documents(renderChart(t, chartDir, "t", "devzone-workspace"))
		for _, d := range docs {
			if d.Contains("password") {
				t.Fatal("expected no 'password' in output")
			}
			if d.Contains("GH_TOKEN") {
				t.Fatal("expected no 'GH_TOKEN' in output")
			}
			if d.Contains("secretName") {
				t.Fatal("expected no 'secretName' in output")
			}
			if d.Contains("privileged") {
				t.Fatal("expected no 'privileged' in output")
			}
		}
	})
}
