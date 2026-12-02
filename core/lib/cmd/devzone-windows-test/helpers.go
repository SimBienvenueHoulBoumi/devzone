package main

import (
	"bufio"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// coreDir locates the core/ directory by walking up from the binary location.
func coreDir() (string, error) {
	// When run as "go run ./lib/cmd/devzone-windows-test/..." the working dir is core/.
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return cwd, nil
}

func readVersion(coreRoot string) string {
	type pkg struct{ Version string }
	data, _ := os.ReadFile(filepath.Join(filepath.Dir(coreRoot), "package.json"))
	if data == nil {
		data, _ = os.ReadFile(filepath.Join(coreRoot, "package.json"))
	}
	var p pkg
	_ = json.Unmarshal(data, &p)
	return p.Version
}

func readRemovedOption(coreRoot string) string {
	b, _ := os.ReadFile(filepath.Join(coreRoot, "lib", "manage", "test", "removed-option.txt"))
	return strings.TrimSpace(string(b))
}

// trackedScripts returns git-tracked files that start with #! or are named Makefile.
func trackedScripts(coreRoot string) []string {
	out, err := exec.Command("git", "-C", coreRoot, "ls-files").Output()
	if err != nil {
		return nil
	}
	var list []string
	sc := bufio.NewScanner(strings.NewReader(string(out)))
	for sc.Scan() {
		f := sc.Text()
		path := filepath.Join(coreRoot, f)
		name := filepath.Base(f)
		if name == "Makefile" {
			list = append(list, path)
			continue
		}
		fh, err := os.Open(path)
		if err != nil {
			continue
		}
		buf := make([]byte, 2)
		n, _ := fh.Read(buf)
		fh.Close()
		if n == 2 && buf[0] == '#' && buf[1] == '!' {
			list = append(list, path)
		}
	}
	return list
}

// toPosixPath converts a Windows path to POSIX for use inside bash commands.
// On non-Windows systems, the path is returned unchanged.
func toPosixPath(p string) string {
	out, err := exec.Command("cygpath", "-u", p).Output()
	if err != nil {
		return p
	}
	return strings.TrimSpace(string(out))
}

func addToPath(tmp, npmPrefix string) {
	extra := filepath.Join(npmPrefix, "bin") + string(os.PathListSeparator) +
		npmPrefix + string(os.PathListSeparator)
	os.Setenv("npm_config_prefix", npmPrefix)
	os.Setenv("PATH", extra+os.Getenv("PATH"))
}
