package checks

// CiRelancer decides the automatic rerun of a run whose bats jobs never started:
// a single rerun at the first attempt, only when no other job really failed.
func CiRelancer(jobs []CiJobLine, tentative int, run string) string {
	if tentative != 1 {
		return "rerun: attempt " + itoa(tentative) + ", a single rerun is allowed: nothing to do"
	}
	neverStarted := 0
	other := 0
	for _, job := range jobs {
		if job.Name == "tests-conteneur" {
			continue
		}
		if job.Conclusion == "cancelled" && job.Runner == "" && job.Steps == 0 {
			neverStarted++
			continue
		}
		if job.Conclusion == "failure" || job.Conclusion == "cancelled" || job.Conclusion == "timed_out" {
			other++
		}
	}
	switch {
	case neverStarted > 0 && other == 0:
		return "rerun: job never started (no runner, no step): gh run rerun " + run + " --failed"
	case neverStarted > 0:
		return "rerun: one job did not start, but another failed or was cancelled during its run: no automatic rerun"
	default:
		return "rerun: no job never started: nothing to rerun"
	}
}

// itoa formats a small integer the way the shell printf %d did.
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	var digits []byte
	for value > 0 {
		digits = append([]byte{byte('0' + value%10)}, digits...)
		value /= 10
	}
	return string(digits)
}
