package workspace

import (
	"sort"
	"strconv"
	"strings"
)

// updateImageChecks is how many recent releases the automatic update inspects
// for a published image before it gives up and changes nothing.
const updateImageChecks = 5

// stableVersionsDescending keeps the stable vX.Y.Z tags of tags, without the v,
// ordered from the most recent to the oldest by number. It is the single place
// that defines the release order, so LatestVersion and the image search agree.
func stableVersionsDescending(tags []string) []string {
	var versions []string
	for _, tag := range tags {
		if stableVersion(tag) {
			versions = append(versions, tag[1:])
		}
	}
	sort.Slice(versions, func(i, j int) bool {
		a, b := strings.Split(versions[i], "."), strings.Split(versions[j], ".")
		for k := range a {
			x, _ := strconv.Atoi(a[k])
			y, _ := strconv.Atoi(b[k])
			if x != y {
				return x > y
			}
		}
		return false
	})
	return versions
}

// LatestVersionWithImage returns the most recent stable version whose image is
// published, checking at most maxChecks versions from the newest down. It also
// returns the newer versions it skipped because their image is absent, so the
// caller can say which release was passed over and why. The registry is never
// asked about a version older than the first one that has an image.
func LatestVersionWithImage(tags []string, imageExists func(string) bool, maxChecks int) (version string, skipped []string) {
	versions := stableVersionsDescending(tags)
	checks := 0
	for _, candidate := range versions {
		if checks >= maxChecks {
			break
		}
		checks++
		if imageExists(candidate) {
			return candidate, skipped
		}
		skipped = append(skipped, candidate)
	}
	return "", skipped
}
