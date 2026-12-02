package checks

import "testing"

// TestCiRelancerNeverStartedOnFirstAttempt checks the rerun of a job that never
// started on the first attempt.
func TestCiRelancerNeverStartedOnFirstAttempt(t *testing.T) {
	jobs := []CiJobLine{{Name: "bats (macos-latest)", Conclusion: "cancelled", Steps: 0}}
	got := CiRelancer(jobs, 1, "4242")
	want := "rerun: job never started (no runner, no step): gh run rerun 4242 --failed"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestCiRelancerRealFailureKeepsTheFailure checks that a real failure is never
// hidden by a rerun.
func TestCiRelancerRealFailureKeepsTheFailure(t *testing.T) {
	jobs := []CiJobLine{{Name: "bats (ubuntu-latest 1/4)", Conclusion: "failure", Steps: 9}}
	if got := CiRelancer(jobs, 1, "4242"); got != "rerun: no job never started: nothing to rerun" {
		t.Fatalf("got %q", got)
	}
}

// TestCiRelancerNeverStartedWithOtherFailure checks that no rerun is requested
// when another job really failed.
func TestCiRelancerNeverStartedWithOtherFailure(t *testing.T) {
	jobs := []CiJobLine{
		{Name: "bats (macos-latest)", Conclusion: "cancelled", Steps: 0},
		{Name: "fonctionnel", Conclusion: "failure", Steps: 12},
	}
	got := CiRelancer(jobs, 1, "4242")
	want := "rerun: one job did not start, but another failed or was cancelled during its run: no automatic rerun"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestCiRelancerSecondAttemptIsIgnored checks that only the first attempt may
// rerun.
func TestCiRelancerSecondAttemptIsIgnored(t *testing.T) {
	jobs := []CiJobLine{{Name: "bats (macos-latest)", Conclusion: "cancelled", Steps: 0}}
	if got := CiRelancer(jobs, 2, "4242"); got != "rerun: attempt 2, a single rerun is allowed: nothing to do" {
		t.Fatalf("got %q", got)
	}
}
