package checks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// logWith writes a 200 line build log in the temporary folder, with the error
// at line 40 when withError is set.
func logWith(t *testing.T, withError bool) string {
	t.Helper()
	lines := make([]string, 200)
	for i := 0; i < 200; i++ {
		if withError && i == 39 {
			lines[i] = `ERROR: failed to solve: process "x"`
		} else {
			lines[i] = "line " + itoa(i+1) + " without error"
		}
	}
	log := filepath.Join(t.TempDir(), "journal.log")
	_ = os.MkdirAll(filepath.Dir(log), 0o755)
	if err := os.WriteFile(log, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return log
}

// fakeBuild returns a build command failing once on a corrupt download, then
// succeeding, and counting its runs in counter.
func fakeBuild(t *testing.T, counter string) []string {
	script := "echo run >> " + counter + "; if grep -q one " + filepath.Join(t.TempDir(), "state") + "; then echo ok; exit 0; fi; echo 'The archive was corrupt and has been removed!'; echo one > " + filepath.Join(t.TempDir(), "state") + "; exit 1"
	return []string{"sh", "-c", script}
}

// TestPrintLogErrors checks the error lines and the tail of a build log.
func TestPrintLogErrors(t *testing.T) {
	log := logWith(t, true)
	got, code := PrintLogErrors(log, 60, 20)
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(got, "    40:ERROR: failed to solve: process \"x\"") {
		t.Fatalf("got %q, want the error line with its number", got)
	}
	if !strings.Contains(got, "    line 200 without error") {
		t.Fatalf("got %q, want the tail of the log", got)
	}
}

// TestPrintLogErrorsWithoutErrorKeepsOnlyTheTail checks that a log without
// error prints only its tail.
func TestPrintLogErrorsWithoutErrorKeepsOnlyTheTail(t *testing.T) {
	log := logWith(t, false)
	got, _ := PrintLogErrors(log, 60, 20)
	if strings.Contains(got, "ERROR") {
		t.Fatalf("got %q, want no error line", got)
	}
	if strings.Contains(got, "line 140 ") {
		t.Fatalf("got %q, want only the tail of the log", got)
	}
}

// TestPrintLogErrorsAbsentLogIsSilent checks that an absent log prints nothing
// and returns success.
func TestPrintLogErrorsAbsentLogIsSilent(t *testing.T) {
	got, code := PrintLogErrors(filepath.Join(t.TempDir(), "absent.log"), 60, 20)
	if code != 0 || got != "" {
		t.Fatalf("got %q, code %d, want empty text and code 0", got, code)
	}
}

// TestPrintLogErrorsLimitsTheErrorLines checks that at most maxErrors error
// lines are printed.
func TestPrintLogErrorsLimitsTheErrorLines(t *testing.T) {
	dir := t.TempDir()
	var lines []string
	for i := 1; i <= 30; i++ {
		lines = append(lines, "ERROR: failed to solve number "+itoa(i))
	}
	for i := 31; i <= 100; i++ {
		lines = append(lines, "line "+itoa(i)+" without error")
	}
	log := filepath.Join(dir, "journal.log")
	_ = os.MkdirAll(filepath.Dir(log), 0o755)
	if err := os.WriteFile(log, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, _ := PrintLogErrors(log, 60, 20)
	if !strings.Contains(got, "ERROR: failed to solve number 20") {
		t.Fatalf("got %q, want the 20th error line", got)
	}
	if strings.Contains(got, "ERROR: failed to solve number 21") {
		t.Fatalf("got %q, want at most 20 error lines", got)
	}
}

// TestBuildWithRetrySuccessOnFirstRun checks that a first successful build
// needs no retry.
func TestBuildWithRetrySuccessOnFirstRun(t *testing.T) {
	log := filepath.Join(t.TempDir(), "journal.log")
	code, out := BuildWithRetry(log, []string{"sh", "-c", "echo ok"}, 0)
	if code != 0 || out != "" {
		t.Fatalf("code %d, out %q, want 0 and no message", code, out)
	}
	content, err := os.ReadFile(log)
	if err != nil || string(content) != "ok\n" {
		t.Fatalf("log %q, err %v, want %q", content, err, "ok\n")
	}
}

// TestBuildWithRetryCorruptOnceThenSuccess checks a single retry after a
// corrupt download, without hiding the second run success.
func TestBuildWithRetryCorruptOnceThenSuccess(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "journal.log")
	runs := filepath.Join(dir, "runs")
	state := filepath.Join(dir, "state")
	script := "echo run >> " + runs + "; if grep -q one " + state + "; then echo ok; exit 0; fi; echo 'The archive was corrupt and has been removed!'; echo one > " + state + "; exit 1"
	_ = os.MkdirAll(filepath.Dir(state), 0o755)
	if err := os.WriteFile(state, []byte("0"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _ := BuildWithRetry(log, []string{"sh", "-c", script}, 0); code != 0 {
		t.Fatalf("code %d, want 0 after the single retry", code)
	}
	content, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	want := "The archive was corrupt and has been removed!\n=== retry of the build in 0s: corrupt download ===\nok\n"
	if string(content) != want {
		t.Fatalf("log %q, want %q", content, want)
	}
	if got := len(strings.Split(strings.TrimSpace(string(mustRead(t, runs))), "\n")); got != 2 {
		t.Fatalf("counter %q, want 2 runs", mustRead(t, runs))
	}
}

// TestBuildWithRetryCorruptTwiceKeepsTheFailure checks that a second corrupt
// run fails without a third run.
func TestBuildWithRetryCorruptTwiceKeepsTheFailure(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "journal.log")
	runs := filepath.Join(dir, "runs")
	script := "echo run >> " + runs + "; echo 'The archive was corrupt'; echo two > " + filepath.Join(dir, "state") + "; exit 1"
	if code, _ := BuildWithRetry(log, []string{"sh", "-c", script}, 0); code == 0 {
		t.Fatal("the failing build must keep its failure")
	}
	if got := len(strings.Split(strings.TrimSpace(string(mustRead(t, runs))), "\n")); got != 2 {
		t.Fatalf("counter %q, want 2 runs", mustRead(t, runs))
	}
}

// TestBuildWithRetryOtherErrorKeepsTheFailure checks that an error other than a
// corrupt download is not retried.
func TestBuildWithRetryOtherErrorKeepsTheFailure(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "journal.log")
	runs := filepath.Join(dir, "runs")
	script := "echo run >> " + runs + "; echo 'ERROR: Feature failed to install'; exit 1"
	if code, _ := BuildWithRetry(log, []string{"sh", "-c", script}, 0); code == 0 {
		t.Fatal("the failing build must keep its failure")
	}
	if got := len(strings.Split(strings.TrimSpace(string(mustRead(t, runs))), "\n")); got != 1 {
		t.Fatalf("counter %q, want 1 run", mustRead(t, runs))
	}
}

// TestBuildWithRetryOldCorruptLineIsIgnored checks that a corrupt line already
// in the log before the run does not count as a new corrupt download.
func TestBuildWithRetryOldCorruptLineIsIgnored(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "journal.log")
	_ = os.MkdirAll(filepath.Dir(log), 0o755)
	if err := os.WriteFile(log, []byte("The archive was corrupt (old run)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runs := filepath.Join(dir, "runs")
	script := "echo run >> " + runs + "; echo 'ERROR: something else'; exit 1"
	if code, _ := BuildWithRetry(log, []string{"sh", "-c", script}, 0); code == 0 {
		t.Fatal("the failing build must keep its failure")
	}
	if got := len(strings.Split(strings.TrimSpace(string(mustRead(t, runs))), "\n")); got != 1 {
		t.Fatalf("counter %q, want 1 run", mustRead(t, runs))
	}
}

// TestBuildWithRetryAnnouncesTheWait checks that the retry announces the wait
// of the retry.
func TestBuildWithRetryAnnouncesTheWait(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "journal.log")
	script := "echo run >> " + filepath.Join(dir, "runs") + "; echo 'The archive was corrupt'; echo two > " + filepath.Join(dir, "state") + "; exit 1"
	if code, _ := BuildWithRetry(log, []string{"sh", "-c", script}, 1); code == 0 {
		t.Fatal("the failing build must keep its failure")
	}
	content, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(content), "=== retry of the build in 1s: corrupt download ===") {
		t.Fatalf("log %q, want the retry line", content)
	}
}

// TestBuildWithRetryAbsentLogSucceeds checks that an absent log with a
// successful build writes no error.
func TestBuildWithRetryAbsentLogSucceeds(t *testing.T) {
	code, out := BuildWithRetry(filepath.Join(t.TempDir(), "not-yet.log"), []string{"sh", "-c", "echo ok; exit 0"}, 0)
	if code != 0 || out != "" {
		t.Fatalf("code %d, out %q, want 0 and no message", code, out)
	}
}

// mustRead reads a file from the temporary folder and fails the test on error.
func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return content
}
