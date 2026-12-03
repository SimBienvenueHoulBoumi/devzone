package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var crossTargets = []string{
	"linux-amd64", "linux-arm64",
	"darwin-amd64", "darwin-arm64",
	"windows-amd64", "windows-arm64",
}

var rootEntries = []string{".devcontainer", "Makefile", ".gitattributes", "README.md", "LICENSE"}

func copyRootFiles(repoRoot, coreRoot string) error {
	for _, name := range rootEntries {
		src := filepath.Join(repoRoot, name)
		dst := filepath.Join(coreRoot, name)
		if err := os.RemoveAll(dst); err != nil {
			return fmt.Errorf("remove %s: %w", dst, err)
		}
		if err := copyPath(src, dst); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("copy %s: %w", name, err)
		}
	}
	return nil
}

func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return copyDir(src, dst, info.Mode())
	}
	return copyFile(src, dst, info.Mode())
}

func copyDir(src, dst string, mode fs.FileMode) error {
	if err := os.MkdirAll(dst, mode); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := copyPath(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// cleanRootFiles removes the copies that copyRootFiles made in coreRoot.
func cleanRootFiles(coreRoot string) error {
	for _, name := range rootEntries {
		if err := os.RemoveAll(filepath.Join(coreRoot, name)); err != nil {
			return fmt.Errorf("remove %s: %w", name, err)
		}
	}
	return nil
}

func buildAll(coreRoot string) error {
	outDir := filepath.Join(coreRoot, "bin")
	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	for _, target := range crossTargets {
		parts := strings.SplitN(target, "-", 2)
		goos, goarch := parts[0], parts[1]
		name := "devzone-" + target
		if goos == "windows" {
			name += ".exe"
		}
		fmt.Fprintf(os.Stderr, "build-binaries: %s\n", name)
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w",
			"-o", filepath.Join(outDir, name), "./lib/cmd/devzone")
		cmd.Dir = coreRoot
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+goarch)
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("build of %s failed: %w", name, err)
		}
	}
	return nil
}

func writeSums(outDir string) error {
	sumFile := filepath.Join(outDir, "SHA256SUMS")
	f, err := os.Create(sumFile)
	if err != nil {
		return err
	}
	defer f.Close()
	count := 0
	for _, target := range crossTargets {
		name := "devzone-" + target
		if strings.HasPrefix(target, "windows-") {
			name += ".exe"
		}
		path := filepath.Join(outDir, name)
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			return fmt.Errorf("binary missing or empty: bin/%s", name)
		}
		sum, err := sha256File(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(f, "%s  %s\n", sum, name)
		count++
	}
	if count != 6 {
		return fmt.Errorf("%d binaries instead of 6", count)
	}
	return nil
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
