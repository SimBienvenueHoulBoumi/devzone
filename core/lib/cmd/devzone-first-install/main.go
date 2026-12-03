// Command devzone-first-install plays a first installation as a new user on a
// disposable kind cluster and prints a report step by step (#1047). It refuses
// to run unless the current kubectl context is the disposable cluster itself,
// so the cluster of a user is never touched.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const clusterName = "devzone-first-install"

type step struct {
	name string
	run  func(work string) error
}

func main() {
	if err := guardContext(); err != nil {
		fmt.Fprintln(os.Stderr, "devzone-first-install:", err)
		os.Exit(2)
	}
	work, err := os.MkdirTemp("", "devzone-first-install-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer os.RemoveAll(work)
	steps := []step{
		{"installation neuve dans un dossier vide", firstInstall},
		{"disposition attendue", checkLayout},
		{"aucun fichier de l'ancienne disposition", checkNoLegacy},
	}
	failed := 0
	for _, s := range steps {
		start := time.Now()
		err := s.run(work)
		d := time.Since(start).Round(time.Millisecond)
		if err != nil {
			failed++
			fmt.Printf("✖ %s (%s): %v\n", s.name, d, err)
			continue
		}
		fmt.Printf("✔ %s (%s)\n", s.name, d)
	}
	fmt.Printf("\nRésultat : %d étape(s), %d en échec\n", len(steps), failed)
	if failed > 0 {
		os.Exit(1)
	}
}

// guardContext refuses to run unless kubectl points at the disposable cluster.
func guardContext() error {
	out, err := exec.Command("kubectl", "config", "current-context").Output()
	if err != nil {
		return fmt.Errorf("no kubectl context: %w", err)
	}
	return checkContext(strings.TrimSpace(string(out)))
}

// checkContext accepts only the context of the disposable cluster.
func checkContext(got string) error {
	if got != "kind-"+clusterName {
		return fmt.Errorf("refused: current context %q is not kind-%s", got, clusterName)
	}
	return nil
}

// firstInstall runs the devzone command of a new folder, without starting the
// workspace: the layout is what a new user gets first.
func firstInstall(work string) error {
	folder := filepath.Join(work, "mon-devzone")
	cmd := exec.Command("devzone", folder, "--gitops", "none")
	cmd.Env = append(os.Environ(), "DEVZONE_NO_START=1")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// checkLayout checks the files a new folder gets under .devzone/ and src/.
func checkLayout(work string) error {
	folder := filepath.Join(work, "mon-devzone")
	for _, rel := range []string{".devzone/config/argocd.conf", ".devzone/config/modules", ".devzone/state/version", "src"} {
		if _, err := os.Stat(filepath.Join(folder, rel)); err != nil {
			return fmt.Errorf("missing %s: %w", rel, err)
		}
	}
	return nil
}

// checkNoLegacy checks that no file of the old layout was created at the root.
func checkNoLegacy(work string) error {
	folder := filepath.Join(work, "mon-devzone")
	for _, rel := range []string{".argocd.conf", ".devzone.modules", ".password", "workspace"} {
		if _, err := os.Stat(filepath.Join(folder, rel)); err == nil {
			return fmt.Errorf("legacy %s created", rel)
		}
	}
	return nil
}
