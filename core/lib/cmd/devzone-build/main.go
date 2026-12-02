package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// npm prepack runs from the core/ directory.
	coreRoot, err := os.Getwd()
	if err != nil {
		die(err.Error())
	}
	repoRoot := filepath.Dir(coreRoot)

	want, err := readGoVersion(filepath.Join(repoRoot, ".devcontainer", "Dockerfile"))
	if err != nil {
		die(err.Error())
	}
	if err := selectToolchain(want); err != nil {
		die(err.Error())
	}
	if err := copyRootFiles(repoRoot, coreRoot); err != nil {
		die(err.Error())
	}
	if err := buildAll(coreRoot); err != nil {
		die(err.Error())
	}
	outDir := filepath.Join(coreRoot, "bin")
	if err := writeSums(outDir); err != nil {
		die(err.Error())
	}
	fmt.Fprintf(os.Stderr, "build-binaries: 6 binaries and SHA256SUMS in %s\n", outDir)
}

func die(msg string) {
	fmt.Fprintln(os.Stderr, "build-binaries:", msg)
	os.Exit(1)
}
