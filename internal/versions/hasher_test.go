package versions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// sha256Hex returns the lowercase hexadecimal sha256 of body.
func sha256Hex(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// fillReader yields the byte 'x' for as long as a caller reads, without ever
// storing the stream, so a large archive can be produced cheaply.
type fillReader struct{}

// Read fills p with 'x' and never reports the end of the stream.
func (fillReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}

// sha256OfFill computes the digest of n bytes of 'x' by streaming them.
func sha256OfFill(n int64) string {
	digest := sha256.New()
	if _, err := io.CopyN(digest, fillReader{}, n); err != nil {
		panic(err)
	}
	return hex.EncodeToString(digest.Sum(nil))
}

// roundTripFunc adapts a function to http.RoundTripper so a test can serve a
// response without a network or a TLS listener.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f for req.
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// chunkReader produces a fixed number of 'x' bytes and records the largest
// buffer it is asked to fill, which reveals a full-archive read.
type chunkReader struct {
	remaining int64
	maxRead   int
}

// Read fills p from the remaining bytes and records the buffer size.
func (c *chunkReader) Read(p []byte) (int, error) {
	if len(p) > c.maxRead {
		c.maxRead = len(p)
	}
	if c.remaining <= 0 {
		return 0, io.EOF
	}
	n := len(p)
	if int64(n) > c.remaining {
		n = int(c.remaining)
	}
	for i := 0; i < n; i++ {
		p[i] = 'x'
	}
	c.remaining -= int64(n)
	return n, nil
}

// TestHTTPHasherTLSResponse checks that a normal HTTPS archive yields the exact
// sha256 of the body that was served.
func TestHTTPHasherTLSResponse(t *testing.T) {
	const body = "archive body"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, body)
	}))
	defer srv.Close()

	hasher := HTTPHasher{Client: srv.Client()}
	got, err := hasher.SHA256(context.Background(), srv.URL+"/archive")
	if err != nil || got != sha256Hex(body) {
		t.Fatalf("SHA256 = %q, %v, want %q", got, err, sha256Hex(body))
	}
}

// TestHTTPHasherMaxBytes checks that an archive over the configured cap is
// refused with a clear error, using a small cap so the test stays fast.
func TestHTTPHasherMaxBytes(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, strings.Repeat("x", 64))
	}))
	defer srv.Close()

	hasher := HTTPHasher{Client: srv.Client(), MaxBytes: 8}
	_, err := hasher.SHA256(context.Background(), srv.URL+"/large")
	if err == nil || !strings.Contains(err.Error(), "archive too large") {
		t.Fatalf("SHA256 error = %v, want archive too large", err)
	}
}

// TestHTTPHasherStatus checks that an error status is reported instead of being
// hashed as if it were an archive.
func TestHTTPHasherStatus(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()

	hasher := HTTPHasher{Client: srv.Client()}
	_, err := hasher.SHA256(context.Background(), srv.URL+"/missing")
	if err == nil || !strings.Contains(err.Error(), "status 404") {
		t.Fatalf("SHA256 error = %v, want status 404", err)
	}
}

// TestHTTPHasherRefusesPlainHTTP checks that a non-HTTPS URL is rejected before
// the request is sent, so the server receives nothing at all.
func TestHTTPHasherRefusesPlainHTTP(t *testing.T) {
	var calls atomic.Int64
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, "archive")
	}))
	defer srv.Close()

	hasher := HTTPHasher{Client: srv.Client()}
	_, err := hasher.SHA256(context.Background(), "http://"+srv.Listener.Addr().String()+"/archive")
	if err == nil || !strings.Contains(err.Error(), "versions: refusing non-https URL") {
		t.Fatalf("SHA256 error = %v, want non-https refusal", err)
	}
	if calls.Load() != 0 {
		t.Errorf("server calls = %d, want 0", calls.Load())
	}
}

// TestHTTPHasherRefusesPlainHTTPRedirect checks that a redirect to a non-HTTPS
// target is refused before that target receives a request.
func TestHTTPHasherRefusesPlainHTTPRedirect(t *testing.T) {
	var targetCalls atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetCalls.Add(1)
		fmt.Fprint(w, "escaped")
	}))
	defer target.Close()

	redirect := httptest.NewTLSServer(http.RedirectHandler(target.URL+"/escape", http.StatusFound))
	defer redirect.Close()

	hasher := HTTPHasher{Client: redirect.Client()}
	_, err := hasher.SHA256(context.Background(), redirect.URL+"/start")
	if err == nil || !strings.Contains(err.Error(), "versions: refusing non-https URL") {
		t.Fatalf("SHA256 error = %v, want non-https redirect refusal", err)
	}
	if targetCalls.Load() != 0 {
		t.Errorf("redirect target calls = %d, want 0", targetCalls.Load())
	}
}

// TestHTTPHasherAcceptsLargeArchive checks that an archive larger than the
// 32 MiB metadata cap is still accepted by the archive hasher.
func TestHTTPHasherAcceptsLargeArchive(t *testing.T) {
	const size = int64(33 << 20)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := io.CopyN(w, fillReader{}, size); err != nil {
			t.Errorf("write archive: %v", err)
		}
	}))
	defer srv.Close()

	hasher := HTTPHasher{Client: srv.Client()}
	got, err := hasher.SHA256(context.Background(), srv.URL+"/large")
	if err != nil {
		t.Fatalf("SHA256 failed on a %d byte archive: %v", size, err)
	}
	if want := sha256OfFill(size); got != want {
		t.Errorf("SHA256 = %q, want %q", got, want)
	}
}

// TestHTTPHasherStreamsLargeArchive proves that a 100 MiB archive is read in
// small chunks: a full-read API would ask for buffers that grow to the archive
// size, while a streamed read keeps a small buffer.
func TestHTTPHasherStreamsLargeArchive(t *testing.T) {
	const size = int64(100 << 20)
	body := &chunkReader{remaining: size}
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(body),
			Header:     make(http.Header),
			Request:    req,
		}, nil
	})}

	hasher := HTTPHasher{Client: client}
	got, err := hasher.SHA256(context.Background(), "https://example.test/archive")
	if err != nil {
		t.Fatalf("SHA256 failed: %v", err)
	}
	if want := sha256OfFill(size); got != want {
		t.Errorf("SHA256 = %q, want %q", got, want)
	}
	if body.maxRead > 64*1024 {
		t.Errorf("largest read = %d bytes, want a small streamed buffer", body.maxRead)
	}
}
