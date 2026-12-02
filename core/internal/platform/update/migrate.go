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

// migrateWorkspaceSecrets moves known secret paths from src/ into .devzone/secrets/.
func migrateWorkspaceSecrets(src, secrets string) error {
	moves := [][2]string{
		{filepath.Join(src, ".gitlab", "root-token"), filepath.Join(secrets, "gitlab", "root-token")},
		{filepath.Join(src, ".argocd", "tokens"), filepath.Join(secrets, "argocd-tokens")},
		{filepath.Join(src, ".postgres"), filepath.Join(secrets, "postgres")},
	}
	created := false
	for _, m := range moves {
		if _, err := os.Stat(m[0]); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}
		if !created {
			if err := os.MkdirAll(secrets, 0o700); err != nil {
				return err
			}
			created = true
		}
		if err := os.MkdirAll(filepath.Dir(m[1]), 0o700); err != nil {
			return err
		}
		if _, err := os.Stat(m[1]); err == nil {
			return fmt.Errorf("cannot migrate %s: destination exists", m[1])
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := os.Rename(m[0], m[1]); err != nil {
			return err
		}
	}
	return nil
}
