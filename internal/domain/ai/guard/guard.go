package guard

import (
	"bytes"
	"encoding/json"
	"io"
)

// UnreadableCallMessage is the protocol refusal written when the guard cannot
// read or recognize a tool call. It is shared so callers never drift.
const UnreadableCallMessage = "devzone guard: unreadable tool call: command refused"

// Messages holds the two refusal texts of `devzone ai guard`, kept identical
// to the frozen wording shown to agents.
type Messages struct {
	Refusal     string
	KubeRefusal string
}

// DefaultMessages returns the frozen messages of the guard.
func DefaultMessages() Messages {
	return Messages{Refusal: refusal, KubeRefusal: kubeRefusal}
}

// callKind describes how a decoded tool call should be treated.
type callKind int

const (
	callUnreadable callKind = iota
	callUnknown
	callNonShell
	callShell
)

// decodedCall is the shared result of decoding one tool call in one format.
type decodedCall struct {
	kind    callKind
	command string
}

// Run checks one tool call read from in. It writes a refusal to errOut and
// returns 2 when a command is blocked, 0 otherwise. The administrator context
// refusal comes first; the host override only concerns the other commands.
func Run(in io.Reader, format string, allowHost bool, errOut io.Writer, messages Messages) int {
	data, err := io.ReadAll(in)
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		return 0
	}
	call := decodeCall(data, format)
	if call.kind != callShell {
		return 0
	}
	return inspectShell(call.command, allowHost, errOut, messages)
}

// decodeCall extracts the format-specific tool call shape. It returns a kind
// so Run keeps its frozen behavior while protocol mode can refuse unreadable or
// unknown input without reimplementing the decoder.
func decodeCall(data []byte, format string) decodedCall {
	var doc struct {
		Tool      json.RawMessage `json:"tool"`
		ToolName  json.RawMessage `json:"tool_name"`
		Args      json.RawMessage `json:"args"`
		ToolInput json.RawMessage `json:"tool_input"`
	}
	if json.Unmarshal(data, &doc) != nil {
		return decodedCall{kind: callUnreadable}
	}
	toolRaw, inner := doc.Tool, doc.Args
	if format == "claude" {
		toolRaw, inner = doc.ToolName, doc.ToolInput
	}
	if len(toolRaw) == 0 {
		return decodedCall{kind: callUnknown}
	}
	var tool string
	if json.Unmarshal(toolRaw, &tool) != nil || tool == "" {
		return decodedCall{kind: callUnknown}
	}
	if len(inner) == 0 || inner[0] != '{' {
		return decodedCall{kind: callUnknown}
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(inner, &fields) != nil {
		return decodedCall{kind: callUnknown}
	}
	if !isShellTool(tool) {
		return decodedCall{kind: callNonShell}
	}
	raw, ok := fields["command"]
	if !ok {
		return decodedCall{kind: callUnknown}
	}
	var cmd string
	if json.Unmarshal(raw, &cmd) != nil || cmd == "" {
		return decodedCall{kind: callUnknown}
	}
	return decodedCall{kind: callShell, command: cmd}
}

// isShellTool reports whether the tool name selects a shell command the guard
// must inspect.
func isShellTool(tool string) bool {
	return tool == "bash" || tool == "shell" || tool == "Bash"
}
