package guard

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestRunArgsParsesFormatsAndProtocol checks the shared argument parser used
// by both programs: both call formats, flag order, absent and bad protocols,
// and the refusal of a blocked command in every mode.
func TestRunArgsParsesFormatsAndProtocol(t *testing.T) {
	messages := DefaultMessages()
	forbidden := "\x64\x6f\x63\x6b\x65\x72" + " ps"
	unsupported := func(protocol string) string {
		return fmt.Sprintf("devzone guard: unsupported protocol %q; update devzone\n", protocol)
	}
	cases := []struct {
		name   string
		format string
		args   []string
		cmd    string
		code   int
		out    string
		errOut string
	}{
		{"claude", "claude", []string{"claude", "--protocol", "1"}, "kubectl get pods", 0, AllowLine + "\n", ""},
		{"opencode", "opencode", []string{"--protocol", "1"}, "kubectl get pods", 0, AllowLine + "\n", ""},
		{"flag before format", "claude", []string{"--protocol", "1", "claude"}, "kubectl get pods", 0, AllowLine + "\n", ""},
		{"format before flag", "claude", []string{"claude", "--protocol", "1"}, "kubectl get pods", 0, AllowLine + "\n", ""},
		{"absent flag", "claude", []string{"claude"}, "kubectl get pods", 0, "", ""},
		{"protocol 2", "opencode", []string{"--protocol", "2"}, "kubectl get pods", 2, "", unsupported("2")},
		{"empty protocol", "opencode", []string{"--protocol"}, "kubectl get pods", 2, "", unsupported("")},
		{"forbidden with protocol", "claude", []string{"claude", "--protocol", "1"}, forbidden, 2, "", messages.Refusal + "\n"},
		{"forbidden without protocol", "claude", []string{"claude"}, forbidden, 2, "", messages.Refusal + "\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			in := strings.NewReader(callInput(t, tc.format, tc.cmd))
			code := RunArgs(tc.args, in, &out, &errOut, false)
			if code != tc.code || out.String() != tc.out || errOut.String() != tc.errOut {
				t.Fatalf("code %d, stdout %q, stderr %q; want %d, %q and %q",
					code, out.String(), errOut.String(), tc.code, tc.out, tc.errOut)
			}
		})
	}
}
