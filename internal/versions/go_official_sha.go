package versions

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
)

// officialSHAPattern is the exact shape of a published sha256: 64 lowercase
// hexadecimal characters. A value with any other shape is refused rather than
// written into an image definition.
var officialSHAPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// goIndexFile is one file entry of the go.dev release index.
type goIndexFile struct {
	Filename string `json:"filename"`
	SHA256   string `json:"sha256"`
}

// goIndexRelease is one release entry of the go.dev release index.
type goIndexRelease struct {
	Files []goIndexFile `json:"files"`
}

// GoOfficialSHA returns the sha256 that go.dev publishes for
// go<version>.linux-<arch>.tar.gz. It returns an empty string when the index
// does not list that file, and an error when the published value is not a
// lowercase 64-character hexadecimal digest.
func GoOfficialSHA(ctx context.Context, up Upstream, version, arch string) (string, error) {
	body, err := up.Get(ctx, goReleasesURL)
	if err != nil {
		return "", fmt.Errorf("versions: cannot read go.dev index: %w", err)
	}
	var releases []goIndexRelease
	if err := json.Unmarshal(body, &releases); err != nil {
		return "", fmt.Errorf("versions: cannot read go.dev index: %w", err)
	}
	filename := fmt.Sprintf("go%s.linux-%s.tar.gz", version, arch)
	for _, release := range releases {
		for _, file := range release.Files {
			if file.Filename != filename {
				continue
			}
			if !officialSHAPattern.MatchString(file.SHA256) {
				return "", fmt.Errorf("versions: invalid official sha256 for %s: %s", filename, file.SHA256)
			}
			return file.SHA256, nil
		}
	}
	return "", nil
}
