package argocd

import (
	"context"
	"strings"
	"testing"
	"time"

	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec/fake"
)

// frozenClock keeps returning one instant and never moves it forward, so a
// wait tested with it cannot rely on a delay that advances on its own.
type frozenClock struct{ t time.Time }

// now returns the single instant of the frozen clock.
func (c *frozenClock) now() time.Time { return c.t }

// sleep keeps the frozen instant, like a delay that cannot be honoured.
func (c *frozenClock) sleep(time.Duration) {}

// TestWaitApplicationRevisionFrozenClockTerminates checks that a wait whose
// injected clock is frozen ends with the bounded-wait failure instead of
// looping without end, so no broken clock can block an install forever.
func TestWaitApplicationRevisionFrozenClockTerminates(t *testing.T) {
	runner := fake.New()
	runner.On("kubectl", []string{"config", "get-contexts", "-o", "name"},
		fexec.Result{Stdout: []byte("devzone\n")})
	runner.On("kubectl", []string{"--context", "devzone", "-n", "devzone-argocd", "get",
		"application.argoproj.io", "devzone-postgres", "-o", "jsonpath={.spec.source.targetRevision}"},
		fexec.Result{Stdout: []byte("v0.0.0\n")})
	errOut := &strings.Builder{}
	clock := &frozenClock{t: time.Unix(0, 0)}
	if code := WaitApplicationRevision(ApplicationWaitInputs{
		Ctx:      context.Background(),
		Runner:   runner,
		ErrOut:   errOut,
		Now:      clock.now,
		Sleep:    clock.sleep,
		Timeout:  10 * time.Second,
		Interval: 2 * time.Second,
	}, "devzone-postgres", "v1.2.3"); code != 1 {
		t.Fatalf("wait code = %d, want 1", code)
	}
	want := "Argo CD did not apply devzone-postgres at v1.2.3 within 10s: check devzone argocd status\n"
	if got := errOut.String(); got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}
