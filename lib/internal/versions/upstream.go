package versions

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// upstreamTimeout bounds how long a real upstream request may wait for a
// response, so a stalled source fails instead of hanging a check.
const upstreamTimeout = 30 * time.Second

// upstreamUserAgent identifies requests sent by this package, which helps
// public APIs distinguish automated checks from anonymous traffic.
const upstreamUserAgent = "devzone-versions"

// maxUpstreamBytes caps the body read from an upstream source so a broken or
// hostile response cannot consume unbounded memory.
const maxUpstreamBytes int64 = 32 << 20

// errNonHTTPSUpstream is returned before any request, including redirects, to
// a source that is not served over HTTPS.
var errNonHTTPSUpstream = errors.New("versions: refusing non-https URL")

// Upstream fetches the raw body of a URL. Tests provide a fake implementation
// so version checks stay hermetic and never reach the network.
type Upstream interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// HTTPUpstream fetches URLs over HTTPS with a bounded timeout, an explicit
// user agent, and a bounded body. It refuses to follow a redirect to a
// non-HTTPS target.
type HTTPUpstream struct {
	// Client performs the HTTP request. When nil, a client with a reasonable
	// timeout is used.
	Client *http.Client
	// MaxBytes caps the body length. Zero selects maxUpstreamBytes.
	MaxBytes int64
}

// httpsRedirectPolicy keeps an existing redirect policy when present and
// rejects any target that would leave HTTPS.
func httpsRedirectPolicy(policy func(*http.Request, []*http.Request) error) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if !strings.EqualFold(req.URL.Scheme, "https") {
			return errNonHTTPSUpstream
		}
		if policy != nil {
			return policy(req, via)
		}
		return nil
	}
}

// Get reads the body of rawURL, accepting only HTTPS and bounded responses. It
// returns an error for any status at or above 400, because an error response
// is not a version source to guess from.
func (u HTTPUpstream) Get(ctx context.Context, rawURL string) ([]byte, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") {
		return nil, errNonHTTPSUpstream
	}
	client := &http.Client{Timeout: upstreamTimeout}
	if u.Client != nil {
		*client = *u.Client
	}
	client.CheckRedirect = httpsRedirectPolicy(client.CheckRedirect)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("versions: build request for %s: %w", rawURL, err)
	}
	req.Header.Set("User-Agent", upstreamUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("versions: get %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return nil, fmt.Errorf("versions: get %s: status %d", rawURL, resp.StatusCode)
	}
	limit := u.MaxBytes
	if limit <= 0 {
		limit = maxUpstreamBytes
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("versions: read %s: %w", rawURL, err)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("versions: get %s: response too large (over %d bytes)", rawURL, limit)
	}
	return body, nil
}
