//go:build !windows

package argocd

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	fexec "github.com/SimBienvenueHoulBoumi/devzone/internal/framework/exec"
)

// errorText returns the text of an error, or an empty string for no error.
func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// requireLiveGitHub skips the live test when gh is missing or not logged in.
func requireLiveGitHub(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("gh"); err != nil {
		t.Skip("gh is not in PATH: " + err.Error())
	}
	res, err := (fexec.ExecRunner{}).Run(context.Background(), "gh", []string{"auth", "status"}, fexec.Opts{})
	if err != nil || res.Code != 0 {
		output := strings.TrimSpace(string(res.Stdout) + string(res.Stderr) + errorText(err))
		t.Skip("gh auth status failed: " + output)
	}
}

// skipOnTransientGitHubFailure skips only infrastructure failures so that an
// outage cannot make the suite unstable; real chart errors still fail.
func skipOnTransientGitHubFailure(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		return
	}
	text := strings.ToLower(err.Error())
	for _, marker := range []string{
		"rate limit", "network", "timeout", "connection", "dial tcp",
		"no such host", "http 500", "http 502", "http 503", "http 504",
	} {
		if strings.Contains(text, marker) {
			t.Skip("GitHub API unavailable: " + err.Error())
		}
	}
}

// TestChartAtAgainstGitHubAPI checks the real shape of the contents API with
// the real runner, on a public repository and a published tag.
func TestChartAtAgainstGitHubAPI(t *testing.T) {
	requireLiveGitHub(t)
	runner := fexec.ExecRunner{}
	for _, tc := range []struct {
		chart string
		want  bool
	}{
		{"devzone-postgres", true},
		{"devzone-workspace", true},
		{"devzone-n-existe-pas", false},
	} {
		t.Run(tc.chart, func(t *testing.T) {
			found, err := chartAt(context.Background(), runner, defaultRepo, tc.chart, "v7.9.5")
			skipOnTransientGitHubFailure(t, err)
			if err != nil {
				t.Fatal(err)
			}
			if found != tc.want {
				t.Fatalf("chartAt(%s) = %t, want %t", tc.chart, found, tc.want)
			}
		})
	}
}
