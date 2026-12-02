package command

import (
	"bytes"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/cli"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// ctxWith builds a command context with a fake runner and captured output.
func ctxWith(args []string, runner *fake.Runner) (*cli.Context, *bytes.Buffer, *bytes.Buffer) {
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	return &cli.Context{Args: args, Out: out, Err: errOut, Stdin: strings.NewReader(""), Runner: runner}, out, errOut
}

// readyKube programs a reachable devzone cluster.
func readyKube(r *fake.Runner) {
	r.On("kubectl", []string{"config", "get-contexts", "-o", "name"}, exec.Result{Stdout: []byte("devzone\n")})
	r.On("kubectl", []string{"cluster-info", "--request-timeout=5s", "--context", "devzone"}, exec.Result{})
}

// TestCreateWorkstationUsage checks a missing folder name is a usage error.
func TestCreateWorkstationUsage(t *testing.T) {
	ctx, _, errOut := ctxWith(nil, fake.New())
	if code := createWorkstationCommandWith(ctx, programLookPath("kubectl", "helm")); code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errOut.String(), "usage") {
		t.Fatalf("stderr %q", errOut.String())
	}
}

// TestCreateWorkstationUnknownOption checks unknown options are refused, e.g.
// --docker, nothing is created.
func TestCreateWorkstationUnknownOption(t *testing.T) {
	dir := t.TempDir()
	_ = config.EnsureDirs(dir)
	target := filepath.Join(dir, "mon")
	ctx, _, errOut := ctxWith([]string{target, "--docker"}, fake.New())
	if code := createWorkstationCommandWith(ctx, programLookPath("kubectl", "helm")); code != 1 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errOut.String(), "unknown option: --docker") {
		t.Fatalf("stderr %q", errOut.String())
	}
	if _, err := os.Stat(target); err == nil {
		t.Fatal("target created")
	}
}

// TestCreateWorkstationGitopsNeedsValue checks a trailing --gitops is refused.
func TestCreateWorkstationGitopsNeedsValue(t *testing.T) {
	ctx, _, errOut := ctxWith([]string{filepath.Join(t.TempDir(), "mon"), "--gitops"}, fake.New())
	if code := createWorkstationCommandWith(ctx, programLookPath("kubectl", "helm")); code != 1 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errOut.String(), "--gitops expects a value") {
		t.Fatalf("stderr %q", errOut.String())
	}
}

// TestCreateWorkstationNoTerminalNotice checks that without a terminal and
// without --gitops, the command prints the notice of the shell script, which
// names --gitops, then creates the devzone with repo = none (exit 0).
func TestCreateWorkstationNoTerminalNotice(t *testing.T) {
	t.Setenv("DEVZONE_NO_START", "1")
	t.Setenv("DEVZONE_TERMINAL", "")
	pkg := t.TempDir()
	_ = config.EnsureDirs(pkg)
	for _, d := range []string{".devcontainer", "core/lib/manage/scripts", "core/charts/devzone-workspace"} {
		if err := os.MkdirAll(filepath.Join(pkg, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"core/lib/manage/scripts/uninstall.sh":     "#!/usr/bin/env bash\n",
		"core/charts/devzone-workspace/Chart.yaml": "name: devzone-workspace\n",
		"core/package.json":                        `{"version":"1.2.3"}`,
		"Makefile":                                 "all:\n",
		".gitattributes":                           "*\n",
		"README.md":                                "#\n",
		"LICENSE":                                  "l\n",
		"package.json":                             `{"version":"1.2.3"}`,
	}
	for name, body := range files {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, filepath.FromSlash(name))), 0o755)
		if err := os.WriteFile(filepath.Join(pkg, filepath.FromSlash(name)), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("DEVZONE_PAQUET", pkg)
	target := filepath.Join(t.TempDir(), "mon")
	runner := fake.New()
	readyKube(runner)
	ctx, out, errOut := ctxWith([]string{target, "--kubernetes"}, runner)
	if code := createWorkstationCommandWith(ctx, programLookPath("kubectl", "helm")); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, errOut.String())
	}
	want := "⚠ no GitOps repository for Argo CD: pass --gitops <github|none|https://github.com/<login>/<name>.git> to create a devzone without a terminal; using none\n"
	if !strings.Contains(errOut.String(), want) {
		t.Fatalf("stderr %q; want %q", errOut.String(), want)
	}
	if !strings.Contains(out.String(), "✔ Kubernetes ready (devzone): workspace in the cluster") {
		t.Fatalf("stdout %q", out.String())
	}
	conf, _ := os.ReadFile(config.ArgoCDConf(target))
	if !strings.Contains(string(conf), "repo = none") {
		t.Fatalf(".devzone/config/argocd.conf %q", conf)
	}
}

// TestCreateWorkstationCreates checks the Go command creates the folder in
// kubernetes mode against a ready cluster, silently when nothing fails.
func TestCreateWorkstationCreates(t *testing.T) {
	t.Setenv("DEVZONE_NO_START", "1")
	pkg := t.TempDir()
	_ = config.EnsureDirs(pkg)
	for _, d := range []string{".devcontainer", "core/lib/manage/scripts", "core/charts/devzone-workspace"} {
		if err := os.MkdirAll(filepath.Join(pkg, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, "core", "lib", "manage", "scripts", "uninstall.sh")), 0o755)
	if err := os.WriteFile(filepath.Join(pkg, "core", "lib", "manage", "scripts", "uninstall.sh"), []byte("#!/usr/bin/env bash\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"Makefile": "all:\n", ".gitattributes": "*\n", "README.md": "#\n", "LICENSE": "l\n"} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, name)), 0o755)
		if err := os.WriteFile(filepath.Join(pkg, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, "core", "package.json")), 0o755)
	if err := os.WriteFile(filepath.Join(pkg, "core", "package.json"), []byte(`{"version":"1.2.3"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEVZONE_PAQUET", pkg)
	dir := t.TempDir()
	_ = config.EnsureDirs(dir)
	target := filepath.Join(dir, "mon")
	runner := fake.New()
	readyKube(runner)
	ctx, out, errOut := ctxWith([]string{target, "--kubernetes", "--gitops", "none"}, runner)
	if code := createWorkstationCommandWith(ctx, programLookPath("kubectl", "helm")); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "devzone 1.2.3 created in") {
		t.Fatalf("stdout %q", out.String())
	}
	modules, _ := os.ReadFile(config.Modules(target))
	if string(modules) != "workspace=kubernetes\n" {
		t.Fatalf(".devzone/config/modules %q", modules)
	}
}

// TestCreateWorkstationDevNullStdinNoPrompt checks that the null device as
// standard input (what bats and cron give) is not a terminal: no GitOps prompt,
// the notice naming --gitops, and repo = none.
func TestCreateWorkstationDevNullStdinNoPrompt(t *testing.T) {
	t.Setenv("DEVZONE_NO_START", "1")
	t.Setenv("DEVZONE_TERMINAL", "")
	pkg := t.TempDir()
	_ = config.EnsureDirs(pkg)
	for _, d := range []string{".devcontainer", "core/lib/manage/scripts", "core/charts/devzone-workspace"} {
		if err := os.MkdirAll(filepath.Join(pkg, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{
		"core/lib/manage/scripts/uninstall.sh":     "#!/usr/bin/env bash\n",
		"core/charts/devzone-workspace/Chart.yaml": "name: devzone-workspace\n",
		"core/package.json":                        `{"version":"1.2.3"}`,
		"Makefile":                                 "all:\n",
		".gitattributes":                           "*\n",
		"README.md":                                "#\n",
		"LICENSE":                                  "l\n",
		"package.json":                             `{"version":"1.2.3"}`,
	} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(pkg, filepath.FromSlash(name))), 0o755)
		if err := os.WriteFile(filepath.Join(pkg, filepath.FromSlash(name)), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("DEVZONE_PAQUET", pkg)
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	target := filepath.Join(t.TempDir(), "mon")
	runner := fake.New()
	readyKube(runner)
	ctx, _, errOut := ctxWith([]string{target, "--kubernetes"}, runner)
	ctx.Stdin = null
	if code := createWorkstationCommandWith(ctx, programLookPath("kubectl", "helm")); code != 0 {
		t.Fatalf("code=%d stderr=%s", code, errOut.String())
	}
	if strings.Contains(errOut.String(), "GitOps repository for Argo CD?") {
		t.Fatalf("prompt on /dev/null:\n%s", errOut.String())
	}
	if !strings.Contains(errOut.String(), "no GitOps repository for Argo CD: pass --gitops") {
		t.Fatalf("stderr %q", errOut.String())
	}
	conf, _ := os.ReadFile(config.ArgoCDConf(target))
	if !strings.Contains(string(conf), "repo = none") {
		t.Fatalf(".devzone/config/argocd.conf %q", conf)
	}
}
