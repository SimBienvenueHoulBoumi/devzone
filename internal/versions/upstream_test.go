package versions

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// TestHTTPUpstreamTLSResponse checks that an injected TLS test client can read
// a normal HTTPS response through a bounded upstream.
func TestHTTPUpstreamTLSResponse(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, "1.27.4")
	}))
	defer srv.Close()

	up := HTTPUpstream{Client: srv.Client()}
	got, err := up.Get(context.Background(), srv.URL+"/version")
	if err != nil || string(got) != "1.27.4" {
		t.Fatalf("Get = %q, %v, want 1.27.4", got, err)
	}
	if calls.Load() != 1 {
		t.Errorf("server calls = %d, want 1", calls.Load())
	}
}

// TestHTTPUpstreamMaxBytes checks that a body over the configured cap is
// refused with a clear error, using a small cap so the test stays fast.
func TestHTTPUpstreamMaxBytes(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, strings.Repeat("x", 64))
	}))
	defer srv.Close()

	up := HTTPUpstream{Client: srv.Client(), MaxBytes: 8}
	_, err := up.Get(context.Background(), srv.URL+"/large")
	if err == nil || !strings.Contains(err.Error(), "response too large") {
		t.Fatalf("Get error = %v, want response too large", err)
	}
}

// TestHTTPUpstreamStatus checks that an error status is reported instead of
// being returned as if it were a version source.
func TestHTTPUpstreamStatus(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()

	up := HTTPUpstream{Client: srv.Client()}
	_, err := up.Get(context.Background(), srv.URL+"/missing")
	if err == nil || !strings.Contains(err.Error(), "status 404") {
		t.Fatalf("Get error = %v, want status 404", err)
	}
}

// TestHTTPUpstreamRefusesPlainHTTP checks that a non-HTTPS URL is rejected
// before the request is sent, so the server receives nothing at all.
func TestHTTPUpstreamRefusesPlainHTTP(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, "1.27.4")
	}))
	defer srv.Close()

	up := HTTPUpstream{Client: srv.Client()}
	_, err := up.Get(context.Background(), "http://"+srv.Listener.Addr().String()+"/version")
	if err == nil || !strings.Contains(err.Error(), "versions: refusing non-https URL") {
		t.Fatalf("Get error = %v, want non-https refusal", err)
	}
	if calls.Load() != 0 {
		t.Errorf("server calls = %d, want 0", calls.Load())
	}
}

// TestHTTPUpstreamRefusesPlainHTTPRedirect checks that a redirect to a
// non-HTTPS target is refused before that target receives a request.
func TestHTTPUpstreamRefusesPlainHTTPRedirect(t *testing.T) {
	var targetCalls atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetCalls.Add(1)
		fmt.Fprint(w, "escaped")
	}))
	defer target.Close()

	redirect := httptest.NewTLSServer(http.RedirectHandler(target.URL+"/escape", http.StatusFound))
	defer redirect.Close()

	up := HTTPUpstream{Client: redirect.Client()}
	_, err := up.Get(context.Background(), redirect.URL+"/start")
	if err == nil || !strings.Contains(err.Error(), "versions: refusing non-https URL") {
		t.Fatalf("Get error = %v, want non-https redirect refusal", err)
	}
	if targetCalls.Load() != 0 {
		t.Errorf("redirect target calls = %d, want 0", targetCalls.Load())
	}
}
