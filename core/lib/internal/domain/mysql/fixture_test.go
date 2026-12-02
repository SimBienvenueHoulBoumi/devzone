package mysql

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// sequenceRunner generates a new password at each call, like the fake openssl
// of mysql.bats, and delegates every other command to the fake runner.
type sequenceRunner struct {
	*fake.Runner
	passwords int
}

// Run implements exec.Runner.
func (s *sequenceRunner) Run(ctx context.Context, name string, args []string, opts exec.Opts) (exec.Result, error) {
	if name == "openssl" {
		s.passwords++
		return exec.Result{Stdout: []byte("mdpmysql" + strconv.Itoa(s.passwords) + "\n")}, nil
	}
	return s.Runner.Run(ctx, name, args, opts)
}

// fixture holds the fake runner, the isolated root and the output of one test.
type fixture struct {
	t         *testing.T
	r         *sequenceRunner
	root      string
	statePath string
	codeRoot  string
	out       strings.Builder
	errOut    strings.Builder
	launches  []launchCall
	opts      Options
}

// launchCall records one requested relay.
type launchCall struct {
	name, ctxName, ns, target string
	ports                     []string
}

// newFixture creates a devzone root with a fake runner and a fake password
// library, like the setup of mysql.bats.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	_ = config.EnsureDirs(root)
	home := filepath.Join(root, "home")
	codeRoot := filepath.Join(root, "code")
	if err := os.MkdirAll(codeRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(home, ".kube"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "charts", "devzone-mysql"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(root, "charts", "devzone-mysql", "Chart.yaml")), 0o755)
	if err := os.WriteFile(filepath.Join(root, "charts", "devzone-mysql", "Chart.yaml"), []byte("name: devzone-mysql\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	statePath := config.Modules(root)
	t.Setenv("HOME", home)
	t.Setenv("DEVZONE_ROOT", root)
	t.Setenv("DEVZONE_STATE", statePath)
	t.Setenv("DEVZONE_KUBE_HOST", filepath.Join(root, "absent-host.config"))
	t.Setenv("DEVZONE_KUBE_CONFIG", filepath.Join(home, ".kube", "config"))
	t.Setenv("DEVZONE_WORKSPACE", "")
	t.Setenv("DEVZONE_INSTANCE", "")
	t.Setenv("DEVZONE_CONTEXT", "")
	base := fake.New()
	base.On("kubectl", []string{"config", "get-contexts", "-o", "name"},
		exec.Result{Stdout: []byte(exec.ContextName() + "\n")})
	base.On("kubectl", nil, exec.Result{})
	base.On("helm", nil, exec.Result{})
	base.On("bash", nil, exec.Result{})
	f := &fixture{t: t, r: &sequenceRunner{Runner: base}, root: root, statePath: statePath, codeRoot: codeRoot}
	f.opts = Options{
		Runner:    f.r,
		Out:       &f.out,
		Err:       &f.errOut,
		Stdin:     strings.NewReader(""),
		Root:      root,
		CodeRoot:  codeRoot,
		StatePath: statePath,
		Sleep:     func(time.Duration) {},
		Launcher: func(dir, name, ctxName, namespace, target string, ports []string) (int, error) {
			f.launches = append(f.launches, launchCall{name, ctxName, namespace, target, ports})
			return 999999, nil
		},
	}
	return f
}

// saveState writes the lines of .devzone/config/modules used by the tests.
func (f *fixture) saveState(lines ...string) {
	f.t.Helper()
	_ = os.MkdirAll(filepath.Dir(f.statePath), 0o755)
	if err := os.WriteFile(f.statePath, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// activeOn saves a chosen cluster and marks the module as installed.
func (f *fixture) activeOn(ctxName string) {
	f.saveState("mysql=on", "cluster="+ctxName)
	f.onAdmin(ctxName, []string{"get", "namespace", ns}, exec.Result{})
}

// on programs a kubectl call on the devzone context.
func (f *fixture) on(args []string, res exec.Result) {
	f.r.On("kubectl", append([]string{"--context", "devzone", "-n", ns}, args...), res)
}

// onNs programs a kubectl call on the devzone context in an arbitrary namespace.
func (f *fixture) onNs(namespace string, args []string, res exec.Result) {
	f.r.On("kubectl", append([]string{"--context", "devzone", "-n", namespace}, args...), res)
}

// onRaw programs a kubectl call with the exact arguments given.
func (f *fixture) onRaw(args []string, res exec.Result) { f.r.On("kubectl", args, res) }

// adminArgs builds the arguments of an administrator kubectl call.
func (f *fixture) adminArgs(ctxName string, args []string) []string {
	conf := filepath.Join(f.root, "home", ".kube", "config")
	return append([]string{"--kubeconfig=" + conf, "--context", ctxName}, args...)
}

// onAdmin programs an administrator kubectl call.
func (f *fixture) onAdmin(ctxName string, args []string, res exec.Result) {
	f.r.On("kubectl", f.adminArgs(ctxName, args), res)
}

// contextReady programs the config queries of devzone_context_set.
func (f *fixture) contextReady(ctxName, cluster, user string) {
	clusterQuery := fmt.Sprintf(`{.contexts[?(@.name==%q)].context.cluster}`, ctxName)
	userQuery := fmt.Sprintf(`{.contexts[?(@.name==%q)].context.user}`, ctxName)
	f.onRaw([]string{"config", "view", "-o", clusterQuery}, exec.Result{Stdout: []byte(cluster + "\n")})
	f.onRaw([]string{"config", "view", "-o", userQuery}, exec.Result{Stdout: []byte(user + "\n")})
	f.onRaw([]string{"config", "set-context", "devzone", "--cluster=" + cluster, "--user=" + user}, exec.Result{})
}

// gitOpsRepo is the GitOps repository declared by the install tests.
const gitOpsRepo = "https://github.com/x/devzone-argocd.git"

// advancingClock is a test clock that moves forward by each injected sleep,
// so a wait can reach its deadline without waiting on the wall clock.
type advancingClock struct{ t time.Time }

// now returns the current instant of the advancing clock.
func (c *advancingClock) now() time.Time { return c.t }

// sleep moves the clock forward by d without blocking the test.
func (c *advancingClock) sleep(d time.Duration) { c.t = c.t.Add(d) }

// installClock builds the advancing clock and bounds of the Argo CD wait of an
// install: no test depends on the wall clock.
func (f *fixture) installClock() {
	clock := &advancingClock{t: time.Unix(0, 0)}
	f.opts.Sleep = clock.sleep
	f.opts.Now = clock.now
	f.opts.RefreshTimeout = 300 * time.Second
	f.opts.RefreshInterval = 5 * time.Second
}

// programGitOps answers the GitOps repository and the wait of the
// devzone-mysql Application of the installation under test. It declares the
// repository only in the environment, as the pod receives it.
func (f *fixture) programGitOps(ctxName, revision string, found bool, releaseName string) {
	f.t.Setenv("DEVZONE_ARGOCD_REPO", gitOpsRepo)
	f.t.Setenv("DEVZONE_ARGOCD_REVISION", revision)
	f.onAdmin(ctxName, []string{"get", "namespace", config.NamespaceArgoCD}, exec.Result{})
	f.r.On("gh", []string{"api", "repos/x/devzone-argocd/contents/apps/devzone-mysql.yaml", "--jq", ".sha"}, exec.Result{})
	f.r.On("gh", nil, exec.Result{})
	read := exec.Result{Stderr: []byte("Error from server (NotFound): applications.argoproj.io \"devzone-mysql\" not found"), Code: 1}
	if found {
		read = exec.Result{Stdout: []byte(`{"spec":{"source":{"helm":{"releaseName":"` + releaseName + `"}}}}`)}
	}
	f.r.On("kubectl", []string{"--context", "devzone", "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-mysql", "-o", "json"}, read)
	f.r.On("kubectl", []string{"--context", "devzone", "-n", config.NamespaceArgoCD, "get", "application.argoproj.io", "devzone-mysql", "-o", "jsonpath={.spec.source.targetRevision}"},
		exec.Result{Stdout: []byte(revision + "\n")})
}

// noSecret programs a missing mysql-admin secret so install creates one.
func (f *fixture) noSecret() {
	f.on([]string{"get", "secret", "mysql-admin"}, exec.Result{Code: 1})
}

// rootReady programs the mysql-admin secret with the given root password.
func (f *fixture) rootReady(password string) {
	encoded := base64Encode(password)
	f.on([]string{"get", "secret", "mysql-admin"}, exec.Result{})
	f.on([]string{"get", "secret", "mysql-admin", "-o", "jsonpath={.data.password}"},
		exec.Result{Stdout: []byte(encoded)})
	dir := filepath.Join(f.root, ".devzone", "secrets", "mysql")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		f.t.Fatal(err)
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, "admin-password")), 0o755)
	if err := os.WriteFile(filepath.Join(dir, "admin-password"), []byte(password), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// base64Encode encodes a secret value as Kubernetes stores it.
func base64Encode(value string) string { return base64.StdEncoding.EncodeToString([]byte(value)) }

// assertCall fails when calls does not contain name with the exact arguments.
func assertCall(t *testing.T, calls []fake.Call, name string, args []string) {
	t.Helper()
	for _, call := range calls {
		if call.Name != name || strings.Join(call.Args, "\x00") != strings.Join(args, "\x00") {
			continue
		}
		return
	}
	t.Fatalf("missing call %s %v in %+v", name, args, calls)
}
