package versions

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// goIndexFixture builds a go.dev index listing one archive with the given
// digest, so each test controls exactly what the source publishes.
func goIndexFixture(version, arch, digest string) fakeUpstream {
	filename := "go" + version + ".linux-" + arch + ".tar.gz"
	return fakeUpstream{responses: map[string][]byte{
		goReleasesURL: []byte(`[{"files":[{"filename":"` + filename + `","sha256":"` + digest + `"}]}]`),
	}}
}

// TestGoOfficialSHA reads the digest of a listed archive.
func TestGoOfficialSHA(t *testing.T) {
	digest := strings.Repeat("a", 64)
	got, err := GoOfficialSHA(context.Background(), goIndexFixture("1.28.0", "amd64", digest), "1.28.0", "amd64")
	if err != nil || got != digest {
		t.Fatalf("GoOfficialSHA = %q, %v, want %q", got, err, digest)
	}
}

// TestGoOfficialSHAMissingArchive returns an empty digest, without an error,
// when the index does not list the requested archive.
func TestGoOfficialSHAMissingArchive(t *testing.T) {
	up := goIndexFixture("1.28.0", "amd64", strings.Repeat("a", 64))
	got, err := GoOfficialSHA(context.Background(), up, "1.28.0", "arm64")
	if err != nil || got != "" {
		t.Fatalf("GoOfficialSHA = %q, %v, want empty without error", got, err)
	}
}

// TestGoOfficialSHAInvalidDigest refuses a published value that is not 64
// lowercase hexadecimal characters.
func TestGoOfficialSHAInvalidDigest(t *testing.T) {
	for _, digest := range []string{
		"",
		"short",
		strings.Repeat("A", 64),
		strings.Repeat("g", 64),
		strings.Repeat("a", 65),
	} {
		up := goIndexFixture("1.28.0", "amd64", digest)
		_, err := GoOfficialSHA(context.Background(), up, "1.28.0", "amd64")
		if err == nil || !strings.Contains(err.Error(), "invalid official sha256") {
			t.Errorf("GoOfficialSHA with %q error = %v, want invalid official sha256", digest, err)
		}
	}
}

// TestGoOfficialSHAErrors reports a source failure and an invalid index instead
// of guessing a digest.
func TestGoOfficialSHAErrors(t *testing.T) {
	cases := []struct {
		name string
		up   fakeUpstream
	}{
		{"source error", fakeUpstream{errors: map[string]error{
			goReleasesURL: errors.New("boom"),
		}}},
		{"invalid json", fakeUpstream{responses: map[string][]byte{
			goReleasesURL: []byte("not json"),
		}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := GoOfficialSHA(context.Background(), tc.up, "1.28.0", "amd64")
			if err == nil || !strings.Contains(err.Error(), "cannot read go.dev index") {
				t.Errorf("error = %v, want cannot read go.dev index", err)
			}
		})
	}
}
