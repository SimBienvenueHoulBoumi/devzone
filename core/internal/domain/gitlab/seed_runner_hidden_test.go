package gitlab

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// hiddenRunnerToken is recognizable in outputs and arguments when leaked.
const hiddenRunnerToken = "glrt-SECRETVALUE123"

// TestSeedRunnerTokenAndSecretNeverLeak checks that the runner token never
// appears in the command output or in any argument of the fake runner, whether
// the cluster token is kept, refused or absent; the manifest on stdin is fine.
func TestSeedRunnerTokenAndSecretNeverLeak(t *testing.T) {
	cases := []struct {
		name         string
		verifyStatus int
		clusterToken string
		wantFile     string
	}{
		{"kept", http.StatusOK, hiddenRunnerToken, ""},
		{"refused", http.StatusForbidden, hiddenRunnerToken, hiddenRunnerToken},
		{"absent", http.StatusOK, "", hiddenRunnerToken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.programSeed()
			f.programClusterRunnerToken(tc.clusterToken)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch {
				case req.URL.Path == "/api/v4/runners/verify":
					w.WriteHeader(tc.verifyStatus)
				case strings.HasSuffix(req.URL.Path, "user/runners"):
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(`{"token":"` + hiddenRunnerToken + `"}`))
				default:
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(`{"id":42}`))
				}
			}))
			t.Cleanup(srv.Close)
			testBaseURL = srv.URL
			t.Cleanup(func() { testBaseURL = "" })

			r := newRun(context.Background(), f.opts())
			if code := r.seedRunnerToken("root-token"); code != 0 {
				t.Fatalf("seedRunnerToken: code = %d, stderr = %q", code, f.errStr())
			}
			if code := r.seedRunnerSecret(); code != 0 {
				t.Fatalf("seedRunnerSecret: code = %d, stderr = %q", code, f.errStr())
			}
			if got := f.readFile(".devzone/secrets/gitlab/runner-token"); got != tc.wantFile {
				t.Errorf("runner-token = %q, want %q", got, tc.wantFile)
			}
			if len(f.r.Calls()) == 0 {
				t.Fatal("no fake runner calls recorded")
			}
			assertNoRunnerTokenLeak(t, f)
		})
	}
}

// assertNoRunnerTokenLeak checks stdout, stderr and every argument recorded by
// the fake runner; standard input is the Secret manifest and may hold the token.
func assertNoRunnerTokenLeak(t *testing.T, f *fixture) {
	t.Helper()
	if strings.Contains(f.outStr(), hiddenRunnerToken) {
		t.Error("runner token in stdout")
	}
	if strings.Contains(f.errStr(), hiddenRunnerToken) {
		t.Error("runner token in stderr")
	}
	for _, call := range f.r.Calls() {
		if strings.Contains(strings.Join(call.Args, " "), hiddenRunnerToken) {
			t.Errorf("runner token in the arguments of %s", call.Name)
		}
	}
}
