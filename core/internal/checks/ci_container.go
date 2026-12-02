package checks

import (
	"regexp"
)

// CiContainerChemins is the set of changed files that triggers the container
// CI tests: the pod, the tests, the CLI, the workflow and the Go code of the
// distributed binary.
const CiContainerChemins = `^(\.devcontainer/|core/(manage/(devzone|scripts|test)|cmd/|internal/|go\.(mod|sum)$|package\.json$)|Makefile$|\.gitattributes$|\.github/workflows/fonctionnel\.yml$)`

var ciContainerPattern = regexp.MustCompile(CiContainerChemins)

// Tester reports whether the container CI tests have to run for the given
// changed files of a pull request.
func Tester(changedFiles string) bool {
	return ciContainerPattern.MatchString(changedFiles)
}

// CiJobVerdict returns the verdict of one CI job, as the former ci-container.sh
// job_reussi did: ok is the success, message the printed verdict.
func CiJobVerdict(name, result string) (string, bool) {
	switch result {
	case "success":
		return "✔ " + name + " : success", true
	case "cancelled":
		return "✖ " + name + " : cancelled (timeout or cancelled run: see the job duration)", false
	default:
		return "✖ " + name + " : " + result, false
	}
}

// CiSynthese computes the verdict of the tests-conteneur check from the results
// of the jobs: bats always counts, the four container jobs only when the pull
// request concerns them.
func CiSynthese(tester string, changements string, fonctionnel, cli, windows, iaArm64, bats string) (string, bool) {
	if changements != "success" {
		return "✖ changes: " + changements + " (changed file detection)\n", false
	}
	var out string
	verdict, ok := CiJobVerdict("bats", bats)
	out += verdict + "\n"
	if !ok {
		return out, false
	}
	if tester != "true" {
		return "✔ nothing to test: the PR touches neither the pod, the tests nor the CLI\n", true
	}
	jobs := []struct{ name, result string }{
		{"fonctionnel", fonctionnel},
		{"cli", cli},
		{"windows", windows},
		{"ia-arm64", iaArm64},
	}
	for _, job := range jobs {
		verdict, ok = CiJobVerdict(job.name, job.result)
		out += verdict + "\n"
		if !ok {
			return out, false
		}
	}
	return out, true
}
