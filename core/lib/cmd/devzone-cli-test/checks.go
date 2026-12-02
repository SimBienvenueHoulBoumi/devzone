package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func testMakeHelp(s *suite, repoRoot string) {
	out, code := humain("make", "-C", repoRoot, "help")
	if code == 124 {
		s.ko("make help: waiting for input (30 s exceeded)", out)
	} else if code == 0 && strings.Contains(out, "make uninstall") {
		s.ok("make help")
	} else {
		s.ko(fmt.Sprintf("make help (code %d)", code), out)
	}
}

func testDevzoneVersion(s *suite, manage, version string) {
	out, code := humain("bash", manage, "--version")
	out = strings.TrimSpace(out)
	if code == 124 {
		s.ko("devzone --version: waiting for input (30 s exceeded)", out)
	} else if code == 0 && out == version {
		s.ok("devzone --version")
	} else {
		s.ko(fmt.Sprintf("devzone --version (code %d, got %q, want %q)", code, out, version), out)
	}
}

func testDevzoneHelp(s *suite, manage string) {
	out, code := humain("bash", manage, "--help")
	if code == 124 {
		s.ko("devzone --help: waiting for input (30 s exceeded)", out)
	} else if code == 0 && strings.Contains(out, "devzone <folder>") {
		s.ok("devzone --help")
	} else {
		s.ko(fmt.Sprintf("devzone --help (code %d)", code), out)
	}
}

func testUninstallOutside(s *suite, manage string) {
	out, code := humain("bash", manage, "uninstall")
	if code == 124 {
		s.ko("devzone uninstall outside a devzone folder: waiting for input", out)
	} else if code == 1 && strings.Contains(out, "devzone folder") {
		s.ok("devzone uninstall outside a devzone folder: refused")
	} else {
		s.ko(fmt.Sprintf("devzone uninstall outside a devzone folder (code %d)", code), out)
	}
}

func testRemovedOption(s *suite, manage, copie, removedOpt, tmp string) {
	out, code := humain("bash", manage, filepath.Join(tmp, "mon-devzone"), removedOpt)
	if code == 124 {
		s.ko("devzone <folder> removed option: waiting for input", out)
	} else if code == 1 && strings.Contains(out, "unknown option: "+removedOpt) {
		s.ok("devzone <folder> removed option: refused")
	} else {
		s.ko(fmt.Sprintf("devzone <folder> removed option (code %d)", code), out)
	}
	if _, err := os.Stat(copie); os.IsNotExist(err) {
		s.ok(removedOpt + ": folder not created")
	} else {
		s.ko(removedOpt+": folder not created", "folder exists")
	}
}

func testNonEmptyFolder(s *suite, manage, tmp string) {
	plein := filepath.Join(tmp, "plein")
	_ = os.MkdirAll(plein, 0o755)
	_ = os.WriteFile(filepath.Join(plein, "file"), []byte("important"), 0o644)
	out, code := humain("bash", manage, plein)
	if code == 124 {
		s.ko("devzone <folder>: non-empty folder: waiting for input", out)
	} else if code == 1 && strings.Contains(out, "not empty") {
		s.ok("devzone <folder>: non-empty folder refused")
	} else {
		s.ko(fmt.Sprintf("devzone <folder>: non-empty folder (code %d)", code), out)
	}
	data, _ := os.ReadFile(filepath.Join(plein, "file"))
	if strings.TrimSpace(string(data)) == "important" {
		s.ok("existing file preserved")
	} else {
		s.ko("existing file preserved", "file changed or missing")
	}
}
