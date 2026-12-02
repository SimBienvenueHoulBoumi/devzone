package podcmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/testkit"
)

// batsPodOnce guards the single build of the pod binary shared by every ported case.
var batsPodOnce sync.Once

// batsPodPath is the pod binary built once for the launcher integration tests.
var batsPodPath string

// batsPodErr keeps the build failure so a case can skip instead of hanging.
var batsPodErr error

// batsPodBinary builds ./cmd/devzone-pod once and returns its path, like the
// devzone_pod_pret helper of the bats setup; it skips when Go is unavailable.
func batsPodBinary(t *testing.T) string {
	t.Helper()
	root := scripttest.Root(t)
	batsPodOnce.Do(func() {
		if _, err := exec.LookPath("go"); err != nil {
			batsPodErr = err
			return
		}
		dir, err := os.MkdirTemp("", "devzone-bats-pod-")
		if err != nil {
			batsPodErr = err
			return
		}
		out := filepath.Join(dir, "devzone-pod")
		cmd := exec.Command("go", "build", "-o", out, "./cmd/devzone-pod")
		cmd.Dir = root
		if combined, err := cmd.CombinedOutput(); err != nil {
			batsPodErr = fmt.Errorf("go build: %v: %s", err, combined)
			return
		}
		batsPodPath = out
	})
	if batsPodErr != nil {
		t.Skipf("pod binary unavailable: %v", batsPodErr)
	}
	return batsPodPath
}

// batsDrop lists inherited variables that would otherwise leak a real instance
// into the temporary HOME of a case.
var batsDrop = []string{
	"DEVZONE_STATE", "DEVZONE_WORKSPACE", "DEVZONE_INSTANCE", "DEVZONE_SERVICES_ADMIN",
	"DEVZONE_INTERACTIVE", "DEVZONE_NO_GO", "DEVZONE_FROM_GO", "DEVZONE_CLUSTER_REMOTE",
	"DEVZONE_KUBE_HOST", "DEVZONE_DEVCONTAINER_DIR", "DEVZONE_PACKAGES_MARKER",
	"KUBECONFIG", "GLAB_LOG", "GLAB_HOSTS", "GLAB_CURL_LOG", "GLAB_SOMME_LOCALE",
	"GLAB_SOMME_FAUX", "FAUX_GLAB_KO", "FAUX_CURL_KO", "NPM_LOG", "NPM_INSTALLEES",
	"NPM_BIN", "NPM_ECHEC", "NPM_IA_ECHECS", "NPM_IA_SANS_BINAIRE", "NPM_DUREE",
	"NPM_VIEW_DUREE", "NPM_VIEW_CODE", "NPM_PUBLIEE", "GH_ETAT", "KUBE_CONTEXTS_FILE",
	"KUBE_MARKED_FILE", "KUBE_DELETE_LOG", "FAKE_TMP", "DEVZONE_OLLAMA_URL",
	"DEVZONE_OLLAMA_REGISTRY",
}

// batsBase holds the disposable folders and the overridden environment of one
// case: a temporary HOME, a fake devzone root and a fake tools folder.
type batsBase struct {
	t        *testing.T
	Tmp      string
	Home     string
	Root     string
	Bin      string
	Launcher string
	vars     map[string]string
}

// newBatsBase creates the hermetic folders and environment shared by the bats
// cases: the real launcher runs with the pod binary built outside the image.
func newBatsBase(t *testing.T) *batsBase {
	t.Helper()
	tmp := t.TempDir()
	home := filepath.Join(tmp, "home")
	root := filepath.Join(tmp, "racine")
	bin := filepath.Join(tmp, "bin")
	scripttest.MakeDir(t, home)
	scripttest.MakeDir(t, filepath.Join(root, "workspace"))
	scripttest.MakeDir(t, bin)
	repo := filepath.Join(scripttest.Root(t), "..", "..")
	launcher := filepath.Join(repo, ".devcontainer", "devzone")
	path := bin + string(os.PathListSeparator) + filepath.Join(repo, ".devcontainer") +
		string(os.PathListSeparator) + os.Getenv("PATH")
	b := &batsBase{t: t, Tmp: tmp, Home: home, Root: root, Bin: bin, Launcher: launcher}
	b.vars = map[string]string{
		"HOME":                    home,
		"PATH":                    path,
		"DEVZONE_ROOT":            root,
		"DEVZONE_HOST_BIN":        batsPodBinary(t),
		"DEVZONE_POD_SCRIPT":      launcher,
		"GIT_CONFIG_NOSYSTEM":     "1",
		"GIT_CONFIG_GLOBAL":       filepath.Join(home, ".gitconfig"),
		"KUBECONFIG":              filepath.Join(tmp, "kubeconfig"),
		"DEVZONE_KUBE_HOST":       filepath.Join(tmp, "hote.config"),
		"DEVZONE_OLLAMA_URL":      "http://127.0.0.1:1",
		"DEVZONE_OLLAMA_REGISTRY": "http://127.0.0.1:1",
	}
	return b
}

// set adds or replaces environment entries for the following runs.
func (b *batsBase) set(pairs ...string) {
	for _, pair := range pairs {
		key, value, _ := strings.Cut(pair, "=")
		b.vars[key] = value
	}
}

// env builds the process environment: inherited values are filtered before the
// case overrides are appended, so no duplicate variable reaches the launcher.
func (b *batsBase) env() []string {
	keys := make([]string, 0, len(b.vars))
	for key := range b.vars {
		keys = append(keys, key)
	}
	base := testkit.FilterEnv(os.Environ(), append(append([]string{}, batsDrop...), keys...)...)
	out := make([]string, 0, len(base)+len(b.vars))
	out = append(out, base...)
	for _, key := range keys {
		out = append(out, key+"="+b.vars[key])
	}
	return out
}

// run starts the real launcher in the case folder with its arguments.
func (b *batsBase) run(args ...string) scripttest.Result {
	return b.runIn(b.Tmp, args...)
}

// runIn starts the real launcher in dir, as a bats "run bash $DEVZONE" does.
func (b *batsBase) runIn(dir string, args ...string) scripttest.Result {
	b.t.Helper()
	argv := append([]string{b.Launcher}, args...)
	return scripttest.Run(b.t, dir, b.env(), "", "bash", argv...)
}

// write creates a file under the temporary folders and returns its path.
func (b *batsBase) write(path, content string) string {
	b.t.Helper()
	return scripttest.Write(b.t, path, content)
}

// writeExec creates an executable file under the temporary folders.
func (b *batsBase) writeExec(path, content string) string {
	b.t.Helper()
	return scripttest.WriteExec(b.t, path, content)
}

// read returns a file's content, failing the case when it cannot be read.
func (b *batsBase) read(path string) string {
	b.t.Helper()
	return scripttest.Read(b.t, path)
}

// log returns a file's content, or an empty string when the file is absent.
func (b *batsBase) log(path string) string {
	b.t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

// batsCode fails the case unless the result has the expected exit code.
func batsCode(t *testing.T, res scripttest.Result, want int) {
	t.Helper()
	if res.Code != want {
		t.Fatalf("code = %d, want %d; output:\n%s", res.Code, want, res.Output())
	}
}

// batsContains fails the case unless the output holds every fragment.
func batsContains(t *testing.T, res scripttest.Result, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(res.Output(), fragment) {
			t.Fatalf("output misses %q:\n%s", fragment, res.Output())
		}
	}
}

// batsNotContains fails the case when the output holds a forbidden fragment.
func batsNotContains(t *testing.T, res scripttest.Result, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if strings.Contains(res.Output(), fragment) {
			t.Fatalf("output holds %q:\n%s", fragment, res.Output())
		}
	}
}

// batsExists reports whether path exists, file or folder.
func batsExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// batsRemove deletes a path, ignoring an already absent one.
func batsRemove(t *testing.T, path string) {
	t.Helper()
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
}
