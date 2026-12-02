package argocd

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/config"
	fexec "github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

const (
	// DefaultApplicationRefreshTimeout is the maximum time Argo CD gets to
	// apply an Application written in the GitOps repository.
	DefaultApplicationRefreshTimeout = 300 * time.Second
	// DefaultApplicationRefreshInterval is the delay between two reads of the
	// cluster while waiting for that Application.
	DefaultApplicationRefreshInterval = 5 * time.Second
)

// ApplicationWaitInputs carries the collaborators and the bounds of one wait
// for an Application written in the GitOps repository. Tests inject a clock
// and a sleep function so no wait depends on the wall clock.
type ApplicationWaitInputs struct {
	Ctx      context.Context
	Runner   fexec.Runner
	ErrOut   io.Writer
	Now      func() time.Time
	Sleep    func(time.Duration)
	Timeout  time.Duration
	Interval time.Duration
}

// WaitApplicationRevision polls the cluster until the named Application
// declares the revision written in the repository, then returns 0. It returns
// 1 with a clear message when the bounded delay expires, so following steps
// never run against an Application Argo CD has not applied yet.
func WaitApplicationRevision(in ApplicationWaitInputs, name, revision string) int {
	if in.Ctx == nil {
		in.Ctx = context.Background()
	}
	now, sleep := in.Now, in.Sleep
	if now == nil {
		now = time.Now
	}
	if sleep == nil {
		sleep = time.Sleep
	}
	timeout, interval := in.Timeout, in.Interval
	if timeout <= 0 {
		timeout = DefaultApplicationRefreshTimeout
	}
	if interval <= 0 {
		interval = DefaultApplicationRefreshInterval
	}
	deadline := now().Add(timeout)
	attempts := maxWaitAttempts(timeout, interval)
	for attempt := 0; attempt < attempts; attempt++ {
		flag := fexec.DevzoneContextFlag(in.Ctx, in.Runner, fexec.KubectlContextFlagName)
		args := append(flag, "-n", config.NamespaceArgoCD, "get", "application.argoproj.io",
			name, "-o", "jsonpath={.spec.source.targetRevision}")
		res, err := in.Runner.Run(in.Ctx, "kubectl", args, fexec.Opts{})
		if err == nil && res.Code == 0 && strings.TrimSpace(string(res.Stdout)) == revision {
			return 0
		}
		if attempt == attempts-1 || !now().Before(deadline) {
			if in.ErrOut != nil {
				fmt.Fprintf(in.ErrOut, "Argo CD did not apply %s at %s within %ds: check devzone argocd status\n",
					name, revision, timeout/time.Second)
			}
			return 1
		}
		sleep(interval)
	}
	return 1
}

// maxWaitAttempts bounds one wait by the number of cluster polls it may run,
// whatever the injected clock does: one attempt per interval plus the final
// check. The bound keeps a wait from looping without end when the clock is
// frozen or the delay is not honoured, so the caller always gets the failure.
func maxWaitAttempts(timeout, interval time.Duration) int {
	attempts := int(timeout/interval) + 1
	if attempts < 1 {
		return 1
	}
	return attempts
}
