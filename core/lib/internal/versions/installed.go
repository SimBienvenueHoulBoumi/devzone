package versions

import (
	"context"
)

// OutdatedInstalled lists the pinned packages installed behind their pin, as
// one "package pin installed" line per outdated package.
func OutdatedInstalled(ctx context.Context, npm NpmSource, versionsEnv, devzone string) ([]string, error) {
	installed, err := npm.Installed(ctx)
	if err != nil {
		return nil, err
	}
	pins, err := allPins(versionsEnv, devzone)
	if err != nil {
		return nil, err
	}
	lines := []string{}
	for _, pin := range pins {
		if pin.Package == "" {
			continue
		}
		version, ok := installed[pin.Package]
		if !ok || version == pin.Version {
			continue
		}
		lines = append(lines, pin.Package+" "+pin.Version+" "+version)
	}
	return lines, nil
}
