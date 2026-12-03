package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var reGoArg = regexp.MustCompile(`^ARG GO_VERSION=(.+)$`)
var reGoVer = regexp.MustCompile(`go version go([0-9][0-9.]*)`)

func readGoVersion(dockerfilePath string) (string, error) {
	f, err := os.Open(dockerfilePath)
	if err != nil {
		return "", fmt.Errorf("%s not found (the Go version is read there)", dockerfilePath)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := reGoArg.FindStringSubmatch(sc.Text()); m != nil {
			return strings.TrimSpace(m[1]), nil
		}
	}
	return "", fmt.Errorf("no ARG GO_VERSION in %s", dockerfilePath)
}

// goVersionOf returns the Go version to build with: the ARG GO_VERSION of the
// devcontainer Dockerfile when the repository has one, else the go directive of
// core/go.mod, so that core/ builds alone (devzone-core).
func goVersionOf(repoRoot, coreRoot string) (string, error) {
	dockerfile := filepath.Join(repoRoot, ".devcontainer", "Dockerfile")
	if _, err := os.Stat(dockerfile); err == nil {
		return readGoVersion(dockerfile)
	}
	return readGoModVersion(filepath.Join(coreRoot, "go.mod"))
}

// readGoModVersion returns the go directive of a go.mod file.
func readGoModVersion(goMod string) (string, error) {
	data, err := os.ReadFile(goMod)
	if err != nil {
		return "", fmt.Errorf("%s not found (the Go version is read there)", goMod)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && fields[0] == "go" {
			return fields[1], nil
		}
	}
	return "", fmt.Errorf("no go directive in %s", goMod)
}

func selectToolchain(want string) error {
	out, err := exec.Command("go", "version").Output()
	if err != nil {
		return fmt.Errorf("go not found: install Go 1.21 or newer (the build then downloads Go %s by itself)", want)
	}
	local := goVersionString(string(out))
	if local == "" {
		return fmt.Errorf("cannot read the version of go (go version: %s)", string(out))
	}
	major, minor := parseVersion(local)
	if major < 1 || (major == 1 && minor < 21) {
		return fmt.Errorf("go %s is too old: Go 1.21 or newer is needed to select Go %s (GOTOOLCHAIN)", local, want)
	}
	if err := os.Setenv("GOTOOLCHAIN", "go"+want); err != nil {
		return err
	}
	var lastErr error
	for i := 1; i <= 3; i++ {
		if _, err := exec.Command("go", "version").Output(); err == nil {
			return nil
		} else {
			lastErr = err
		}
		if i < 3 {
			fmt.Fprintf(os.Stderr, "build-binaries: attempt %d of 3 failed, new attempt in 5s\n", i)
			time.Sleep(5 * time.Second)
		}
	}
	return fmt.Errorf("cannot obtain the Go %s toolchain (network?): %v", want, lastErr)
}

func goVersionString(out string) string {
	m := reGoVer.FindStringSubmatch(out)
	if m == nil {
		return ""
	}
	return m[1]
}

func parseVersion(v string) (int, int) {
	parts := strings.SplitN(v, ".", 3)
	if len(parts) < 2 {
		return 0, 0
	}
	major, _ := strconv.Atoi(parts[0])
	minor, _ := strconv.Atoi(parts[1])
	return major, minor
}
