package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// legacyMarkers tell that a folder is a devzone folder made before #1063.
var legacyMarkers = []string{".devzone.version", ".devzone.modules", ".argocd.conf", ".password", ".devzone.log"}

var movedLocations = []location{
	locArgoCDConf, locModules, locPackages, locModulesLock, locModulesPrev, locVersion,
	locLog, locState, locBackup, locPortsState, locPortsDisabled, locPortsFailure,
	locCatalogWatcher, locPassword,
}

// EnsureDirs creates the folders of devzone in root: config, state and secrets
// (0700), whatever the folder holds.
func EnsureDirs(root string) error {
	for _, dir := range []string{DirConfig, DirState} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return err
		}
	}
	return os.MkdirAll(filepath.Join(root, DirSecrets), 0o700)
}

// IsFolder tells whether root is a devzone folder: it has the .devzone folder or
// one of the legacy marker files.
func IsFolder(root string) bool {
	if _, err := os.Lstat(filepath.Join(root, DirRoot)); err == nil {
		return true
	}
	for _, name := range legacyMarkers {
		if _, err := os.Lstat(filepath.Join(root, name)); err == nil {
			return true
		}
	}
	return false
}

// EnsureLayout moves every file still at its legacy location to its place under
// .devzone/, then creates the folders. It is idempotent and does nothing in a
// folder that is not a devzone folder. A legacy file whose new place is already
// taken is refused, nothing is moved.
func EnsureLayout(root string) error {
	if !IsFolder(root) {
		return nil
	}
	for _, l := range movedLocations {
		legacy := filepath.Join(root, l.legacy)
		current := filepath.Join(root, filepath.FromSlash(l.current))
		if _, err := os.Lstat(legacy); err != nil {
			continue
		}
		if _, err := os.Lstat(current); err == nil {
			return fmt.Errorf("cannot move %s: %s already exists", l.legacy, l.current)
		}
	}
	if err := EnsureDirs(root); err != nil {
		return err
	}
	for _, l := range movedLocations {
		legacy := filepath.Join(root, l.legacy)
		current := filepath.Join(root, filepath.FromSlash(l.current))
		if _, err := os.Lstat(legacy); err != nil {
			continue
		}
		if err := os.Rename(legacy, current); err != nil {
			return fmt.Errorf("move %s: %w", l.legacy, err)
		}
	}
	return nil
}

// LegacyNames are the names devzone used before #1063, for the protections that
// keep an old folder's files.
func LegacyNames() []string {
	names := []string{".devzone.modules.lock", ".devzone.modules.prev"}
	for _, l := range movedLocations {
		names = append(names, l.legacy)
	}
	return names
}
