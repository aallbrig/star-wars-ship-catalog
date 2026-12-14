// Package replicas downloads 3D models (glTF binaries) of Starships from where their creators
// published them, with plain net/http. Which model belongs to which Starship, and its credit,
// is chosen by hand in Sources.
package replicas

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
)

// Source is where one Starship's replica is published, and its credit.
type Source struct {
	GLB       string
	Title     string
	Creator   string
	License   string
	SourceURL string
}

// Sources maps SWAPI Starship uids to freely licensed replicas, chosen by hand by comparing
// candidates' renders to each ship's reference picture.
var Sources = map[string]Source{
	"3": { // Star Destroyer
		GLB:       "https://static.poly.pizza/b964c07a-a1ae-4b8d-95a2-0aa9b327e38c.glb",
		Title:     "Star Destroyer 1 V1",
		Creator:   "Joe Scalise",
		License:   "CC-BY 3.0",
		SourceURL: "https://poly.pizza/m/dl2aVTlVph1",
	},
	"12": { // X-wing
		GLB:       "https://static.poly.pizza/6520d5a9-8a54-4a8d-8386-45989fbd9810.glb",
		Title:     "petblo sw xwing",
		Creator:   "Ross B",
		License:   "CC-BY 3.0",
		SourceURL: "https://poly.pizza/m/9qvmlqsC4pd",
	},
}

const (
	maxReplicaBytes = 16 << 20
	userAgent       = "starship-catalog-ingest/1.0"
)

// ErrResponse is returned when a replica cannot be fetched or is not a glTF binary.
var ErrResponse = errors.New("unexpected replica response")

// Replica is a downloaded glTF binary and its credit.
type Replica struct {
	Source

	StarshipID string
	Data       []byte
}

// Client downloads replicas.
type Client struct {
	http *http.Client
}

// NewClient returns a Client using httpClient.
func NewClient(httpClient *http.Client) Client {
	return Client{http: httpClient}
}

// FetchReplicas downloads each source's glTF binary. It returns every replica it could get,
// with an error describing any it could not.
func (c Client) FetchReplicas(ctx context.Context, sources map[string]Source) ([]Replica, error) {
	ids := make([]string, 0, len(sources))
	for id := range sources {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var replicas []Replica
	var errs []error
	for _, id := range ids {
		src := sources[id]
		data, err := c.download(ctx, src.GLB)
		if err != nil {
			errs = append(errs, fmt.Errorf("starship %s: %w", id, err))

			continue
		}
		replicas = append(replicas, Replica{Source: src, StarshipID: id, Data: data})
	}

	return replicas, errors.Join(errs...)
}

func (c Client) download(ctx context.Context, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get %s: %w", target, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s answered %d", ErrResponse, target, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxReplicaBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", target, err)
	}
	if len(data) > maxReplicaBytes {
		return nil, fmt.Errorf("%w: %s is larger than %d bytes", ErrResponse, target, maxReplicaBytes)
	}
	if !bytes.HasPrefix(data, []byte("glTF")) {
		return nil, fmt.Errorf("%w: %s is not a glTF binary", ErrResponse, target)
	}

	return data, nil
}
