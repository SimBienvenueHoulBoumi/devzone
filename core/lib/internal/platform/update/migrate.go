package update

import (
	"fmt"
	"os"
	"path/filepath"
)

// migrateWorkspaceLayout moves legacy workspace/ to src/ and relocates secrets
// into .devzone/secrets/. It renames atomically on the same filesystem and
// never copies data.
func migrateWorkspaceLayout(folder string) error {
	workspace := filepath.Join(folder, "workspace")
	src := filepath.Join(folder, "src")
	if info, err := os.Stat(workspace); err == nil && info.IsDir() {
		if _, err := os.Stat(src); err == nil {
			return fmt.Errorf("cannot migrate workspace/: src/ already exists")
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.Rename(workspace, src); err != nil {
			return fmt.Errorf("migrate workspace/ to src/: %w", err)
		}
	}
	if _, err := os.Stat(src); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return migrateWorkspaceSecrets(src, filepath.Join(folder, ".devzone", "secrets"))
}

type secretMove struct{ from, to string }

// secretMoves is checked entirely before the first rename: a conflict refuses
// the whole migration, nothing is left half-moved.
func secretMoves(src, secrets string) ([]secretMove, error) {
	dirs := [][2]string{
		{".gitlab", "gitlab"},
		{".postgres", "postgres"},
		{".mysql", "mysql"},
		{filepath.Join(".argocd", "tokens"), "argocd-tokens"},
		{".argocd", "argocd"},
	}
	var moves []secretMove
	for _, d := range dirs {
		from := filepath.Join(src, d[0])
		entries, err := os.ReadDir(from)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.Name() == "tokens" && d[1] == "argocd" {
				continue
			}
			moves = append(moves, secretMove{filepath.Join(from, e.Name()), filepath.Join(secrets, d[1], e.Name())})
		}
	}
	for _, m := range moves {
		if _, err := os.Lstat(m.to); err == nil {
			return nil, fmt.Errorf("cannot migrate %s: destination exists", m.to)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	return moves, nil
}

func migrateWorkspaceSecrets(src, secrets string) error {
	moves, err := secretMoves(src, secrets)
	if err != nil {
		return err
	}
	for _, m := range moves {
		if err := os.MkdirAll(filepath.Dir(m.to), 0o700); err != nil {
			return err
		}
		if err := os.Rename(m.from, m.to); err != nil {
			return err
		}
	}
	for _, d := range []string{filepath.Join(src, ".argocd", "tokens"), filepath.Join(src, ".argocd"), filepath.Join(src, ".postgres"), filepath.Join(src, ".mysql"), filepath.Join(src, ".gitlab")} {
		_ = os.Remove(d)
	}
	return nil
}
