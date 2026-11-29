package versions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// goReleasesURL is the go.dev index used to discover stable Go releases.
const goReleasesURL = "https://go.dev/dl/?mode=json&include=all"

// gitHubLatestReleaseURLFmt builds the GitHub API endpoint for a repository's
// latest release.
const gitHubLatestReleaseURLFmt = "https://api.github.com/repos/%s/releases/latest"

// upstreamVersionPattern accepts only decimal versions with two to four
// numeric components, so a provider value cannot inject text into an image
// definition or an archive URL.
var upstreamVersionPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){1,3}$`)

// errInvalidUpstreamVersion is reported when a provider publishes a version
// that is not a plain numeric version.
var errInvalidUpstreamVersion = errors.New("invalid version")

// validUpstreamVersion reports whether version is safe to write into an image
// definition and into an archive URL.
func validUpstreamVersion(version string) bool {
	return upstreamVersionPattern.MatchString(version)
}

// goRelease is the small part of the go.dev index needed to pick a stable Go
// release version.
type goRelease struct {
	Version string `json:"version"`
	Stable  bool   `json:"stable"`
}

// gitHubRelease is the small part of a GitHub release response needed to read
// the latest published tag.
type gitHubRelease struct {
	TagName string `json:"tag_name"`
}

// ToolLatest returns the latest upstream version of tool. Go is read from the
// go.dev release index and other tools from their GitHub latest release. Any
// source failure, invalid JSON, or missing version is reported as an error so
// callers never act on a guessed version.
func ToolLatest(ctx context.Context, up Upstream, tool string) (string, error) {
	if !ToolKnown(tool) {
		return "", fmt.Errorf("versions: unknown tool: %s", tool)
	}
	if tool == "go" {
		return latestGo(ctx, up)
	}
	return latestGitHub(ctx, up, tool)
}

// latestGo reads the go.dev index, keeps only stable releases, removes the go
// prefix, and returns the highest version found.
func latestGo(ctx context.Context, up Upstream) (string, error) {
	body, err := up.Get(ctx, goReleasesURL)
	if err != nil {
		return "", latestToolError("go", err)
	}
	var releases []goRelease
	if err := json.Unmarshal(body, &releases); err != nil {
		return "", latestToolError("go", err)
	}
	versions := make([]string, 0, len(releases))
	for _, release := range releases {
		if !release.Stable {
			continue
		}
		version := strings.TrimPrefix(release.Version, "go")
		if validUpstreamVersion(version) {
			versions = append(versions, version)
		}
	}
	best := Highest(versions)
	if best == "" {
		return "", latestToolError("go", fmt.Errorf("no stable version"))
	}
	return best, nil
}

// latestGitHub reads the latest GitHub release tag for tool and removes its
// leading v prefix, matching the shell script behavior.
func latestGitHub(ctx context.Context, up Upstream, tool string) (string, error) {
	repo, err := ToolRepo(tool)
	if err != nil {
		return "", err
	}
	body, err := up.Get(ctx, fmt.Sprintf(gitHubLatestReleaseURLFmt, repo))
	if err != nil {
		return "", latestToolError(tool, err)
	}
	var release gitHubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return "", latestToolError(tool, err)
	}
	version := strings.TrimPrefix(release.TagName, "v")
	if !validUpstreamVersion(version) {
		return "", latestToolError(tool, errInvalidUpstreamVersion)
	}
	return version, nil
}

// latestToolError wraps an upstream failure in the stable message expected by
// callers and the existing shell behavior.
func latestToolError(tool string, err error) error {
	return fmt.Errorf("versions: cannot read upstream version for %s: %w", tool, err)
}
