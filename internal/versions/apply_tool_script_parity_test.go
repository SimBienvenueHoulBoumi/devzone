//go:build !windows

package versions

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// parityApplyDef is the image definition used by both sides of the parity test:
// one k9s version line and the two checksum lines, arm64 first.
func parityApplyDef(armSHA, amdSHA string) string {
	return "# k9s fixture\n" +
		"ARG K9S_VERSION=0.51.0\n" +
		"ARG OTHER_VERSION=1.0\n" +
		"RUN set -eu; \\\n" +
		"    case \"$arch\" in \\\n" +
		"        arm64) k9s_sha=" + armSHA + "; \\\n" +
		"        amd64) k9s_sha=" + amdSHA + " ;; \\\n" +
		"    esac\n"
}

// writeApplyRepo copies the real scripts and writes the given image definition
// into a disposable repository.
func writeApplyRepo(t *testing.T, root, def string) (string, string) {
	t.Helper()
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
	if err := os.WriteFile(defPath, []byte(def), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(ciDir, "versions.sh"), defPath
}

// hasSHA256Tool reports whether the shell script can hash an archive.
func hasSHA256Tool() bool {
	if _, err := exec.LookPath("sha256sum"); err == nil {
		return true
	}
	_, err := exec.LookPath("shasum")
	return err == nil
}

// TestApplyToolMatchesScript runs the real versions.sh --apply k9s and compares
// its image definition with ApplyTool, byte for byte, on the same archive.
func TestApplyToolMatchesScript(t *testing.T) {
	for _, bin := range []string{"bash", "curl"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is not available")
		}
	}
	if !hasSHA256Tool() {
		t.Skip("sha256sum and shasum are not available")
	}

	const version = "0.52.0"
	contents := k9sArchives(version)
	root := t.TempDir()
	scriptRoot := filepath.Join(root, "script")
	goRoot := filepath.Join(root, "go")
	def := parityApplyDef(strings.Repeat("a", 64), strings.Repeat("b", 64))
	script, scriptDef := writeApplyRepo(t, scriptRoot, def)
	_, goDef := writeApplyRepo(t, goRoot, def)

	httpDir := fakeCurl(t, scriptRoot)
	for url, body := range contents {
		serveFixture(t, httpDir, url, body)
	}

	cmd := exec.Command("bash", script, "--apply", "k9s", version)
	cmd.Env = append(os.Environ(),
		"PATH="+filepath.Join(scriptRoot, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_HTTP="+httpDir,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("script failed: %v, output %q", err, out)
	}
	if len(out) != 0 {
		t.Fatalf("script output = %q, want none", out)
	}

	if err := ApplyTool(context.Background(), fakeUpstream{}, fakeHasher{contents: contents}, goDef, "k9s", version, false); err != nil {
		t.Fatalf("ApplyTool failed: %v", err)
	}

	want, err := os.ReadFile(scriptDef)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(goDef)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("ApplyTool image definition = %q, script left %q", got, want)
	}
	t.Logf("parity: script and ApplyTool produced %d identical bytes", len(got))
}
