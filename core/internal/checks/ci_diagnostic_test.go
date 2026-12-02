package checks

import "testing"

// TestCiDiagnosticNeverStarted checks the cancelled bats job that never ran.
func TestCiDiagnosticNeverStarted(t *testing.T) {
	jobs := []CiJobLine{{Name: "bats (macos-latest)", Conclusion: "cancelled", Steps: 0}}
	messages := CiDiagnostic("4242", jobs)
	if len(messages) != 1 {
		t.Fatalf("messages = %v", messages)
	}
	want := "\u2716 bats (macos-latest) : never started, no GitHub runner was available ; rerun with : gh run rerun 4242 --failed"
	if messages[0] != want {
		t.Fatalf("message = %q, want %q", messages[0], want)
	}
}

// TestCiDiagnosticCancelledWhileRunning checks the cancelled bats job that ran.
func TestCiDiagnosticCancelledWhileRunning(t *testing.T) {
	jobs := []CiJobLine{{Name: "bats (macos-latest)", Conclusion: "cancelled", Runner: "GitHub Actions 3", Steps: 4}}
	messages := CiDiagnostic("4242", jobs)
	if len(messages) != 1 {
		t.Fatalf("messages = %v", messages)
	}
	want := "\u2716 bats (macos-latest) : cancelled while running (a newer run on the same ref ?)"
	if messages[0] != want {
		t.Fatalf("message = %q, want %q", messages[0], want)
	}
}

// TestCiDiagnosticAllSucceeded checks the silent verdict when no bats job failed.
func TestCiDiagnosticAllSucceeded(t *testing.T) {
	jobs := []CiJobLine{
		{Name: "bats (ubuntu-latest 1/4)", Conclusion: "success", Steps: 9},
		{Name: "bats (macos-latest)", Conclusion: "success", Steps: 7},
	}
	if messages := CiDiagnostic("4242", jobs); len(messages) != 0 {
		t.Fatalf("messages = %v", messages)
	}
}
