package config

import "path/filepath"

// Names of the files and folders devzone keeps in its folder. The locations are
// decided here only (#1063): the code asks for a path through the functions below.
const (
	NameArgoCDConf     = ".argocd.conf"
	NameModules        = ".devzone.modules"
	NamePackages       = ".devzone.packages"
	NameVersion        = ".devzone.version"
	NameLog            = ".devzone.log"
	NameState          = ".devzone.state"
	NamePassword       = ".password"
	NameBackup         = ".devzone.backup"
	NamePortsState     = ".devzone.workspace-ports"
	NamePortsDisabled  = ".devzone.ports-disabled"
	NamePortsFailure   = ".devzone.ports-autostart-failed"
	NameCatalogWatcher = ".devzone.catalog-watcher"
	NameRepowarden     = ".repowarden.conf"
)

func ArgoCDConf(root string) string     { return filepath.Join(root, NameArgoCDConf) }
func Modules(root string) string        { return filepath.Join(root, NameModules) }
func Packages(root string) string       { return filepath.Join(root, NamePackages) }
func Version(root string) string        { return filepath.Join(root, NameVersion) }
func Log(root string) string            { return filepath.Join(root, NameLog) }
func State(root string) string          { return filepath.Join(root, NameState) }
func Password(root string) string       { return filepath.Join(root, NamePassword) }
func Backup(root string) string         { return filepath.Join(root, NameBackup) }
func PortsState(root string) string     { return filepath.Join(root, NamePortsState) }
func PortsDisabled(root string) string  { return filepath.Join(root, NamePortsDisabled) }
func CatalogWatcher(root string) string { return filepath.Join(root, NameCatalogWatcher) }
