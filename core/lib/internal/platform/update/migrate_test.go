package update

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSecret(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateWorkspaceMovesProjectsAndSecrets(t *testing.T) {
	folder := t.TempDir()
	writeSecret(t, filepath.Join(folder, "workspace", "projet", "main.go"), "package main", 0o644)
	writeSecret(t, filepath.Join(folder, "workspace", ".gitlab", "root-token"), "glpat-x", 0o600)
	writeSecret(t, filepath.Join(folder, "workspace", ".postgres", "alpha.env"), "PASS=x", 0o600)
	writeSecret(t, filepath.Join(folder, "workspace", ".gitlab", "rails-secret.yaml"), "k: v", 0o600)
	writeSecret(t, filepath.Join(folder, "workspace", ".argocd", "tokens", "1"), "tok", 0o600)
	writeSecret(t, filepath.Join(folder, "workspace", ".argocd", "admin.env"), "A=1", 0o600)

	if err := migrateWorkspaceLayout(folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(folder, "workspace")); !os.IsNotExist(err) {
		t.Fatalf("workspace/ still present: %v", err)
	}
	if _, err := os.Stat(filepath.Join(folder, "src", "projet", "main.go")); err != nil {
		t.Fatalf("project not moved to src/: %v", err)
	}
	token := filepath.Join(folder, ".devzone", "secrets", "gitlab", "root-token")
	info, err := os.Stat(token)
	if err != nil {
		t.Fatalf("root-token not moved: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("root-token mode = %v, want 600", info.Mode().Perm())
	}
	if _, err := os.Stat(filepath.Join(folder, ".devzone", "secrets", "postgres", "alpha.env")); err != nil {
		t.Fatalf("postgres env not moved: %v", err)
	}
	for _, p := range []string{
		filepath.Join(".devzone", "secrets", "gitlab", "rails-secret.yaml"),
		filepath.Join(".devzone", "secrets", "argocd-tokens", "1"),
		filepath.Join(".devzone", "secrets", "argocd", "admin.env"),
	} {
		if _, err := os.Stat(filepath.Join(folder, p)); err != nil {
			t.Fatalf("%s not moved: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(folder, "src", ".gitlab")); !os.IsNotExist(err) {
		t.Fatalf("emptied secret dir left in src/: %v", err)
	}
}

func TestMigrateWorkspaceRefusesWithoutPartialMove(t *testing.T) {
	folder := t.TempDir()
	writeSecret(t, filepath.Join(folder, "workspace", "projet", "main.go"), "x", 0o644)
	writeSecret(t, filepath.Join(folder, "src", "existant"), "y", 0o644)

	if err := migrateWorkspaceLayout(folder); err == nil {
		t.Fatal("want refusal when src/ already exists")
	}
	if _, err := os.Stat(filepath.Join(folder, "workspace", "projet", "main.go")); err != nil {
		t.Fatalf("workspace/ touched on refusal: %v", err)
	}
}

func TestMigrateWorkspaceSecondRunIsNoop(t *testing.T) {
	folder := t.TempDir()
	writeSecret(t, filepath.Join(folder, "workspace", ".gitlab", "root-token"), "glpat-x", 0o600)
	if err := migrateWorkspaceLayout(folder); err != nil {
		t.Fatal(err)
	}
	if err := migrateWorkspaceLayout(folder); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(folder, ".devzone", "secrets", "gitlab", "root-token")); err != nil {
		t.Fatalf("secret lost on second run: %v", err)
	}
}
