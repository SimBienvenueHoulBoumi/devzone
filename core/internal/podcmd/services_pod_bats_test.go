package podcmd

import (
	"testing"
)

// TestServicesPodStatusGitlabResolved ports the first services-pod.bats case:
// an enabled gitlab found by the cluster DNS is active, and a stale failure
// marker is never read in the pod.
func TestServicesPodStatusGitlabResolved(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "gitlab=on\n")
	sp.writeDNS(t, "gitlab-webservice-default.devzone-gitlab.svc\n")
	sp.writeMarker(t, "gitlab")

	res := sp.run()
	batsCode(t, res, 0)
	batsContains(t, res, "✔ module gitlab", "active:", "gitlab-webservice-default.devzone-gitlab.svc")
	batsNotContains(t, res, "✖ module")
	if sp.kubectlLogHas(t, "get namespace") {
		t.Fatalf("kubectl was asked for a namespace:\n%s", sp.log(sp.kubectlLog))
	}
}

// TestServicesPodStatusGitlabAbsent ports the second case: an enabled gitlab
// absent from the cluster warns and names the workstation command only.
func TestServicesPodStatusGitlabAbsent(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "gitlab=on\n")
	sp.writeDNS(t, "")

	res := sp.run()
	batsCode(t, res, 0)
	batsContains(t, res, "⚠ module gitlab", "not in the cluster", "devzone workspace services enable gitlab")
	batsNotContains(t, res, "✖ module")
}

// TestServicesPodStatusOptionalServices ports the third case: postgres and
// argocd off are optional and advertise the workstation command.
func TestServicesPodStatusOptionalServices(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "gitlab=off\npostgres=off\nargocd=off\n")
	sp.writeDNS(t, "")

	res := sp.run()
	batsCode(t, res, 0)
	batsContains(t, res, "○ module postgres", "devzone workspace services enable postgres")
	batsContains(t, res, "○ module argocd", "devzone workspace services enable argocd")
	batsNotContains(t, res, "devzone enable postgres")
}

// TestServicesPodStatusPostgresPresent ports the fourth case: an off postgres
// still present in the cluster is reported active by its DNS name.
func TestServicesPodStatusPostgresPresent(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "postgres=off\n")
	sp.writeDNS(t, "postgres.devzone-postgres.svc\n")

	res := sp.run()
	batsCode(t, res, 0)
	batsContains(t, res, "✔ module postgres", "active:", "postgres.devzone-postgres.svc")
}

// TestServicesPodStatusJSON ports the fifth case: the JSON module states come
// from the DNS, the absent service carries the workstation command, failure is
// null.
func TestServicesPodStatusJSON(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "gitlab=on\npostgres=on\n")
	sp.writeDNS(t, "postgres.devzone-postgres.svc\n")

	res := sp.run("status", "--json")
	batsCode(t, res, 0)
	status := servicesPodParseJSON(t, res)

	postgres := status.moduleByName(t, "postgres")
	if postgres.State != "active: postgres.devzone-postgres.svc" {
		t.Fatalf("postgres state = %q", postgres.State)
	}
	gitlab := status.moduleByName(t, "gitlab")
	if gitlab.State != "not in the cluster" {
		t.Fatalf("gitlab state = %q", gitlab.State)
	}
	if gitlab.Command == nil || *gitlab.Command != "devzone workspace services enable gitlab" {
		t.Fatalf("gitlab command = %v", gitlab.Command)
	}
	if gitlab.Failed != nil {
		t.Fatalf("gitlab failed = %q, want null", *gitlab.Failed)
	}
}

// TestServicesPodApplyInstallsNothing ports the sixth case: apply installs no
// service, clears the failure markers and asks no namespace from kubectl.
func TestServicesPodApplyInstallsNothing(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "gitlab=on\npostgres=on\nargocd=on\n")
	sp.writeMarker(t, "gitlab")
	sp.writeMarker(t, "argocd")

	res := sp.run("apply")
	batsCode(t, res, 0)
	batsContains(t, res,
		"gitlab is installed from the workstation (devzone workspace services enable gitlab)",
		"postgres is installed from the workstation",
		"argocd is installed from the workstation",
	)
	batsNotContains(t, res, "activation via installer")
	if sp.markerExists(t, "gitlab") {
		t.Fatalf("gitlab failure marker kept")
	}
	if sp.markerExists(t, "argocd") {
		t.Fatalf("argocd failure marker kept")
	}
	if sp.kubectlLogHas(t, "get namespace") {
		t.Fatalf("kubectl was asked for a namespace:\n%s", sp.log(sp.kubectlLog))
	}
}

// TestServicesPodEnableRefused ports the seventh case: enabling gitlab in the
// pod is refused with the workstation command and leaves the state untouched.
func TestServicesPodEnableRefused(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "gitlab=off\n")

	res := sp.run("enable", "gitlab")
	batsCode(t, res, 2)
	batsContains(t, res, "devzone workspace services enable gitlab")
	if !sp.stateHasLine(t, "gitlab=off") {
		t.Fatalf("state = %q", sp.read(sp.state))
	}
	if sp.markerExists(t, "gitlab") {
		t.Fatalf("gitlab failure marker written")
	}
}

// TestServicesPodDisableRefused ports the eighth case: disabling postgres in
// the pod is refused with the workstation command and keeps the state.
func TestServicesPodDisableRefused(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "postgres=on\n")

	res := sp.run("disable", "postgres", "--yes")
	batsCode(t, res, 2)
	batsContains(t, res, "devzone workspace services disable postgres")
	if !sp.stateHasLine(t, "postgres=on") {
		t.Fatalf("state = %q", sp.read(sp.state))
	}
}

// TestServicesPodAdminReachesInstaller ports the ninth case: with the services
// administrator flag the pod reaches the installer, which refuses the unknown
// cluster instead of printing the workstation refusal.
func TestServicesPodAdminReachesInstaller(t *testing.T) {
	sp := newServicesPod(t)
	sp.writeState(t, "postgres=off\n")
	sp.set("DEVZONE_SERVICES_ADMIN=1")

	res := sp.run("enable", "postgres", "--context", "nulle-part")
	batsNotContains(t, res, "devzone workspace services enable")
	batsContains(t, res, "unknown or unreachable cluster")
}
