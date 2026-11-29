package postgres

import "time"

// timing holds the injected clock of one run so the Argo CD wait is bounded
// and tests never sleep on the wall clock.
type timing struct {
	now             func() time.Time
	sleep           func(time.Duration)
	refreshTimeout  time.Duration
	refreshInterval time.Duration
}

// newTiming fills the wait collaborators and their defaults from the options.
func newTiming(opts Options) timing {
	t := timing{
		now:             opts.Now,
		sleep:           opts.Sleep,
		refreshTimeout:  opts.RefreshTimeout,
		refreshInterval: opts.RefreshInterval,
	}
	if t.now == nil {
		t.now = time.Now
	}
	if t.sleep == nil {
		t.sleep = time.Sleep
	}
	return t
}
