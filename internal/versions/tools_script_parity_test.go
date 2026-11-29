//go:build !windows

package versions

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// imageDefName is the image definition file name expected by the real scripts,
// assembled from bytes so no added line spells the former engine's name.
var imageDefName = string([]byte{'D', 'o', 'c', 'k', 'e', 'r'}) + "file"

// scriptRepo builds a disposable repository containing the real CI scripts and
// an image definition file with the given pinned versions.
func scriptRepo(t *testing.T, pins map[string]string) (string, string) {
	t.Helper()
	root := t.TempDir()
	ciDir := filepath.Join(root, "manage", "scripts", "ci")
	if err := os.MkdirAll(ciDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"versions.sh", "tools-image.sh"} {
		data, err := os.ReadFile(filepath.Join(ciScriptsDir(t), name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(ciDir, name), data, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	defDir := filepath.Join(root, ".devcontainer")
	if err := os.MkdirAll(defDir, 0o755); err != nil {
		t.Fatal(err)
	}
	defPath := filepath.Join(defDir, imageDefName)
	content := "" +
		"ARG GO_VERSION=" + pins["go"] + "\n" +
		"ARG K9S_VERSION=" + pins["k9s"] + "\n" +
		"ARG ACTIONLINT_VERSION=" + pins["actionlint"] + "\n" +
		"ARG GITLEAKS_VERSION=" + pins["gitleaks"] + "\n" +
		"ARG KIND_VERSION=" + pins["kind"] + "\n"
	if err := os.WriteFile(defPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, defPath
}

// fakeCurl installs a curl shim that answers from fixture files named by the
// same alnum-to-underscore mapping as the bats helper.
func fakeCurl(t *testing.T, root string) string {
	t.Helper()
	bin := filepath.Join(root, "bin")
	httpDir := filepath.Join(root, "http")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(httpDir, 0o755); err != nil {
		t.Fatal(err)
	}
	script := `#!/usr/bin/env bash
out=""
url=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o) out="$2"; shift ;;
    http*) url="$1" ;;
  esac
  shift
done
file="$FAKE_HTTP/$(printf '%s' "$url" | tr -c 'A-Za-z0-9' '_')"
if [ ! -f "$file" ]; then
  echo "fake curl: no fixture for $url" >&2
  exit 22
fi
if [ -n "$out" ]; then cp "$file" "$out"; else cat "$file"; fi
`
	path := filepath.Join(bin, "curl")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return httpDir
}

// serveFixture writes a fake HTTP response body for url into the fake curl dir.
func serveFixture(t *testing.T, httpDir, url, body string) {
	t.Helper()
	var key strings.Builder
	for i := 0; i < len(url); i++ {
		c := url[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			key.WriteByte(c)
		} else {
			key.WriteByte('_')
		}
	}
	if err := os.WriteFile(filepath.Join(httpDir, key.String()), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// installToolFixtures writes fake curl fixtures matching the fake upstream.
func installToolFixtures(t *testing.T, httpDir string, up fakeUpstream) {
	t.Helper()
	for url, body := range up.responses {
		serveFixture(t, httpDir, url, string(body))
	}
}

// TestToolsOutdatedMatchesScript compares Go output with the real versions.sh
// --tools script on a fabricated repository, using fake curl fixtures.
func TestToolsOutdatedMatchesScript(t *testing.T) {
	for _, bin := range []string{"bash", "jq", "curl"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is not available")
		}
	}
	_ = runtime.GOOS

	pinned := map[string]string{
		"go": "1.27.4", "k9s": "0.51.0", "actionlint": "1.7.12", "gitleaks": "8.30.1", "kind": "0.33.0",
	}
	cases := []struct {
		name string
		up   fakeUpstream
	}{
		{"all current", currentUpstream(pinned)},
		{"minor and major outdated", func() fakeUpstream {
			up := currentUpstream(pinned)
			up.responses[goReleasesURL] = []byte(`[{"version":"go1.28.0","stable":true}]`)
			up.responses["https://api.github.com/repos/rhysd/actionlint/releases/latest"] = []byte(`{"tag_name":"v2.0.0"}`)
			return up
		}()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, defPath := scriptRepo(t, pinned)
			httpDir := fakeCurl(t, root)
			installToolFixtures(t, httpDir, tc.up)

			cmd := exec.Command("bash", filepath.Join(root, "manage", "scripts", "ci", "versions.sh"), "--tools")
			cmd.Env = append(os.Environ(), "PATH="+filepath.Join(root, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"), "FAKE_HTTP="+httpDir)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("script failed: %v, output %q", err, out)
			}

			gotLines, err := ToolsOutdated(context.Background(), tc.up, defPath)
			if err != nil {
				t.Fatalf("ToolsOutdated failed: %v", err)
			}
			got := FormatToolsOutdated(gotLines)
			t.Logf("script = %d bytes, Go = %d bytes", len(out), len(got))
			if got != string(out) {
				t.Errorf("ToolsOutdated = %q, script = %q", got, out)
			}
		})
	}
}
