package podcmd

import (
	"encoding/json"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// servicesPodKubectl is the fake kubectl of services-pod.bats: it only knows
// the context listing (empty) and fails every other call.
const servicesPodKubectl = `#!/usr/bin/env bash
echo "kubectl $*" >>"${DEVZONE_BATS_KUBECTL_LOG:?}"
case "$*" in
    "config get-contexts -o name") exit 0 ;;
esac
exit 1
`

// servicesPodGetent is the fake getent of services-pod.bats: a host resolves
// exactly when its name is listed in the DNS fixture file.
const servicesPodGetent = `#!/usr/bin/env bash
grep -qxF "${2:-}" "${DEVZONE_BATS_DNS:?}" 2>/dev/null
`

// servicesPod holds one case's disposable fixtures: the state file, the DNS
// list and the kubectl log on top of the shared bats base.
type servicesPod struct {
	*batsBase
	state      string
	dns        string
	kubectlLog string
}

// newServicesPod creates the isolated pod environment of services-pod.bats and
// writes the fake kubectl, getent and tools, so no cluster or network is used.
func newServicesPod(t *testing.T) *servicesPod {
	t.Helper()
	b := newBatsBase(t)
	sp := &servicesPod{
		batsBase:   b,
		state:      config.Modules(b.Root),
		dns:        filepath.Join(b.Tmp, "dns"),
		kubectlLog: filepath.Join(b.Tmp, "kubectl.log"),
	}
	b.set(
		"DEVZONE_STATE="+sp.state,
		"DEVZONE_WORKSPACE=kubernetes",
		"DEVZONE_INSTANCE=devzone",
		"DEVZONE_BATS_DNS="+sp.dns,
		"DEVZONE_BATS_KUBECTL_LOG="+sp.kubectlLog,
	)
	b.write(sp.dns, "")
	b.write(sp.kubectlLog, "")
	b.writeExec(filepath.Join(b.Bin, "kubectl"), servicesPodKubectl)
	b.writeExec(filepath.Join(b.Bin, "getent"), servicesPodGetent)
	for _, name := range []string{"npm", "gh", "kind", "helm"} {
		b.writeExec(filepath.Join(b.Bin, name), "#!/usr/bin/env bash\nexit 1\n")
	}
	return sp
}

// writeState writes the module state file of the case.
func (sp *servicesPod) writeState(t *testing.T, content string) {
	t.Helper()
	sp.write(sp.state, content)
}

// writeDNS writes the names the fake getent resolves, one per line.
func (sp *servicesPod) writeDNS(t *testing.T, names string) {
	t.Helper()
	sp.write(sp.dns, names)
}

// writeMarker creates a failure marker file for a module.
func (sp *servicesPod) writeMarker(t *testing.T, module string) {
	t.Helper()
	sp.write(sp.state+"-failed-"+module, module+"\n")
}

// stateHasLine reports whether the state file holds line as an exact line, as
// the bats "grep -qx" check did.
func (sp *servicesPod) stateHasLine(t *testing.T, line string) bool {
	t.Helper()
	for _, got := range strings.Split(sp.read(sp.state), "\n") {
		if got == line {
			return true
		}
	}
	return false
}

// markerExists reports whether the failure marker file of a module is present.
func (sp *servicesPod) markerExists(t *testing.T, module string) bool {
	t.Helper()
	return batsExists(sp.state + "-failed-" + module)
}

// kubectlLogHas reports whether the fake kubectl logged the fragment, as the
// bats "grep -q" check on kubectl.log did.
func (sp *servicesPod) kubectlLogHas(t *testing.T, fragment string) bool {
	t.Helper()
	return strings.Contains(sp.log(sp.kubectlLog), fragment)
}

// servicesPodModule is the JSON view of one module of "status --json", with
// nullable command and failed fields so null can be told from a value.
type servicesPodModule struct {
	Name    string  `json:"name"`
	State   string  `json:"state"`
	Command *string `json:"command"`
	Failed  *string `json:"failed"`
}

// servicesPodStatus is the parsed "status --json" document limited to modules.
type servicesPodStatus struct {
	Modules []servicesPodModule `json:"modules"`
}

// servicesPodParseJSON parses the standard output of "status --json" and fails
// the case when it is not a valid document.
func servicesPodParseJSON(t *testing.T, res scripttest.Result) servicesPodStatus {
	t.Helper()
	var status servicesPodStatus
	if err := json.Unmarshal([]byte(res.Stdout), &status); err != nil {
		t.Fatalf("status --json: %v\n%s", err, res.Output())
	}
	return status
}

// servicesPodModuleByName returns the module named name, failing the case when
// the JSON document does not carry it.
func (s servicesPodStatus) moduleByName(t *testing.T, name string) servicesPodModule {
	t.Helper()
	for _, module := range s.Modules {
		if module.Name == name {
			return module
		}
	}
	t.Fatalf("module %q absent from status --json", name)
	return servicesPodModule{}
}
