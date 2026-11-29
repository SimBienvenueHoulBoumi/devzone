package versions

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Pinned lines kept by the shell filters. A version cannot hold whitespace,
// parentheses or a double quote on an IA_ line; an empty version after the
// last @ is kept, as it is by the shell case pattern.
var (
	envPinPattern = regexp.MustCompile(`^REPOWARDEN_VERSION=([^[:space:]]+)$`)
	iaPinPattern  = regexp.MustCompile(`^IA_[A-Z0-9_]+=([^[:space:]()"]+)$`)
)

// Pin is one package and the version pinned for it.
type Pin struct {
	Package string
	Version string
}

// String renders a pin in the "package version" form printed by the shell.
func (p Pin) String() string {
	return p.Package + " " + p.Version
}

// Pinned reads the pins held by file: a REPOWARDEN_VERSION assignment and the
// IA_<NAME>=<package>@<version> lines. Lines the shell filters ignore are
// skipped, and repowarden is returned ahead of the AI packages.
func Pinned(file string) ([]Pin, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}
	out := []Pin{}
	ai := []Pin{}
	for _, line := range strings.Split(string(data), "\n") {
		if match := envPinPattern.FindStringSubmatch(line); match != nil {
			out = append(out, Pin{Package: "repowarden", Version: match[1]})
		}
		if match := iaPinPattern.FindStringSubmatch(line); match != nil {
			if pin, ok := iaPin(match[1]); ok {
				ai = append(ai, pin)
			}
		}
	}
	return append(out, ai...), nil
}

// iaPin splits the value of an IA_ line at its last @. At least one character
// must stand before that @, as required by the shell case pattern.
func iaPin(value string) (Pin, bool) {
	at := strings.LastIndex(value, "@")
	if at < 1 {
		return Pin{}, false
	}
	return Pin{Package: value[:at], Version: value[at+1:]}, true
}
