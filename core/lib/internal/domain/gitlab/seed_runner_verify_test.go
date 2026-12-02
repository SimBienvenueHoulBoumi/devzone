package gitlab

import (
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/SimBienvenueHoulBoumi/devzone/lib/internal/framework/exec"
)

// programClusterRunnerToken programs the fake kubectl read of the runner-token
// key of the gitlab-runner-secret of the cluster.
func (f *fixture) programClusterRunnerToken(token string) {
	f.r.On("kubectl", []string{"--context", "devzone", "get", "secret", "-n", "devzone-gitlab",
		"gitlab-runner-secret", "-o", "jsonpath={.data.runner-token}"},
		exec.Result{Stdout: []byte(base64.StdEncoding.EncodeToString([]byte(token)))})
}

// countRunnerSecretWrites returns the number of Secret changes recorded by the
// fake runner (creation of the manifest, apply and rollout restart).
func countRunnerSecretWrites(f *fixture) int {
	writes := 0
	for _, call := range f.calls() {
		if strings.Contains(call, "create secret generic gitlab-runner-secret") ||
			strings.Contains(call, "rollout restart deployment") {
			writes++
		}
	}
	return writes
}

// TestSeedRunnerTokenVerifyUsesPost checks that the token of the Secret of the
// cluster is verified with a POST and that the codes 200, 403, 404 and 500
// keep, recreate and stop the seed.
func TestSeedRunnerTokenVerifyUsesPost(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		wantCode int
		wantErr  string
		wantFile string
	}{
		{"200 kept", http.StatusOK, 0, "", ""},
		{"403 recreated", http.StatusForbidden, 0, "", "token-runner-secret"},
		{"404 recreated", http.StatusNotFound, 0, "", "token-runner-secret"},
		{"500 stopped", http.StatusInternalServerError, 1, "check impossible (code 500)", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			f.programSeed()
			f.programClusterRunnerToken("token-runner-secret")
			var mu sync.Mutex
			method := ""
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/api/v4/runners/verify" {
					mu.Lock()
					method = r.Method
					mu.Unlock()
					w.WriteHeader(tc.status)
					return
				}
				if strings.HasSuffix(r.URL.Path, "user/runners") {
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write([]byte(`{"token":"token-runner-secret"}`))
					return
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"id":42}`))
			}))
			t.Cleanup(srv.Close)
			testBaseURL = srv.URL
			t.Cleanup(func() { testBaseURL = "" })
			if code := f.run("seed"); code != tc.wantCode {
				t.Fatalf("seed: code = %d, want %d, stderr = %q", code, tc.wantCode, f.errStr())
			}
			mu.Lock()
			got := method
			mu.Unlock()
			if got != http.MethodPost {
				t.Errorf("verify method = %q, want POST", got)
			}
			if tc.wantErr != "" && !strings.Contains(f.errStr(), tc.wantErr) {
				t.Errorf("stderr = %q, want %q", f.errStr(), tc.wantErr)
			}
			if got := f.readFile(".devzone/secrets/gitlab/runner-token"); got != tc.wantFile {
				t.Errorf("runner-token = %q, want %q", got, tc.wantFile)
			}
		})
	}
}

// TestSeedRunnerClusterTokenKeptWithoutLocalFile checks that a healthy
// installation keeps its runner when the call runs inside the pod, where the
// local copy of the token does not exist: the decision must come from the
// Secret of the cluster.
func TestSeedRunnerClusterTokenKeptWithoutLocalFile(t *testing.T) {
	f := newFixture(t)
	f.programSeed()
	f.programClusterRunnerToken("token-runner-secret")
	var mu sync.Mutex
	creates, verified := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		if strings.HasSuffix(r.URL.Path, "user/runners") {
			creates++
		}
		if r.URL.Path == "/api/v4/runners/verify" {
			verified++
		}
		mu.Unlock()
		switch {
		case r.URL.Path == "/api/v4/runners/verify" && string(body) == "token=token-runner-secret":
			w.WriteHeader(http.StatusOK)
		case strings.HasSuffix(r.URL.Path, "user/runners"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"token":"token-runner-secret"}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":42}`))
		}
	}))
	t.Cleanup(srv.Close)
	testBaseURL = srv.URL
	t.Cleanup(func() { testBaseURL = "" })
	if code := f.run("seed"); code != 0 {
		t.Fatalf("seed: code = %d, stderr = %q", code, f.errStr())
	}
	mu.Lock()
	gotCreates, gotVerified := creates, verified
	mu.Unlock()
	if gotCreates != 0 {
		t.Errorf("runner creations = %d, want 0", gotCreates)
	}
	if gotVerified != 1 {
		t.Errorf("verify calls = %d, want 1", gotVerified)
	}
	if got := countRunnerSecretWrites(f); got != 0 {
		t.Errorf("Secret writes = %d, want 0: %v", got, f.calls())
	}
	if got := f.readFile(".devzone/secrets/gitlab/runner-token"); got != "" {
		t.Errorf("local runner-token written = %q, want empty", got)
	}
	assertRunnerTokenHidden(t, f, "token-runner-secret")
}
