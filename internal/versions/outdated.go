package versions

import (
	"context"
	"fmt"
)

// Outdated lists the pinned packages behind their latest version, as one
// "package old new" line per outdated package, in pin order.
func Outdated(ctx context.Context, npm NpmSource, versionsEnv, devzone string) ([]string, error) {
	pins, err := allPins(versionsEnv, devzone)
	if err != nil {
		return nil, err
	}
	lines := []string{}
	for _, pin := range pins {
		if pin.Package == "" {
			continue
		}
		new, err := npm.Latest(ctx, pin.Package)
		if err != nil || new == "" {
			return nil, fmt.Errorf("versions: cannot read npm version for %s", pin.Package)
		}
		if !Newer(new, pin.Version) {
			continue
		}
		lines = append(lines, pin.Package+" "+pin.Version+" "+new)
	}
	return lines, nil
}

// allPins returns the pinned packages of the versions file and of the devzone
// file, repowarden first as the shell script reads them.
func allPins(versionsEnv, devzone string) ([]Pin, error) {
	envPins, err := Pinned(versionsEnv)
	if err != nil {
		return nil, err
	}
	aiPins, err := Pinned(devzone)
	if err != nil {
		return nil, err
	}
	return append(envPins, aiPins...), nil
}
