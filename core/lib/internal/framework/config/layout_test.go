package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeLegacy(t *testing.T, root, name, content string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func TestEnsureLayoutMovesLegacyFiles(t *testing.T) {
	root := t.TempDir()
	writeLegacy(t, root, ".devzone.version", "1.0.0\n", 0o644)
	writeLegacy(t, root, ".devzone.modules", "gitlab=on\n", 0o644)
	writeLegacy(t, root, ".password", "secret\n", 0o600)
	if err := EnsureLayout(root); err != nil {
		t.Fatal(err)
	}
	if got := Modules(root); got != filepath.Join(root, ".devzone", "config", "modules") {
		t.Fatalf("Modules = %s", got)
	}
	for _, rel := range []string{".devzone.version", ".devzone.modules", ".password"} {
		if _, err := os.Lstat(filepath.Join(root, rel)); !os.IsNotExist(err) {
			t.Fatalf("%s still at its legacy place: %v", rel, err)
		}
	}
	info, err := os.Stat(Password(root))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("password moved badly: %v %v", info, err)
	}
}

func TestEnsureLayoutIsIdempotent(t *testing.T) {
	root := t.TempDir()
	writeLegacy(t, root, ".devzone.modules", "gitlab=on\n", 0o644)
	if err := EnsureLayout(root); err != nil {
		t.Fatal(err)
	}
	if err := EnsureLayout(root); err != nil {
		t.Fatalf("second run: %v", err)
	}
	data, _ := os.ReadFile(Modules(root))
	if string(data) != "gitlab=on\n" {
		t.Fatalf("content changed: %q", data)
	}
}

func TestEnsureLayoutRefusesWhenBothExist(t *testing.T) {
	root := t.TempDir()
	writeLegacy(t, root, ".devzone.modules", "old\n", 0o644)
	if err := EnsureDirs(root); err != nil {
		t.Fatal(err)
	}
	writeLegacy(t, filepath.Join(root, DirConfig), "modules", "new\n", 0o644)
	if err := EnsureLayout(root); err == nil {
		t.Fatal("want refusal when the new place is taken")
	}
	if _, err := os.Stat(filepath.Join(root, ".devzone.modules")); err != nil {
		t.Fatalf("legacy file moved despite the refusal: %v", err)
	}
}

func TestEnsureLayoutIgnoresOtherFolders(t *testing.T) {
	root := t.TempDir()
	if err := EnsureLayout(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, DirRoot)); !os.IsNotExist(err) {
		t.Fatalf("a non devzone folder got a .devzone folder: %v", err)
	}
}

func TestLegacyFileStillReadWhenNotMoved(t *testing.T) {
	root := t.TempDir()
	writeLegacy(t, root, ".argocd.conf", "[argocd]\n", 0o644)
	if ArgoCDConf(root) != filepath.Join(root, ".argocd.conf") {
		t.Fatalf("legacy file not read: %s", ArgoCDConf(root))
	}
}
