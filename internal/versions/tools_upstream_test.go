package versions

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"
)

// fakeUpstream returns canned responses by URL so upstream parsing stays
// hermetic and deterministic.
type fakeUpstream struct {
	responses map[string][]byte
	errors    map[string]error
}

func (f fakeUpstream) Get(_ context.Context, url string) ([]byte, error) {
	if err, ok := f.errors[url]; ok {
		return nil, err
	}
	body, ok := f.responses[url]
	if !ok {
		return nil, errors.New("unexpected url: " + url)
	}
	return body, nil
}

// TestToolLatestGo selects the highest stable Go version, ignoring unstable
// entries and removing the go prefix from the index.
func TestToolLatestGo(t *testing.T) {
	up := fakeUpstream{responses: map[string][]byte{
		goReleasesURL: []byte(`[
			{"version":"go1.28rc1","stable":false},
			{"version":"go1.27.4","stable":true},
			{"version":"go1.28.0","stable":true},
			{"version":"go1.26.0","stable":true}
		]`),
	}}
	got, err := ToolLatest(context.Background(), up, "go")
	if err != nil || got != "1.28.0" {
		t.Fatalf("ToolLatest(go) = %q, %v, want 1.28.0", got, err)
	}
}

// TestToolLatestGitHub reads the latest release tag and strips its v prefix.
func TestToolLatestGitHub(t *testing.T) {
	up := fakeUpstream{responses: map[string][]byte{
		"https://api.github.com/repos/derailed/k9s/releases/latest": []byte(`{"tag_name":"v0.52.0"}`),
	}}
	got, err := ToolLatest(context.Background(), up, "k9s")
	if err != nil || got != "0.52.0" {
		t.Fatalf("ToolLatest(k9s) = %q, %v, want 0.52.0", got, err)
	}
}

// TestToolLatestErrors reports source failures, invalid payloads and missing
// versions without guessing a value.
func TestToolLatestErrors(t *testing.T) {
	cases := []struct {
		name string
		tool string
		up   fakeUpstream
	}{
		{"source error", "k9s", fakeUpstream{errors: map[string]error{
			"https://api.github.com/repos/derailed/k9s/releases/latest": errors.New("boom"),
		}}},
		{"invalid github json", "k9s", fakeUpstream{responses: map[string][]byte{
			"https://api.github.com/repos/derailed/k9s/releases/latest": []byte("{"),
		}}},
		{"empty github tag", "k9s", fakeUpstream{responses: map[string][]byte{
			"https://api.github.com/repos/derailed/k9s/releases/latest": []byte(`{"tag_name":""}`),
		}}},
		{"invalid go json", "go", fakeUpstream{responses: map[string][]byte{
			goReleasesURL: []byte("not json"),
		}}},
		{"go index without stable version", "go", fakeUpstream{responses: map[string][]byte{
			goReleasesURL: []byte(`[{"version":"go1.28rc1","stable":false}]`),
		}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ToolLatest(context.Background(), tc.up, tc.tool)
			if err == nil {
				t.Fatal("ToolLatest returned no error")
			}
			want := "cannot read upstream version for " + tc.tool
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error = %q, want %q", err.Error(), want)
			}
		})
	}
	if _, err := ToolLatest(context.Background(), fakeUpstream{}, "unknown"); err == nil {
		t.Error("ToolLatest accepted an unknown tool")
	}
}

// TestUpstreamVersionValidation lists the accepted and refused version shapes
// so a provider value cannot inject text into files or archive URLs.
func TestUpstreamVersionValidation(t *testing.T) {
	accepted := []string{"1.2.3", "1.25", "1.25.4"}
	for _, version := range accepted {
		t.Logf("accept %q -> %t", version, validUpstreamVersion(version))
		if !validUpstreamVersion(version) {
			t.Errorf("validUpstreamVersion(%q) = false, want true", version)
		}
	}
	refused := []string{
		"", "1.2.3\nARG X=1", "1.2.3 ", "vv1.2.3", "1.2.3-rc1",
		"../1.2", "1.2.3.4.5", "abc", "go1.2.3",
	}
	for _, version := range refused {
		t.Logf("refuse %q -> %t", version, validUpstreamVersion(version))
		if validUpstreamVersion(version) {
			t.Errorf("validUpstreamVersion(%q) = true, want false", version)
		}
	}
}

// TestUpstreamVersionValidationGo ignores an invalid stable go.dev entry so it
// cannot win over the valid stable version in the comparison.
func TestUpstreamVersionValidationGo(t *testing.T) {
	up := fakeUpstream{responses: map[string][]byte{
		goReleasesURL: []byte(`[
			{"version":"go1.28.0","stable":true},
			{"version":"go9.0.0\nARG X=1","stable":true}
		]`),
	}}
	got, err := ToolLatest(context.Background(), up, "go")
	t.Logf("go.dev index -> %q, %v", got, err)
	if err != nil || got != "1.28.0" {
		t.Fatalf("ToolLatest(go) = %q, %v, want 1.28.0", got, err)
	}
}

// TestUpstreamVersionValidationGitHubAccepted checks that GitHub tags accepted
// after the leading v is removed reach the caller unchanged.
func TestUpstreamVersionValidationGitHubAccepted(t *testing.T) {
	cases := []struct{ tag, want string }{
		{"1.2.3", "1.2.3"},
		{"1.25", "1.25"},
		{"1.25.4", "1.25.4"},
		{"v1.2.3", "1.2.3"},
	}
	for _, tc := range cases {
		up := fakeUpstream{responses: map[string][]byte{
			"https://api.github.com/repos/derailed/k9s/releases/latest": []byte(`{"tag_name":` + strconv.Quote(tc.tag) + `}`),
		}}
		got, err := ToolLatest(context.Background(), up, "k9s")
		t.Logf("tag %q -> %q, %v", tc.tag, got, err)
		if err != nil || got != tc.want {
			t.Errorf("ToolLatest(k9s) with tag %q = %q, %v, want %q", tc.tag, got, err, tc.want)
		}
	}
}

// TestUpstreamVersionValidationGitHubRefused checks that every invalid GitHub
// tag is reported with the same upstream version error.
func TestUpstreamVersionValidationGitHubRefused(t *testing.T) {
	tags := []string{
		"", "1.2.3\nARG X=1", "1.2.3 ", "vv1.2.3", "1.2.3-rc1",
		"../1.2", "1.2.3.4.5", "abc",
	}
	want := "versions: cannot read upstream version for k9s: invalid version"
	for i, tag := range tags {
		t.Run(fmt.Sprintf("case-%02d", i), func(t *testing.T) {
			up := fakeUpstream{responses: map[string][]byte{
				"https://api.github.com/repos/derailed/k9s/releases/latest": []byte(`{"tag_name":` + strconv.Quote(tag) + `}`),
			}}
			got, err := ToolLatest(context.Background(), up, "k9s")
			t.Logf("tag %q -> %q, %v", tag, got, err)
			if err == nil || err.Error() != want {
				t.Errorf("ToolLatest(k9s) error = %v, want %q", err, want)
			}
		})
	}
}
