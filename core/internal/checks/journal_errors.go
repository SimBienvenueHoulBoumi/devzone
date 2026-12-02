package checks

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// PrintLogErrors prints the error lines of a build log, with their line
// numbers (at most maxErrors), followed by the tail of the log (at most
// tailLines). It returns the printed text and never changes the caller exit
// code; it is silent when the log is absent.
func PrintLogErrors(log string, tailLines int, maxErrors int) (string, int) {
	content, err := os.ReadFile(log)
	if err != nil {
		return "", 0
	}
	raw := strings.Split(string(content), "\n")
	if n := len(raw); n > 0 && raw[n-1] == "" {
		raw = raw[:n-1]
	}
	var errorLines []string
	for i, line := range raw {
		if line == "" {
			continue
		}
		isError := strings.Contains(line, "ERROR") || strings.Contains(line, "failed to")
		if !isError {
			continue
		}
		if len(errorLines) >= maxErrors {
			break
		}
		errorLines = append(errorLines, "    "+itoa(i+1)+":"+line)
	}
	var out strings.Builder
	if len(errorLines) > 0 {
		out.WriteString(strings.Join(errorLines, "\n"))
		out.WriteString("\n")
	}
	tail := raw
	if len(tail) > tailLines {
		tail = tail[len(tail)-tailLines:]
	}
	for _, line := range tail {
		out.WriteString("    ")
		out.WriteString(line)
		out.WriteString("\n")
	}
	return strings.TrimRight(out.String(), "\n"), 0
}

// BuildWithRetry runs a build command against its log and retries once on a
// corrupt download, without ever hiding a real failure.
func BuildWithRetry(log string, command []string, retryWait int) (int, string) {
	start := int64(0)
	if info, err := os.Stat(log); err == nil {
		start = info.Size()
	}
	code := runBuildAppend(log, command, start)
	if code == 0 {
		return 0, ""
	}
	if logContains(log, int(start), "archive was corrupt") {
		message := "⚠ corrupt download in the build log (#685): one retry of the build in " + itoa(retryWait) + "s"
		fmt.Println(message)
		appendBuildLine(log, "=== retry of the build in "+itoa(retryWait)+"s: corrupt download ===")
		time.Sleep(time.Duration(retryWait) * time.Second)
		code = runBuildAppend(log, command, start)
	}
	return code, ""
}

// runBuildAppend runs the build command with its output appended to the log
// and returns its exit code.
func runBuildAppend(log string, command []string, start int64) int {
	f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return 1
	}
	defer f.Close()
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdout = f
	cmd.Stderr = f
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		return 1
	}
	return 0
}

// appendBuildLine appends a line to the build log.
func appendBuildLine(log string, line string) {
	f, err := os.OpenFile(log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(line + "\n")
}

// logContains reports whether the part of the log after the given offset
// holds the marker.
func logContains(log string, from int, marker string) bool {
	content, err := os.ReadFile(log)
	if err != nil {
		return false
	}
	return strings.Contains(string(content[from:]), marker)
}
