package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func checkCRLF(s *suite, coreRoot string) {
	files := trackedScripts(coreRoot)
	for _, path := range files {
		rel, _ := filepath.Rel(coreRoot, path)
		data, err := os.ReadFile(path)
		if err != nil {
			s.ko("no CRLF in "+rel, err.Error())
			continue
		}
		if strings.Contains(string(data), "\r") {
			s.ko("no CRLF in "+rel, "file contains \\r")
		} else {
			s.ok("no CRLF in " + rel)
		}
	}
}

func packNpm(s *suite, coreRoot, tmp string) string {
	out, err := exec.Command("npm", "pack", "--silent", "--pack-destination", tmp).
		CombinedOutput()
	_ = out
	if err != nil {
		s.ko("npm pack: archive created", string(out))
		return ""
	}
	entries, _ := os.ReadDir(tmp)
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".tgz") {
			s.ok("npm pack: archive created")
			return filepath.Join(tmp, e.Name())
		}
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	s.ko("npm pack: archive created", strings.Join(names, ", "))
	return ""
}

func installNpm(s *suite, archive, npmPrefix string) {
	archiveName := filepath.Base(archive)
	prefixPosix := toPosixPath(npmPrefix)
	cmd := exec.Command("bash", "-c",
		fmt.Sprintf("npm install -g --prefix '%s' --no-audit --no-fund ./%s", prefixPosix, archiveName))
	cmd.Dir = filepath.Dir(archive)
	out, err := cmd.CombinedOutput()
	result := strings.ReplaceAll(string(out), "\r", "")
	if err != nil {
		s.ko("npm install -g of the archive", result)
		return
	}
	s.ok("npm install -g of the archive")
}

func checkVersion(s *suite, version string) {
	out, err := bz("devzone --version")
	if err == nil && strings.TrimSpace(out) == version {
		s.ok("devzone --version: the package.json version")
	} else {
		s.ko("devzone --version: the package.json version", out)
	}
}

func checkHelp(s *suite) {
	out, err := bz("devzone --help")
	if err == nil && strings.Contains(out, "devzone <folder>") {
		s.ok("devzone --help: the help")
	} else {
		s.ko("devzone --help: the help", out)
	}
}

func checkUnknownOption(s *suite) {
	out, _ := bz("devzone --option-inconnue")
	if strings.Contains(out, "option inconnue") {
		s.ok("devzone --option-inconnue: error output")
	} else {
		s.ko("devzone --option-inconnue: error output", out)
	}
}

func checkWindowsPath(s *suite, tmp, version string) {
	cygpath, err := exec.LookPath("cygpath")
	if err != nil {
		fmt.Println("  ○ skipped (outside Windows: no cygpath)")
		return
	}
	npmScript := filepath.Join(tmp, "npm", "node_modules", "devzone-core", "lib", "manage", "devzone")
	winScript, err := exec.Command(cygpath, "-u", npmScript).Output()
	if err != nil {
		s.ko("Windows path: cygpath", string(winScript))
		return
	}
	wsPath := strings.TrimSpace(string(winScript))
	out, err := bz(fmt.Sprintf("bash %s --version", wsPath))
	if err == nil && strings.TrimSpace(out) == version {
		s.ok("Windows path: --version gives the version")
	} else {
		s.ko("Windows path: --version gives the version", out)
	}
	out, err = bz(fmt.Sprintf("bash %s --help", wsPath))
	if err == nil && strings.Contains(out, "devzone <folder>") {
		s.ok("Windows path: --help gives the help")
	} else {
		s.ko("Windows path: --help gives the help", out)
	}
}

func checkRemovedOption(s *suite, testDir, removedOpt string) {
	cmd := fmt.Sprintf("DEVZONE_NO_START=1 devzone %s %s", testDir, removedOpt)
	out, _ := bz(cmd)
	if strings.Contains(out, "unknown option: "+removedOpt) {
		s.ok("removed option refused as unknown")
	} else {
		s.ko("removed option refused as unknown", out)
	}
	_, err := os.Stat(testDir)
	if os.IsNotExist(err) {
		s.ok(removedOpt + ": folder not created")
	} else {
		s.ko(removedOpt+": folder not created", "folder exists")
	}
}

func checkNonEmptyFolder(s *suite, tmp string) {
	plein := filepath.Join(tmp, "plein")
	_ = os.MkdirAll(plein, 0o755)
	_ = os.WriteFile(filepath.Join(plein, "file"), []byte("important"), 0o644)
	out, _ := bz(fmt.Sprintf("DEVZONE_NO_START=1 devzone %s", toPosixPath(plein)))
	if strings.Contains(out, "not empty") {
		s.ok("non-empty folder refused")
	} else {
		s.ko("non-empty folder refused", out)
	}
	data, _ := os.ReadFile(filepath.Join(plein, "file"))
	if strings.TrimSpace(string(data)) == "important" {
		s.ok("existing file preserved")
	} else {
		s.ko("existing file preserved", "file changed or missing")
	}
	if _, err := os.Stat(filepath.Join(plein, "Makefile")); os.IsNotExist(err) {
		s.ok("Makefile not created")
	} else {
		s.ko("Makefile not created", "Makefile exists")
	}
}

func checkUninstall(s *suite, tmp string) {
	out, _ := bz(fmt.Sprintf("cd %s && devzone uninstall", toPosixPath(tmp)))
	if strings.Contains(out, "Not a devzone folder") {
		s.ok("uninstall refused outside devzone")
	} else {
		s.ko("uninstall refused outside devzone", out)
	}
}
