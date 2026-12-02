package command

import (
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/scripttest"
)

// TestGoParityWorkspaceStatusExtra ports the bats case where extra words after
// workspace status give the same output and status in both programs.
func TestGoParityWorkspaceStatusExtra(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.parite("workspace", "status", "extra")
}

// TestGoParityWorkspaceAlone ports the bats case where workspace alone shows
// its help, the same in the bash entry point and the Go binary.
func TestGoParityWorkspaceAlone(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.parite("workspace")
}

// TestGoParityWorkspaceServicesStatus ports the bats case listing the services
// with postgres and argocd installed: parity, status zero and both hints.
func TestGoParityWorkspaceServicesStatus(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeServices(t)
	f.parite("workspace", "services", "status")
	res := f.runGo("workspace", "services", "status")
	requireCode(t, res, 0)
	requireOutput(t, res,
		"devzone workspace services disable postgres",
		"devzone workspace services enable gitlab")
}

// TestGoParityWorkspaceServices ports the bats case showing the services with
// postgres and argocd installed: parity, status zero and both hints.
func TestGoParityWorkspaceServices(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeServices(t)
	f.parite("workspace", "services")
	res := f.runGo("workspace", "services")
	requireCode(t, res, 0)
	requireOutput(t, res,
		"devzone workspace services disable argocd",
		"devzone workspace services enable mysql")
}

// TestGoParityWorkspaceStop ports the bats case where workspace stop uninstalls
// the release with the same output and status in both programs.
func TestGoParityWorkspaceStop(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.parite("workspace", "stop")
	res := f.runGo("workspace", "stop")
	requireCode(t, res, 0)
	requireOutput(t, res, "uninstall devzone-workspace --namespace devzone-workspace")
}

// TestGoParityWorkspaceStopNoRelease ports the bats case where no helm release
// exists: the same error and status in both programs.
func TestGoParityWorkspaceStopNoRelease(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.set("FAKE_NO_RELEASE=yes")
	f.parite("workspace", "stop")
}

// TestGoParityWorkspaceStopClusterDown ports the bats case where the cluster
// does not answer: the same error and status in both programs.
func TestGoParityWorkspaceStopClusterDown(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.set("FAKE_KUBE_DOWN=yes")
	f.parite("workspace", "stop")
}

// TestGoParityWorkspaceStopExtra ports the bats case where extra words after
// workspace stop are ignored, with the same output and status.
func TestGoParityWorkspaceStopExtra(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.parite("workspace", "stop", "extra")
}

// TestGoParityWorkspaceStopCleansPortState ports the bats case where workspace
// stop removes the pid, the lock and the relay file in bash and in Go alike.
func TestGoParityWorkspaceStopCleansPortState(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	state := config.PortsState(f.tmp)
	seedParityStopState(t, state)
	scripttest.Bash(t, f.tmp, f.env(), "", f.cli, "workspace", "stop")
	requireParityStopState(t, state)
	seedParityStopState(t, state)
	requireCode(t, f.runGo("workspace", "stop"), 0)
	requireParityStopState(t, state)
}

// TestGoParityWorkspaceShellCurrentContext ports the bats case where shell uses
// the current context and the expected kubectl arguments in both programs.
func TestGoParityWorkspaceShellCurrentContext(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.parite("workspace", "shell")
	res := f.runGo("workspace", "shell")
	requireCode(t, res, 0)
	want := "kubectl exec -it devzone-workspace-0 --namespace devzone-workspace -c workspace -- bash"
	if got := parityWritten(res); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// TestGoParityWorkspaceShellDevzoneContext ports the bats case where a devzone
// context is declared and shell uses it, the same in both programs.
func TestGoParityWorkspaceShellDevzoneContext(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.set("FAKE_DEVZONE=yes")
	f.parite("workspace", "shell")
	res := f.runGo("workspace", "shell")
	requireCode(t, res, 0)
	want := "kubectl --context devzone exec -it devzone-workspace-0 --namespace devzone-workspace -c workspace -- bash"
	if got := parityWritten(res); got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

// TestGoParityWorkspaceShellStatus130 ports the bats case where kubectl exits
// 130: the same status is returned by the bash entry point and the Go binary.
func TestGoParityWorkspaceShellStatus130(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.set("FAKE_SHELL_STATUS=130")
	f.parite("workspace", "shell")
	requireCode(t, f.runGo("workspace", "shell"), 130)
}

// TestGoParityWorkspaceShellExtra ports the bats case where extra words after
// workspace shell are ignored, with the same output and status.
func TestGoParityWorkspaceShellExtra(t *testing.T) {
	f := newParityFixture(t)
	f.useFakeCluster(t)
	f.parite("workspace", "shell", "extra")
}
