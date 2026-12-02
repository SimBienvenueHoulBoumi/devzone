package argocd

import (
	"strings"
	"testing"

	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// declareRepo is the GitOps repository whose tags are listed by the fake git.
const declareRepo = "https://github.com/acme/devzone.git"

// declareTags is a multi-tag `git ls-remote --tags --refs` output mixing
// stable versions, a preview and a non-version tag.
const declareTags = "sha-a\trefs/tags/v1.0.0\n" +
	"sha-b\trefs/tags/v1.1.0\n" +
	"sha-c\trefs/tags/v1.2.0\n" +
	"sha-d\trefs/tags/v1.3.0\n" +
	"sha-e\trefs/tags/v2.0.0\n" +
	"sha-f\trefs/tags/v9.9.9-preview\n" +
	"sha-g\trefs/tags/not-a-version\n"

// declareFixture prepares a module with a fake runner, no package version, no
// kept revision, no network, and an installed service chart, so the revision
// resolution always reaches `git ls-remote --tags --refs`.
func declareFixture(t *testing.T, svc, chart string) *modFixture {
	t.Helper()
	f := newModFixture(t)
	f.r.On("kubectl", nil, fexec.Result{})
	t.Setenv("DEVZONE_ARGOCD_REVISION", "")
	t.Setenv("DEVZONE_ARGOCD_CONF", "")
	t.Setenv("DEVZONE_REPO_URL", declareRepo)
	writeChart(t, f.root, svc, chart)
	f.r.On("git", []string{"ls-remote", "--tags", "--refs", declareRepo}, fexec.Result{Stdout: []byte(declareTags)})
	return f
}

// allowChartAt registers a `gh api` answer for the chart manifest at one tag: a
// "file" answer when found, an HTTP 404 otherwise.
func allowChartAt(f *modFixture, chart, tag string, found bool) {
	path := "repos/acme/devzone/contents/charts/" + chart + "/Chart.yaml?ref=" + tag
	if found {
		f.r.On("gh", []string{"api", path, "--jq", ".type"}, fexec.Result{Stdout: []byte("file\n"), Code: 0})
		return
	}
	f.r.On("gh", []string{"api", path, "--jq", ".type"}, fexec.Result{
		Stderr: []byte("gh: Not Found (HTTP 404)\n"),
		Code:   1,
	})
}

// appliedManifest returns the stdin of the kubectl apply -f - call carrying
// the Application manifest.
func appliedManifest(t *testing.T, f *modFixture) string {
	t.Helper()
	for _, call := range f.r.Calls() {
		n := len(call.Args)
		if call.Name != "kubectl" || n < 3 || call.Args[n-3] != "apply" || call.Args[n-2] != "-f" || call.Args[n-1] != "-" {
			continue
		}
		body := stdinOf(t, call)
		if strings.Contains(body, "kind: Application") {
			return body
		}
	}
	t.Fatalf("no Application applied: %v", f.r.Calls())
	return ""
}

// TestServicesDeclarationPostgresResolvesLatestTagContainingChart checks that
// declaring postgres lists several tags, finds charts/devzone-postgres only in
// recent tags and declares the most recent tag containing it.
func TestServicesDeclarationPostgresResolvesLatestTagContainingChart(t *testing.T) {
	f := declareFixture(t, "postgres", "devzone-postgres")
	// The chart is absent in the newest stable tag and in old tags, present in
	// recent ones: the newest containing tag wins.
	allowChartAt(f, "devzone-postgres", "v2.0.0", false)
	allowChartAt(f, "devzone-postgres", "v1.3.0", true)
	if code := newFixtureModule(t, f).servicesApplicationApply("postgres"); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	manifest := appliedManifest(t, f)
	if !strings.Contains(manifest, "targetRevision: v1.3.0") {
		t.Fatalf("postgres not pinned to the newest tag containing charts/devzone-postgres:\n%s", manifest)
	}
	if !strings.Contains(manifest, "path: charts/devzone-postgres") {
		t.Fatalf("postgres chart path missing:\n%s", manifest)
	}
	if strings.Contains(manifest, "targetRevision: v2.0.0") || strings.Contains(manifest, "charts/devzone\n") {
		t.Fatalf("wrong chart or revision:\n%s", manifest)
	}
}

// TestServicesDeclarationMysqlResolvesLatestTagContainingChart checks the same
// resolution for mysql with charts/devzone-mysql.
func TestServicesDeclarationMysqlResolvesLatestTagContainingChart(t *testing.T) {
	f := declareFixture(t, "mysql", "devzone-mysql")
	allowChartAt(f, "devzone-mysql", "v2.0.0", true)
	if code := newFixtureModule(t, f).servicesApplicationApply("mysql"); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, f.out.String(), f.err.String())
	}
	manifest := appliedManifest(t, f)
	if !strings.Contains(manifest, "targetRevision: v2.0.0") {
		t.Fatalf("mysql not pinned to the newest tag containing charts/devzone-mysql:\n%s", manifest)
	}
	if !strings.Contains(manifest, "path: charts/devzone-mysql") {
		t.Fatalf("mysql chart path missing:\n%s", manifest)
	}
}

// TestServicesDeclarationUnknownService checks that an unknown service is a
// clear error, never a fallback to a default chart name, and that no revision
// lookup is attempted for it.
func TestServicesDeclarationUnknownService(t *testing.T) {
	f := newModFixture(t)
	f.r.On("kubectl", nil, fexec.Result{})
	t.Setenv("DEVZONE_ARGOCD_REVISION", "")
	t.Setenv("DEVZONE_REPO_URL", declareRepo)
	m := newFixtureModule(t, f)
	if _, err := m.argocdRevision("nope"); err == nil || !strings.Contains(err.Error(), "no chart declared for service nope") {
		t.Fatalf("err=%v, want a clear no chart declared for service nope", err)
	}
	if _, err := ChartForService("nope"); err == nil || !strings.Contains(err.Error(), "no chart declared for service nope") {
		t.Fatalf("err=%v, want a clear no chart declared for service nope", err)
	}
	if strings.Contains(f.err.String(), "charts/devzone\n") {
		t.Fatalf("fell back to a default chart: %q", f.err.String())
	}
}

// TestServicesApplicationApplyUnknownService checks that declaring an unknown
// service fails without applying anything.
func TestServicesApplicationApplyUnknownService(t *testing.T) {
	f := newModFixture(t)
	f.r.On("kubectl", nil, fexec.Result{})
	t.Setenv("DEVZONE_ARGOCD_REVISION", "")
	code := newFixtureModule(t, f).servicesApplicationApply("nope")
	if code == 0 {
		t.Fatalf("unknown service applied, out=%q", f.out.String())
	}
	if !strings.Contains(f.err.String(), "no chart declared for service nope") {
		t.Fatalf("err=%q, want no chart declared for service nope", f.err.String())
	}
	for _, call := range f.r.Calls() {
		if call.Name == "kubectl" && len(call.Args) == 3 && call.Args[0] == "apply" {
			t.Fatalf("applied for unknown service: %v", call)
		}
	}
}
