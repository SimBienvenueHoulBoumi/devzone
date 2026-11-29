package workspace

import (
	"reflect"
	"strings"
	"testing"
)

// fakeRegistry answers image existence from published and records every tag it
// is asked about, so a test can prove how many registry calls were made.
type fakeRegistry struct {
	published map[string]bool
	calls     []string
}

// exists records one lookup and returns whether that tag has an image.
func (r *fakeRegistry) exists(tag string) bool {
	r.calls = append(r.calls, tag)
	return r.published[tag]
}

// TestLatestVersionWithImage checks the first published release is kept, the
// newer unpublished ones are listed as skipped, and no older tag is probed.
func TestLatestVersionWithImage(t *testing.T) {
	tags := []string{"v7.9.5-next.1", "v7.9.4", "v7.9.3", "v7.9.2", "v7.9.1", "v7.9.0"}
	for _, tc := range []struct {
		name      string
		published map[string]bool
		maxChecks int
		want      string
		skipped   []string
		calls     int
	}{
		{name: "newest has image", published: map[string]bool{"7.9.4": true}, maxChecks: 5, want: "7.9.4", calls: 1},
		{name: "newest skipped", published: map[string]bool{"7.9.3": true}, maxChecks: 5, want: "7.9.3", skipped: []string{"7.9.4"}, calls: 2},
		{name: "two skipped", published: map[string]bool{"7.9.2": true}, maxChecks: 5, want: "7.9.2", skipped: []string{"7.9.4", "7.9.3"}, calls: 3},
		{name: "none within maxChecks", published: map[string]bool{"7.9.0": true}, maxChecks: 2, want: "", skipped: []string{"7.9.4", "7.9.3"}, calls: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := &fakeRegistry{published: tc.published}
			got, skipped := LatestVersionWithImage(tags, registry.exists, tc.maxChecks)
			if got != tc.want || !reflect.DeepEqual(skipped, tc.skipped) || len(registry.calls) != tc.calls {
				t.Fatalf("version = %q, skipped = %v, calls = %v; want %q, %v, %d",
					got, skipped, registry.calls, tc.want, tc.skipped, tc.calls)
			}
		})
	}
}

// TestLatestVersionWithImageIgnoresPrereleases checks that a next tag is never
// selected, skipped nor counted against maxChecks.
func TestLatestVersionWithImageIgnoresPrereleases(t *testing.T) {
	registry := &fakeRegistry{published: map[string]bool{"7.9.3": true, "7.9.5-next.1": true}}
	got, skipped := LatestVersionWithImage([]string{"v7.9.5-next.1", "v7.9.3"}, registry.exists, 5)
	if got != "7.9.3" || len(skipped) != 0 || len(registry.calls) != 1 || registry.calls[0] != "7.9.3" {
		t.Fatalf("version = %q, skipped = %v, calls = %v", got, skipped, registry.calls)
	}
}

// TestLatestVersionWithImageNoStable checks that tags without a stable release
// give an empty version and no registry call at all.
func TestLatestVersionWithImageNoStable(t *testing.T) {
	registry := &fakeRegistry{published: map[string]bool{}}
	got, skipped := LatestVersionWithImage([]string{"v7.9.5-next.1", "0.99.0", "v1.2"}, registry.exists, 5)
	if got != "" || len(skipped) != 0 || len(registry.calls) != 0 {
		t.Fatalf("version = %q, skipped = %v, calls = %v", got, skipped, registry.calls)
	}
}

// TestUpdateExplicitVersionNeedsItsImage checks that an explicit version with
// no image is a clean error and that no other release is probed instead.
func TestUpdateExplicitVersionNeedsItsImage(t *testing.T) {
	h := newUpdateHarness(t, "v0.47.0 0.47.0")
	registry := &fakeRegistry{published: map[string]bool{"0.47.0": true}}
	h.env.ImageExists = registry.exists
	if status := h.env.Run([]string{"--version", "0.48.0", "--yes"}); status != 1 {
		t.Fatalf("status = %d, errOut = %q", status, h.errOut.String())
	}
	if !strings.Contains(h.errOut.String(), "not found on ghcr.io") {
		t.Fatalf("errOut = %q", h.errOut.String())
	}
	if len(registry.calls) != 1 || registry.calls[0] != "0.48.0" {
		t.Fatalf("registry calls = %v", registry.calls)
	}
	if len(h.deploy) != 0 {
		t.Fatalf("deploy called on a missing image: %v", h.deploy)
	}
}

// TestUpdateExplicitVersionWithImageDeploys checks that an explicit version
// whose image exists is deployed as asked.
func TestUpdateExplicitVersionWithImageDeploys(t *testing.T) {
	h := newUpdateHarness(t, "v0.47.0 0.47.0")
	registry := &fakeRegistry{published: map[string]bool{"0.48.0": true}}
	h.env.ImageExists = registry.exists
	if status := h.env.Run([]string{"--version", "0.48.0", "--yes"}); status != 0 {
		t.Fatalf("status = %d, errOut = %q", status, h.errOut.String())
	}
	if len(h.deploy) != 1 || h.deploy[0][1] != "0.48.0" {
		t.Fatalf("deploy = %v", h.deploy)
	}
}
