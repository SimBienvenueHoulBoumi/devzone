package config

import (
	"os"
	"path/filepath"
)

// Where devzone keeps its own files in a folder (#1063). The code asks for a path
// through the functions below only. A file still at its legacy location (before
// the migration of EnsureLayout) is read from there.
const (
	DirConfig  = ".devzone/config"
	DirState   = ".devzone/state"
	DirSecrets = ".devzone/secrets"
	// DirRoot is the one devzone folder every file of devzone lives in.
	DirRoot = ".devzone"
)

type location struct{ current, legacy string }

var (
	locArgoCDConf     = location{DirConfig + "/argocd.conf", ".argocd.conf"}
	locModules        = location{DirConfig + "/modules", ".devzone.modules"}
	locPackages       = location{DirConfig + "/packages", ".devzone.packages"}
	locModulesLock    = location{DirState + "/modules.lock", ".devzone.modules.lock"}
	locModulesPrev    = location{DirState + "/modules.prev", ".devzone.modules.prev"}
	locVersion        = location{DirState + "/version", ".devzone.version"}
	locLog            = location{DirState + "/log", ".devzone.log"}
	locState          = location{DirState + "/state", ".devzone.state"}
	locBackup         = location{DirState + "/backup", ".devzone.backup"}
	locPortsState     = location{DirState + "/workspace-ports", ".devzone.workspace-ports"}
	locPortsDisabled  = location{DirState + "/ports-disabled", ".devzone.ports-disabled"}
	locPortsFailure   = location{DirState + "/ports-autostart-failed", ".devzone.ports-autostart-failed"}
	locCatalogWatcher = location{DirState + "/catalog-watcher", ".devzone.catalog-watcher"}
	locPassword       = location{DirSecrets + "/password", ".password"}
)

// NameRepowarden is the one file that stays at the root: repowarden reads only
// $GIT_TOPLEVEL/.repowarden.conf.
const NameRepowarden = ".repowarden.conf"

func (l location) in(root string) string {
	current := filepath.Join(root, filepath.FromSlash(l.current))
	if _, err := os.Lstat(current); err == nil {
		return current
	}
	legacy := filepath.Join(root, l.legacy)
	if _, err := os.Lstat(legacy); err == nil {
		return legacy
	}
	return current
}

func ArgoCDConf(root string) string     { return locArgoCDConf.in(root) }
func Modules(root string) string        { return locModules.in(root) }
func Packages(root string) string       { return locPackages.in(root) }
func ModulesLock(root string) string    { return locModulesLock.in(root) }
func ModulesPrev(root string) string    { return locModulesPrev.in(root) }
func Version(root string) string        { return locVersion.in(root) }
func Log(root string) string            { return locLog.in(root) }
func State(root string) string          { return locState.in(root) }
func Backup(root string) string         { return locBackup.in(root) }
func PortsState(root string) string     { return locPortsState.in(root) }
func PortsDisabled(root string) string  { return locPortsDisabled.in(root) }
func PortsFailure(root string) string   { return locPortsFailure.in(root) }
func CatalogWatcher(root string) string { return locCatalogWatcher.in(root) }
func Password(root string) string       { return locPassword.in(root) }
func Repowarden(root string) string     { return filepath.Join(root, NameRepowarden) }
