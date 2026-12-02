package gitlab

import (
	"strings"
	"testing"
)

// checks that the first installation is synchronised by hand and never prunes.
func TestInstallFirstApplicationManualWithoutPruning(t *testing.T) {
	f := newFixture(t)
	f.programInstallFull()
	if code := f.run("install"); code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, f.errStr())
	}
	manifest := writtenApplicationManifest(t, f)
	if !strings.Contains(manifest, "      - PruneLast=true") {
		t.Errorf("first install lacks PruneLast:\n%s", manifest)
	}
	for _, forbidden := range []string{"automated:", "prune: true", "selfHeal: true"} {
		if strings.Contains(manifest, forbidden) {
			t.Errorf("first install must be synchronised by hand and never prune: %q\n%s", forbidden, manifest)
		}
	}
}
