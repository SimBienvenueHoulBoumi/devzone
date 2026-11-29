package guard

import (
	"bytes"
	"strings"
	"testing"
)

// TestProtocolRefusesUnreadableCalls checks that protocol mode fails closed on
// empty, malformed, or unrecognized tool calls in both formats.
func TestProtocolRefusesUnreadableCalls(t *testing.T) {
	messages := DefaultMessages()
	inputs := []struct {
		name  string
		input string
	}{
		{name: "empty", input: ""},
		{name: "spaces", input: "   \n\t  "},
		{name: "truncated json", input: `{"tool":"bash","args":{"command":"kubectl get pods"`},
		{name: "not json", input: "plain text"},
		{name: "json without tool name", input: `{"args":{"command":"kubectl get pods"}}`},
		{name: "unknown tool name with payload", input: `{"tool":"","args":{"command":"kubectl get pods"}}`},
		{name: "empty object", input: `{}`},
	}
	for _, format := range []string{"opencode", "claude"} {
		for _, tc := range inputs {
			t.Run(format+"/"+tc.name, func(t *testing.T) {
				var out, errOut bytes.Buffer
				code := RunProtocol(strings.NewReader(tc.input), format, ProtocolOne, false, &out, &errOut, messages)
				if code != 2 || out.Len() != 0 || errOut.String() != UnreadableCallMessage+"\n" {
					t.Fatalf("code %d, stdout %q, stderr %q; want 2, no stdout and %q",
						code, out.String(), errOut.String(), UnreadableCallMessage+"\n")
				}
			})
		}
	}
}

// TestProtocolAllowsWellFormedNonShellCalls checks that protocol mode allows
// recognized non-shell tools without inspecting their payload.
func TestProtocolAllowsWellFormedNonShellCalls(t *testing.T) {
	messages := DefaultMessages()
	for _, format := range []string{"opencode", "claude"} {
		var input string
		if format == "claude" {
			input = `{"tool_name":"Write","tool_input":{"content":"kubectl get pods","file_path":"x"}}`
		} else {
			input = `{"tool":"write","args":{"content":"kubectl get pods","filePath":"x"}}`
		}
		t.Run(format, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := RunProtocol(strings.NewReader(input), format, ProtocolOne, false, &out, &errOut, messages)
			if code != 0 || out.String() != AllowLine+"\n" || errOut.Len() != 0 {
				t.Fatalf("code %d, stdout %q, stderr %q; want 0, %q and no stderr",
					code, out.String(), errOut.String(), AllowLine+"\n")
			}
		})
	}
}

// TestProtocolShellCallsKeepInspection checks that protocol mode still inspects
// well-formed shell calls and only announces the exact allow line on success.
func TestProtocolShellCallsKeepInspection(t *testing.T) {
	messages := DefaultMessages()
	forbidden := "\x64\x6f\x63\x6b\x65\x72" + " ps"
	for _, format := range []string{"opencode", "claude"} {
		t.Run(format+"/allowed", func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := RunProtocol(strings.NewReader(callInput(t, format, "kubectl get pods")),
				format, ProtocolOne, false, &out, &errOut, messages)
			if code != 0 || out.String() != AllowLine+"\n" || errOut.Len() != 0 {
				t.Fatalf("code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
			}
		})
		t.Run(format+"/forbidden", func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := RunProtocol(strings.NewReader(callInput(t, format, forbidden)),
				format, ProtocolOne, false, &out, &errOut, messages)
			if code != 2 || out.Len() != 0 || errOut.String() != messages.Refusal+"\n" {
				t.Fatalf("code %d, stdout %q, stderr %q; want refusal", code, out.String(), errOut.String())
			}
		})
	}
}
