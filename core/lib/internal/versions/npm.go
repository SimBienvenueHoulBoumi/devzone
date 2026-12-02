package versions

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// NpmSource answers the version questions of the pinned packages. It is the
// injected boundary of the external source of versions: tests provide a fake,
// never the npm process itself.
type NpmSource interface {
	// Latest returns the version npm published for pkg, or an error when npm
	// does not answer.
	Latest(ctx context.Context, pkg string) (string, error)
	// Installed returns the globally installed packages with their versions,
	// as the dependencies of the global install tree.
	Installed(ctx context.Context) (map[string]string, error)
}

// NpmExec reads the versions through the npm command. It is the production
// source of the versions command.
type NpmExec struct{}

// Latest returns the version npm publishes for pkg, or an error when npm does
// not answer.
func (NpmExec) Latest(ctx context.Context, pkg string) (string, error) {
	cmd := exec.CommandContext(ctx, "npm", "view", pkg, "version")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("npm view %s version: %w", pkg, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Installed returns the globally installed packages with their versions, as
// the dependencies of the global install tree.
func (NpmExec) Installed(ctx context.Context) (map[string]string, error) {
	cmd := exec.CommandContext(ctx, "npm", "ls", "-g", "--depth=0", "--json")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("npm ls -g --depth=0 --json: %w", err)
	}
	var tree struct {
		Dependencies map[string]struct {
			Version string `json:"version"`
		} `json:"dependencies"`
	}
	if err := json.Unmarshal(out, &tree); err != nil {
		return nil, fmt.Errorf("npm ls -g --depth=0 --json: %w", err)
	}
	installed := map[string]string{}
	for name, dep := range tree.Dependencies {
		installed[name] = dep.Version
	}
	return installed, nil
}
