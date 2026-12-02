package checks

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// chemins is the regex of paths that trigger the CI container tests.
// It mirrors the CHEMINS variable of ci-container.sh.
var chemins = regexp.MustCompile(`^(\.devcontainer/|core/(manage/(devzone|scripts|test)|cmd/|internal/|package\.json$|go\.(mod|sum)$)|Makefile$|\.gitattributes$|\.github/workflows/fonctionnel\.yml$)`)

// ATester returns true when any line of r matches a CI-triggering path.
func ATester(r io.Reader) (bool, error) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		if chemins.MatchString(sc.Text()) {
			return true, nil
		}
	}
	return false, sc.Err()
}

// jobOK prints the result of one CI job and returns whether it succeeded.
func jobOK(name, result string, w io.Writer) bool {
	switch result {
	case "success":
		fmt.Fprintf(w, "✔ %s : success\n", name)
		return true
	case "cancelled":
		fmt.Fprintf(w, "✖ %s : cancelled (timeout or cancelled run: see the job duration)\n", name)
		return false
	default:
		fmt.Fprintf(w, "✖ %s : %s\n", name, result)
		return false
	}
}

// Synthese checks the job results of a PR run and returns 0 (pass) or 1 (fail).
// Arguments mirror ci-container.sh synthese: tester, changements, fonctionnel,
// cli, windows, iaArm64, bats.
func Synthese(tester, changements, fonctionnel, cli, windows, iaArm64, bats string, w io.Writer) int {
	if changements != "success" {
		fmt.Fprintf(w, "✖ changes: %s (changed file detection)\n", changements)
		return 1
	}
	ko := 0
	if !jobOK("bats", bats, w) {
		ko = 1
	}
	if tester != "true" {
		fmt.Fprintln(w, "✔ nothing to test: the PR touches neither the pod, the tests nor the CLI")
		return ko
	}
	for _, j := range []struct{ name, result string }{
		{"fonctionnel", fonctionnel}, {"cli", cli}, {"windows", windows}, {"ia-arm64", iaArm64},
	} {
		if !jobOK(j.name, j.result, w) {
			ko = 1
		}
	}
	return ko
}

// parseTSVJobs runs gh api and parses the TSV lines for Diagnostic/Relancer.
// Each row: [name, conclusion, runner_name, step_count].
func parseTSVJobs(repo, runID, jqFilter string) ([][]string, error) {
	out, err := exec.Command("gh", "api", fmt.Sprintf("repos/%s/actions/runs/%s/jobs", repo, runID), "--jq", jqFilter).Output()
	if err != nil {
		return nil, err
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
		if line == "" {
			continue
		}
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows, nil
}

// Diagnostic prints info about cancelled bats jobs. Always returns 0.
func Diagnostic(repo, runID string, w io.Writer) int {
	jq := `.jobs[] | select(.name | startswith("bats")) | [.name, .conclusion, (.runner_name // ""), (.steps | length | tostring)] | @tsv`
	rows, err := parseTSVJobs(repo, runID, jq)
	if err != nil {
		return 0
	}
	for _, cols := range rows {
		if len(cols) < 4 {
			continue
		}
		name, conclusion, runner, nsteps := cols[0], cols[1], cols[2], cols[3]
		steps, _ := strconv.Atoi(nsteps)
		switch {
		case conclusion == "cancelled" && runner == "" && steps == 0:
			fmt.Fprintf(w, "✖ %s : never started, no GitHub runner was available ; rerun with : gh run rerun %s --failed\n", name, runID)
		case conclusion == "cancelled" && steps > 0:
			fmt.Fprintf(w, "✖ %s : cancelled while running (a newer run on the same ref ?)\n", name)
		}
	}
	return 0
}

// Relancer reruns jobs that never started (attempt 1 only). Always returns 0.
func Relancer(repo, runID string, attempt int, w io.Writer) int {
	if attempt != 1 {
		fmt.Fprintf(w, "rerun: attempt %d, a single rerun is allowed: nothing to do\n", attempt)
		return 0
	}
	jq := `.jobs[] | [.name, .conclusion, (.runner_name // ""), (.steps | length | tostring)] | @tsv`
	rows, err := parseTSVJobs(repo, runID, jq)
	if err != nil {
		fmt.Fprintln(w, "relance : jobs illisibles, aucune relance")
		return 0
	}
	jamais, autre := 0, 0
	for _, cols := range rows {
		if len(cols) < 4 || cols[0] == "tests-conteneur" {
			continue
		}
		conclusion, runner, nsteps := cols[1], cols[2], cols[3]
		steps, _ := strconv.Atoi(nsteps)
		switch {
		case conclusion == "cancelled" && runner == "" && steps == 0:
			jamais++
		case conclusion == "failure" || conclusion == "cancelled" || conclusion == "timed_out":
			autre++
		}
	}
	switch {
	case jamais > 0 && autre == 0:
		fmt.Fprintf(w, "rerun: job never started (no runner, no step): gh run rerun %s --failed\n", runID)
		if err := exec.Command("gh", "run", "rerun", runID, "--failed").Run(); err != nil {
			fmt.Fprintln(w, "rerun: gh run rerun failed, nothing more to do")
		}
	case jamais > 0:
		fmt.Fprintln(w, "rerun: one job did not start, but another failed or was cancelled during its run: no automatic rerun")
	default:
		fmt.Fprintln(w, "rerun: no job never started: nothing to rerun")
	}
	return 0
}

// Tester returns true when any line of input (newline-separated) matches a
// CI-triggering path. It wraps ATester for callers that have a string.
func Tester(input string) bool {
	result, _ := ATester(strings.NewReader(input))
	return result
}

// CiSynthese is a string-based wrapper around Synthese: it returns the full
// verdict text and whether the check passed.
func CiSynthese(tester, changements, fonctionnel, cli, windows, iaArm64, bats string) (string, bool) {
	var buf strings.Builder
	code := Synthese(tester, changements, fonctionnel, cli, windows, iaArm64, bats, &buf)
	return buf.String(), code == 0
}
