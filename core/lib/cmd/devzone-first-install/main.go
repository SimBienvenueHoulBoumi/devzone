// Command devzone-first-install plays a first installation as a new user on a
// disposable kind cluster and prints a report step by step (#1047). It refuses
// to run unless the current kubectl context is the disposable cluster itself,
// so the cluster of a user is never touched.
package main

import (
	"encoding/json"
	"fmt"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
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
		{"first installation in an empty folder", firstInstall},
		{"expected layout", checkLayout},
		{"no file of the old layout", checkNoLegacy},
		{"enable argocd", enableArgoCD},
		{"argocd server ready", checkArgoCDReady},
		{"no helm release except argocd", checkOnlyArgoHelm},
		{"start the workspace", startWorkspace},
		{"workspace pod ready", checkWorkspacePod},
		{"enable postgres", enablePostgres},
		{"postgres application healthy", checkPostgresApp},
		{"applications declared in argocd", checkApplicationsDeclared},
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
	fmt.Printf("\nResult: %d step(s), %d failed\n", len(steps), failed)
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

// enableArgoCD runs, on the workstation, the command workspace start runs to
// install Argo CD ("devzone enable" is a pod command, refused on the host).
func enableArgoCD(work string) error {
	cmd := exec.Command("devzone", "workspace", "services", "enable", "argocd")
	cmd.Dir = filepath.Join(work, "mon-devzone")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// checkArgoCDReady waits for the Argo CD server deployment of its namespace.
func checkArgoCDReady(string) error {
	out, err := exec.Command("kubectl", "-n", config.NamespaceArgoCD, "rollout", "status",
		"deployment/argocd-server", "--timeout=300s").CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// checkOnlyArgoHelm checks that the only helm release is argocd itself: the
// services must come from Argo CD Applications, not from helm.
func checkOnlyArgoHelm(string) error {
	out, err := exec.Command("helm", "list", "-A", "-o", "json").Output()
	if err != nil {
		return fmt.Errorf("helm list: %w", err)
	}
	var releases []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(out, &releases); err != nil {
		return fmt.Errorf("helm list output: %w", err)
	}
	for _, r := range releases {
		if r.Name != "argocd" {
			return fmt.Errorf("unexpected helm release %q", r.Name)
		}
	}
	return nil
}

// enablePostgres runs, on the workstation, the command that declares postgres
// as an Argo CD Application.
func enablePostgres(work string) error {
	cmd := exec.Command("devzone", "workspace", "services", "enable", "postgres")
	cmd.Dir = filepath.Join(work, "mon-devzone")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// checkPostgresApp waits until the postgres Application is Synced and Healthy.
func checkPostgresApp(string) error {
	for _, cond := range []string{
		"--for=jsonpath={.status.health.status}=Healthy",
		"--for=jsonpath={.status.sync.status}=Synced",
	} {
		out, err := exec.Command("kubectl", "-n", config.NamespaceArgoCD, "wait",
			"application/"+applicationName("postgres"), cond, "--timeout=300s").CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// checkApplicationsDeclared checks that the services of the scenario are
// declared as Argo CD Applications.
func checkApplicationsDeclared(string) error {
	out, err := exec.Command("kubectl", "-n", config.NamespaceArgoCD, "get",
		"applications", "-o", "jsonpath={.items[*].metadata.name}").Output()
	if err != nil {
		return fmt.Errorf("list applications: %w", err)
	}
	names := strings.Fields(string(out))
	for _, want := range []string{applicationName("postgres")} {
		found := false
		for _, n := range names {
			if n == want {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("application %s not declared (found: %s)", want, strings.Join(names, " "))
		}
	}
	return nil
}

// applicationName is the Argo CD Application of a service: devzone-<service>.
func applicationName(service string) string {
	return "devzone-" + service
}

// startWorkspace runs, on the workstation, the command that starts the
// workspace pod; postgres is enabled only once the pod runs.
func startWorkspace(work string) error {
	cmd := exec.Command("devzone", "workspace", "start")
	cmd.Dir = filepath.Join(work, "mon-devzone")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// checkWorkspacePod waits for the workspace pod; when it is not ready, the pod
// events are printed so the report shows why (image pull, crash, scheduling).
func checkWorkspacePod(string) error {
	out, err := exec.Command("kubectl", "-n", config.NamespaceWorkspace, "wait",
		"pod/devzone-workspace-0", "--for=condition=Ready", "--timeout=300s").CombinedOutput()
	if err == nil {
		return nil
	}
	desc, _ := exec.Command("kubectl", "-n", config.NamespaceWorkspace, "describe",
		"pod/devzone-workspace-0").CombinedOutput()
	events := string(desc)
	if i := strings.Index(events, "Events:"); i >= 0 {
		events = events[i:]
	}
	fmt.Println(events)
	node, _ := exec.Command("kubectl", "describe", "nodes").CombinedOutput()
	if i := strings.Index(string(node), "Allocated resources:"); i >= 0 {
		fmt.Println(string(node)[i:])
	}
	pods, _ := exec.Command("kubectl", "get", "pods", "-A", "-o",
		"custom-columns=NS:.metadata.namespace,NAME:.metadata.name,CPU:.spec.containers[*].resources.requests.cpu").CombinedOutput()
	fmt.Println(string(pods))
	return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
}
