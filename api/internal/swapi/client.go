package swapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

// DefaultBaseURL is the public swapi.tech API.
const DefaultBaseURL = "https://www.swapi.tech/api"

const (
	pageLimit    = "100"
	maxPages     = 20
	maxBodyBytes = 8 << 20
)

// ErrResponse is returned when swapi.tech answers with something other than a page of Starships.
var ErrResponse = errors.New("unexpected swapi response")

// Client fetches Starship records from swapi.tech with plain net/http.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient returns a Client for baseURL (DefaultBaseURL in production) using httpClient.
func NewClient(baseURL string, httpClient *http.Client) Client {
	return Client{baseURL: baseURL, http: httpClient}
}

// FetchRecords returns every Starship record, following pagination.
func (c Client) FetchRecords(ctx context.Context) ([]Record, error) {
	next, err := url.JoinPath(c.baseURL, "starships")
	if err != nil {
		return nil, fmt.Errorf("build swapi url: %w", err)
	}
	next += "?expanded=true&page=1&limit=" + pageLimit
	var records []Record
	for page := 0; next != ""; page++ {
		if page == maxPages {
			return nil, fmt.Errorf("%w: more than %d pages", ErrResponse, maxPages)
		}
		listed, err := c.fetchPage(ctx, next)
		if err != nil {
			return nil, err
		}
		for _, e := range listed.Results {
			records = append(records, Record(e))
		}
		next = ""
		if listed.Next != nil {
			next = *listed.Next
		}
	}

	return records, nil
}

func (c Client) fetchPage(ctx context.Context, pageURL string) (listPage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, http.NoBody)
	if err != nil {
		return listPage{}, fmt.Errorf("build swapi request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return listPage{}, fmt.Errorf("get %s: %w", pageURL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return listPage{}, fmt.Errorf("%w: %s answered %d", ErrResponse, pageURL, resp.StatusCode)
	}
	var page listPage
	err = json.NewDecoder(io.LimitReader(resp.Body, maxBodyBytes)).Decode(&page)
	if err != nil {
		return listPage{}, fmt.Errorf("decode %s: %w", pageURL, err)
	}
	if page.Message != "ok" {
		return listPage{}, fmt.Errorf("%w: message %q", ErrResponse, page.Message)
	}

	return page, nil
}

// DecodeSnapshot reads a saved list response (as GET /starships?expanded=true returns it) into
// records, for tests and offline runs.
func DecodeSnapshot(r io.Reader) ([]Record, error) {
	var page listPage
	err := json.NewDecoder(r).Decode(&page)
	if err != nil {
		return nil, fmt.Errorf("decode snapshot: %w", err)
	}
	records := make([]Record, 0, len(page.Results))
	for _, e := range page.Results {
		records = append(records, Record(e))
	}

	return records, nil
}

// SnapshotFile serves records from a saved list response on disk, as a stand-in for the API.
type SnapshotFile struct {
	Path string
}

// FetchRecords reads the snapshot.
func (s SnapshotFile) FetchRecords(context.Context) ([]Record, error) {
	f, err := os.Open(s.Path)
	if err != nil {
		return nil, fmt.Errorf("open snapshot: %w", err)
	}
	defer func() { _ = f.Close() }()

	return DecodeSnapshot(f)
}
