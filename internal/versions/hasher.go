package versions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// maxArchiveBytes caps the archive a Hasher may read. It is larger than the
// metadata cap of Upstream because tool archives, such as the Go one, are tens
// of megabytes and must still be read as a stream.
const maxArchiveBytes int64 = 1 << 30

// archiveTimeout bounds a real archive download. It is long because an archive
// can be large, but finite so a stalled source cannot hang a check.
const archiveTimeout = 10 * time.Minute

// Hasher computes the sha256 of a remote archive. Implementations must stream
// the archive instead of storing it, so a large archive never sits in memory.
type Hasher interface {
	SHA256(ctx context.Context, url string) (string, error)
}

// HTTPHasher streams an HTTPS archive into a sha256 digest. It refuses a
// non-HTTPS URL before sending any request, refuses a redirect that leaves
// HTTPS, and caps the stream so a hostile response cannot run forever.
type HTTPHasher struct {
	// Client performs the HTTP request. When nil, a client with archiveTimeout
	// is used.
	Client *http.Client
	// MaxBytes caps the archive length. Zero selects maxArchiveBytes.
	MaxBytes int64
}

// SHA256 downloads rawURL and returns the lowercase hexadecimal sha256 of its
// body, reading it as a stream and never storing the archive.
func (h HTTPHasher) SHA256(ctx context.Context, rawURL string) (string, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(parsed.Scheme, "https") {
		return "", errNonHTTPSUpstream
	}
	client := &http.Client{Timeout: archiveTimeout}
	if h.Client != nil {
		*client = *h.Client
	}
	client.CheckRedirect = httpsRedirectPolicy(client.CheckRedirect)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("versions: build request for %s: %w", rawURL, err)
	}
	req.Header.Set("User-Agent", upstreamUserAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("versions: get %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("versions: get %s: status %d", rawURL, resp.StatusCode)
	}
	limit := h.MaxBytes
	if limit <= 0 {
		limit = maxArchiveBytes
	}
	digest := sha256.New()
	n, err := io.Copy(digest, io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return "", fmt.Errorf("versions: read %s: %w", rawURL, err)
	}
	if n > limit {
		return "", fmt.Errorf("versions: get %s: archive too large (over %d bytes)", rawURL, limit)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}
