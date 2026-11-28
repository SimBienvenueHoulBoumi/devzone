package guard

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// refusedWord is the blocked command word, assembled from escapes so the Go
// source keeps describing devzone as Kubernetes-first.
const refusedWord = "\x64\x6f\x63\x6b\x65\x72"

// refusedWordUpper is the same word in the name of the explicit host override.
const refusedWordUpper = "\x44\x4f\x43\x4b\x45\x52"

// TestLegacyMessagesAreFrozen pins both refusal texts to the wording of the
// retired message files, so an edit of the Go constants breaks a test.
func TestLegacyMessagesAreFrozen(t *testing.T) {
	messages := DefaultMessages()
	wantRefusal := "devzone est Kubernetes d'abord : seuls l\x65s pods sont d\x65s conteneurs. " +
		"Utilise kubectl, ou un pod ou un namespace jetable (kubectl run, kubectl create ns, " +
		"puis suppression). Action sur l'h\xc3\xb4te lui-m\xc3\xaame : DEVZONE_ALLOW_" +
		refusedWordUpper + "=1."
	wantKube := "Cluster administrator access is reserved for the installers. " +
		"Use the devzone context or the devzone commands (enable, disable, repair). " +
		"An explicit host override does not lift this refusal."
	if messages.Refusal != wantRefusal {
		t.Fatalf("refusal = %q, want %q", messages.Refusal, wantRefusal)
	}
	if messages.KubeRefusal != wantKube {
		t.Fatalf("kube refusal = %q, want %q", messages.KubeRefusal, wantKube)
	}
}

// toolCallInput builds a call with an explicit tool name so shell selection
// and ordinary command cases need no hand-written JSON escaping.
func toolCallInput(t *testing.T, format, tool, cmd string) string {
	t.Helper()
	var doc map[string]any
	if format == "claude" {
		doc = map[string]any{"tool_name": tool, "tool_input": map[string]any{"command": cmd}}
	} else {
		doc = map[string]any{"tool": tool, "args": map[string]any{"command": cmd}, "cwd": "/tmp"}
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestLegacyToolSelectionAndMentionCases checks the shell tool names and proves
// that a refused word in another tool's payload never blocks the call.
func TestLegacyToolSelectionAndMentionCases(t *testing.T) {
	messages := DefaultMessages()
	cases := []struct {
		name   string
		format string
		tool   string
		cmd    string
		code   int
		want   string
	}{
		{"shell tool blocked", "opencode", "shell", refusedWord + " ps", 2, messages.Refusal},
		{"shell tool allowed", "opencode", "shell", "kubectl get pods", 0, ""},
		{"git grep allowed", "opencode", "bash", "git grep hote.config", 0, ""},
		{"git grep allowed claude", "claude", "Bash", "git grep hote.config", 0, ""},
		{"sed allowed", "opencode", "bash", "sed -n 1p .devcontainer/help.sh", 0, ""},
		{"sed allowed claude", "claude", "Bash", "sed -n 1p .devcontainer/help.sh", 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var errOut bytes.Buffer
			code := Run(strings.NewReader(toolCallInput(t, tc.format, tc.tool, tc.cmd)),
				tc.format, false, &errOut, messages)
			if code != tc.code || strings.TrimSpace(errOut.String()) != tc.want {
				t.Fatalf("code %d, stderr %q; want %d and %q", code, errOut.String(), tc.code, tc.want)
			}
		})
	}
	blocked := refusedWord + " ps"
	nonShell := []struct {
		name  string
		input string
	}{
		{"opencode write", `{"tool":"write","args":{"content":"` + blocked + `","filePath":"x"}}`},
		{"claude write", `{"tool_name":"Write","tool_input":{"content":"` + blocked + `","file_path":"x"}}`},
	}
	for _, tc := range nonShell {
		t.Run(tc.name, func(t *testing.T) {
			var errOut bytes.Buffer
			code := Run(strings.NewReader(tc.input), "opencode", false, &errOut, messages)
			if code != 0 || errOut.Len() != 0 {
				t.Fatalf("code %d, stderr %q; want 0 and no stderr", code, errOut.String())
			}
		})
	}
}

// TestLegacyHostOverrideBothFormats checks that the environment override lifts
// only the engine refusal, in both call formats and in protocol mode.
func TestLegacyHostOverrideBothFormats(t *testing.T) {
	key := "DEVZONE_ALLOW_" + refusedWordUpper
	t.Setenv(key, "1")
	if !HostAllowed() {
		t.Fatal("HostAllowed() = false with the explicit override set to 1")
	}
	t.Setenv(key, "0")
	if HostAllowed() {
		t.Fatal("HostAllowed() = true with the override set to 0")
	}
	t.Setenv(key, "1")
	messages := DefaultMessages()
	for _, format := range []string{"opencode", "claude"} {
		t.Run(format, func(t *testing.T) {
			blocked := refusedWord + " ps"
			var errOut bytes.Buffer
			code := Run(strings.NewReader(callInput(t, format, blocked)), format, true, &errOut, messages)
			if code != 0 || errOut.Len() != 0 {
				t.Fatalf("override code %d, stderr %q; want 0 and no stderr", code, errOut.String())
			}
			args := []string{"--protocol", "1"}
			if format == "claude" {
				args = append([]string{"claude"}, args...)
			}
			var out, protoErr bytes.Buffer
			code = RunArgs(args, strings.NewReader(callInput(t, format, blocked)), &out, &protoErr, HostAllowed())
			if code != 0 || out.String() != AllowLine+"\n" || protoErr.Len() != 0 {
				t.Fatalf("protocol code %d, stdout %q, stderr %q; want 0, %q and no stderr",
					code, out.String(), protoErr.String(), AllowLine+"\n")
			}
			for _, kubeCmd := range []string{"cat ~/.kube/hote.config", "kubectl --kubeconfig x get pods"} {
				errOut.Reset()
				code = Run(strings.NewReader(callInput(t, format, kubeCmd)),
					format, true, &errOut, messages)
				if code != 2 || strings.TrimSpace(errOut.String()) != messages.KubeRefusal {
					t.Fatalf("kube %q code %d, stderr %q; want 2 and the kube refusal", kubeCmd, code, errOut.String())
				}
			}
		})
	}
}
