package guard

import (
	"bytes"
	"fmt"
	"io"
)

// ProtocolOne is the only announced protocol version the guard accepts.
const ProtocolOne = "1"

// AllowLine is the exact success line written in protocol mode. Callers and
// tests share this single definition so the announcement cannot drift.
const AllowLine = "devzone-guard/1 allow"

// RunProtocol checks one tool call and announces the result in protocol mode.
// An unknown protocol is refused before the call is inspected. Empty,
// unreadable, or unknown calls are refused; well-formed non-shell calls are
// allowed; shell calls are inspected like Run. The allow line is written only
// after the call has been authorized.
func RunProtocol(in io.Reader, format, protocol string, allowHost bool, out, errOut io.Writer, messages Messages) int {
	if protocol != ProtocolOne {
		fmt.Fprintf(errOut, "devzone guard: unsupported protocol %q; update devzone\n", protocol)
		return 2
	}
	data, err := io.ReadAll(in)
	if err != nil || len(bytes.TrimSpace(data)) == 0 {
		fmt.Fprintln(errOut, UnreadableCallMessage)
		return 2
	}
	call := decodeCall(data, format)
	switch call.kind {
	case callUnreadable, callUnknown:
		fmt.Fprintln(errOut, UnreadableCallMessage)
		return 2
	case callNonShell:
		fmt.Fprintln(out, AllowLine)
		return 0
	case callShell:
		code := inspectShell(call.command, allowHost, errOut, messages)
		if code != 0 {
			return code
		}
		fmt.Fprintln(out, AllowLine)
		return 0
	default:
		fmt.Fprintln(errOut, UnreadableCallMessage)
		return 2
	}
}

// inspectShell applies the frozen shell-command refusals and returns the guard
// exit code. It is shared so protocol mode and Run evaluate shell commands the
// same way.
func inspectShell(command string, allowHost bool, errOut io.Writer, messages Messages) int {
	if KubeForbidden(command) {
		fmt.Fprintln(errOut, messages.KubeRefusal)
		return 2
	}
	if allowHost {
		return 0
	}
	if CommandForbidden(command) {
		fmt.Fprintln(errOut, messages.Refusal)
		return 2
	}
	return 0
}
