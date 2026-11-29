package versions

import (
	"os"
	"path/filepath"
)

// Config carries the paths of the pinned files of the repository on which one
// run of the versions command operates.
type Config struct {
	VersionsEnv string
	Devzone     string
	ImageDef    string
}

// DiscoverConfig walks up from start until it finds the directory holding both
// the pinned files and the CI scripts, then returns their paths. Walking up
// keeps the command independent of the directory it is started from, as the
// script is independent of the caller's directory.
func DiscoverConfig(start string) (Config, bool) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return Config{}, false
	}
	for {
		devDir := filepath.Join(dir, ".devcontainer")
		candidate := Config{
			VersionsEnv: filepath.Join(devDir, "versions.env"),
			Devzone:     filepath.Join(devDir, "devzone"),
			ImageDef:    filepath.Join(devDir, ImageFileName),
		}
		script := filepath.Join(dir, "manage", "scripts", "ci", "versions.sh")
		if isRegularFile(candidate.VersionsEnv) && isRegularFile(candidate.Devzone) &&
			isRegularFile(candidate.ImageDef) && isRegularFile(script) {
			return candidate, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Config{}, false
		}
		dir = parent
	}
}

// isRegularFile reports whether path names an existing regular file, so the
// discovery cannot mistake a directory with the right name for a pinned file.
func isRegularFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
