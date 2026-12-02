package checks

// CiJobLine is one job of a GitHub Actions run, as the TSV the fake gh prints.
type CiJobLine struct {
	Name       string
	Conclusion string
	Runner     string
	Steps      int
}

// CiDiagnostic returns the verdicts of the cancelled bats jobs that need a rerun
// for the given run: a job that never started, or one cancelled while running.
func CiDiagnostic(run string, jobs []CiJobLine) []string {
	var out []string
	for _, job := range jobs {
		if job.Conclusion != "cancelled" {
			continue
		}
		if job.Runner == "" && job.Steps == 0 {
			out = append(out, "\u2716 "+job.Name+" : never started, no GitHub runner was available ; rerun with : gh run rerun "+run+" --failed")
			continue
		}
		if job.Steps > 0 {
			out = append(out, "\u2716 "+job.Name+" : cancelled while running (a newer run on the same ref ?)")
		}
	}
	return out
}
