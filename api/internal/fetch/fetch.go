// Package fetch gets one bounded HTTP response, the way every ingest source reads the web.
package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// ErrResponse is an answer that is not a 200 or is larger than allowed.
var ErrResponse = errors.New("unexpected response")

const userAgent = "starship-catalog-ingest/1.0"

// Get returns target's body and Content-Type, failing on any status but 200 or a body over limit
// bytes (read no further than that).
func Get(ctx context.Context, client *http.Client, target string, limit int64) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return nil, "", fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("get %s: %w", target, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("%w: %s answered %d", ErrResponse, target, resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, "", fmt.Errorf("read %s: %w", target, err)
	}
	if int64(len(body)) > limit {
		return nil, "", fmt.Errorf("%w: %s is larger than %d bytes", ErrResponse, target, limit)
	}

	return body, resp.Header.Get("Content-Type"), nil
}
