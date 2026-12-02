package command

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/bashbridge"
	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/domain/ai/guard"
)

// guardStdin installs a process stdin for one test, so the host command reads
// the tool call exactly as the hook gives it to the built program.
func guardStdin(t *testing.T, input string) {
	t.Helper()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(writer, input); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = reader
	t.Cleanup(func() {
		os.Stdin = old
		reader.Close()
	})
}

// hostCallInput builds a Claude Code tool call for a shell command in a test.
func hostCallInput(t *testing.T, cmd string) string {
	t.Helper()
	return `{"tool_name":"Bash","tool_input":{"command":"` + cmd + `"}}`
}

// TestRunAIGuardOnHost checks the exact protocol output of the host program,
// outside and inside the pod, with no bash entry point available.
func TestRunAIGuardOnHost(t *testing.T) {
	t.Setenv("DEVZONE_ALLOW_"+"\x44\x4f\x43\x4b\x45\x52", "")
	t.Setenv(bashbridge.EnvVar, filepath.Join(t.TempDir(), "absent"))
	forbidden := "\x64\x6f\x63\x6b\x65\x72" + " ps"
	messages := guard.DefaultMessages()
	environments := []struct {
		name      string
		workspace string
	}{
		{"outside pod", ""},
		{"inside pod", "kubernetes"},
	}
	for _, env := range environments {
		t.Run(env.name, func(t *testing.T) {
			t.Setenv("DEVZONE_WORKSPACE", env.workspace)
			t.Setenv("DEVZONE_ROOT", t.TempDir())
			cases := []struct {
				name   string
				cmd    string
				code   int
				out    string
				errOut string
			}{
				{"allowed", "kubectl get pods", 0, guard.AllowLine + "\n", ""},
				{"forbidden", forbidden, 2, "", messages.Refusal + "\n"},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					guardStdin(t, hostCallInput(t, tc.cmd))
					var out, errOut bytes.Buffer
					code := Run([]string{"ai", "guard", "claude", "--protocol", "1"}, &out, &errOut)
					if code != tc.code || out.String() != tc.out || errOut.String() != tc.errOut {
						t.Fatalf("code %d, stdout %q, stderr %q; want %d, %q and %q",
							code, out.String(), errOut.String(), tc.code, tc.out, tc.errOut)
					}
				})
			}
		})
	}
}

// TestRunAIGuardKeepsOtherSubcommandsDelegated checks that only `ai guard` is
// handled in Go: bare `ai` and the other subcommands still reach the folder
// routing of the entry point.
func TestRunAIGuardKeepsOtherSubcommandsDelegated(t *testing.T) {
	requireBash(t)
	entry(t, echoArgs+"\nexit 0\n")
	for _, args := range [][]string{{"ai"}, {"ai", "check"}, {"ai", "--protocol", "1"}} {
		t.Run(strings.Join(args, "-"), func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := Run(args, &out, &errOut); code != 0 {
				t.Fatalf("exit status = %d, want 0", code)
			}
			want := "args:"
			for _, arg := range args {
				want += "[" + arg + "]"
			}
			if out.String() != want+"\n" || errOut.Len() != 0 {
				t.Fatalf("stdout %q, stderr %q; want %q", out.String(), errOut.String(), want+"\n")
			}
		})
	}
}
