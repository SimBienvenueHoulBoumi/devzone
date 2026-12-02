package argocd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// chartAPIPath builds the GitHub contents path of a chart or of its manifest.
func chartAPIPath(repo, chart, tag string, manifest bool) string {
	path := "repos/" + repoSlug(repo) + "/contents/charts/" + chart
	if manifest {
		path += "/Chart.yaml"
	}
	return path + "?ref=" + tag
}

// chartAPIArgs builds the gh api arguments of one contents lookup.
func chartAPIArgs(repo, chart, tag string, manifest bool) []string {
	return []string{"api", chartAPIPath(repo, chart, tag, manifest), "--jq", ".type"}
}

// tagListing builds a git ls-remote output holding only stable tags.
func tagListing(tags ...string) []byte {
	var out strings.Builder
	for _, tag := range tags {
		fmt.Fprintf(&out, "0123456789abcdef0123456789abcdef01234567\trefs/tags/%s\n", tag)
	}
	return []byte(out.String())
}

// programChartAPI programs a fake that answers like the real contents API: a
// directory cannot be parsed by "--jq .type", while a file is either "file" or
// an HTTP 404. The failing directory answers stay programmed so that a
// regression querying the directory is visible in the recorded calls.
func programChartAPI(r *fake.Runner, repo, chart string, tags []string, present map[string]bool) {
	r.On("git", []string{"ls-remote", "--tags", "--refs", repo}, fexec.Result{Stdout: tagListing(tags...)})
	for _, tag := range tags {
		r.OnError("gh", chartAPIArgs(repo, chart, tag, false), fexec.Result{
			Stderr: []byte("error parsing JSON: expected an object but got: array\n"),
			Code:   1,
		}, nil)
		if present[tag] {
			r.On("gh", chartAPIArgs(repo, chart, tag, true), fexec.Result{Stdout: []byte("file\n")})
			continue
		}
		r.OnError("gh", chartAPIArgs(repo, chart, tag, true), fexec.Result{
			Stderr: []byte("gh: Not Found (HTTP 404)\n"),
			Code:   1,
		}, nil)
	}
}

// TestLatestChartRevisionUsesNewestTag checks that the newest stable tag
// carrying the chart is chosen.
func TestLatestChartRevisionUsesNewestTag(t *testing.T) {
	repo := "https://github.com/acme/devzone.git"
	chart := "devzone-workspace"
	r := fake.New()
	programChartAPI(r, repo, chart, []string{"v7.9.6", "v7.9.5"}, map[string]bool{
		"v7.9.6": true, "v7.9.5": true,
	})
	got, err := latestChartRevision(context.Background(), RevisionInputs{
		Runner: r, Repo: repo, Chart: chart,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "v7.9.6" {
		t.Fatalf("revision = %q, want v7.9.6", got)
	}
}

// TestLatestChartRevisionFallsBackToOneTagBefore checks that a chart missing
// from the newest published tag does not hide an older valid tag.
func TestLatestChartRevisionFallsBackToOneTagBefore(t *testing.T) {
	repo := "https://github.com/acme/devzone.git"
	chart := "devzone-workspace"
	r := fake.New()
	programChartAPI(r, repo, chart, []string{"v7.9.6", "v7.9.5"}, map[string]bool{
		"v7.9.5": true,
	})
	got, err := latestChartRevision(context.Background(), RevisionInputs{
		Runner: r, Repo: repo, Chart: chart,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != "v7.9.5" {
		t.Fatalf("revision = %q, want v7.9.5", got)
	}
}

// TestLatestChartRevisionReportsMissingChart checks the error of a chart that
// no stable tag contains.
func TestLatestChartRevisionReportsMissingChart(t *testing.T) {
	repo := "https://github.com/acme/devzone.git"
	chart := "devzone-n-existe-pas"
	r := fake.New()
	programChartAPI(r, repo, chart, []string{"v7.9.6", "v7.9.5"}, nil)
	_, err := latestChartRevision(context.Background(), RevisionInputs{
		Runner: r, Repo: repo, Chart: chart,
	})
	if err == nil {
		t.Fatal("missing chart was reported as a valid revision")
	}
	if !strings.Contains(err.Error(), "no published tag") || !strings.Contains(err.Error(), "charts/"+chart) {
		t.Fatalf("unexpected error: %v", err)
	}
}

// TestChartAtSeparatesMissingFromFailures checks that only an HTTP 404 means
// absence: every other gh failure is returned with its own output.
func TestChartAtSeparatesMissingFromFailures(t *testing.T) {
	repo := "https://github.com/acme/devzone.git"
	chart := "devzone-workspace"
	tag := "v7.9.5"
	for _, tc := range []struct {
		name      string
		response  fexec.Result
		runErr    error
		wantFound bool
		wantText  string
	}{
		{"file", fexec.Result{Stdout: []byte("file\n")}, nil, true, ""},
		{"gh Not Found (HTTP 404)", fexec.Result{Stderr: []byte("gh: Not Found (HTTP 404)\n"), Code: 1}, nil, false, ""},
		{"bare HTTP 404", fexec.Result{Stderr: []byte("HTTP 404\n"), Code: 1}, nil, false, ""},
		{"gh command not found", fexec.Result{Stderr: []byte("gh: command not found\n"), Code: 127}, nil, false, "gh: command not found"},
		{"gh executable missing", fexec.Result{Stderr: []byte("exec: \"gh\": executable file not found in $PATH\n"), Code: 1}, nil, false, "executable file not found in $PATH"},
		{"bad credentials", fexec.Result{Stderr: []byte("gh: Bad credentials (HTTP 401)\n"), Code: 1}, nil, false, "Bad credentials"},
		{"array error", fexec.Result{Stderr: []byte("expected an object but got: array\n"), Code: 1}, nil, false, "expected an object but got: array"},
		{"rate limit", fexec.Result{Stderr: []byte("gh: API rate limit exceeded\n"), Code: 1}, nil, false, "API rate limit exceeded"},
		{"network error", fexec.Result{}, errors.New("dial tcp: network is unreachable"), false, "network is unreachable"},
		{"unexpected output", fexec.Result{Stdout: []byte("dir\n")}, nil, false, "dir"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := fake.New()
			r.OnError("gh", chartAPIArgs(repo, chart, tag, true), tc.response, tc.runErr)
			found, err := chartAt(context.Background(), r, repo, chart, tag)
			if found != tc.wantFound {
				t.Fatalf("chartAt found = %t, want %t (err: %v)", found, tc.wantFound, err)
			}
			if tc.wantText == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantText) {
				t.Fatalf("error %v does not carry %q", err, tc.wantText)
			}
			if !strings.Contains(err.Error(), "DEVZONE_ARGOCD_REVISION=<tag>") {
				t.Fatalf("error %v lost the revision hint", err)
			}
		})
	}
}

// TestLatestChartRevisionPropagatesRateLimit checks that an API failure on the
// newest tag is not turned into a silent "no tag contains this chart".
func TestLatestChartRevisionPropagatesRateLimit(t *testing.T) {
	repo := "https://github.com/acme/devzone.git"
	chart := "devzone-workspace"
	r := fake.New()
	programChartAPI(r, repo, chart, []string{"v7.9.6", "v7.9.5"}, map[string]bool{"v7.9.5": true})
	r.OnError("gh", chartAPIArgs(repo, chart, "v7.9.6", true), fexec.Result{
		Stderr: []byte("gh: API rate limit exceeded for this token\n"),
		Code:   1,
	}, nil)
	_, err := latestChartRevision(context.Background(), RevisionInputs{
		Runner: r, Repo: repo, Chart: chart,
	})
	if err == nil {
		t.Fatal("rate limit was reported as a missing chart")
	}
	if !strings.Contains(err.Error(), "API rate limit exceeded") {
		t.Fatalf("error %v lost the gh output", err)
	}
}

// TestChartAtNeverQueriesTheDirectory checks that the lookup targets the
// Chart.yaml file, never the directory whose list breaks "--jq .type".
func TestChartAtNeverQueriesTheDirectory(t *testing.T) {
	repo := "https://github.com/acme/devzone.git"
	chart := "devzone-workspace"
	tag := "v7.9.5"
	r := fake.New()
	programChartAPI(r, repo, chart, []string{tag}, map[string]bool{tag: true})
	found, err := chartAt(context.Background(), r, repo, chart, tag)
	ghCalls := 0
	for _, call := range r.Calls() {
		if call.Name != "gh" {
			continue
		}
		ghCalls++
		if len(call.Args) < 2 {
			t.Fatalf("short gh call: %v", call.Args)
		}
		if strings.Contains(call.Args[1], "contents/charts/"+chart+"?ref=") {
			t.Fatalf("directory queried with .type: %v", call.Args)
		}
	}
	if ghCalls == 0 {
		t.Fatal("no gh api call was recorded")
	}
	if err != nil || !found {
		t.Fatalf("chartAt = %t, %v; want true, nil", found, err)
	}
}
