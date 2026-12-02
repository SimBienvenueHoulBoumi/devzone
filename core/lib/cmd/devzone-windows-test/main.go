package main

// Windows and local tests (macOS/Linux): line endings, npm pack, CLI behaviour.
// Equivalent of core/lib/manage/test/windows.sh.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type suite struct{ passed, failed int }

func (s *suite) ok(name string) {
	s.passed++
	fmt.Printf("  ✔ %s\n", name)
}

func (s *suite) ko(name, output string) {
	s.failed++
	fmt.Printf("  ✖ %s\n", name)
	if output == "" {
		return
	}
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) > 5 {
		lines = lines[len(lines)-5:]
	}
	for _, l := range lines {
		fmt.Printf("      %s\n", l)
	}
}

// bz runs a bash -c command and returns stdout+stderr without \r.
func bz(cmd string) (string, error) {
	out, err := exec.Command("bash", "-c", cmd).CombinedOutput()
	return strings.ReplaceAll(string(out), "\r", ""), err
}

func main() {
	coreRoot, err := coreDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "devzone-windows-test:", err)
		os.Exit(1)
	}
	s := &suite{}
	tmp, err := os.MkdirTemp("", "devzone-windows-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(tmp)

	version := readVersion(coreRoot)

	fmt.Println("▶ Line endings (no CRLF in the scripts)")
	checkCRLF(s, coreRoot)

	fmt.Println("▶ npm pack then global install of the archive")
	archive := packNpm(s, coreRoot, tmp)

	npmPrefix := filepath.Join(tmp, "npm")
	if archive != "" {
		installNpm(s, archive, npmPrefix)
	}

	addToPath(tmp, npmPrefix)

	fmt.Println("▶ devzone --version, --help, unknown option")
	checkVersion(s, version)
	checkHelp(s)
	checkUnknownOption(s)

	fmt.Println("▶ devzone via Windows path (Git Bash only, skip elsewhere)")
	checkWindowsPath(s, tmp, version)

	fmt.Println("▶ removed image option: refused as unknown, folder not created")
	removedOpt := readRemovedOption(coreRoot)
	testDir := filepath.Join(tmp, "testdz")
	checkRemovedOption(s, testDir, removedOpt)

	fmt.Println("▶ Non-empty folder refused, nothing overwritten")
	checkNonEmptyFolder(s, tmp)

	fmt.Println("▶ devzone uninstall outside a devzone folder")
	checkUninstall(s, tmp)

	fmt.Printf("\nResult: %d passed, %d failed\n", s.passed, s.failed)
	if s.failed != 0 {
		os.Exit(1)
	}
}
