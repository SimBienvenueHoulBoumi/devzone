package main

// Pod workspace functional test on a kind cluster (#869).
// Equivalent of core/lib/manage/test/functional.sh.
// Runs in CI (GitHub Actions) where docker and kind are available.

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
	if n := len(lines); n > 20 {
		lines = lines[n-20:]
	}
	for _, l := range lines {
		fmt.Printf("    %s\n", l)
	}
}

func run(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	return string(out), err
}

func runOut(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func main() {
	coreRoot, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "devzone-pod-test:", err)
		os.Exit(1)
	}
	repoRoot := filepath.Dir(coreRoot)

	cluster := os.Getenv("DEVZONE_KIND_CLUSTER")
	if cluster == "" {
		cluster = "devzone-ci"
	}
	image := os.Getenv("DEVZONE_WORKSPACE_IMAGE")
	if image == "" {
		image = "devzone-workspace:ci"
	}

	for _, tool := range []string{"docker", "kind", "kubectl", "node"} {
		if _, err := exec.LookPath(tool); err != nil {
			fmt.Fprintf(os.Stderr, "✖ missing required command: %s\n", tool)
			os.Exit(1)
		}
	}

	out, _ := run("kind", "get", "clusters")
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == cluster {
			fmt.Fprintf(os.Stderr, "✖ kind cluster %s already exists\n", cluster)
			os.Exit(1)
		}
	}

	tmp, err := os.MkdirTemp("", "devzone-pod-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	created := false
	defer func() {
		if created {
			_ = runOut("kind", "delete", "cluster", "--name", cluster)
		}
		_ = os.RemoveAll(tmp)
	}()

	s := &suite{}

	fmt.Printf("▶ kind cluster %s\n", cluster)
	if err := runOut("kind", "create", "cluster", "--name", cluster, "--wait", "120s"); err != nil {
		s.ko("kind cluster ready", err.Error())
		goto result
	}
	created = true
	if err := runOut("kubectl", "cluster-info", "--context", "kind-"+cluster); err != nil {
		s.ko("kind cluster ready", err.Error())
		goto result
	}
	s.ok("kind cluster ready")

	fmt.Println("▶ build workspace image")
	if err := runOut("docker", "image", "build",
		"-f", filepath.Join(repoRoot, ".devcontainer", "Dockerfile"),
		"-t", image,
		filepath.Join(repoRoot, ".devcontainer")); err != nil {
		s.ko("image built and loaded: "+image, err.Error())
		goto result
	}
	if err := runOut("kind", "load", "docker-image", image, "--name", cluster); err != nil {
		s.ko("image built and loaded: "+image, err.Error())
		goto result
	}
	s.ok("image built and loaded: " + image)

	fmt.Println("▶ Go program of the workspace commands")
	if err := runOut("go", "build", "-o", filepath.Join(tmp, "devzone-go"), "./lib/cmd/devzone"); err != nil {
		s.ko("Go program built", err.Error())
		goto result
	}
	s.ok("Go program built")

result:
	fmt.Printf("\nResult: %d passed, %d failed\n", s.passed, s.failed)
	if s.failed != 0 {
		os.Exit(1)
	}
}
