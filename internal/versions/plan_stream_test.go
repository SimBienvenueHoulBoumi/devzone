package versions

import "testing"

// TestPlanKeepsEarlierLinesOnError checks that a line already produced stays on
// stdout when a later line fails, as in the shell plan.
func TestPlanKeepsEarlierLinesOnError(t *testing.T) {
	input := "go 1.27.1 1.28.0\nzzz 1.0.0 1.1.0"
	out, errOut, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err == nil || err.Error() != "versions-tools-plan: unknown tool: zzz" {
		t.Fatalf("error = %v, want the unknown tool error", err)
	}
	wantOut := "plan\tgo\t1.27.1\t1.28.0\tgo 1.27.1 → 1.28.0 in the image\thttps://go.dev/doc/devel/release#go1.28.0\t-\n"
	if out != wantOut {
		t.Fatalf("stdout = %q, want %q", out, wantOut)
	}
	if errOut != "" {
		t.Fatalf("stderr = %q, want none", errOut)
	}
}

// TestPlanDeferredMessageGoesToStderr checks the exact stdout and stderr streams
// when five valid tools exceed the limit of three.
func TestPlanDeferredMessageGoesToStderr(t *testing.T) {
	input := "go 1.27.1 1.28.0\nk9s 0.51.0 0.52.0\nkind 0.30.0 0.31.0\ngitleaks 8.28.0 8.29.0\nactionlint 1.7.7 1.8.0"
	out, errOut, err := runPlan(t, "app/repowarden-devzone", 3, input, newFakeTicketChecker())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantOut := "" +
		"plan\tgo\t1.27.1\t1.28.0\tgo 1.27.1 → 1.28.0 in the image\thttps://go.dev/doc/devel/release#go1.28.0\t-\n" +
		"plan\tk9s\t0.51.0\t0.52.0\tk9s 0.51.0 → 0.52.0 in the image\thttps://github.com/derailed/k9s/releases/tag/v0.52.0\t-\n" +
		"plan\tkind\t0.30.0\t0.31.0\tkind 0.30.0 → 0.31.0 in the image\thttps://github.com/kubernetes-sigs/kind/releases/tag/v0.31.0\t-\n"
	if out != wantOut {
		t.Fatalf("stdout = %q, want %q", out, wantOut)
	}
	wantErr := "versions-tools-plan: deferred to the next run (at most 3 per run): gitleaks actionlint\n"
	if errOut != wantErr {
		t.Fatalf("stderr = %q, want %q", errOut, wantErr)
	}
}
